package main

import (
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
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

// Tiers say what freefall can actually drive an app with. "ui-only" is the
// strong claim (it owns a window), "ax-only" is the weak one (no window at all,
// only the accessibility tree — an LSUIElement agent), "none" means neither is
// known, and the badge stays hidden.
const (
	tierNone = "none"
	tierAX   = "ax-only"
	tierUI   = "ui-only"
)

// AppEntry is one launchable app. Display is the binding key freefall is given
// (--target-app / --private); Exec is a cross-check only, never the key, because
// a bundle's executable name and its localized name differ.
type AppEntry struct {
	Display string `json:"display"`
	Exec    string `json:"exec"`
	Path    string `json:"path"`
	Tier    string `json:"tier"`
}

// appScan is the whole table plus the two things the UI needs to know about it:
// the saved aliases and how many candidates the scan actually walked.
type appScan struct {
	Apps    []AppEntry        `json:"apps"`
	Aliases map[string]string `json:"aliases"`
	Scanned int               `json:"scanned"`
}

// ScanApps walks the platform's app sources. It never fails hard: a missing
// directory or a refused exec just contributes nothing.
func ScanApps() appScan {
	seen := map[string]AppEntry{}
	n := 0
	add := func(e AppEntry) {
		if e.Display == "" {
			return
		}
		n++
		// First writer wins: /Applications beats ~/Applications for the same
		// name, which is the order the sources are walked in.
		if _, ok := seen[e.Display]; !ok {
			seen[e.Display] = e
		}
	}
	switch runtime.GOOS {
	case "darwin":
		for _, dir := range []string{"/Applications", "/System/Applications", homeApps()} {
			n += scanMacDir(dir, add)
		}
	case "windows":
		n += scanWinAppPaths(add)
		n += scanWinLinks(add)
	default:
		for _, dir := range []string{"/usr/share/applications", homeShare()} {
			n += scanLinuxDir(dir, add)
		}
	}
	out := make([]AppEntry, 0, len(seen))
	for _, e := range seen {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Display < out[j].Display })
	return appScan{Apps: out, Scanned: n}
}

func homeApps() string {
	if h, err := os.UserHomeDir(); err == nil {
		return filepath.Join(h, "Applications")
	}
	return ""
}

func homeShare() string {
	if h, err := os.UserHomeDir(); err == nil {
		return filepath.Join(h, ".local", "share", "applications")
	}
	return ""
}

// --- macOS ---------------------------------------------------------------

// scanMacDir reads one .app directory: the display name comes from the bundle's
// localized name (CFBundleDisplayName, else CFBundleName), the executable from
// CFBundleExecutable, and the tier from LSUIElement / LSBackgroundOnly.
func scanMacDir(dir string, add func(AppEntry)) int {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range ents {
		if !e.IsDir() || !strings.HasSuffix(e.Name(), ".app") {
			continue
		}
		n++
		p := filepath.Join(dir, e.Name())
		pl := readPlist(filepath.Join(p, "Contents", "Info.plist"))
		name := pl["CFBundleDisplayName"]
		if name == "" {
			name = pl["CFBundleName"]
		}
		if name == "" {
			// No plist name: the bundle's own file name is the last resort.
			name = strings.TrimSuffix(e.Name(), ".app")
		}
		add(AppEntry{Display: name, Exec: pl["CFBundleExecutable"], Path: p,
			Tier: macTier(pl)})
	}
	return n
}

func macTier(pl map[string]string) string {
	if truthy(pl["LSUIElement"]) || truthy(pl["LSBackgroundOnly"]) {
		return tierAX
	}
	return tierUI
}

