package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

type apiState struct {
	Bin       Binaries            `json:"bins"`
	StorePath string              `json:"storePath"`
	Profiles  []Profile           `json:"profiles"`
	Active    string              `json:"active"`
	Keys      map[string][]string  `json:"keys"`
	Brains    map[string]procView  `json:"brains"`
	Runs      []procView           `json:"runs"`
	// OldGangster is the old-Mac compat selector the UI checkbox mirrors.
	OldGangster bool `json:"oldGangster"`
	// FreefallRepo is the global old-gangster checkout path; RepoOK/RepoWhy say
	// whether it actually holds an elvuel/freefall og checkout.
	FreefallRepo string `json:"freefallRepo"`
	RepoOK       bool   `json:"repoOK"`
	RepoWhy      string `json:"repoWhy,omitempty"`
	// RepoFromFlag says the path came from -freefall-repo at launch.
	RepoFromFlag bool `json:"repoFromFlag"`
}

type procView struct {
	Kind    string   `json:"kind"`
	ID      string   `json:"id,omitempty"`
	Name    string   `json:"name,omitempty"`
	Port    int      `json:"port,omitempty"`
	Label   string   `json:"label"`
	PID     int      `json:"pid"`
	Running bool     `json:"running"`
	Code    int      `json:"code"`
	Lines   []string `json:"lines"`
}

func view(p *Proc) *procView {
	if p == nil {
		return nil
	}
	return &procView{Kind: p.kind, ID: p.id, Name: p.display, Port: p.port, Label: p.label, PID: p.PID(), Running: p.Running(), Code: p.ExitCode(), Lines: p.Lines()}
}

func (m *Manager) state() apiState {
	act, _ := m.Active()
	keys := map[string][]string{}
	for _, p := range m.Store.Profiles {
		keys[p.Name] = m.Keys(p.Name)
	}
	runs := []procView{}
	for _, r := range m.Runs() {
		runs = append(runs, *view(r))
	}
	profs := m.List()
	if profs == nil {
		profs = []Profile{} // never marshal null: the UI maps over this
	}
	brains := map[string]procView{}
	for name, pr := range m.Brains() {
		brains[name] = *view(pr)
	}
	repo := m.FreefallRepo()
	ok, why := repoCheck(repo)
	m.mu.Lock()
	fromFlag := m.repoFromFlag
	m.mu.Unlock()
	return apiState{
		Bin: m.bins, StorePath: m.path, Profiles: profs, Active: act.Name,
		Keys: keys, Brains: brains, Runs: runs, OldGangster: m.OldGangster(),
		FreefallRepo: repo, RepoOK: ok, RepoWhy: why, RepoFromFlag: fromFlag,
	}
}

