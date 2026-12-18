//go:build windows

package main

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// setProcGroup is a no-op on Windows: there are no process groups to join.
func setProcGroup(*exec.Cmd) {}

// killTreeOS walks the tree with taskkill /T. The brain is freefall-brain.cmd,
// a batch wrapper around a bundled python, so killing the cmd.exe process
// alone leaves python holding the port.
func killTreeOS(p *Proc) error {
	out, err := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(p.cmd.Process.Pid)).CombinedOutput()
	if err != nil {
		return fmt.Errorf("taskkill: %s", strings.TrimSpace(string(out)))
	}
	return nil
}