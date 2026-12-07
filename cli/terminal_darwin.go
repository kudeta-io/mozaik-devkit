package main

import "golang.org/x/sys/unix"

// terminal is true when fd is an interactive terminal (not a pipe, file or /dev/null).
func terminal(fd uintptr) bool {
	_, err := unix.IoctlGetTermios(int(fd), unix.TIOCGETA)
	return err == nil
}

const (
	ioctlGetTermios = unix.TIOCGETA
	ioctlSetTermios = unix.TIOCSETA
)