// handleOldGangster flips the old-Mac compat selector from the UI checkbox.
func (m *Manager) handleOldGangster(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		fail(w, 405, "用 POST")
		return
	}
	var body struct {
		On bool `json:"on"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		fail(w, 400, "JSON 解析失败: "+err.Error())
		return
	}
	m.SetOldGangster(body.On)
	writeJSON(w, m.state())
}

// handleFreefallRepo sets the global old-gangster checkout path.
func (m *Manager) handleFreefallRepo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		fail(w, 405, "用 POST")
		return
	}
	var body struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		fail(w, 400, "JSON 解析失败: "+err.Error())
		return
	}
	m.SetFreefallRepo(strings.TrimSpace(body.Path))
	writeJSON(w, m.state())
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	w.WriteHeader(code)
	writeJSON(w, map[string]string{"error": msg})
}

// cfgFor writes a profile's TOML to a per-profile file and returns its path.
func (m *Manager) cfgFor(p Profile) (string, error) {
	dir := filepath.Dir(m.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, "profile-"+p.Name+".toml")
	if err := os.WriteFile(path, []byte(ConfigTOML(p, m.Store.Keys[p.Name])), 0o600); err != nil {
		return "", err
	}
	return path, nil
}

func (m *Manager) handleState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, m.state())
}

func (m *Manager) handleProfiles(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		fail(w, 405, "用 POST")
		return
	}
	var p Profile
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		fail(w, 400, "JSON 解析失败: "+err.Error())
		return
	}
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		fail(w, 400, "档案名不能为空")
		return
	}
	// 0 means "unset" and Upsert fills the documented 8765; anything else has to
	// be a real port. Without this an out-of-range value goes straight to disk
	// and the 控制 panel then prefills it as if it were the profile's port.
	if p.Port != 0 && (p.Port < 1 || p.Port > 65535) {
		fail(w, 400, fmt.Sprintf("serve 端口 %d 不是合法端口（1–65535），换一个空闲端口或留空用默认 8765", p.Port))
		return
	}
	if err := m.Upsert(p); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, m.state())
}

func (m *Manager) handleDelete(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if err := m.Delete(name); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, m.state())
}

func (m *Manager) handleActivate(w http.ResponseWriter, r *http.Request) {
	if err := m.Activate(r.URL.Query().Get("name")); err != nil {
		fail(w, 400, err.Error())
		return
	}
	writeJSON(w, m.state())
}

func (m *Manager) handleKeys(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Profile string            `json:"profile"`
		Values  map[string]string `json:"values"`
		Clear   bool              `json:"clear"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		fail(w, 400, "JSON 解析失败: "+err.Error())
		return
	}
	var err error
	if body.Clear {
		err = m.ClearKeys(body.Profile)
	} else {
		err = m.SetKeys(body.Profile, body.Values)
	}
	if err != nil {
		fail(w, 500, "写密钥失败: "+err.Error())
		return
	}
	writeJSON(w, m.state())
}

// handleImport lists provider candidates found in other agents' configs.
func (m *Manager) handleImport(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"imported": ImportProviders()})
}

func (m *Manager) handleServeStart(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	var p Profile
	var ok bool
	if name != "" {
		q, i := m.find(name)
		p, ok = q, i >= 0
	} else {
		p, ok = m.Active()
	}
	if !ok {
		fail(w, 400, "没有档案")
		return
	}
	// The port is a brain-start argument, not a profile field: the UI passes
	// it from the 控制 panel.
	if q := r.URL.Query().Get("port"); q != "" {
		if n, err := strconv.Atoi(q); err == nil && n > 0 && n < 65536 {
			p.Port = n
		}
	}
	if p.Port <= 0 {
		p.Port = 8765
	}
	cfg, err := m.cfgFor(p)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	if pid, busy := portListener(p.Port); busy {
		fail(w, 400, fmt.Sprintf("端口 %d 已被 pid %d 占用，换端口或先停掉它", p.Port, pid))
		return
	}
	pr, err := m.StartServe(p, cfg)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	ready := Ready(pr, 20*time.Second)
	why := ""
	if !ready {
		// The brain got far enough to print why it died; surface that instead
		// of a bare timeout.
		for i := len(pr.lines) - 1; i >= 0; i-- {
			if strings.Contains(pr.lines[i], "error:") {
				why = pr.lines[i]
				break
			}
		}
	}
	writeJSON(w, map[string]any{"ok": true, "ready": ready, "why": why, "proc": view(pr)})
}

// handleRunStop kills one in-flight run by handle; the queue loop watches the
// same flag and abandons its remaining lines.
func (m *Manager) handleRunStop(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		fail(w, 400, "缺 name")
		return
	}
	m.mu.Lock()
	var pr *Proc
	for _, p := range m.runs {
		if p.id == name {
			pr = p
			break
		}
	}
	m.mu.Unlock()
	if pr == nil {
		fail(w, 404, "没有这个 run: "+name)
		return
	}
	if err := killTree(pr); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

func (m *Manager) handleLogClear(w http.ResponseWriter, r *http.Request) {
	m.ClearLog()
	writeJSON(w, map[string]any{"ok": true})
}

func (m *Manager) handleServeStop(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		ap, _ := m.Active()
		name = ap.Name
	}
	if err := m.StopServe(name); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, m.state())
}