// readPlist pulls the flat string pairs out of an Apple XML plist. Only the
// keys a bundle name can live under are of interest, so every <string> is kept
// and the rest is discarded by the caller.
func readPlist(path string) map[string]string {
	out := map[string]string{}
	f, err := os.Open(path)
	if err != nil {
		return out
	}
	defer f.Close()
	dec := xml.NewDecoder(f)
	var stack []map[string]string
	key, val := "", ""
	capturing := false
	for {
		tok, err := dec.Token()
		// io.EOF ends the document; anything else is a malformed plist and the
		// pairs read so far are all we get.
		if err != nil {
			break
		}
		switch e := tok.(type) {
		case xml.StartElement:
			switch e.Name.Local {
			case "dict":
				stack = append(stack, map[string]string{})
			case "key":
				capturing = true
				key, val = "", ""
			case "string", "integer", "real":
				capturing = true
				val = ""
			case "true", "false":
				capturing = true
				val = e.Name.Local
			}
		case xml.CharData:
			if capturing {
				val += string(e)
			}
		case xml.EndElement:
			switch e.Name.Local {
			case "key":
				// The text of a <key> is the name; the value element that
				// follows fills val and stores the pair.
				key = strings.TrimSpace(val)
				val = ""
				capturing = false
			case "string", "integer", "real", "true", "false":
				if len(stack) > 0 && key != "" {
					stack[len(stack)-1][key] = strings.TrimSpace(val)
				}
				capturing = false
				key = ""
			case "dict":
				if len(stack) > 0 {
					m := stack[len(stack)-1]
					stack = stack[:len(stack)-1]
					if len(stack) == 0 {
						for k, v := range m {
							out[k] = v
						}
					}
				}
			}
		}
		if err != nil && err != io.EOF {
			break
		}
	}
	return out
}

func truthy(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes":
		return true
	}
	return false
}

// --- Windows -------------------------------------------------------------

// scanWinAppPaths reads HKLM + HKCU App Paths: one recursive reg query per hive,
// whose output pairs each <exe>.exe key with its default value (the exe path).
func scanWinAppPaths(add func(AppEntry)) int {
	n := 0
	for _, hive := range []string{`HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths`,
		`HKCU\SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths`} {
		// reg.exe writes in the console codepage; CJK values arrive mangled.
		// PowerShell decodes them as the ANSI codepage and hands the whole
		// capture back base64, so no encoding flag has to survive the pipe.
		out, err := exec.Command("powershell", "-NoProfile", "-Command",
			"[Console]::InputEncoding=[Text.Encoding]::Default; $o = reg query "+
			quotePS([]string{hive})[0]+" /s | Out-String; [Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($o))").Output()
		if err != nil {
			continue
		}
		dec, berr := base64.StdEncoding.DecodeString(strings.TrimSpace(string(out)))
		if berr != nil {
			continue
		}
		out = dec
		key := ""
		for _, line := range strings.Split(string(out), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			if strings.HasPrefix(line, "HKEY") {
				key = line
				continue
			}
			if key == "" || !strings.Contains(line, "REG_") {
				continue
			}
			parts := strings.Fields(line)
			if len(parts) < 3 {
				continue
			}
			target := strings.Join(parts[2:], " ")
			base := strings.TrimSuffix(filepath.Base(key), ".exe")
			if base == "" || base == "(Default)" {
				continue
			}
			n++
			add(AppEntry{Display: base, Exec: base + ".exe", Path: target, Tier: winTier(target)})
		}
	}
	return n
}

// scanWinLinks walks the two Start Menu trees. One PowerShell call resolves
// every shortcut's target, so the display name is the shortcut's own name and
// the tier can still come from the target's PE subsystem.
func scanWinLinks(add func(AppEntry)) int {
	dirs := []string{}
	for _, base := range []string{os.Getenv("APPDATA"), os.Getenv("ProgramData")} {
		if base != "" {
			dirs = append(dirs, filepath.Join(base, "Microsoft", "Windows", "Start Menu", "Programs"))
		}
	}
	if len(dirs) == 0 {
		return 0
	}
	// The tab separator is a literal backtick-t inside PowerShell's own string,
	// so the Go side has to be an interpreted string, not a raw one.
	// Base64 per line: the console codepage mangles CJK shortcut names on the
	// way out, and no encoding flag survives it reliably.
	script := "$w=New-Object -ComObject WScript.Shell; Get-ChildItem -Path " +
		strings.Join(quotePS(dirs), ",") +
		" -Recurse -Filter *.lnk -ErrorAction SilentlyContinue |" +
		" ForEach-Object { [Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($_.FullName + \"`t\" + $w.CreateShortcut($_.FullName).TargetPath)) }"
	out, err := exec.Command("powershell", "-NoProfile", "-Command", script).Output()
	if err != nil {
		return 0
	}
	n := 0
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		raw, berr := base64.StdEncoding.DecodeString(line)
		if berr != nil {
			continue
		}
		f := strings.SplitN(string(raw), "\t", 2)
		lnk, target := f[0], ""
		if len(f) > 1 {
			target = strings.TrimSpace(f[1])
		}
		name := strings.TrimSuffix(filepath.Base(lnk), ".lnk")
		if name == "" {
			continue
		}
		n++
		add(AppEntry{Display: name, Exec: filepath.Base(target), Path: lnk, Tier: winTier(target)})
	}
	return n
}

