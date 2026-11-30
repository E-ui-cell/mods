//go:build !windows
// +build !windows

package main

func legacyWindowsConsole() bool {
	return false
}
