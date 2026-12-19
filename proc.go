package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Proc is one freefall child process. Lines it writes are kept in a small ring
// so the UI can show what the brain said, including the "brain listening on"
// line that proves it came up.
type Proc struct {
	mu   sync.Mutex
	cmd  *exec.Cmd
	kind string // "serve" | "run"
	// id is a brain's unique handle, assigned at start, so later calls and the
	// UI can refer to it without the profile name.
	id string
	// display is a human-friendly unique nickname, also assigned at start.
	display string
	// port is the brain's listen port, recorded at start for the UI.
	port int
	// prof is the profile this brain was started from, so a bare name can
	// still find it after the handle-keyed map stopped holding names.
	prof   string
	label  string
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

// bundledPython names the interpreter freefall ships beside the brain
// launcher. The Windows bundle carries python.exe; the unix bundles do not.
func bundledPython() string {
	if runtime.GOOS == "windows" {
		return "python.exe"
	}
	return "python3"
}

// patchDirOr returns the .ffpatch dir next to the exe, or "" when absent.
func patchDirOr(exe string) string {
	p := filepath.Join(filepath.Dir(exe), ".ffpatch")
	if dirExists(p) {
		return p
	}
	return ""
}

// patchDir is patchDirOr for callers that do not have the exe path.
func patchDir() (string, bool) {
	exe, err := os.Executable()
	if err != nil {
		return "", false
	}
	p := patchDirOr(exe)
	if p == "" {
		return "", false
	}
	return p, true
}

// StartServe launches `freefall serve` for a profile. The profile's TOML is
// written next to the process so --config can point at it.
func (m *Manager) StartServe(p Profile, cfgPath string) (*Proc, error) {
	// One profile may run several brains at once; each gets its own handle bn-N
	// and its own port, so the map is keyed by handle, not profile name.
	// freefall-brain.cmd already appends `serve`, so only its flags go here.
	args := []string{"--port", fmt.Sprint(p.Port)}
	// The brain refuses Drive from any client it did not start itself: without
	// --drive the client's --drive-consent is refused and the session closes at
	// once, which the client sees as a dead socket. mgr's client is always such
	// a client, so every drive run needs this.
	args = append(args, "--drive")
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
	execPath, spawnArgs := m.bins.Brain, args
	// 0.3.0's bundled python ships a ._pth, which puts it in isolated mode
	// and ignores PYTHONPATH — so the .ffpatch shadow no longer takes. When
	// the patch dir exists, skip brain.cmd and boot the bundled python with
	// a bootstrap that inserts .ffpatch at the head of sys.path.
	if pd, ok := patchDir(); ok {
		py := filepath.Join(filepath.Dir(m.bins.Brain), "brain", "python", bundledPython())
		// The bundled python only exists beside an installed brain. A dev
		// launcher (or a bare name) has no such directory, so boot the
		// launcher itself and let its own interpreter carry the patch.
		if _, ok := firstExisting(py); ok {
			boot := fmt.Sprintf("import sys,runpy;sys.path.insert(0,%q);sys.argv=[%q]+sys.argv[1:];runpy.run_module(%q,run_name=%q)",
				pd, "freefall", "freefall.cli", "__main__")
			// brain.cmd appends `serve` itself; the bootstrap must too.
			execPath, spawnArgs = py, append([]string{"-c", boot, "serve"}, args...)
		}
	}
	pr, err := m.spawn("serve", fmt.Sprintf("serve :%d %s", p.Port, p.Provider), execPath, spawnArgs, m.Env(p))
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
		pr.prof = p.Name
		m.brains[pr.id] = pr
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
	if runtime.GOOS == "windows" {
		stem := strings.TrimSuffix(name, ".exe")
		out, _ := exec.Command("tasklist", "/FI", "IMAGENAME eq "+stem+".exe", "/NH").CombinedOutput()
		if strings.Contains(string(out), stem+".exe") {
			return
		}
		_ = exec.Command("cmd.exe", "/C", "start", "", name).Start()
		time.Sleep(2 * time.Second)
		return
	}
	// unix: pgrep -x matches the process name exactly. A miss is harmless —
	// `open -a` on an already-running app only activates it.
	stem := strings.TrimSuffix(name, ".app")
	if out, err := exec.Command("pgrep", "-x", stem).CombinedOutput(); err == nil && len(out) > 0 {
		return
	}
	_ = exec.Command("open", "-a", name).Start()
	time.Sleep(2 * time.Second)
}

// bringToFront makes the bound app the foreground window: background mode
// denies clicks that land outside the shared window (off_target_window), and
// a freshly started app is not necessarily frontmost.
func bringToFront(name string) {
	if runtime.GOOS == "windows" {
		stem := strings.TrimSuffix(name, ".exe")
		script := `$w=New-Object -ComObject WScript.Shell; foreach($p in (Get-Process | Where-Object { $_.ProcessName -like '` + stem + `' }) { try { $w.AppActivate($p.Id) } catch {} }`
		_ = exec.Command("powershell", "-NoProfile", "-Command", script).Run()
		time.Sleep(500 * time.Millisecond)
		return
	}
	q := strings.ReplaceAll(name, `"`, `\"`)
	_ = exec.Command("osascript", "-e", `tell application "`+q+`" to activate`).Run()
	time.Sleep(500 * time.Millisecond)
}

func (m *Manager) StartRun(p Profile, text string, mode string, priv string, seconds int) (*Proc, error) {
	if mode != "background" && mode != "drive" && mode != "guide" {
		mode = "dry-run"
	}
	if mode == "background" {
		// Windows background refuses modifier shortcuts and drive mode has no
		// consent flow here, so tell the planner to stay off modifiers.
		orig := text
		text += "\n（约束：background 模式不支持带修饰键的快捷键，禁用 ctrl+l/ctrl+t/ctrl+w 等；地址栏用点击或元素定位聚焦；type 文本不要带换行符；不要用 focus 命令（background 下报 background_focus），用坐标点击，坐标须落在目标窗口内，否则报 off_target_window；若该 app 有多个窗口，只操作带黄边框的 private 窗口；必须把任务的所有步骤做完才结束，不要中途 stop）"
		// Save-like tasks truncate silently without an explicit confirm step.
		if strings.ContainsAny(orig, "保存导出下载另存") {
			text += "：最后必须点击对话框里的确认/保存按钮，没点就不算完成"
		}
	}
	// The two clients do not share a CLI. The Windows binary takes bare
	// flags; the macOS Swift client takes a subcommand first and spells the
	// same ideas differently (--target-app, --once, --drive-consent).
	mac := runtime.GOOS != "windows"
	args := []string{}
	if mac {
		args = append(args, "connect")
	}
	args = append(args,
		"--brain", fmt.Sprintf("ws://127.0.0.1:%d/v1/session", p.Port),
		"--mode", mode,
		"--text", text,
	)
	if mac {
		// With no terminal attached nobody can answer the drive prompt, so
		// consent up front.
		args = append(args, "--drive-consent")
	} else {
		// 0.3.0's client asks for yes before the first frame; with no
		// terminal attached nobody can answer, so accept up front.
		args = append(args, "--yes")
	}
	// NOTE: --yes is passed above; the 0.2.0 binary lacked it and rustc
	// crashed on this box, which is why the gate was bypassed brain-side
	// instead (see .ffpatch gate.py FAST_VERBS).
	// Background acts on one bound app; without --private every acting line is
	// refused with no_target_app. Only meaningful in live mode. The client
	// enumerates windows at start, so a bound app that is not up yet makes it
	// fail with "no visible window"; launch it first and give it a moment.
	if mode != "dry-run" && priv != "" {
		ensureApp(priv)
		bringToFront(priv)
		if mac {
			args = append(args, "--target-app", priv)
		} else {
			args = append(args, "--private", priv)
		}
	}
	// The client's default 30s is too short for a model round trip plus
	// execution; give it a real budget, overridable per run.
	if seconds <= 0 {
		seconds = 90
	}
	if mac {
		args = append(args, "--once", fmt.Sprint(seconds))
	} else {
		args = append(args, "--seconds", fmt.Sprint(seconds))
	}
	pr, err := m.spawn("run", fmt.Sprintf("run[%s] %q", mode, text), m.bins.Client, args, m.Env(p))
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	m.runSeq++
	pr.id = fmt.Sprintf("run-%d", m.runSeq)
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
	// Own process group, so killTree can take the whole tree with one signal.
	// Without this, killing a wrapper script orphans the real listener.
	setProcGroup(cmd)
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
		// Name the flag that actually overrides this binary: -brain for the
		// brain launcher, -client for the native client.
		flag := "-client"
		if kind == "serve" {
			flag = "-brain"
		}
		return nil, fmt.Errorf("启动 %s 失败: %w（在 PATH 上找不到，可用 %s 指定路径）", bin, err, flag)
	}
	go func() {
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); pump(p, stdout) }()
		go func() { defer wg.Done(); pump(p, stderr) }()
		wg.Wait()
		// Reap the child. Without this every stopped brain leaves a zombie on
		// unix, and ProcessState stays nil so ExitCode is永远 0.
		_ = cmd.Wait()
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

// killTree stops a child and everything it started. The mechanism is
// platform-shaped and lives in proc_windows.go / proc_unix.go.
func killTree(p *Proc) error {
	if p == nil || p.cmd == nil || p.cmd.Process == nil {
		return nil
	}
	return killTreeOS(p)
}

// StopServe kills one brain by handle (bn-N); a bare profile name stops the
// first brain of that profile, which is what the old single-brain UI passed.
func (m *Manager) StopServe(name string) error {
	m.mu.Lock()
	p := m.brains[name]
	key := name
	if p == nil {
		for k, b := range m.brains {
			if b.prof == name {
				p, key = b, k
				break
			}
		}
	}
	delete(m.brains, key)
	m.mu.Unlock()
	if p == nil || !p.Running() {
		return nil
	}
	return killTree(p)
}

// Brains returns a copy of the running-brain table.
// ClearLog wipes the captured output of every brain and run, so the wall's
// log can be emptied without restarting anything.
func (m *Manager) ClearLog() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, pr := range m.brains {
		pr.mu.Lock()
		pr.lines = nil
		pr.mu.Unlock()
	}
	for _, pr := range m.runs {
		pr.mu.Lock()
		pr.lines = nil
		pr.mu.Unlock()
	}
}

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