func quotePS(list []string) []string {
	out := make([]string, 0, len(list))
	for _, s := range list {
		out = append(out, `'`+strings.ReplaceAll(s, "'", "''")+`'`)
	}
	return out
}

// winTier reads the PE subsystem of a target: 2 is the GUI subsystem, anything
// else (console, or no file to read) is not a windowed app we can claim.
func winTier(path string) string {
	if path == "" || !strings.HasSuffix(strings.ToLower(path), ".exe") {
		return tierNone
	}
	b, err := os.ReadFile(path)
	if err != nil || len(b) < 0x40 {
		return tierNone
	}
	if b[0] != 'M' || b[1] != 'Z' {
		return tierNone
	}
	off := int(b[0x3C]) | int(b[0x3D])<<8 | int(b[0x3E])<<16 | int(b[0x3F])<<24
	sub := off + 4 + 20 + 68 // PE sig + COFF header + optional header to Subsystem
	if sub+2 > len(b) {
		return tierNone
	}
	if int(b[sub])|int(b[sub+1])<<8 == 2 {
		return tierUI
	}
	return tierNone
}

// --- Linux ---------------------------------------------------------------

// scanLinuxDir reads .desktop files. NoDisplay and a missing Exec both mean
// freefall has nothing to bind, so those are tier none rather than dropped.
func scanLinuxDir(dir string, add func(AppEntry)) int {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".desktop") {
			continue
		}
		n++
		d := readDesktop(filepath.Join(dir, e.Name()))
		name := d["Name"]
		if name == "" {
			name = strings.TrimSuffix(e.Name(), ".desktop")
		}
		tier := tierUI
		if truthy(d["NoDisplay"]) || strings.TrimSpace(d["Exec"]) == "" {
			tier = tierNone
		}
		add(AppEntry{Display: name, Exec: d["Exec"], Path: filepath.Join(dir, e.Name()), Tier: tier})
	}
	return n
}

func readDesktop(path string) map[string]string {
	b, err := os.ReadFile(path)
	if err != nil {
		return map[string]string{}
	}
	out := map[string]string{}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "[") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		// A localized key (Name[zh_CN]) loses to the plain one.
		if strings.Contains(k, "[") {
			continue
		}
		if _, has := out[k]; !has {
			out[k] = strings.TrimSpace(v)
		}
	}
	return out
}

// --- lookup, running, launch ---------------------------------------------

// ResolveApp finds an entry by display name, or by alias when the name is one.
func (m *Manager) ResolveApp(name string) (AppEntry, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return AppEntry{}, false
	}
	m.mu.Lock()
	alias := m.Store.Aliases[name]
	m.mu.Unlock()
	if alias != "" {
		name = alias
	}
	scan := ScanApps()
	for _, e := range scan.Apps {
		if e.Display == name {
			return e, true
		}
	}
	// A bind may name an executable rather than a display name; match on that
	// too so a stale binding still resolves.
	for _, e := range scan.Apps {
		if e.Exec != "" && strings.TrimSuffix(e.Exec, ".exe") == name {
			return e, true
		}
	}
	return AppEntry{}, false
}

