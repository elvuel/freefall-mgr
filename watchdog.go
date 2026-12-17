package main

// The watchdog is a second instance of this binary. It holds a process handle
// on the manager and waits; when the manager dies — by any means, including a
// kill that delivers no signal — it wakes and kills whatever is listening on
// the brain's port. That closes the hard-kill gap a job object would have.

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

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
	out, _ := exec.Command("netstat", "-ano", "-p", "TCP").CombinedOutput()
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) < 5 || !strings.Contains(f[1], ":"+strconv.Itoa(port)) || f[3] != "LISTENING" {
			continue
		}
		_ = exec.Command("taskkill", "/F", "/PID", f[4]).Run()
	}
}

// portListener reports who is LISTENING on a port, so 启动 can say
// "端口被占用" instead of waiting 20 seconds for a brain that never binds.
func portListener(port int) (int, bool) {
	out, _ := exec.Command("netstat", "-ano", "-p", "TCP").CombinedOutput()
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) < 5 || !strings.Contains(f[1], ":"+strconv.Itoa(port)) || f[3] != "LISTENING" {
			continue
		}
		pid, err := strconv.Atoi(f[4])
		if err != nil {
			continue
		}
		return pid, true
	}
	return 0, false
}

func spawnWatchdog(port int) {
	_ = exec.Command(os.Args[0], "-watchdog", strconv.Itoa(os.Getpid()), strconv.Itoa(port)).Start()
}

