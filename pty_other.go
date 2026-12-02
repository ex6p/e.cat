//go:build !linux

package main

import (
	"net"
)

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
