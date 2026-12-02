//go:build !linux

package main

import (
	"net"
)

func termSize() (int, int) { return 24, 80 }

// runExecPTY is a portable fallback that uses script/python/... helpers.
func runExecPTY(conn net.Conn, shell string) {
	cmd := ptyCmd(shell)
	if cmd == nil {
		runExecPlain(conn, shell, "")
		return
	}
	cmd.Stdin = conn
	cmd.Stdout = conn
	cmd.Stderr = conn
	if err := cmd.Run(); err != nil {
		conn.Close()
	}
}
