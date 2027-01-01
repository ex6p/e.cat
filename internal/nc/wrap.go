package nc

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"ecat/internal/metrics"
)

// --- passthrough helper ---
func closeWrite(c net.Conn) error {
	if cw, ok := c.(interface{ CloseWrite() error }); ok {
		return cw.CloseWrite()
	}
	return nil
}

// --- stats + checksum ---
type statsConn struct {
	net.Conn
	tx, rx    hash.Hash
	once      sync.Once
	checksum  bool
}

func (c *statsConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	if n > 0 {
		metrics.AddRx(n)
		if c.rx != nil {
			c.rx.Write(p[:n])
		}
	}
	return n, err
}
func (c *statsConn) Write(p []byte) (int, error) {
	n, err := c.Conn.Write(p)
	if n > 0 {
		metrics.AddTx(n)
		if c.tx != nil {
			c.tx.Write(p[:n])
		}
	}
	return n, err
}
func (c *statsConn) CloseWrite() error { return closeWrite(c.Conn) }
func (c *statsConn) Close() error {
	if c.checksum {
		c.once.Do(func() {
			fmt.Fprintf(os.Stderr, "e.cat: sha256 tx=%x rx=%x\n", c.tx.Sum(nil), c.rx.Sum(nil))
		})
	}
	return c.Conn.Close()
}

// --- record ---
type recordConn struct {
	net.Conn
}

func (c *recordConn) writeRec(dir byte, p []byte) {
	if recordFile == nil || len(p) == 0 {
		return
	}
	var hdr [13]byte
	binary.BigEndian.PutUint64(hdr[0:8], uint64(time.Now().UnixNano()))
	hdr[8] = dir
	binary.BigEndian.PutUint32(hdr[9:13], uint32(len(p)))
	recordMu.Lock()
	recordFile.Write(hdr[:])
	recordFile.Write(p)
	recordMu.Unlock()
}
func (c *recordConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	if n > 0 {
		c.writeRec('<', p[:n])
	}
	return n, err
}
func (c *recordConn) Write(p []byte) (int, error) {
	c.writeRec('>', p)
	return c.Conn.Write(p)
}
func (c *recordConn) CloseWrite() error { return closeWrite(c.Conn) }

// --- rate limit: token bucket, one per direction ---
type limiter struct {
	rate   float64 // bytes/sec
	mu     sync.Mutex
	tokens float64
	last   time.Time
}

func newLimiter(rate int64) *limiter {
	if rate <= 0 {
		return nil
	}
	return &limiter{rate: float64(rate), tokens: float64(rate), last: time.Now()}
}

func (l *limiter) chunkSize() int {
	c := int(l.rate / 10)
	if c < 64 {
		c = 64
	}
	if c > 32*1024 {
		c = 32 * 1024
	}
	return c
}

func (l *limiter) Wait(n int) {
	if l == nil || n <= 0 {
		return
	}
	for n > 0 {
		take := n
		if cs := l.chunkSize(); take > cs {
			take = cs
		}
		l.mu.Lock()
		now := time.Now()
		l.tokens += now.Sub(l.last).Seconds() * l.rate
		if cap := l.rate; l.tokens > cap {
			l.tokens = cap
		}
		l.last = now
		if l.tokens >= float64(take) {
			l.tokens -= float64(take)
			l.mu.Unlock()
			n -= take
			continue
		}
		deficit := float64(take) - l.tokens
		wait := time.Duration(deficit / l.rate * float64(time.Second))
		l.tokens = 0
		l.last = now.Add(wait)
		l.mu.Unlock()
		time.Sleep(wait)
		n -= take
	}
}

type rateConn struct {
	net.Conn
	rl, wl *limiter
}

func (c *rateConn) Read(p []byte) (int, error) {
	if c.rl != nil {
		if cs := c.rl.chunkSize(); len(p) > cs {
			p = p[:cs]
		}
	}
	n, err := c.Conn.Read(p)
	if n > 0 {
		c.rl.Wait(n)
	}
	return n, err
}
func (c *rateConn) Write(p []byte) (int, error) {
	if c.wl == nil {
		return c.Conn.Write(p)
	}
	total := 0
	for len(p) > 0 {
		chunk := p
		if cs := c.wl.chunkSize(); len(chunk) > cs {
			chunk = chunk[:cs]
		}
		c.wl.Wait(len(chunk))
		n, err := c.Conn.Write(chunk)
		total += n
		if err != nil {
			return total, err
		}
		p = p[n:]
		if n == 0 {
			break
		}
	}
	return total, nil
}
func (c *rateConn) CloseWrite() error { return closeWrite(c.Conn) }

// --- compress: framed gzip records (uint32 len + gzip(payload)) ---
type compressConn struct {
	net.Conn
	wmu sync.Mutex
	rmu sync.Mutex
	rbuf []byte
}

func (c *compressConn) Write(p []byte) (int, error) {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	if _, err := gw.Write(p); err != nil {
		return 0, err
	}
	if err := gw.Close(); err != nil {
		return 0, err
	}
	rec := make([]byte, 4+buf.Len())
	binary.BigEndian.PutUint32(rec[:4], uint32(buf.Len()))
	copy(rec[4:], buf.Bytes())
	if _, err := c.Conn.Write(rec); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (c *compressConn) Read(p []byte) (int, error) {
	c.rmu.Lock()
	defer c.rmu.Unlock()
	for len(c.rbuf) == 0 {
		var hdr [4]byte
		if _, err := io.ReadFull(c.Conn, hdr[:]); err != nil {
			return 0, err
		}
		n := binary.BigEndian.Uint32(hdr[:])
		if n == 0 || n > 1<<26 {
			return 0, fmt.Errorf("e.cat: bad compress record length %d", n)
		}
		rec := make([]byte, n)
		if _, err := io.ReadFull(c.Conn, rec); err != nil {
			return 0, err
		}
		gr, err := gzip.NewReader(bytes.NewReader(rec))
		if err != nil {
			return 0, err
		}
		plain, err := io.ReadAll(gr)
		gr.Close()
		if err != nil {
			return 0, err
		}
		c.rbuf = plain // may be empty (empty write); loop refills
	}
	n := copy(p, c.rbuf)
	c.rbuf = c.rbuf[n:]
	return n, nil
}
func (c *compressConn) CloseWrite() error { return closeWrite(c.Conn) }

// Wrap applies configured layers at the plaintext level.
// Order (inner->outer): stats/checksum, record, rate, compress.
// Peer must use same --compress/--rate is local-only, safe asymmetrically.
func Wrap(c net.Conn) net.Conn { return wrap(c, Compress) }

// WrapForward: rate/stats/record/checksum, never compress (peer is not e.cat).
func WrapForward(c net.Conn) net.Conn { return wrap(c, false) }

func wrap(c net.Conn, compress bool) net.Conn {
	if c == nil {
		return c
	}
	sc := &statsConn{Conn: c, checksum: Checksum}
	if Checksum {
		sc.tx = sha256.New()
		sc.rx = sha256.New()
	}
	c = sc
	if recordFile != nil {
		c = &recordConn{Conn: c}
	}
	if RateLimitBps > 0 {
		c = &rateConn{Conn: c, rl: newLimiter(RateLimitBps), wl: newLimiter(RateLimitBps)}
	}
	if compress && !strings.HasPrefix(c.LocalAddr().Network(), "udp") {
		c = &compressConn{Conn: c}
	}
	return c
}
