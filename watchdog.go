package main

// The watchdog is a second instance of this binary. It holds a handle on the
// manager and waits; when the manager dies — by any means, including a kill
// that delivers no signal — it wakes and kills whatever is listening on the
// brain's port. That closes the hard-kill gap a job object would have.
//
// The wait and the port lookup are platform-shaped and live in
// watchdog_windows.go / watchdog_other.go; only the self-spawn is shared.

import (
	"os"
	"os/exec"
	"strconv"
)

// spawnWatchdog starts a second instance of this binary in watchdog mode.
// os.Executable is preferred over os.Args[0], which is empty or relative when
// the binary was started by bare name.
func spawnWatchdog(port int) {
	exe := os.Args[0]
	if p, err := os.Executable(); err == nil && p != "" {
		exe = p
	}
	_ = exec.Command(exe, "-watchdog", strconv.Itoa(os.Getpid()), strconv.Itoa(port)).Start()
}