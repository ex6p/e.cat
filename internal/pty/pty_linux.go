//go:build linux

package pty

import (
	"io"
	"net"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"unsafe"

	"ecat/internal/args"
)

const (
	Tiocgptn   = 0x80045430
	Tiocsptlck = 0x40045431
	Tiocgwinsz = 0x5413
	Tiocswinsz = 0x5414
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

func OpenPTY() (*os.File, *os.File, error) {
	m, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		return nil, nil, err
	}
	var unlock int32
	if err := IoctlPtr(m.Fd(), Tiocsptlck, unsafe.Pointer(&unlock)); err != nil {
		m.Close()
		return nil, nil, err
	}
	var n uint32
	if err := IoctlPtr(m.Fd(), Tiocgptn, unsafe.Pointer(&n)); err != nil {
		m.Close()
		return nil, nil, err
	}
	s, err := os.OpenFile("/dev/pts/"+strconv.Itoa(int(n)), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		m.Close()
		return nil, nil, err
	}
	var ws WinSize
	if err := IoctlPtr(os.Stdin.Fd(), Tiocgwinsz, unsafe.Pointer(&ws)); err == nil {
		IoctlPtr(m.Fd(), Tiocswinsz, unsafe.Pointer(&ws))
	}
	return m, s, nil
}

func RunExecPTY(c net.Conn, shell string) {
	m, s, err := OpenPTY()
		if err != nil {
			os.Stderr.WriteString("e.cat: warning: native PTY unavailable (" + err.Error() + "); using plain shell\n")
			RunExecPlain(c, shell, "")
			return
		}
		parts := args.ParseCmd(shell)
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
		RunExecPlain(c, shell, "")
		return
	}
	s.Close()

	done := make(chan struct{}, 2)
	go func() { io.Copy(m, c); done <- struct{}{} }()
	go func() { io.Copy(c, m); done <- struct{}{} }()
	<-done
	if cmd.Process != nil {
		cmd.Process.Kill()
	}
	m.Close()
}