func (m *Manager) handleRun(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Text    string `json:"text"`
		Live    bool   `json:"live"`
		Private string `json:"private"`
		// Brain is a brain handle (bn-N) or profile name; empty means active.
		Brain string `json:"brain"`
		// MaxTurns caps this task's turns; 0 means the default (100).
		MaxTurns int `json:"max_turns"`
		Seconds  int `json:"seconds"`
		// Mode is dry-run / background / drive; an empty or legacy live=true
		// body still maps to background in the UI layer.
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		fail(w, 400, "JSON 解析失败: "+err.Error())
		return
	}
	if body.MaxTurns > 0 {
		m.maxTurns = body.MaxTurns
	}
	if strings.TrimSpace(body.Text) == "" {
		fail(w, 400, "任务文本不能为空")
		return
	}
	var p Profile
	var ok bool
	if body.Brain != "" {
		// A brain handle (bn-N) or a profile name picks which brain the run
		// talks to; without it the run uses the active profile.
		for name, pr := range m.Brains() {
			if pr.id == body.Brain || name == body.Brain {
				// The map key is the handle now; the run needs the profile the
				// brain was started from, which lives on pr.prof.
				q, i := m.find(pr.prof)
				p, ok = q, i >= 0
				// The run dials p.Port, and the profile's port is only where the
				// brain was *meant* to listen: a brain started on another port
				// (or an orphan on the profile's) would be missed. Dial the brain
				// that was actually picked.
				if ok {
					p.Port = pr.port
				}
				break
			}
		}
		if !ok {
			fail(w, 400, "没有这个 brain: "+body.Brain)
			return
		}
	} else {
		p, ok = m.Active()
	}
	if !ok {
		fail(w, 400, "没有档案")
		return
	}
	cfg, err := m.cfgFor(p)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	_ = cfg
	pr, err := m.StartRun(p, body.Text, body.Mode, body.Private, body.Seconds)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true, "proc": view(pr)})
}
// sysHosts own a window but are not apps; offering them makes the picker read
// as noise and they 404 on resolve.
var sysHosts = map[string]bool{
	"TextInputHost": true, "SearchHost": true, "ShellExperienceHost": true,
	"ApplicationFrameHost": true, "LockApp": true, "StartMenuExperienceHost": true,
}

// handleApps lists candidate bind names: the installed table plus whatever is
// running with a window. Running is an annotation, never a filter, so a closed
// app stays bindable and a titled window that MainWindowTitle drops (explorer,
// tray apps) still shows through the table.
func (m *Manager) handleApps(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command",
			"[Console]::OutputEncoding=[Text.Encoding]::UTF8; Get-Process | Where-Object { $_.MainWindowTitle } | Select-Object -ExpandProperty Name | Sort-Object -Unique")
	} else {
		cmd = exec.CommandContext(ctx, "ps", "-axo", "comm=")
	}
	out, err := cmd.Output()
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	running := map[string]bool{}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		// Skip before Base: filepath.Base("") is ".", which would show up
		// as a junk candidate from the trailing newline of every output.
		if line == "" {
			continue
		}
		// On macOS a bare comm is every process on the box, not an app; only
		// bundle executables qualify.
		if runtime.GOOS != "windows" && !strings.Contains(line, ".app/") {
			continue
		}
		name := filepath.Base(line)
		if name == "" || sysHosts[name] || running[name] {
			continue
		}
		running[name] = true
	}
	seen := map[string]bool{}
	var apps []string
	for _, e := range ScanApps().Apps {
		if e.Display == "" || seen[e.Display] {
			continue
		}
		seen[e.Display] = true
		apps = append(apps, e.Display)
	}
	var run []string
	for name := range running {
		if seen[name] {
			continue
		}
		seen[name] = true
		apps = append(apps, name)
		run = append(run, name)
	}
	sort.Strings(apps)
	sort.Strings(run)
	writeJSON(w, map[string]any{"apps": apps, "running": run})
}
