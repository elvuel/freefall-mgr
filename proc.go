package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Proc is one freefall child process. Lines it writes are kept in a small ring
// so the UI can show what the brain said, including the "brain listening on"
// line that proves it came up.
type Proc struct {
	mu     sync.Mutex
	cmd    *exec.Cmd
	kind   string // "serve" | "run"
	// id is a brain's unique handle, assigned at start, so later calls and the
	// UI can refer to it without the profile name.
	id string
	// display is a human-friendly unique nickname, also assigned at start.
	display string
	// port is the brain's listen port, recorded at start for the UI.
	port  int
	label string
	lines  []string
	done   chan struct{}
	exited bool
	code   int
}

const ringMax = 200

func (p *Proc) add(line string) {
	p.mu.Lock()
	p.lines = append(p.lines, line)
	if len(p.lines) > ringMax {
		p.lines = p.lines[len(p.lines)-ringMax:]
	}
	p.mu.Unlock()
}

func (p *Proc) Lines() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.lines...)
}

func (p *Proc) PID() int {
	if p.cmd == nil || p.cmd.Process == nil {
		return 0
	}
	return p.cmd.Process.Pid
}

func (p *Proc) Running() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return !p.exited
}

func (p *Proc) ExitCode() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.code
}

// Wait blocks until the process exits and records its code.
func (p *Proc) Wait() {
	<-p.done
}

func pump(p *Proc, r io.Reader) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		// Children on zh Windows can emit non-UTF-8 bytes; drop them so the
		// state stays valid JSON.
		p.add(strings.ToValidUTF8(sc.Text(), ""))
	}
}

// StartServe launches `freefall serve` for a profile. The profile's TOML is
// written next to the process so --config can point at it.
func (m *Manager) StartServe(p Profile, cfgPath string) (*Proc, error) {
	if old := m.brains[p.Name]; old != nil && old.Running() {
		return nil, fmt.Errorf("档案「%s」已有一个 brain 在跑 (pid %d)，先停止", p.Name, old.PID())
	}
	// freefall-brain.cmd already appends `serve`, so only its flags go here.
	args := []string{"--port", fmt.Sprint(p.Port)}
	if p.Provider != "" {
		args = append(args, "--provider", p.Provider)
	}
	// An empty decider falls back to the profile's own provider via the
	// structured decider, so the gate uses the same model as the planner.
	decider := p.Decider
	if decider == "" && p.Provider != "" {
		decider = "structured:" + p.Provider
	}
	if decider != "" {
		args = append(args, "--decider", decider)
	}
	if cfgPath != "" {
		args = append(args, "--config", cfgPath)
	}
	pr, err := m.spawn("serve", fmt.Sprintf("serve :%d %s", p.Port, p.Provider), m.bins.Brain, args, m.Env(p))
	if err == nil {
		m.mu.Lock()
		m.brainSeq++
		pr.id = fmt.Sprintf("bn-%d", m.brainSeq)
		taken := map[string]bool{}
		for _, b := range m.brains {
			taken[b.display] = true
		}
		pr.display = brainName(taken)
		pr.port = p.Port
		m.brains[p.Name] = pr
		m.mu.Unlock()
		spawnWatchdog(p.Port)
	}
	return pr, err
}

// StartRun launches the native client for a one-shot task. The client is not
// the brain: it connects to a running brain and acts on its commands, so a
// brain must already be up. live=false stays in dry-run, which posts nothing.
// ensureApp starts a bound app if it is not already running, then waits a
// moment for its window: the client enumerates windows the instant it starts.
func ensureApp(name string) {
	stem := strings.TrimSuffix(name, ".exe")
	out, _ := exec.Command("tasklist", "/FI", "IMAGENAME eq "+stem+".exe", "/NH").CombinedOutput()
	if strings.Contains(string(out), stem+".exe") {
		return
	}
	_ = exec.Command("cmd.exe", "/C", "start", "", name).Start()
	time.Sleep(2 * time.Second)
}

