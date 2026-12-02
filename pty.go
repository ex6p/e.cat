package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

func makeRaw() (restore func(), err error) {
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

func attachConn(conn net.Conn, shellID int, execMode bool, outFile *os.File) {
	restore, err := makeRaw()
	if err != nil {
		io.Copy(os.Stdout, conn)
		return
	}
	defer restore()

	fd := int(os.Stdin.Fd())
	syscall.SetNonblock(fd, true)
	defer syscall.SetNonblock(fd, false)

	var s *netShell
	if shellID > 0 {
		s = findShell(shellID)
	}
	shown := 0
	emit := func() {
		if s == nil {
			return
		}
		str := s.buf.String()
		if len(str) <= shown {
			return
		}
		chunk := strings.ReplaceAll(str[shown:], "\r\n", "\n")
		chunk = strings.ReplaceAll(chunk, "\n", "\r\n")
		fmt.Print(chunk)
		shown = len(str)
	}
	if s != nil {
		fmt.Printf("%s(attached sh%d; detach: Ctrl+C)%s\r\n", cDim, s.id, cReset)
	} else {
		fmt.Printf("%s(connected; detach: Ctrl+C)%s\r\n", cDim, cReset)
	}
	emit()

	detached := false
	interactive := false
	buf := make([]byte, 32*1024)
	for {
		if n, _ := syscall.Read(fd, buf); n > 0 {
			for i := 0; i < n; i++ {
				if buf[i] == detachKey {
					detached = true
					continue
				}
				if buf[i] == interactiveKey {
					interactive = true
					break
				}
				conn.Write(buf[i : i+1])
			}
		}
		if interactive {
			interactive = false
			interactivePrompt(s)
			restoreRaw()
			syscall.SetNonblock(fd, true)
		}
		if execMode || s == nil {
			if n, rerr := conn.Read(buf); n > 0 {
				os.Stdout.Write(buf[:n])
				if outFile != nil {
					outFile.Write(buf[:n])
				}
			} else if rerr != nil {
				break
			}
		} else {
			emit()
			if !s.running() {
				emit()
				break
			}
		}
		if detached {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if s != nil && !s.running() {
		info("shell sh%d closed.", s.id)
	} else if detached {
		if s != nil {
			info("detached; sh%d keeps running.", s.id)
		} else {
			info("detached.")
		}
	}
}

const interactiveKey = 0x1b

func restoreRaw() {
	set := exec.Command("stty", "raw", "-echo", "-ixon")
	set.Stdin = os.Stdin
	set.Run()
}

func interactivePrompt(s *netShell) {
	cooked := exec.Command("stty", "sane")
	cooked.Stdin = os.Stdin
	cooked.Run()
	syscall.SetNonblock(int(os.Stdin.Fd()), false)
	signal.Ignore(os.Interrupt)
	defer signal.Reset(os.Interrupt)

	fmt.Printf("%s--- e.cat interactive (Ctrl+[ to resume session) ---%s\r\n", cDim, cReset)
	r := bufio.NewReader(os.Stdin)
	for {
		fmt.Printf("%se.cat>%s ", cCyan, cReset)
		line, err := r.ReadString('\n')
		if err != nil {
			break
		}
		parts := parseCmd(strings.TrimSpace(line))
		if len(parts) == 0 {
			continue
		}
		switch parts[0] {
		case "exit", "quit", "back":
			fmt.Println()
			return
		case "help":
			fmt.Println("commands: upload <local> [remote] | download <remote> [local] | exit")
		case "upload":
			interactiveUpload(parts[1:])
		case "download":
			interactiveDownload(parts[1:])
		default:
			warn("unknown command: %s (try: help)", parts[0])
		}
	}
}

func interactiveUpload(args []string) {
	if len(args) < 1 {
		warn("usage: upload <local> [remote]")
		return
	}
	warn("upload: not implemented yet")
}

func interactiveDownload(args []string) {
	if len(args) < 1 {
		warn("usage: download <remote> [local]")
		return
	}
	warn("download: not implemented yet")
}

func cmdShellAttach(id int) {
	s := findShell(id)
	if s == nil {
		warn("no such shell: sh%d", id)
		return
	}
	if !s.running() {
		fmt.Print(s.buf.String())
		info("shell sh%d already closed.", id)
		return
	}
	attachConn(s.conn, id, s.execMode, nil)
}
