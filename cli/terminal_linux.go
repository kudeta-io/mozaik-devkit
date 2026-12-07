package main

import "golang.org/x/sys/unix"

// terminal is true when fd is an interactive terminal (not a pipe, file or /dev/null).
func terminal(fd uintptr) bool {
	_, err := unix.IoctlGetTermios(int(fd), unix.TCGETS)
	return err == nil
}

const (
	ioctlGetTermios = unix.TCGETS
	ioctlSetTermios = unix.TCSETS
)