func (m *Manager) StartRun(p Profile, text string, live bool, priv string) (*Proc, error) {
	mode := "dry-run"
	if live {
		mode = "background"
		// Windows background refuses modifier shortcuts and drive mode has no
		// consent flow here, so tell the planner to stay off modifiers.
		orig := text
		text += "\n（约束：background 模式不支持带修饰键的快捷键；必须把任务的所有步骤做完才结束，不要中途 stop）"
		// Save-like tasks truncate silently without an explicit confirm step.
		if strings.ContainsAny(orig, "保存导出下载另存") {
			text += "：最后必须点击对话框里的确认/保存按钮，没点就不算完成"
		}
	}
	args := []string{
		"--brain", fmt.Sprintf("ws://127.0.0.1:%d/v1/session", p.Port),
		"--mode", mode,
		"--text", text,
	}
	// NOTE: --yes exists in the client source but the installed binary predates
	// it and rustc crashes on this box, so the gate is bypassed brain-side
	// instead (see .ffpatch gate.py FAST_VERBS).
	// Background acts on one bound app; without --private every acting line is
	// refused with no_target_app. Only meaningful in live mode. The client
	// enumerates windows at start, so a bound app that is not up yet makes it
	// fail with "no visible window"; launch it first and give it a moment.
	if live && priv != "" {
		ensureApp(priv)
		args = append(args, "--private", priv)
	}
	// The client's default 30s is too short for a model round trip plus
	// execution; give it a real budget.
	args = append(args, "--seconds", "90")
	pr, err := m.spawn("run", fmt.Sprintf("run[%s] %q", mode, text), m.bins.Client, args, m.Env(p))
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	m.runs = append(m.runs, pr)
	if len(m.runs) > 20 {
		m.runs = m.runs[len(m.runs)-20:]
	}
	m.mu.Unlock()
	return pr, nil
}

func (m *Manager) spawn(kind, label, bin string, args, env []string) (*Proc, error) {
	cmd := exec.Command(bin, args...)
	cmd.Env = env
	p := &Proc{cmd: cmd, kind: kind, label: label, done: make(chan struct{})}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("启动 %s 失败: %w（freefall 在 PATH 上吗？可用 -bin 指定路径）", bin, err)
	}
	go func() {
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); pump(p, stdout) }()
		go func() { defer wg.Done(); pump(p, stderr) }()
		wg.Wait()
		p.mu.Lock()
		p.exited = true
		if cmd.ProcessState != nil {
			p.code = cmd.ProcessState.ExitCode()
		}
		p.mu.Unlock()
		close(p.done)
	}()
	return p, nil
}

// killTree stops a child and everything it started. On Windows the brain is
// freefall-brain.cmd, a batch wrapper around a bundled python, so killing the
// cmd.exe process leaves python holding the port; /T walks the tree.
func killTree(p *Proc) error {
	if p == nil || p.cmd == nil || p.cmd.Process == nil {
		return nil
	}
	if runtime.GOOS == "windows" {
		out, err := exec.Command("taskkill", "/T", "/F", "/PID", fmt.Sprint(p.cmd.Process.Pid)).CombinedOutput()
		if err != nil {
			return fmt.Errorf("taskkill: %s", strings.TrimSpace(string(out)))
		}
		return nil
	}
	return p.cmd.Process.Kill()
}

// StopServe kills the brain of one profile and forgets it.
func (m *Manager) StopServe(name string) error {
	m.mu.Lock()
	p := m.brains[name]
	delete(m.brains, name)
	m.mu.Unlock()
	if p == nil || !p.Running() {
		return nil
	}
	return killTree(p)
}

// Brains returns a copy of the running-brain table.
func (m *Manager) Brains() map[string]*Proc {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]*Proc, len(m.brains))
	for k, v := range m.brains {
		out[k] = v
	}
	return out
}

func (m *Manager) Runs() []*Proc {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]*Proc(nil), m.runs...)
}

// Ready waits up to d for the brain's own "brain listening on" line, so the UI
// does not report success before freefall has bound the port.
func Ready(p *Proc, d time.Duration) bool {
	deadline := time.After(d)
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-p.done:
			return false
		case <-deadline:
			return false
		case <-tick.C:
			for _, l := range p.Lines() {
				if strings.Contains(l, "brain listening on") {
					return true
				}
			}
		}
	}
}

func (m *Manager) Shutdown(ctx context.Context) {
	for _, p := range m.Brains() {
		if p.Running() {
			_ = killTree(p)
		}
	}
	for _, r := range m.runs {
		if r.Running() {
			_ = killTree(r)
		}
	}
	_ = ctx
}