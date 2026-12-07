package main

import (
	"os"

	"golang.org/x/sys/windows"
)

// readHidden reads one line from the console f without echoing it. It reads f itself: a second
// os.File on the same handle would close it when collected.
func readHidden(f *os.File) (string, error) {
	fd := f.Fd()
	h := windows.Handle(fd)
	var old uint32
	if err := windows.GetConsoleMode(h, &old); err != nil {
		return "", err
	}
	quiet := old&^windows.ENABLE_ECHO_INPUT | windows.ENABLE_PROCESSED_INPUT | windows.ENABLE_LINE_INPUT
	if err := windows.SetConsoleMode(h, quiet); err != nil {
		return "", err
	}
	defer windows.SetConsoleMode(h, old)
	return readLine(f)
}
