package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// KeyVendors mirrors freefall's DEFAULT_KEY_ENVS (src/freefall/config.py). The
// key UI is driven by this list, one row per vendor, so a key is always tied to
// the provider it belongs to instead of a free-form global env var name. The
// first env var of each vendor is the one freefall reads first.
var KeyVendors = []struct {
	Name string
	Envs []string
}{
	{"openai", []string{"OPENAI_API_KEY"}},
	{"anthropic", []string{"ANTHROPIC_API_KEY", "CLAUDE_API_KEY"}},
	{"gemini", []string{"GEMINI_API_KEY", "GOOGLE_API_KEY"}},
	{"openrouter", []string{"OPENROUTER_API_KEY"}},
	{"deepseek", []string{"DEEPSEEK_API_KEY"}},
	{"vercel", []string{"AI_GATEWAY_API_KEY"}},
	{"openai-compatible", []string{"OPENAI_COMPATIBLE_API_KEY"}},
	{"deepgram", []string{"DEEPGRAM_API_KEY"}},
	{"typesafe", []string{"TYPESAFE_API_KEY"}},
	{"dashscope", []string{"DASHSCOPE_API_KEY"}},
	{"dexter", []string{"FREEFALL_DEXTER_KEY"}},
}

// Profile is one agent configuration. The api keys live in Store.Keys (on
// disk, 0600) and are injected into the child process env at spawn time.
type Profile struct {
	Name     string            `json:"name"`
	Provider string            `json:"provider"`
	Decider  string            `json:"decider"`
	STT      string            `json:"stt,omitempty"`
	Port     int               `json:"port"`
	// BaseURL is a single override for the provider's own vendor; the vendor
	// name is implied by the provider string, so the user does not type it.
	BaseURL string            `json:"base_url,omitempty"`
	// Key is this provider's api key. It is mirrored into Store.Keys under the
	// provider's vendor, which is what Env() injects.
	Key     string            `json:"key,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
	// Drive lets clients other than the app that started the brain ask for
	// Drive (real mouse and keyboard). freefall's gate is off by default and
	// only readable from the config, so a profile that runs drive tasks must
	// say so here.
	Drive bool `json:"drive,omitempty"`
	// KeyVendors are the provider aliases this profile holds a key for. They are
	// user-defined, not a fixed list: freefall reads key_envs from the config, so
	// an alias here is written into [key_envs] and its key injected as
	// <ALIAS>_API_KEY. Names only — the values stay in Manager.keys.
	KeyVendors []string `json:"key_vendors,omitempty"`
}

// Store is the on-disk half: profiles, which one is active, and the api keys.
// Keys are persisted here (the file is written 0600); they are never echoed
// back by the API, only their names.
type Store struct {
	Active   string                         `json:"active"`
	Profiles []Profile                      `json:"profiles"`
	Keys     map[string]map[string]string   `json:"keys,omitempty"` // profile -> vendor -> value
	// FreefallRepo is the global old-gangster checkout path; empty means the
	// launcher's $HOME/projects/freefall default.
	FreefallRepo string `json:"freefallRepo,omitempty"`
	// Aliases maps a name the operator types to the app's display name, which
	// stays the binding key. Persisted with the rest of the store (0600).
	Aliases map[string]string `json:"aliases,omitempty"`
}

type Manager struct {
	mu       sync.Mutex
	path  string
	Store Store
	bins Binaries
	// brains is one running brain per profile name; a profile can have at most
	// one, but several profiles can run at once.
	brains map[string]*Proc
	runs   []*Proc
	// brainSeq numbers brains so each gets a unique handle at start.
	brainSeq int
	// runSeq numbers runs the same way, so /api/run/stop has a handle to kill.
	runSeq int
	// maxTurns is the per-task turn cap sent with the last run; 0 means 100.
	maxTurns int
	// oldGangster is the old-Mac compat selector: on, the brain is the repo
	// venv launcher instead of an installed Freefall.app.
	oldGangster bool
	// freefallRepo is where the old-gangster brain's venv lives; empty falls
	// back to $HOME/projects/freefall inside the launcher.
	freefallRepo string
	// repoFromFlag says the path above came from -freefall-repo at launch, so
	// the UI can say so instead of implying the user set it.
	repoFromFlag bool
}

func defaultStorePath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "freefall-mgr", "profiles.json"), nil
}

func NewManager(bins Binaries) (*Manager, error) {
	path, err := defaultStorePath()
	if err != nil {
		return nil, err
	}
	m := &Manager{path: path, bins: bins, brains: map[string]*Proc{}}
	if data, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(data, &m.Store); err != nil {
			return nil, fmt.Errorf("读 %s 失败: %w", path, err)
		}
	}
	if m.Store.Keys == nil {
		m.Store.Keys = map[string]map[string]string{}
	}
	if len(m.Store.Profiles) == 0 {
		m.Store.Profiles = []Profile{{
			Name:     "默认",
			Provider: "openrouter:google/gemini-3.1-flash-lite",
			Decider:  "openai:gpt-6-luna",
			Port:     8765,
		}}
		m.Store.Active = "默认"
	}
	return m, nil
}

func (m *Manager) save() error {
	if err := os.MkdirAll(filepath.Dir(m.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(m.Store, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(m.path, data, 0o600)
}

func (m *Manager) Path() string { return m.path }

func (m *Manager) Bins() Binaries { return m.bins }

func (m *Manager) find(name string) (Profile, int) {
	for i, p := range m.Store.Profiles {
		if p.Name == name {
			return p, i
		}
	}
	return Profile{}, -1
}

// Active returns the active profile, or the first one when none is chosen.
func (m *Manager) Active() (Profile, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, i := m.find(m.Store.Active); i >= 0 {
		return p, true
	}
	if len(m.Store.Profiles) > 0 {
		return m.Store.Profiles[0], true
	}
	return Profile{}, false
}

func (m *Manager) List() []Profile {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := append([]Profile(nil), m.Store.Profiles...)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Keys reports which env vars a profile has a key for. Values are never
// returned, only their names, so the UI can show "已填" without exposing them.
func (m *Manager) Keys(name string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []string{}
	for k := range m.Store.Keys[name] {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (m *Manager) SetKeys(name string, vals map[string]string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cur := m.Store.Keys[name]
	if cur == nil {
		cur = map[string]string{}
	}
	for k, v := range vals {
		if strings.TrimSpace(v) == "" {
			delete(cur, k)
			continue
		}
		cur[k] = v
	}
	if len(cur) == 0 {
		delete(m.Store.Keys, name)
	} else {
		m.Store.Keys[name] = cur
	}
	return m.save()
}

func (m *Manager) ClearKeys(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.Store.Keys, name)
	return m.save()
}

// Env builds the child process environment for a profile: the inherited
// environment plus this profile's non-secret env and its in-memory keys.
func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func (m *Manager) Env(p Profile) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	env := os.Environ()
	// The brain is python; without this its stdout follows the console
	// codepage (GBK on zh Windows) and the log lines carry invalid UTF-8.
	env = append(env, "PYTHONIOENCODING=utf-8")
	// The old-gangster launcher reads this to find its venv; empty means the
	// launcher's own $HOME/projects/freefall default.
	if m.freefallRepo != "" {
		env = append(env, "FREEFALL_REPO="+m.freefallRepo)
	}
	// Background runs default to 6 turns; a save sequence needs more.
	turn := m.maxTurns
	if turn <= 0 {
		turn = 100
	}
	env = append(env, fmt.Sprintf("FREEFALL_MAX_TURNS=%d", turn))
	// A patched freefall copy next to the exe shadows the installed package,
	// so brain-side fixes land without touching Program Files.
	if exe, err := os.Executable(); err == nil {
		if p := patchDirOr(exe); p != "" {
			env = append(env, "PYTHONPATH="+p)
		}
	}
	for k, v := range p.Env {
		env = append(env, k+"="+v)
	}
	// Keys are stored per vendor; inject the env var freefall reads for it.
	for vendor, v := range m.Store.Keys[p.Name] {
		if e := vendorEnv(vendor); e != "" {
			env = append(env, e+"="+v)
		}
	}
	// freefall rejects a cleartext http base url to a non-loopback host, which
	// would silently drop the provider and read as "no model reachable". A
	// LAN server is the common case, so allow it when the profile asks for it.
	if cleartextBaseURL(p) {
		env = append(env, "FREEFALL_ALLOW_CLEARTEXT_BASE_URL=1")
	}
	return env
}

// cleartextBaseURL reports whether a profile points a vendor at an http:// url
// on a non-loopback host.
func cleartextBaseURL(p Profile) bool {
	u := p.BaseURL
	if !strings.HasPrefix(u, "http://") {
		return false
	}
	host := u[len("http://"):]
	if i := strings.IndexAny(host, "/:"); i >= 0 {
		host = host[:i]
	}
	return host != "localhost" && !strings.HasPrefix(host, "127.") && host != "::1"
}

// providerVendor returns the vendor half of a "vendor:model" provider string.
func providerVendor(provider string) string {
	if i := strings.Index(provider, ":"); i > 0 {
		return provider[:i]
	}
	return provider
}

// vendorEnv returns the env var freefall reads for a vendor. Known vendors use
// freefall's own mapping; a user-added alias follows the <ALIAS>_API_KEY
// convention that ConfigTOML declares in [key_envs].
func vendorEnv(vendor string) string {
	for _, kv := range KeyVendors {
		if kv.Name == vendor && len(kv.Envs) > 0 {
			return kv.Envs[0]
		}
	}
	if vendor == "" {
		return ""
	}
	return strings.ToUpper(vendor) + "_API_KEY"
}

func (m *Manager) Upsert(p Profile) error {
	m.mu.Lock()
	if p.Port == 0 {
		p.Port = 8765
	}
	if _, i := m.find(p.Name); i >= 0 {
		old := m.Store.Profiles[i].Name
		m.Store.Profiles[i] = p
		if old != p.Name {
			if ks, ok := m.Store.Keys[old]; ok {
				m.Store.Keys[p.Name] = ks
				delete(m.Store.Keys, old)
			}
		}
	} else {
		m.Store.Profiles = append(m.Store.Profiles, p)
	}
	// The key now lives on the profile; mirror it into the per-vendor table
	// Env() injects from, under the provider's own vendor.
	v := providerVendor(p.Provider)
	if p.Key != "" && v != "" {
		if m.Store.Keys[p.Name] == nil {
			m.Store.Keys[p.Name] = map[string]string{}
		}
		m.Store.Keys[p.Name][v] = p.Key
	} else {
		delete(m.Store.Keys[p.Name], v)
		if len(m.Store.Keys[p.Name]) == 0 {
			delete(m.Store.Keys, p.Name)
		}
	}
	if m.Store.Active == "" {
		m.Store.Active = p.Name
	}
	m.mu.Unlock()
	return m.save()
}

func (m *Manager) Delete(name string) error {
	m.mu.Lock()
	kept := m.Store.Profiles[:0]
	for _, p := range m.Store.Profiles {
		if p.Name != name {
			kept = append(kept, p)
		}
	}
	m.Store.Profiles = kept
	delete(m.Store.Keys, name)
	if m.Store.Active == name {
		m.Store.Active = ""
		if len(kept) > 0 {
			m.Store.Active = kept[0].Name
		}
	}
	m.mu.Unlock()
	return m.save()
}

func (m *Manager) Activate(name string) error {
	m.mu.Lock()
	if _, i := m.find(name); i < 0 {
		m.mu.Unlock()
		return fmt.Errorf("没有名为 %q 的档案", name)
	}
	m.Store.Active = name
	m.mu.Unlock()
	return m.save()
}

// ConfigTOML writes the profile's non-secret settings as a TOML file freefall
// can read with --config. Base URLs go in their own table because Config keeps
// them as a per-vendor dict.
func ConfigTOML(p Profile, keys map[string]string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "provider = %q\n", p.Provider)
	if p.Decider != "" {
		fmt.Fprintf(&b, "decider = %q\n", p.Decider)
	}
	if p.STT != "" {
		fmt.Fprintf(&b, "stt = %q\n", p.STT)
	}
	// freefall's Drive gate is config-only; serve --drive is the CLI equivalent.
	if p.Drive {
		b.WriteString("drive_allowed = true\n")
	}
	// A single override, attached to the vendor the provider string names, so
	// the user never types the vendor here.
	if p.BaseURL != "" && providerVendor(p.Provider) != "" {
		b.WriteString("\n[base_urls]\n")
		fmt.Fprintf(&b, "%s = %q\n", tomlKey(providerVendor(p.Provider)), p.BaseURL)
	}
	// User-defined provider aliases. freefall reads key_envs from the config, so
	// declaring an alias here is what makes its key env var reachable.
	if len(p.KeyVendors) > 0 {
		b.WriteString("\n[key_envs]\n")
		for _, v := range p.KeyVendors {
			fmt.Fprintf(&b, "%s = [%q]\n", tomlKey(v), strings.ToUpper(v)+"_API_KEY")
		}
	}
	// The key values themselves. freefall has no config field for a key value
	// (it reads env vars), so this table is inert for it; it exists so the
	// provider file is self-contained.
	if len(keys) > 0 {
		b.WriteString("\n[keys]\n")
		for _, k := range sortedKeys(keys) {
			fmt.Fprintf(&b, "%s = %q\n", tomlKey(k), keys[k])
		}
	}
	return b.String()
}

func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// tomlKey quotes a bare key only when it holds characters TOML allows unquoted.
func tomlKey(k string) string {
	if k != "" && strings.IndexFunc(k, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-')
	}) >= 0 {
		return fmt.Sprintf("%q", k)
	}
	return k
}