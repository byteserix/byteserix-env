//go:build windows

package tui

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

const (
	enableProcessedInput = 0x0001
	enableLineInput      = 0x0002
	enableEchoInput      = 0x0004
)

var (
	kernel32                 = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleMode       = kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode       = kernel32.NewProc("SetConsoleMode")
	procGetConsoleScreenInfo = kernel32.NewProc("GetConsoleScreenBufferInfo")
)

type coord struct {
	X int16
	Y int16
}

type smallRect struct {
	Left   int16
	Top    int16
	Right  int16
	Bottom int16
}

type consoleScreenBufferInfo struct {
	Size              coord
	CursorPosition    coord
	Attributes        uint16
	Window            smallRect
	MaximumWindowSize coord
}

func isTerminal(f *os.File) bool {
	if f == nil {
		return false
	}
	var mode uint32
	r1, _, _ := procGetConsoleMode.Call(f.Fd(), uintptr(unsafe.Pointer(&mode)))
	return r1 != 0
}

func terminalWidth(f *os.File) int {
	if f == nil {
		return defaultWidth
	}
	var info consoleScreenBufferInfo
	r1, _, _ := procGetConsoleScreenInfo.Call(f.Fd(), uintptr(unsafe.Pointer(&info)))
	if r1 == 0 {
		return defaultWidth
	}
	width := int(info.Window.Right - info.Window.Left + 1)
	if width <= 0 {
		return defaultWidth
	}
	return width
}

func enableRawMode() (func(), error) {
	fd := os.Stdin.Fd()
	var oldMode uint32
	r1, _, err := procGetConsoleMode.Call(fd, uintptr(unsafe.Pointer(&oldMode)))
	if r1 == 0 {
		return nil, fmt.Errorf("GetConsoleMode: %w", err)
	}
	newMode := oldMode &^ (enableLineInput | enableEchoInput | enableProcessedInput)
	r1, _, err = procSetConsoleMode.Call(fd, uintptr(newMode))
	if r1 == 0 {
		return nil, fmt.Errorf("SetConsoleMode: %w", err)
	}
	return func() {
		_, _, _ = procSetConsoleMode.Call(fd, uintptr(oldMode))
	}, nil
}
