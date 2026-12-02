package main

import (
	"bufio"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
)

const cryptRecordOverhead = 4 + 12 + 16

func deriveKey(password string) []byte {
	sum := sha256.Sum256([]byte(password))
	return sum[:]
}

// cryptConn encrypts every Write as an independent AES-256-GCM record and
// decrypts every Read. Record layout: [4-byte length][12-byte nonce][ciphertext+tag].
type cryptConn struct {
	net.Conn
	aead cipher.AEAD
	rmu  sync.Mutex
	wmu  sync.Mutex
	rbuf []byte
}

func newCryptConn(c net.Conn, password string) (*cryptConn, error) {
	block, err := aes.NewCipher(deriveKey(password))
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &cryptConn{Conn: c, aead: aead}, nil
}

func (c *cryptConn) Write(p []byte) (int, error) {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return 0, err
	}
	sealed := c.aead.Seal(nil, nonce, p, nil)
	rec := make([]byte, 4+len(nonce)+len(sealed))
	binary.BigEndian.PutUint32(rec[:4], uint32(len(nonce)+len(sealed)))
	copy(rec[4:], nonce)
	copy(rec[4+len(nonce):], sealed)
	if _, err := c.Conn.Write(rec); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (c *cryptConn) Read(p []byte) (int, error) {
	for len(c.rbuf) == 0 {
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
		ns := c.aead.NonceSize()
		nonce := rec[:ns]
		plain, err := c.aead.Open(nil, nonce, rec[ns:], nil)
		if err != nil {
			return 0, fmt.Errorf("e.cat: decrypt: %w", err)
		}
		c.rbuf = plain
	}
	c.rmu.Lock()
	n := copy(p, c.rbuf)
	c.rbuf = c.rbuf[n:]
	c.rmu.Unlock()
	return n, nil
}

// webConn masks the stream as HTTP traffic. Each Write is sent as a POST with a
// base64 body; each Read consumes one full HTTP message and returns its body.
type webConn struct {
	net.Conn
	r    *bufio.Reader
	wmu  sync.Mutex
	rmu  sync.Mutex
	rbuf []byte
}

func newWebConn(c net.Conn) *webConn {
	return &webConn{Conn: c, r: bufio.NewReader(c)}
}

func (w *webConn) Write(p []byte) (int, error) {
	w.wmu.Lock()
	defer w.wmu.Unlock()
	body := base64.StdEncoding.EncodeToString(p)
	req := fmt.Sprintf("POST /%s HTTP/1.1\r\nHost: %s\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: text/plain\r\nContent-Length: %d\r\nConnection: keep-alive\r\n\r\n%s",
		"api", "example.com", len(body), body)
	if _, err := w.Conn.Write([]byte(req)); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (w *webConn) Read(p []byte) (int, error) {
	w.rmu.Lock()
	if len(w.rbuf) > 0 {
		n := copy(p, w.rbuf)
		w.rbuf = w.rbuf[n:]
		w.rmu.Unlock()
		return n, nil
	}
	w.rmu.Unlock()
	for {
		if _, err := w.r.ReadString('\n'); err != nil {
			return 0, err
		}
		clen := 0
		for {
			line, err := w.r.ReadString('\n')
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
		if _, err := io.ReadFull(w.r, body); err != nil {
			return 0, err
		}
		plain, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(body)))
		if err != nil {
			return 0, fmt.Errorf("e.cat: web decode: %w", err)
		}
		if len(plain) == 0 {
			continue
		}
		w.rmu.Lock()
		w.rbuf = append(w.rbuf, plain...)
		n := copy(p, w.rbuf)
		w.rbuf = w.rbuf[n:]
		w.rmu.Unlock()
		return n, nil
	}
}

// wrapConn layers the requested transforms. Order on the wire is web(crypt(conn)),
// so the outermost bytes look like HTTP while the payload stays encrypted.
func wrapConn(c net.Conn, password string, web bool) (net.Conn, error) {
	if password != "" {
		cc, err := newCryptConn(c, password)
		if err != nil {
			return nil, err
		}
		c = cc
	}
	if web {
		c = newWebConn(c)
	}
	return c, nil
}
