//go:build linux

package main

import (
	"io"
	"net"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"unsafe"
)

const (
	tiocgptn   = 0x80045430
	tiocsptlck = 0x40045431
	tiocgwinsz = 0x5413
	tiocswinsz = 0x5414
)

type winsize struct {
	Row, Col, X, Y uint16
}

func ioctlPtr(fd, req uintptr, arg unsafe.Pointer) error {
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(arg))
	if e != 0 {
		return e
	}
	return nil
}

func openPTY() (*os.File, *os.File, error) {
	m, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		return nil, nil, err
	}
	var unlock int32
	if err := ioctlPtr(m.Fd(), tiocsptlck, unsafe.Pointer(&unlock)); err != nil {
		m.Close()
		return nil, nil, err
	}
	var n uint32
	if err := ioctlPtr(m.Fd(), tiocgptn, unsafe.Pointer(&n)); err != nil {
		m.Close()
		return nil, nil, err
	}
	s, err := os.OpenFile("/dev/pts/"+strconv.Itoa(int(n)), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		m.Close()
		return nil, nil, err
	}
	var ws winsize
	if err := ioctlPtr(os.Stdin.Fd(), tiocgwinsz, unsafe.Pointer(&ws)); err == nil {
		ioctlPtr(m.Fd(), tiocswinsz, unsafe.Pointer(&ws))
	}
	return m, s, nil
}

func termSize() (int, int) {
	var ws winsize
	if err := ioctlPtr(os.Stdin.Fd(), tiocgwinsz, unsafe.Pointer(&ws)); err == nil && ws.Col > 0 && ws.Row > 0 {
		return int(ws.Row), int(ws.Col)
	}
	return 24, 80
}

// runExecPTY spawns shell inside a real PTY and bridges it to conn.
func runExecPTY(conn net.Conn, shell string) {
	m, s, err := openPTY()
	if err != nil {
		os.Stderr.WriteString("e.cat: warning: native PTY unavailable (" + err.Error() + "); using plain shell\n")
		runExecPlain(conn, shell, "")
		return
	}
	parts := parseCmd(shell)
	if len(parts) == 0 {
		m.Close()
		s.Close()
		return
	}
	cmd := exec.Command(parts[0], parts[1:]...)
	cmd.Stdin = s
	cmd.Stdout = s
	cmd.Stderr = s
	cmd.Env = os.Environ()
	if os.Getenv("TERM") == "" {
		cmd.Env = append(cmd.Env, "TERM=xterm")
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
	if err := cmd.Start(); err != nil {
		os.Stderr.WriteString("e.cat: warning: native PTY start failed (" + err.Error() + "); using plain shell\n")
		m.Close()
		s.Close()
		runExecPlain(conn, shell, "")
		return
	}
	s.Close()

	done := make(chan struct{}, 2)
	go func() { io.Copy(m, conn); done <- struct{}{} }()
	go func() { io.Copy(conn, m); done <- struct{}{} }()
	<-done
	if cmd.Process != nil {
		cmd.Process.Kill()
	}
	m.Close()
}
