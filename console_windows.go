//go:build windows

package main

import (
	"os"
	"syscall"
)

// GUI builds stay quiet on double-click, but cli explicitly attaches to a console.
func prepareCLI() {
	kernel := syscall.NewLazyDLL("kernel32.dll")
	attached, _, _ := kernel.NewProc("AttachConsole").Call(uintptr(0xffffffff))
	if attached == 0 {
		kernel.NewProc("AllocConsole").Call()
	}
	// Preserve valid redirected streams supplied by the calling shell.
	if _, err := os.Stdin.Stat(); err != nil {
		if in, err := os.OpenFile("CONIN$", os.O_RDONLY, 0); err == nil {
			os.Stdin = in
		}
	}
	if _, err := os.Stdout.Stat(); err != nil {
		if out, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
			os.Stdout = out
		}
	}
	if _, err := os.Stderr.Stat(); err != nil {
		if out, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
			os.Stderr = out
		}
	}
}
