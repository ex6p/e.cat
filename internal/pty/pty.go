package pty

import (
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"ecat/internal/args"
	"ecat/internal/conn"
	"ecat/internal/log"
)

func MakeRaw() (restore func(), err error) {
	noop := func() {}
	cmd := exec.Command("stty", "-g")
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	if err != nil {
		return noop, err
	}
	saved := strings.TrimSpace(string(out))
	set := exec.Command("stty", "raw", "-echo", "-ixon")
	set.Stdin = os.Stdin
	if err := set.Run(); err != nil {
		return noop, err
	}
	return func() {
		r := exec.Command("stty", saved)
		r.Stdin = os.Stdin
		r.Run()
	}, nil
}

func AttachConn(c net.Conn, shellID int, execMode bool, outFile *os.File) {
	restore, err := MakeRaw()
	if err != nil {
		io.Copy(os.Stdout, c)
		return
	}
	defer restore()

	fd := int(os.Stdin.Fd())
	syscall.SetNonblock(fd, true)
	defer syscall.SetNonblock(fd, false)

	var s *conn.NetShell
	if shellID > 0 {
		s = conn.FindShell(shellID)
	}
	shown := 0
	emit := func() {
		if s == nil {
			return
		}
		str := s.Buf.String()
		if len(str) <= shown {
			return
		}
		chunk := strings.ReplaceAll(str[shown:], "\r\n", "\n")
		chunk = strings.ReplaceAll(chunk, "\n", "\r\n")
		fmt.Print(chunk)
		shown = len(str)
	}
	if s != nil {
		fmt.Printf("\r\n%sattached sh%d; detach Ctrl+]%s\r\n", log.CDim, s.ID, log.CReset)
	}
	emit()

	detached := false
	buf := make([]byte, 32*1024)
	connLost := false
	for {
		if n, _ := syscall.Read(fd, buf); n > 0 {
			for i := 0; i < n; i++ {
				if buf[i] == conn.DetachKey {
					detached = true
					continue
				}
				c.Write(buf[i : i+1])
			}
		}
		if execMode || s == nil {
			c.SetReadDeadline(time.Now().Add(20 * time.Millisecond))
			n, rerr := c.Read(buf)
			if n > 0 {
				WriteNorm(buf[:n], outFile)
			} else if rerr != nil {
				if ne, ok := rerr.(net.Error); ok && ne.Timeout() {
				} else {
					if !connLost {
						fmt.Printf("\r\n%s[connection lost: %v]%s\r\n", log.CRed, rerr, log.CReset)
						connLost = true
					}
					break
				}
			}
		} else {
			emit()
			if !s.Running() {
				emit()
				break
			}
		}
		if detached {
			if s != nil {
				fmt.Printf("\r\n%sdetached; sh%d keeps running.%s\r\n", log.CDim, s.ID, log.CReset)
			} else {
				fmt.Printf("\r\n%sdetached.%s\r\n", log.CDim, log.CReset)
			}
			break
		}
		if connLost {
			fmt.Printf("%spress Enter to exit...%s\r\n", log.CYel, log.CReset)
			syscall.SetNonblock(fd, false)
			os.Stdin.Read(make([]byte, 1))
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if s != nil && !s.Running() {
		fmt.Printf("\r\n%sshell sh%d closed.%s\r\n", log.CDim, s.ID, log.CReset)
	}
}

func WriteNorm(p []byte, outFile *os.File) {
	out := make([]byte, 0, len(p)+8)
	for i := 0; i < len(p); i++ {
		c := p[i]
		if c == '\n' && (i == 0 || p[i-1] != '\r') {
			out = append(out, '\r')
		}
		out = append(out, c)
	}
	os.Stdout.Write(out)
	if outFile != nil {
		outFile.Write(p)
	}
}

func RestoreRaw() {
	set := exec.Command("stty", "raw", "-echo", "-ixon")
	set.Stdin = os.Stdin
	set.Run()
}

func CmdShellAttach(id int) {
	s := conn.FindShell(id)
	if s == nil {
		log.Warn("no such shell: sh%d", id)
		return
	}
	if !s.Running() {
		fmt.Print(s.Buf.String())
		log.Info("shell sh%d already closed.", id)
		return
	}
	AttachConn(s.Conn, id, s.ExecMode, nil)
}

func RunExecPlain(conn net.Conn, eCmd, cCmd string) {
	var cmd *exec.Cmd
	if cCmd != "" {
		cmd = exec.Command("/bin/sh", "-c", cCmd)
	} else {
		parts := args.ParseCmd(eCmd)
		if len(parts) == 0 {
			return
		}
		cmd = exec.Command(parts[0], parts[1:]...)
	}
	cmd.Stdin = conn
	cmd.Stdout = conn
	cmd.Stderr = conn
	if err := cmd.Run(); err != nil {
		conn.Close()
	}
}