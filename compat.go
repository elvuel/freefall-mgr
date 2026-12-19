package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// detectOldGangster reports whether this is the old Mac: darwin, x86_64 and
// macOS 13. No Intel Mac ships with a newer macOS, so arch plus the product
// version is enough; the Swift 5.8 toolchain is a build-time fact, not one you
// can read at runtime.
func detectOldGangster() bool {
	if runtime.GOOS != "darwin" || runtime.GOARCH != "amd64" {
		return false
	}
	out, err := exec.Command("sw_vers", "-productVersion").Output()
	if err != nil {
		return false
	}
	return strings.HasPrefix(strings.TrimSpace(string(out)), "13.")
}

// devBrain is the old-Mac brain launcher, beside the manager binary.
func devBrain() string {
	if exe, err := os.Executable(); err == nil && exe != "" {
		return filepath.Join(filepath.Dir(exe), "scripts", "dev-brain.sh")
	}
	return "scripts/dev-brain.sh"
}

// SetOldGangster flips the old-Mac compat selector and swaps the brain
// launcher with it: on, the brain is the repo venv; off, it goes back to
// whatever FindBin resolved (an installed Freefall.app, or a bare name).
func (m *Manager) SetOldGangster(on bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.oldGangster = on
	if on {
		m.bins.Brain = devBrain()
	} else if m.bins.Brain == devBrain() {
		m.bins.Brain = "freefall-brain.sh"
	}
}

// OldGangster reports the current selector state.
func (m *Manager) OldGangster() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.oldGangster
}

// FreefallRepo reports the global old-gangster checkout path.
func (m *Manager) FreefallRepo() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.freefallRepo
}

// SetFreefallRepo sets the global checkout path and persists it.
func (m *Manager) SetFreefallRepo(path string) {
	m.mu.Lock()
	m.freefallRepo = path
	m.Store.FreefallRepo = path
	m.repoFromFlag = false // a UI save overrides the launch flag
	m.mu.Unlock()
	_ = m.save()
}

// repoCheck reports whether path holds an elvuel/freefall checkout on og.
func repoCheck(path string) (bool, string) {
	if path == "" {
		return false, "未设置 freefall 检出路径"
	}
	if _, err := os.Stat(filepath.Join(path, ".git")); err != nil {
		return false, path + " 不是 git 仓库"
	}
	// Any remote of a freefall repo counts (origin may be the upstream fork
	// source, not elvuel's); the og branch and the package are the real test.
	url, err := exec.Command("git", "-C", path, "remote", "-v").Output()
	if err != nil || !strings.Contains(string(url), "freefall") {
		return false, path + " 不是 freefall 仓库"
	}
	if _, err := os.Stat(filepath.Join(path, "src", "freefall")); err != nil {
		return false, path + " 不含 src/freefall"
	}
	if err := exec.Command("git", "-C", path, "rev-parse", "--verify", "og").Run(); err != nil {
		return false, path + " 没有 og 分支"
	}
	return true, ""
}