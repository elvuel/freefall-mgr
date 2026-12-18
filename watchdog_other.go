//go:build !windows

package main

import (
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// runWatchdog blocks until the manager pid stops answering signal 0, then kills
// the port's listener. There is no portable "wait on a process handle", and the
// watchdog is not the manager's parent, so the pid is reaped by init and signal
// 0 starts failing once it is gone.
func runWatchdog(managerPid, port int) {
	for managerPid > 0 {
		if err := syscall.Kill(managerPid, 0); err != nil {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	killListener(port)
}

// killListener kills every pid listening on the port, so an orphaned brain goes
// with its manager.
func killListener(port int) {
	for _, pid := range portPIDs(port) {
		_ = syscall.Kill(pid, syscall.SIGKILL)
	}
}

// portListener reports who is listening on a port, so 启动 can say
// "端口被占用" instead of waiting 20 seconds for a brain that never binds.
func portListener(port int) (int, bool) {
	pids := portPIDs(port)
	if len(pids) == 0 {
		return 0, false
	}
	return pids[0], true
}

// portPIDs asks lsof for the pids in LISTEN state on the port. BSD netstat has
// no pid column and spells the state LISTEN, so lsof is the only clean source.
func portPIDs(port int) []int {
	out, err := exec.Command("lsof", "-nP", "-iTCP:"+strconv.Itoa(port), "-sTCP:LISTEN", "-t").CombinedOutput()
	if err != nil {
		return nil
	}
	var pids []int
	for _, f := range strings.Fields(string(out)) {
		if pid, err := strconv.Atoi(f); err == nil {
			pids = append(pids, pid)
		}
	}
	return pids
}