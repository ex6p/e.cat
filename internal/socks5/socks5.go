package socks5

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"ecat/internal/log"
	"ecat/internal/metrics"
	"ecat/internal/nc"
)

// Serve runs a SOCKS5 server (CONNECT only, RFC1928) on :port.
// auth is "" or "user:pass".
func Serve(port int, auth string, verbose bool) {
	if port == 0 {
		log.Warn("e.cat: socks5 needs a port (-p <port>)")
		log.SetExit(2)
		return
	}
	addr := net.JoinHostPort("", strconv.Itoa(port))
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Errp("e.cat: socks5 listen %s: %v", addr, err)
		return
	}
	var user, pass string
	if auth != "" {
		parts := strings.SplitN(auth, ":", 2)
		user = parts[0]
		if len(parts) > 1 {
			pass = parts[1]
		}
	}
	if verbose {
		log.Info("e.cat: socks5 listening %s (auth=%v)", addr, auth != "")
	}
	for {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		go handle(c, user, pass)
	}
}

func reply(c net.Conn, code byte) {
	c.Write([]byte{0x05, code, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
}

func readAddr(r io.Reader, atyp byte) (string, error) {
	switch atyp {
	case 0x01:
		b := make([]byte, 4)
		if _, err := io.ReadFull(r, b); err != nil {
			return "", err
		}
		return net.IP(b).String(), nil
	case 0x03:
		var lb [1]byte
		if _, err := io.ReadFull(r, lb[:]); err != nil {
			return "", err
		}
		b := make([]byte, int(lb[0]))
		if _, err := io.ReadFull(r, b); err != nil {
			return "", err
		}
		return string(b), nil
	case 0x04:
		b := make([]byte, 16)
		if _, err := io.ReadFull(r, b); err != nil {
			return "", err
		}
		return net.IP(b).String(), nil
	}
	return "", fmt.Errorf("bad atyp %d", atyp)
}

func handle(c net.Conn, user, pass string) {
	defer c.Close()
	remote := c.RemoteAddr().String()
	local := c.LocalAddr().String()
	if !nc.Allowed(c.RemoteAddr()) {
		metrics.IncRejected()
		nc.Audit("rejected", remote, local)
		return
	}
	nc.ApplyTCP(c)
	c = nc.WrapForward(c)
	metrics.IncConn()
	defer metrics.DecConn()
	nc.Audit("socks5-connect", remote, local)
	defer nc.Audit("disconnect", remote, local)

	c.SetDeadline(time.Now().Add(30 * time.Second))
	var hdr [2]byte
	if _, err := io.ReadFull(c, hdr[:]); err != nil || hdr[0] != 0x05 {
		return
	}
	methods := make([]byte, int(hdr[1]))
	if _, err := io.ReadFull(c, methods); err != nil {
		return
	}
	wantAuth := user != "" || pass != ""
	if wantAuth {
		ok := false
		for _, m := range methods {
			if m == 0x02 {
				ok = true
			}
		}
		if !ok {
			c.Write([]byte{0x05, 0xFF})
			return
		}
		c.Write([]byte{0x05, 0x02})
		var ah [2]byte
		if _, err := io.ReadFull(c, ah[:]); err != nil || ah[0] != 0x01 {
			return
		}
		ub := make([]byte, int(ah[1]))
		io.ReadFull(c, ub)
		var pl [1]byte
		io.ReadFull(c, pl[:])
		pb := make([]byte, int(pl[0]))
		io.ReadFull(c, pb)
		if string(ub) != user || string(pb) != pass {
			c.Write([]byte{0x01, 0x01})
			return
		}
		c.Write([]byte{0x01, 0x00})
	} else {
		ok := false
		for _, m := range methods {
			if m == 0x00 {
				ok = true
			}
		}
		if !ok {
			c.Write([]byte{0x05, 0xFF})
			return
		}
		c.Write([]byte{0x05, 0x00})
	}

	var req [4]byte
	if _, err := io.ReadFull(c, req[:]); err != nil || req[0] != 0x05 {
		return
	}
	if req[1] != 0x01 { // CONNECT only
		reply(c, 0x07)
		return
	}
	host, err := readAddr(c, req[3])
	if err != nil {
		reply(c, 0x08)
		return
	}
	var pb [2]byte
	if _, err := io.ReadFull(c, pb[:]); err != nil {
		return
	}
	port := int(binary.BigEndian.Uint16(pb[:]))
	target := net.JoinHostPort(nc.ResolveHost(host), strconv.Itoa(port))

	c.SetDeadline(time.Time{})
	dialer := net.Dialer{Timeout: 10 * time.Second}
	out, err := dialer.Dial("tcp", target)
	if err != nil {
		reply(c, 0x05)
		return
	}
	defer out.Close()
	nc.ApplyTCP(out)
	out = nc.WrapForward(out)
	// bound addr: 0.0.0.0:0 (valid per RFC)
	reply(c, 0x00)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() { io.Copy(out, c); wg.Done() }()
	go func() { io.Copy(c, out); wg.Done() }()
	wg.Wait()
}