// appRunning reports whether a process of this app is up. The check is the same
// shape handleApps uses, narrowed to one app.
func appRunning(e AppEntry) bool {
	stem := e.Exec
	if stem == "" {
		stem = e.Display
	}
	if stem == "" {
		return false
	}
	switch runtime.GOOS {
	case "windows":
		out, err := exec.Command("tasklist", "/FI", "IMAGENAME eq \""+stem+"\"", "/NH").CombinedOutput()
		return err == nil && strings.Contains(string(out), stem)
	default:
		out, err := exec.Command("pgrep", "-x", strings.TrimSuffix(stem, ".app")).CombinedOutput()
		return err == nil && len(strings.TrimSpace(string(out))) > 0
	}
}

// appPid is the pid whose window we are waiting for. On macOS `open` is only a
// launcher: it exits at once, so its own pid is never the app's. Resolve the
// real one by name and fall back to the spawned pid when that misses.
//
// `open` returns before the app exists under its name, so a single pgrep races
// it and misses: the fallback is then the already-dead launcher pid, and the
// readiness loop below waits on a pid that owns no window, making every launch
// report 迟. Poll by name until the app shows up, then fall back.
func appPid(e AppEntry, fallback int) int {
	if runtime.GOOS != "darwin" {
		return fallback
	}
	stem := strings.TrimSuffix(e.Exec, ".exe")
	if stem == "" {
		stem = strings.TrimSuffix(e.Display, ".app")
	}
	if stem == "" {
		return fallback
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		if out, err := exec.Command("pgrep", "-x", stem).Output(); err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				if n, err := strconv.Atoi(strings.TrimSpace(line)); err == nil && n > 0 {
					return n
				}
			}
		}
		if time.Now().After(deadline) {
			return fallback
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// pidOwnsWindow is the readiness signal: the launched pid has to own a window
// before freefall's client enumerates them. Linux has no portable per-pid
// window query here, so aliveness is what it degrades to.
func pidOwnsWindow(pid int) bool {
	switch runtime.GOOS {
	case "windows":
		out, err := exec.Command("powershell", "-NoProfile", "-Command",
			fmt.Sprintf(`(Get-Process -Id %d -ErrorAction SilentlyContinue).MainWindowTitle`, pid)).Output()
		return err == nil && strings.TrimSpace(string(out)) != ""
	case "darwin":
		out, err := exec.Command("osascript", "-e",
			fmt.Sprintf(`tell application "System Events" to count of windows of (first process whose unix id is %d)`, pid)).Output()
		return err == nil && strings.TrimSpace(string(out)) != "0"
	default:
		// Linux has no portable per-pid window query here; /proc says whether
		// the process is still the one we started.
		_, err := os.Stat("/proc/" + itoa(pid))
		return err == nil
	}
}

// launchTimeout is how long a launched app gets to own a window before the call
// degrades its own tier and says so.
const launchTimeout = 8 * time.Second

// LaunchApp spawns an app and waits for its window. The returned tier is the
// entry's own tier, degraded when the window never showed up: a claim the
// machine did not confirm is not a claim.
func (m *Manager) LaunchApp(name string) (AppEntry, string, int, bool, string, error) {
	e, ok := m.ResolveApp(name)
	if !ok {
		return AppEntry{}, tierNone, 0, false, "", fmt.Errorf("没有这个 app: %s", name)
	}
	if appRunning(e) {
		return e, e.Tier, 0, true, "", nil
	}
	cmd, err := launchCmd(e)
	if err != nil {
		return e, e.Tier, 0, false, "", err
	}
	if err := cmd.Start(); err != nil {
		return e, e.Tier, 0, false, "", fmt.Errorf("启动 %s 失败: %w", e.Display, err)
	}
	// The tier the caller gets back is the one this call proved, not the one
	// the bundle claims.
	tier := e.Tier
	pid := appPid(e, cmd.Process.Pid)
	// An ax-only app never owns a window by definition, so polling one for the
	// full 8s would answer 未响应 one pixel from a badge that says 仅辅助功能.
	if tier == tierAX {
		return e, tier, pid, true, "", nil
	}
	deadline := time.After(launchTimeout)
	tick := time.NewTicker(300 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-deadline:
			if tier == tierUI {
				tier = tierAX
			}
			return e, tier, pid, false, fmt.Sprintf("%s 启动了，但 %s 内没看到它的窗口", e.Display, launchTimeout), nil
		case <-tick.C:
			if pidOwnsWindow(pid) {
				return e, tier, pid, true, "", nil
			}
		}
	}
}

