//go:build !linux && !darwin

package pty

import (
	"net"
)

func RunExecPTY(c net.Conn, shell string) {
	cmd := PtyCmd(shell)
	if cmd == nil {
		exec.RunExecPlain(c, shell, "")
		return
	}
	cmd.Stdin = c
	cmd.Stdout = c
	cmd.Stderr = c
	if err := cmd.Run(); err != nil {
		c.Close()
	}
}