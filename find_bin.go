package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// Binaries names the two executables Freefall installs. They are not the same
// program: the brain is the Python planner started by freefall-brain.cmd, and
// the client is the native binary that captures the screen and posts input.
type Binaries struct {
	Brain  string // freefall-brain.cmd -> bundled python -m freefall.cli serve
	Client string // freefall-windows.exe / freefall-linux
}

// FindBin locates both. The Windows MSI puts them under Program Files and does
// not put a bare `freefall` on PATH, so the install folders are checked first.
func FindBin() Binaries {
	dirs := []string{}
	if pf := os.Getenv("ProgramFiles"); pf != "" {
		dirs = append(dirs, filepath.Join(pf, "Freefall"))
	}
	if pf86 := os.Getenv("ProgramFiles(x86)"); pf86 != "" {
		dirs = append(dirs, filepath.Join(pf86, "Freefall"))
	}
	if la := os.Getenv("LOCALAPPDATA"); la != "" {
		dirs = append(dirs, filepath.Join(la, "Programs", "Freefall"))
	}

	b := Binaries{Brain: "freefall-brain.cmd", Client: "freefall"}
	if runtime.GOOS != "windows" {
		b.Client = "freefall"
	} else {
		b.Client = "freefall-windows.exe"
	}

	for _, d := range dirs {
		brain := filepath.Join(d, "freefall-brain.cmd")
		if _, err := os.Stat(brain); err == nil {
			b.Brain = brain
		}
		client := filepath.Join(d, "bin", b.Client)
		if _, err := os.Stat(client); err == nil {
			b.Client = client
		}
	}

	if p, err := exec.LookPath("freefall"); err == nil && b.Client == "freefall" {
		b.Client = p
	}
	return b
}