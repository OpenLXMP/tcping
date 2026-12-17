//go:build windows

package main

import (
	"os"
	"strings"
	"syscall"
	"unsafe"
)

// defaultColorEnabled decides whether ANSI color codes can be used on Windows.
// Modern terminals (Windows Terminal, ConEmu, ANSICON, MSYS) advertise support
// via environment variables. For the classic console we try to enable virtual
// terminal processing; if that fails (old Windows, output redirected, etc.)
// colors are disabled so raw escape codes never leak into the output.
func defaultColorEnabled() bool {
	for _, key := range []string{"WT_SESSION", "ANSICON", "ConEmuANSI", "TERM"} {
		if v := os.Getenv(key); v != "" && !strings.EqualFold(v, "OFF") && !strings.EqualFold(v, "dumb") {
			return true
		}
	}

	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	procGetStdHandle := kernel32.NewProc("GetStdHandle")
	procGetConsoleMode := kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode := kernel32.NewProc("SetConsoleMode")

	const stdOutputHandle = uintptr(0xFFFFFFF5) // (DWORD)-11
	const enableVirtualTerminalProcessing = uint32(0x0004)

	handle, _, _ := procGetStdHandle.Call(stdOutputHandle)
	if handle == 0 || handle == ^uintptr(0) {
		return false
	}
	var mode uint32
	ret, _, _ := procGetConsoleMode.Call(handle, uintptr(unsafe.Pointer(&mode)))
	if ret == 0 {
		return false
	}
	ret, _, _ = procSetConsoleMode.Call(handle, uintptr(mode|enableVirtualTerminalProcessing))
	return ret != 0
}
