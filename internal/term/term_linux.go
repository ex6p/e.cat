//go:build linux

package term

import (
	"os"
	"syscall"
	"unsafe"
)

const (
	Tiocgwinsz = 0x5413
)

type WinSize struct {
	Row, Col, X, Y uint16
}

func IoctlPtr(fd, req uintptr, arg unsafe.Pointer) error {
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(arg))
	if e != 0 {
		return e
	}
	return nil
}

func TermSize() (int, int) {
	var ws WinSize
	if err := IoctlPtr(os.Stdin.Fd(), Tiocgwinsz, unsafe.Pointer(&ws)); err == nil && ws.Col > 0 && ws.Row > 0 {
		return int(ws.Row), int(ws.Col)
	}
	return 24, 80
}