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