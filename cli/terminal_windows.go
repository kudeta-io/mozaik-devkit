package main

import "golang.org/x/sys/windows"

// terminal is true when fd is a console (not a pipe, file or NUL).
func terminal(fd uintptr) bool {
	var mode uint32
	return windows.GetConsoleMode(windows.Handle(fd), &mode) == nil
}
