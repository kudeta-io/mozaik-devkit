//go:build darwin || linux

package main

import (
	"os"

	"golang.org/x/sys/unix"
)

// readHidden reads one line from the terminal f without echoing it. It reads f itself: a second
// os.File on the same descriptor would close it when collected.
func readHidden(f *os.File) (string, error) {
	fd := f.Fd()
	old, err := unix.IoctlGetTermios(int(fd), ioctlGetTermios)
	if err != nil {
		return "", err
	}
	quiet := *old
	quiet.Lflag &^= unix.ECHO
	quiet.Lflag |= unix.ICANON | unix.ISIG
	quiet.Iflag |= unix.ICRNL
	if err := unix.IoctlSetTermios(int(fd), ioctlSetTermios, &quiet); err != nil {
		return "", err
	}
	defer unix.IoctlSetTermios(int(fd), ioctlSetTermios, old)
	return readLine(f)
}
