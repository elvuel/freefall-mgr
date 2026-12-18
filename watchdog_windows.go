//go:build windows

package main

import (
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

// runWatchdog blocks until the manager's process handle closes, then kills the
// port's listener. OpenProcess with SYNCHRONIZE lets WaitForSingleObject wake
// on any exit, including a kill that delivers no signal.
func runWatchdog(managerPid, port int) {
	h, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("OpenProcess").Call(
		0x00100000|0x1000, 0, uintptr(managerPid)) // SYNCHRONIZE | QUERY_LIMITED_INFORMATION
	if h == 0 {
		return
	}
	syscall.WaitForSingleObject(syscall.Handle(h), syscall.INFINITE)
	killListener(port)
}

// killListener taskkills whichever pid listens on the port, so an orphaned
// brain goes with its manager.
func killListener(port int) {
	for _, pid := range portPIDs(port) {
		_ = exec.Command("taskkill", "/F", "/PID", strconv.Itoa(pid)).Run()
	}
}

// portListener reports who is LISTENING on a port, so 启动 can say
// "端口被占用" instead of waiting 20 seconds for a brain that never binds.
func portListener(port int) (int, bool) {
	pids := portPIDs(port)
	if len(pids) == 0 {
		return 0, false
	}
	return pids[0], true
}

// portPIDs parses `netstat -ano -p TCP` for the pids in LISTENING state on the
// port. Windows prints the local address as addr:port and the pid last.
func portPIDs(port int) []int {
	out, _ := exec.Command("netstat", "-ano", "-p", "TCP").CombinedOutput()
	suffix := ":" + strconv.Itoa(port)
	var pids []int
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) < 5 || !strings.Contains(f[1], suffix) || f[3] != "LISTENING" {
			continue
		}
		if pid, err := strconv.Atoi(f[len(f)-1]); err == nil {
			pids = append(pids, pid)
		}
	}
	return pids
}