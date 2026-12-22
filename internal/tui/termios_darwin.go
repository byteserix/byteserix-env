//go:build darwin

package tui

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"unsafe"
)

func isTerminal(f *os.File) bool {
	if f == nil {
		return false
	}
	st, err := f.Stat()
	if err != nil || st.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	var termios syscall.Termios
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		f.Fd(),
		uintptr(syscall.TIOCGETA),
		uintptr(unsafe.Pointer(&termios)),
	)
	return errno == 0
}

type winsize struct {
	Row    uint16
	Col    uint16
	Xpixel uint16
	Ypixel uint16
}

func terminalWidth(f *os.File) int {
	if f == nil {
		return defaultWidth
	}
	var ws winsize
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		f.Fd(),
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(&ws)),
	)
	if errno != 0 || ws.Col == 0 {
		return defaultWidth
	}
	return int(ws.Col)
}

func enableRawMode() (func(), error) {
	saveCmd := exec.Command("stty", "-g")
	saveCmd.Stdin = os.Stdin
	savedBytes, err := saveCmd.Output()
	if err != nil {
		return nil, err
	}
	saved := strings.TrimSpace(string(savedBytes))
	if saved == "" {
		return nil, fmt.Errorf("empty stty state")
	}

	rawCmd := exec.Command("stty", "raw", "-echo")
	rawCmd.Stdin = os.Stdin
	if err := rawCmd.Run(); err != nil {
		return nil, err
	}

	return func() {
		restoreCmd := exec.Command("stty", saved)
		restoreCmd.Stdin = os.Stdin
		_ = restoreCmd.Run()
	}, nil
}
