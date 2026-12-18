//go:build !windows

package main

import (
	"os/exec"
	"syscall"
)

// setProcGroup puts the child in its own process group, so killTreeOS can take
// the whole tree with one signal.
func setProcGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// killTreeOS kills the child's group. The negative pid reaches the launcher
// wrapper and everything it started, which is what stops an orphaned brain
// from keeping the port.
func killTreeOS(p *Proc) error {
	return syscall.Kill(-p.cmd.Process.Pid, syscall.SIGKILL)
}