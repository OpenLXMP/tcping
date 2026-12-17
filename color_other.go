//go:build !windows

package main

// On Unix-like systems ANSI escape sequences are handled by the terminal
// emulator, so colors are safe to enable by default.
func defaultColorEnabled() bool {
	return true
}
