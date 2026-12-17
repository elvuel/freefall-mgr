//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var setConsoleCtrlHandler = syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleCtrlHandler")

// watchConsoleClose runs fn when the console window is closed. os/signal does
// not deliver CTRL_CLOSE_EVENT, so without this a closed window leaves the
// brains it started running.
func watchConsoleClose(fn func()) {
	cb := syscall.NewCallback(func(uint32) uintptr { fn(); return 0 })
	setConsoleCtrlHandler.Call(uintptr(unsafe.Pointer(cb)), 1)
}