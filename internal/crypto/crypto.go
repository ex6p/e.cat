package crypto

import (
	"bufio"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const CryptRecordOverhead = 4 + 12 + 16

func DeriveKey(password string) []byte {
	sum := sha256.Sum256([]byte(password))
	return sum[:]
}

type CryptConn struct {
	net.Conn
	Aead cipher.AEAD
	Rmu  sync.Mutex
	Wmu  sync.Mutex
	Rbuf []byte
}

func NewCryptConn(c net.Conn, password string) (*CryptConn, error) {
	block, err := aes.NewCipher(DeriveKey(password))
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &CryptConn{Conn: c, Aead: aead}, nil
}

func (c *CryptConn) Write(p []byte) (int, error) {
	c.Wmu.Lock()
	defer c.Wmu.Unlock()
	nonce := make([]byte, c.Aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return 0, err
	}
	sealed := c.Aead.Seal(nil, nonce, p, nil)
	rec := make([]byte, 4+len(nonce)+len(sealed))
	binary.BigEndian.PutUint32(rec[:4], uint32(len(nonce)+len(sealed)))
	copy(rec[4:], nonce)
	copy(rec[4+len(nonce):], sealed)
	if _, err := c.Conn.Write(rec); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (c *CryptConn) CloseWrite() error {
	if cw, ok := c.Conn.(interface{ CloseWrite() error }); ok {
		return cw.CloseWrite()
	}
	return nil
}
func (c *CryptConn) NetConn() net.Conn { return c.Conn }

func (c *CryptConn) Read(p []byte) (int, error) {
	for len(c.Rbuf) == 0 {
		var hdr [4]byte
		if _, err := io.ReadFull(c.Conn, hdr[:]); err != nil {
			return 0, err
		}
		n := binary.BigEndian.Uint32(hdr[:])
		if n < 12+16 || n > 1<<24 {
			return 0, fmt.Errorf("e.cat: bad crypt record length %d", n)
		}
		rec := make([]byte, n)
		if _, err := io.ReadFull(c.Conn, rec); err != nil {
			return 0, err
		}
		ns := c.Aead.NonceSize()
		nonce := rec[:ns]
		plain, err := c.Aead.Open(nil, nonce, rec[ns:], nil)
		if err != nil {
			return 0, fmt.Errorf("e.cat: decrypt: %w", err)
		}
		c.Rbuf = plain
	}
	c.Rmu.Lock()
	n := copy(p, c.Rbuf)
	c.Rbuf = c.Rbuf[n:]
	c.Rmu.Unlock()
	return n, nil
}

type WebConn struct {
	net.Conn
	R    *bufio.Reader
	Wmu  sync.Mutex
	Rmu  sync.Mutex
	Rbuf []byte
}

func NewWebConn(c net.Conn) *WebConn {
	return &WebConn{Conn: c, R: bufio.NewReader(c)}
}

func (w *WebConn) Write(p []byte) (int, error) {
	w.Wmu.Lock()
	defer w.Wmu.Unlock()
	body := base64.StdEncoding.EncodeToString(p)
	req := fmt.Sprintf("POST /%s HTTP/1.1\r\nHost: %s\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: text/plain\r\nContent-Length: %d\r\nConnection: keep-alive\r\n\r\n%s",
		"api", "example.com", len(body), body)
	if _, err := w.Conn.Write([]byte(req)); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (w *WebConn) CloseWrite() error {
	if cw, ok := w.Conn.(interface{ CloseWrite() error }); ok {
		return cw.CloseWrite()
	}
	return nil
}
func (w *WebConn) NetConn() net.Conn { return w.Conn }

func (w *WebConn) Read(p []byte) (int, error) {
	w.Rmu.Lock()
	if len(w.Rbuf) > 0 {
		n := copy(p, w.Rbuf)
		w.Rbuf = w.Rbuf[n:]
		w.Rmu.Unlock()
		return n, nil
	}
	w.Rmu.Unlock()
	for {
		if _, err := w.R.ReadString('\n'); err != nil {
			return 0, err
		}
		clen := 0
		for {
			line, err := w.R.ReadString('\n')
			if err != nil {
				return 0, err
			}
			if line == "\r\n" || line == "\n" {
				break
			}
			if strings.HasPrefix(strings.ToLower(line), "content-length:") {
				fmt.Sscanf(strings.TrimSpace(line[len("content-length:"):]), "%d", &clen)
			}
		}
		if clen <= 0 {
			continue
		}
		body := make([]byte, clen)
		if _, err := io.ReadFull(w.R, body); err != nil {
			return 0, err
		}
		plain, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(body)))
		if err != nil {
			return 0, fmt.Errorf("e.cat: web decode: %w", err)
		}
		if len(plain) == 0 {
			continue
		}
		w.Rmu.Lock()
		w.Rbuf = append(w.Rbuf, plain...)
		n := copy(p, w.Rbuf)
		w.Rbuf = w.Rbuf[n:]
		w.Rmu.Unlock()
		return n, nil
	}
}

type TLSConfig struct {
	CertFile   string
	KeyFile    string
	CAFile     string
	Insecure   bool
	ServerName string
	Ciphers    string
	ALPN       string
}

type ProxyConfig struct {
	Type     string
	Address  string
	Username string
	Password string
}

var TlsCipherSuite = map[string]uint16{
	"TLS_AES_128_GCM_SHA256":       tls.TLS_AES_128_GCM_SHA256,
	"TLS_AES_256_GCM_SHA384":       tls.TLS_AES_256_GCM_SHA384,
	"TLS_CHACHA20_POLY1305_SHA256": tls.TLS_CHACHA20_POLY1305_SHA256,
	"TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256": tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
	"TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256":   tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
	"TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384": tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
	"TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384":   tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
	"TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305":  tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305,
	"TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305":    tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305,
}

func LoadTLSConfig(cfg TLSConfig, isServer bool) (*tls.Config, error) {
	tlsCfg := &tls.Config{
		MinVersion: tls.VersionTLS12,
	}

	if cfg.Ciphers != "" {
		var cipherSuites []uint16
		for _, name := range strings.Split(cfg.Ciphers, ",") {
			name = strings.TrimSpace(name)
			if id, ok := TlsCipherSuite[name]; ok {
				cipherSuites = append(cipherSuites, id)
			}
		}
		if len(cipherSuites) > 0 {
			tlsCfg.CipherSuites = cipherSuites
		}
	}

	if cfg.ALPN != "" {
		tlsCfg.NextProtos = strings.Split(cfg.ALPN, ",")
	}

	if isServer {
		if cfg.CertFile == "" || cfg.KeyFile == "" {
			return nil, fmt.Errorf("server requires --ssl-cert and --ssl-key")
		}
		cert, err := tls.LoadX509KeyPair(cfg.CertFile, cfg.KeyFile)
		if err != nil {
			return nil, err
		}
		tlsCfg.Certificates = []tls.Certificate{cert}

		if cfg.CAFile != "" {
			caCert, err := os.ReadFile(cfg.CAFile)
			if err != nil {
				return nil, err
			}
			pool := x509.NewCertPool()
			pool.AppendCertsFromPEM(caCert)
			tlsCfg.ClientCAs = pool
			tlsCfg.ClientAuth = tls.RequireAndVerifyClientCert
		}
	} else {
		if cfg.CAFile != "" {
			caCert, err := os.ReadFile(cfg.CAFile)
			if err != nil {
				return nil, err
			}
			pool := x509.NewCertPool()
			pool.AppendCertsFromPEM(caCert)
			tlsCfg.RootCAs = pool
		}
		if cfg.Insecure {
			tlsCfg.InsecureSkipVerify = true
		}
		if cfg.ServerName != "" {
			tlsCfg.ServerName = cfg.ServerName
		}
		if cfg.CertFile != "" && cfg.KeyFile != "" {
			cert, err := tls.LoadX509KeyPair(cfg.CertFile, cfg.KeyFile)
			if err != nil {
				return nil, err
			}
			tlsCfg.Certificates = []tls.Certificate{cert}
		}
	}

	return tlsCfg, nil
}

func DialWithProxy(network, address string, proxy ProxyConfig, timeout time.Duration) (net.Conn, error) {
	if proxy.Address == "" {
		d := net.Dialer{Timeout: timeout}
		return d.Dial(network, address)
	}

	proxyURL, err := url.Parse(proxy.Address)
	if err != nil {
		return nil, err
	}
	if proxy.Username != "" || proxy.Password != "" {
		proxyURL.User = url.UserPassword(proxy.Username, proxy.Password)
	}

	switch strings.ToLower(proxy.Type) {
	case "http", "https":
		return DialHTTPProxy(network, address, proxyURL, timeout)
	case "socks4":
		return DialSOCKS4Proxy(network, address, proxyURL, timeout)
	case "socks5":
		return DialSOCKS5Proxy(network, address, proxyURL, timeout)
	default:
		return nil, fmt.Errorf("unsupported proxy type: %s", proxy.Type)
	}
}

func DialHTTPProxy(network, address string, proxyURL *url.URL, timeout time.Duration) (net.Conn, error) {
	d := net.Dialer{Timeout: timeout}
	conn, err := d.Dial("tcp", proxyURL.Host)
	if err != nil {
		return nil, err
	}

	req := fmt.Sprintf("CONNECT %s HTTP/1.1\r\nHost: %s\r\n", address, address)
	if proxyURL.User != nil {
		auth := base64.StdEncoding.EncodeToString([]byte(proxyURL.User.String()))
		req += "Proxy-Authorization: Basic " + auth + "\r\n"
	}
	req += "\r\n"
	if _, err := conn.Write([]byte(req)); err != nil {
		conn.Close()
		return nil, err
	}

	r := bufio.NewReader(conn)
	line, err := r.ReadString('\n')
	if err != nil {
		conn.Close()
		return nil, err
	}
	if !strings.Contains(line, "200") {
		conn.Close()
		return nil, fmt.Errorf("proxy CONNECT failed: %s", line)
	}
	for {
		line, err = r.ReadString('\n')
		if err != nil || line == "\r\n" || line == "\n" {
			break
		}
	}
	return conn, nil
}

func DialSOCKS4Proxy(network, address string, proxyURL *url.URL, timeout time.Duration) (net.Conn, error) {
	d := net.Dialer{Timeout: timeout}
	conn, err := d.Dial("tcp", proxyURL.Host)
	if err != nil {
		return nil, err
	}

	host, portStr, _ := net.SplitHostPort(address)
	port, _ := strconv.Atoi(portStr)
	ip := net.ParseIP(host)
	if ip == nil {
		ips, _ := net.LookupIP(host)
		if len(ips) > 0 {
			ip = ips[0].To4()
		}
	}
	if ip == nil {
		conn.Close()
		return nil, fmt.Errorf("SOCKS4 requires IPv4 address")
	}

	userID := ""
	if proxyURL.User != nil {
		userID = proxyURL.User.Username()
	}

	req := make([]byte, 9+len(userID))
	req[0] = 0x04
	req[1] = 0x01
	binary.BigEndian.PutUint16(req[2:4], uint16(port))
	copy(req[4:8], ip.To4())
	copy(req[8:], userID)
	req[8+len(userID)] = 0x00

	if _, err := conn.Write(req); err != nil {
		conn.Close()
		return nil, err
	}

	resp := make([]byte, 8)
	if _, err := io.ReadFull(conn, resp); err != nil {
		conn.Close()
		return nil, err
	}
	if resp[1] != 0x5A {
		conn.Close()
		return nil, fmt.Errorf("SOCKS4 request rejected: %d", resp[1])
	}
	return conn, nil
}

func DialSOCKS5Proxy(network, address string, proxyURL *url.URL, timeout time.Duration) (net.Conn, error) {
	d := net.Dialer{Timeout: timeout}
	conn, err := d.Dial("tcp", proxyURL.Host)
	if err != nil {
		return nil, err
	}

	authMethods := []byte{0x05, 0x01, 0x00}
	if proxyURL.User != nil {
		authMethods = []byte{0x05, 0x02, 0x00, 0x02}
	}
	if _, err := conn.Write(authMethods); err != nil {
		conn.Close()
		return nil, err
	}

	resp := make([]byte, 2)
	if _, err := io.ReadFull(conn, resp); err != nil {
		conn.Close()
		return nil, err
	}
	if resp[0] != 0x05 {
		conn.Close()
		return nil, fmt.Errorf("SOCKS5 version mismatch")
	}

	if resp[1] == 0x02 {
		user := proxyURL.User.Username()
		pass, _ := proxyURL.User.Password()
		authReq := []byte{0x01, byte(len(user))}
		authReq = append(authReq, user...)
		authReq = append(authReq, byte(len(pass)))
		authReq = append(authReq, pass...)
		if _, err := conn.Write(authReq); err != nil {
			conn.Close()
			return nil, err
		}
		authResp := make([]byte, 2)
		if _, err := io.ReadFull(conn, authResp); err != nil {
			conn.Close()
			return nil, err
		}
		if authResp[1] != 0x00 {
			conn.Close()
			return nil, fmt.Errorf("SOCKS5 auth failed")
		}
	} else if resp[1] != 0x00 {
		conn.Close()
		return nil, fmt.Errorf("SOCKS5 no acceptable auth method")
	}

	host, portStr, _ := net.SplitHostPort(address)
	port, _ := strconv.Atoi(portStr)
	ip := net.ParseIP(host)
	addrType := byte(0x01)
	addrBytes := ip.To4()
	if addrBytes == nil {
		addrType = 0x03
		addrBytes = []byte(host)
	} else if len(addrBytes) == 16 {
		addrType = 0x04
	}

	req := []byte{0x05, 0x01, 0x00, addrType}
	if addrType == 0x03 {
		req = append(req, byte(len(addrBytes)))
	}
	req = append(req, addrBytes...)
	req = append(req, byte(port>>8), byte(port&0xFF))

	if _, err := conn.Write(req); err != nil {
		conn.Close()
		return nil, err
	}

	resp = make([]byte, 4)
	if _, err := io.ReadFull(conn, resp); err != nil {
		conn.Close()
		return nil, err
	}
	if resp[1] != 0x00 {
		conn.Close()
		return nil, fmt.Errorf("SOCKS5 connect failed: %d", resp[1])
	}
	addrLen := 0
	switch resp[3] {
	case 0x01:
		addrLen = 4
	case 0x04:
		addrLen = 16
	case 0x03:
		var lb [1]byte
		if _, err := io.ReadFull(conn, lb[:]); err != nil {
			conn.Close()
			return nil, err
		}
		addrLen = int(lb[0])
	}
	if addrLen > 0 {
		skip := make([]byte, addrLen+2)
		io.ReadFull(conn, skip)
	}
	return conn, nil
}

func WrapConn(c net.Conn, password string, web bool) (net.Conn, error) {
	if password != "" {
		cc, err := NewCryptConn(c, password)
		if err != nil {
			return nil, err
		}
		c = cc
	}
	if web {
		c = NewWebConn(c)
	}
	return c, nil
}