//go:build windows
// +build windows

package main

import (
	"os"

	"golang.org/x/sys/windows"
)

func legacyWindowsConsole() bool {
	return consoleModeUnsupported(
		os.Stdin.Fd(),
		windows.ENABLE_VIRTUAL_TERMINAL_INPUT,
	) || consoleModeUnsupported(
		os.Stderr.Fd(),
		windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING,
	)
}

func consoleModeUnsupported(fd uintptr, feature uint32) bool {
	handle := windows.Handle(fd)
	var mode uint32
	if err := windows.GetConsoleMode(handle, &mode); err != nil {
		return false
	}

	if err := windows.SetConsoleMode(handle, mode|feature); err != nil {
		return true
	}

	return windows.SetConsoleMode(handle, mode) != nil
}
