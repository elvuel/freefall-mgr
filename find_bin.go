package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// Binaries names the two executables Freefall installs. They are not the same
// program: the brain is the Python planner started by the brain launcher, and
// the client is the native binary that captures the screen and posts input.
type Binaries struct {
	Brain  string // brain launcher -> bundled python -m freefall.cli serve
	Client string // freefall-windows.exe / freefall
}

// installDirs lists the folders a Freefall install is checked in, per platform.
// The Windows MSI puts them under Program Files and does not put a bare
// `freefall` on PATH; the unix installs live under /Applications and the user
// library, and no equivalent of ProgramFiles exists there.
func installDirs() []string {
	var dirs []string
	if runtime.GOOS == "windows" {
		if pf := os.Getenv("ProgramFiles"); pf != "" {
			dirs = append(dirs, filepath.Join(pf, "Freefall"))
		}
		if pf86 := os.Getenv("ProgramFiles(x86)"); pf86 != "" {
			dirs = append(dirs, filepath.Join(pf86, "Freefall"))
		}
		if la := os.Getenv("LOCALAPPDATA"); la != "" {
			dirs = append(dirs, filepath.Join(la, "Programs", "Freefall"))
		}
		return dirs
	}
	dirs = append(dirs, "/Applications/Freefall", "/usr/local/Freefall", "/opt/Freefall")
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		dirs = append(dirs,
			filepath.Join(home, "Applications", "Freefall"),
			filepath.Join(home, "Library", "Application Support", "Freefall"),
		)
	}
	return dirs
}

// brainLaunchers are the brain wrapper names to try, in order. The Windows MSI
// ships a .cmd batch file; a unix install cannot use one, because exec does not
// fall back to a shell for a script with no shebang.
func brainLaunchers() []string {
	if runtime.GOOS == "windows" {
		return []string{"freefall-brain.cmd"}
	}
	return []string{"freefall-brain.sh", "freefall-brain"}
}

// firstExisting returns the first path that names a real file.
func firstExisting(paths ...string) (string, bool) {
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p, true
		}
	}
	return "", false
}

// FindBin locates both. Install folders are checked first; PATH is the
// fallback, and a bare name is left behind so exec can resolve it there.
func FindBin() Binaries {
	// The macOS client is the Swift product freefall-client; a bare "freefall"
	// on PATH is the Python brain entrypoint, not the client.
	client := "freefall-client"
	if runtime.GOOS == "windows" {
		client = "freefall-windows.exe"
	}
	b := Binaries{Client: client}

	for _, d := range installDirs() {
		for _, n := range brainLaunchers() {
			if p, ok := firstExisting(filepath.Join(d, n)); ok {
				b.Brain = p
				break
			}
		}
		if p, ok := firstExisting(filepath.Join(d, "bin", client)); ok {
			b.Client = p
		}
	}

	if b.Brain == "" {
		b.Brain = brainLaunchers()[0]
	}
	// On a Mac the client is a swift build product, not an installed binary, so
	// look in the freefall checkout's build dir before falling back to PATH.
	if b.Client == client && runtime.GOOS != "windows" {
		roots := []string{os.Getenv("FREEFALL_REPO")}
		if home, err := os.UserHomeDir(); err == nil {
			roots = append(roots, filepath.Join(home, "projects", "freefall"))
		}
		for _, root := range roots {
			if root == "" {
				continue
			}
			if m, _ := filepath.Glob(filepath.Join(root, "app", ".build", "*", "release", client)); len(m) > 0 {
				b.Client = m[0]
				break
			}
		}
	}
	if b.Client == client {
		if p, err := exec.LookPath(client); err == nil {
			b.Client = p
		}
	}
	return b
}