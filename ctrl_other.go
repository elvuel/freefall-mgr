//go:build !windows

package main

// watchConsoleClose is a no-op off Windows, where console-close events do not
// exist; the signal path in main covers termination there.
func watchConsoleClose(fn func()) {}