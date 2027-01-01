package listener

import (
	"crypto/tls"
	"fmt"
	"net"
	"os"
	"strconv"
	"time"

	"ecat/internal/conn"
	"ecat/internal/crypto"
	"ecat/internal/exec"
	"ecat/internal/log"
	"ecat/internal/metrics"
	"ecat/internal/nc"
	"ecat/internal/pty"
	"ecat/internal/term"
)

func StartListener(host string, port int, network string, verbose bool, eCmd, cCmd string, tty, ptyFlg bool, shellPath string, broker bool, iFile, oFile, src string, quit bool, password string, web bool, useSSL bool, tlsCfg crypto.TLSConfig) {
	if network != "unix" && port == 0 {
		log.Warn("e.cat: listen needs a port (-p <port> or positional)")
		log.SetExit(2)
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
		log.Warn("e.cat: -X/--web are not supported over UDP; ignoring")
		password, web = "", false
	}

	if network == "udp" || network == "udp4" || network == "udp6" {
		pc, err := net.ListenPacket(network, addr)
		if err != nil {
			log.Errp("e.cat: listen %s: %v", addr, err)
			return
		}
		if verbose {
			log.Info("e.cat: listening UDP %s", addr)
		}
		UdpAcceptLoop(pc, eCmd, cCmd, tty, ptyFlg, shellPath, iFile, oFile)
		return
	}

	var ln net.Listener
	var err error

	if useSSL {
		tlsConfig, err := crypto.LoadTLSConfig(tlsCfg, true)
		if err != nil {
			log.Errp("e.cat: TLS config: %v", err)
			return
		}
		ln, err = tls.Listen(network, addr, tlsConfig)
	} else {
		ln, err = net.Listen(network, addr)
	}
	if err != nil {
		log.Errp("e.cat: listen %s: %v", addr, err)
		return
	}
	if verbose {
		log.Info("e.cat: listening %s %s%s", network, addr, map[bool]string{true: " (TLS)", false: ""}[useSSL])
	}
	log.LogLine("$ e.cat -l %d", port)
	TcpAcceptLoop(ln, eCmd, cCmd, tty, ptyFlg, shellPath, iFile, oFile, quit, password, web)
}

func TcpAcceptLoop(ln net.Listener, eCmd, cCmd string, tty, ptyFlg bool, shellPath string, iFile, oFile string, quit bool, password string, web bool) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		if !nc.Allowed(conn.RemoteAddr()) {
			metrics.IncRejected()
			log.Warn("e.cat: rejected %s (ACL)", conn.RemoteAddr())
			nc.Audit("rejected", conn.RemoteAddr().String(), conn.LocalAddr().String())
			conn.Close()
			continue
		}
		nc.ApplyTCP(conn)
		metrics.IncConn()
		nc.Audit("connect", conn.RemoteAddr().String(), conn.LocalAddr().String())
		if tlsConn, ok := conn.(*tls.Conn); ok {
			state := tlsConn.ConnectionState()
			log.Info("e.cat: TLS client connected, cipher: %s", tls.CipherSuiteName(state.CipherSuite))
		}
		if password != "" || web {
			wc, werr := crypto.WrapConn(conn, password, web)
			if werr != nil {
				log.Errp("e.cat: %v", werr)
				conn.Close()
				continue
			}
			conn = wc
		}
		conn = nc.Wrap(conn)
		execMode := eCmd != "" || cCmd != ""
		fmt.Printf("\r\n%sconnected; detach Ctrl+]%s\r\n", log.CDim, log.CReset)
		if execMode {
			go exec.RunExec(conn, eCmd, cCmd, ptyFlg, shellPath)
		}
		if !execMode || tty {
			term.SendBootstrap(conn)
		}
		var of *os.File
		if oFile != "" {
			of, _ = os.Create(oFile)
		}
		pty.AttachConn(conn, 0, execMode, of)
		if of != nil {
			of.Close()
		}
		nc.Audit("disconnect", conn.RemoteAddr().String(), conn.LocalAddr().String())
		metrics.DecConn()
		conn.Close()
		if quit {
			return
		}
	}
}

func UdpAcceptLoop(pc net.PacketConn, eCmd, cCmd string, tty, ptyFlg bool, shellPath string, iFile, oFile string) {
	buf := make([]byte, 32*1024)
	for {
		n, raddr, err := pc.ReadFrom(buf)
		if err != nil {
			return
		}
		if !nc.Allowed(raddr) {
			metrics.IncRejected()
			nc.Audit("rejected", raddr.String(), pc.LocalAddr().String())
			continue
		}
		nc.Audit("connect", raddr.String(), pc.LocalAddr().String())
		uc := &UdpConn{PacketConn: pc, Raddr: raddr}
		s := conn.AddShell(nc.Wrap(uc), 1, false, tty, false, iFile, oFile)
		s.Buf.Write(buf[:n])
	}
}

type UdpConn struct {
	net.PacketConn
	Raddr net.Addr
}

func (c *UdpConn) Read(b []byte) (int, error) {
	n, _, err := c.PacketConn.ReadFrom(b)
	return n, err
}
func (c *UdpConn) Write(b []byte) (int, error) { return c.PacketConn.WriteTo(b, c.Raddr) }
func (c *UdpConn) Close() error                { return nil }
func (c *UdpConn) LocalAddr() net.Addr         { return c.PacketConn.LocalAddr() }
func (c *UdpConn) RemoteAddr() net.Addr        { return c.Raddr }
func (c *UdpConn) SetDeadline(t time.Time) error {
	return c.PacketConn.SetDeadline(t)
}