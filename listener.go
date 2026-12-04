package main

import (
	"crypto/tls"
	"fmt"
	"net"
	"os"
	"strconv"
	"time"
)

func startListener(host string, port int, network string, verbose bool, eCmd, cCmd string, tty, ptyFlg bool, shellPath string, broker bool, iFile, oFile, src string, quit bool, password string, web bool, useSSL bool, tlsCfg TLSConfig) {
	if network != "unix" && port == 0 {
		warn("e.cat: listen needs a port (-p <port> or positional)")
		setExit(2)
		return
	}
	addr := fmt.Sprintf(":%d", port)
	if network == "unix" {
		addr = host
	} else if src != "" {
		addr = net.JoinHostPort(src, strconv.Itoa(port))
	} else if network == "tcp6" || network == "udp6" {
		addr = fmt.Sprintf("[::]:%d", port)
	}

	if (network == "udp" || network == "udp4" || network == "udp6") && (password != "" || web) {
		warn("e.cat: -X/--web are not supported over UDP; ignoring")
		password, web = "", false
	}

	if network == "udp" || network == "udp4" || network == "udp6" {
		pc, err := net.ListenPacket(network, addr)
		if err != nil {
			errp("e.cat: listen %s: %v", addr, err)
			return
		}
		if verbose {
			info("e.cat: listening UDP %s", addr)
		}
		udpAcceptLoop(pc, eCmd, cCmd, tty, ptyFlg, shellPath, iFile, oFile)
		return
	}

	var ln net.Listener
	var err error

	if useSSL {
		tlsConfig, err := loadTLSConfig(tlsCfg, true)
		if err != nil {
			errp("e.cat: TLS config: %v", err)
			return
		}
		ln, err = tls.Listen(network, addr, tlsConfig)
	} else {
		ln, err = net.Listen(network, addr)
	}
	if err != nil {
		errp("e.cat: listen %s: %v", addr, err)
		return
	}
	if verbose {
		info("e.cat: listening %s %s%s", network, addr, map[bool]string{true: " (TLS)", false: ""}[useSSL])
	}
	logLine("$ e.cat -l %d", port)
	tcpAcceptLoop(ln, eCmd, cCmd, tty, ptyFlg, shellPath, iFile, oFile, quit, password, web)
}

func tcpAcceptLoop(ln net.Listener, eCmd, cCmd string, tty, ptyFlg bool, shellPath string, iFile, oFile string, quit bool, password string, web bool) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		// Log TLS info if applicable
		if tlsConn, ok := conn.(*tls.Conn); ok {
			state := tlsConn.ConnectionState()
			info("e.cat: TLS client connected, cipher: %s", tls.CipherSuiteName(state.CipherSuite))
		}
		if password != "" || web {
			wc, werr := wrapConn(conn, password, web)
			if werr != nil {
				errp("e.cat: %v", werr)
				conn.Close()
				continue
			}
			conn = wc
		}
		execMode := eCmd != "" || cCmd != ""
		fmt.Printf("\r\n%sconnected; detach Ctrl+C%s\r\n", cDim, cReset)
		if execMode {
			go runExec(conn, eCmd, cCmd, ptyFlg, shellPath)
		}
		if !execMode || tty {
			sendBootstrap(conn)
		}
		var of *os.File
		if oFile != "" {
			of, _ = os.Create(oFile)
		}
		attachConn(conn, 0, execMode, of)
		if of != nil {
			of.Close()
		}
		conn.Close()
		if quit {
			return
		}
	}
}

func udpAcceptLoop(pc net.PacketConn, eCmd, cCmd string, tty, ptyFlg bool, shellPath string, iFile, oFile string) {
	buf := make([]byte, 32*1024)
	for {
		n, raddr, err := pc.ReadFrom(buf)
		if err != nil {
			return
		}
		conn := &udpConn{PacketConn: pc, raddr: raddr}
		s := addShell(conn, 1, false, tty, false, iFile, oFile)
		s.buf.Write(buf[:n])
	}
}

type udpConn struct {
	net.PacketConn
	raddr net.Addr
}

func (c *udpConn) Read(b []byte) (int, error) {
	n, _, err := c.PacketConn.ReadFrom(b)
	return n, err
}
func (c *udpConn) Write(b []byte) (int, error) { return c.PacketConn.WriteTo(b, c.raddr) }
func (c *udpConn) Close() error                { return nil }
func (c *udpConn) LocalAddr() net.Addr         { return c.PacketConn.LocalAddr() }
func (c *udpConn) RemoteAddr() net.Addr        { return c.raddr }
func (c *udpConn) SetDeadline(t time.Time) error {
	return c.PacketConn.SetDeadline(t)
}