func launchCmd(e AppEntry) (*exec.Cmd, error) {
	switch runtime.GOOS {
	case "darwin":
		if e.Path != "" {
			return exec.Command("open", e.Path), nil
		}
		return exec.Command("open", "-a", e.Display), nil
	case "windows":
		if e.Path != "" && strings.HasSuffix(strings.ToLower(e.Path), ".lnk") {
			return exec.Command("cmd.exe", "/C", "start", "", e.Path), nil
		}
		if e.Path != "" {
			return exec.Command(e.Path), nil
		}
		return exec.Command("cmd.exe", "/C", "start", "", e.Display), nil
	default:
		if e.Exec == "" {
			return nil, fmt.Errorf("%s 没有 Exec，起不来", e.Display)
		}
		f := strings.Fields(e.Exec)
		return exec.Command(f[0], f[1:]...), nil
	}
}

// --- handlers -------------------------------------------------------------

// handleAppsTable is the full table: entries, the saved aliases, and how many
// candidates the scan walked (0 means the scan found nothing to walk).
func (m *Manager) handleAppsTable(w http.ResponseWriter, r *http.Request) {
	s := ScanApps()
	m.mu.Lock()
	al := map[string]string{}
	for k, v := range m.Store.Aliases {
		al[k] = v
	}
	m.mu.Unlock()
	if s.Apps == nil {
		s.Apps = []AppEntry{}
	}
	writeJSON(w, s)
}

// handleAppsResolve answers the badge: which tier the named app claims, and
// whether it is up right now. A name that resolves to nothing is a 404, not an
// empty body, so the UI can tell "unknown" from "known and tierless".
func (m *Manager) handleAppsResolve(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	e, ok := m.ResolveApp(name)
	if !ok {
		fail(w, 404, "没有这个 app: "+name)
		return
	}
	writeJSON(w, map[string]any{"entry": e, "tier": e.Tier, "running": appRunning(e)})
}

// handleAppsLaunch spawns and waits. The verdict rides in the body, not the
// status: a launch that timed out is still a 200 with ready=false and a why.
func (m *Manager) handleAppsLaunch(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		fail(w, 400, "JSON 解析失败: "+err.Error())
		return
	}
	e, tier, pid, ready, why, err := m.LaunchApp(body.Name)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true, "pid": pid, "tier": tier, "ready": ready, "why": why, "display": e.Display})
}

// handleAppsAlias remembers an alias for a display name. The alias is the key
// the operator types; the display name stays the binding key.
func (m *Manager) handleAppsAlias(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Alias string `json:"alias"`
		Name  string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		fail(w, 400, "JSON 解析失败: "+err.Error())
		return
	}
	alias, name := strings.TrimSpace(body.Alias), strings.TrimSpace(body.Name)
	if alias == "" || name == "" {
		fail(w, 400, "别名和应用名都不能为空")
		return
	}
	if _, ok := m.ResolveApp(name); !ok {
		fail(w, 404, "没有这个 app: "+name)
		return
	}
	m.mu.Lock()
	if m.Store.Aliases == nil {
		m.Store.Aliases = map[string]string{}
	}
	m.Store.Aliases[alias] = name
	m.mu.Unlock()
	if err := m.save(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true, "aliases": m.Store.Aliases})
}

// handleAppsAliasDel forgets one alias. Deleting an unknown one is not an
// error: the end state is what the caller asked for.
func (m *Manager) handleAppsAliasDel(w http.ResponseWriter, r *http.Request) {
	alias := strings.TrimSpace(r.URL.Query().Get("alias"))
	m.mu.Lock()
	delete(m.Store.Aliases, alias)
	m.mu.Unlock()
	if err := m.save(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}
