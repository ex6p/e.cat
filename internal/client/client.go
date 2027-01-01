package client

import (
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"time"

	"ecat/internal/crypto"
	"ecat/internal/exec"
	"ecat/internal/log"
	"ecat/internal/metrics"
	"ecat/internal/nc"
	"ecat/internal/pty"
)

func RunClient(network, host string, port int, timeout time.Duration, verbose bool, iFile, oFile, eCmd, cCmd, src, password string, web bool, useSSL bool, tlsCfg crypto.TLSConfig, proxyCfg crypto.ProxyConfig) {
	if nc.NoDNS && network != "unix" && net.ParseIP(host) == nil && nc.ResolveMap[host] == "" {
		log.Warn("e.cat: -n requires an IP address (got %q)", host)
		log.SetExit(2)
		return
	}
	host = nc.ResolveHost(host)
	addr := host
	if network != "unix" {
		addr = net.JoinHostPort(host, strconv.Itoa(port))
	}
	d := timeout
	if d == 0 {
		d = 10 * time.Second
	}
	start := time.Now()

	var conn net.Conn
	var err error

	if proxyCfg.Address != "" && network == "tcp" {
		conn, err = crypto.DialWithProxy(network, addr, proxyCfg, d)
	} else {
		dialer := net.Dialer{Timeout: d}
		if src != "" {
			if ta, err := net.ResolveTCPAddr("tcp", src+":0"); err == nil {
				dialer.LocalAddr = ta
			}
		}
		conn, err = dialer.Dial(network, addr)
	}
	if err != nil {
		log.Errp("e.cat: connect %s: %v", addr, err)
		return
	}
	nc.ApplyTCP(conn)
	metrics.IncConn()
	defer metrics.DecConn()
	nc.Audit("connect", addr, conn.LocalAddr().String())
	defer nc.Audit("disconnect", addr, conn.LocalAddr().String())

	// Apply TLS if requested
	if useSSL && network != "unix" {
		tlsConfig, err := crypto.LoadTLSConfig(tlsCfg, false)
		if err != nil {
			log.Errp("e.cat: TLS config: %v", err)
			conn.Close()
			return
		}
		tlsConn := tls.Client(conn, tlsConfig)
		if err := tlsConn.Handshake(); err != nil {
			log.Errp("e.cat: TLS handshake: %v", err)
			conn.Close()
			return
		}
		conn = tlsConn
		if verbose {
			state := tlsConn.ConnectionState()
			log.Info("e.cat: TLS %s, cipher: %s", state.Version, tls.CipherSuiteName(state.CipherSuite))
		}
	}

	if verbose {
		log.Info("e.cat: connected to %s in %v", addr, time.Since(start).Round(time.Millisecond))
	}
	log.LogLine("$ e.cat %s %d", host, port)

	if password != "" || web {
		wc, werr := crypto.WrapConn(conn, password, web)
		if werr != nil {
			log.Errp("e.cat: %v", werr)
			conn.Close()
			return
		}
		conn = wc
		if verbose {
			log.Info("e.cat: transport wrapped (crypt=%v web=%v)", password != "", web)
		}
	}
	conn = nc.Wrap(conn)
	defer conn.Close()

	if eCmd != "" || cCmd != "" {
		exec.RunExec(conn, eCmd, cCmd, true, "")
		return
	}
	if iFile != "" {
		f, ferr := os.Open(iFile)
		if ferr == nil {
			go func() {
				io.Copy(conn, f)
				f.Close()
				nc.CloseWriteHelper(conn)
			}()
		} else {
			log.Errp("e.cat: -i: %v", ferr)
		}
	}
	var of *os.File
	if oFile != "" {
		f, ferr := os.Create(oFile)
		if ferr == nil {
			of = f
			defer f.Close()
		} else {
			log.Errp("e.cat: -o: %v", ferr)
		}
	}
	fmt.Printf("\r\n%sconnected; detach Ctrl+]%s\r\n", log.CDim, log.CReset)
	pty.AttachConn(conn, 0, false, of)
}
