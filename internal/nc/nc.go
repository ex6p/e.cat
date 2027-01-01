package nc

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"ecat/internal/metrics"
)

// Globals set from main flags (same pattern as log.Version).
var (
	RateLimitBps  int64 // 0 = unlimited, bytes/sec per direction
	AllowList     []*net.IPNet
	DenyList      []*net.IPNet
	Compress      bool
	KeepAlive     bool
	NoDelay       bool
	KeepIdleSec   int
	Checksum      bool
	NoDNS         bool
	ResolveMap    = map[string]string{}
	StatsInterval int // seconds, 0 = off

	auditFile *os.File
	auditMu   sync.Mutex

	recordFile *os.File
	recordMu   sync.Mutex
)

// ParseRate parses "1024", "100KB", "100K", "1MB", "1M" (KB=1000, KiB=1024).
func ParseRate(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	mult := int64(1)
	upper := strings.ToUpper(s)
	switch {
	case strings.HasSuffix(upper, "KIB"):
		mult, s = 1024, s[:len(s)-3]
	case strings.HasSuffix(upper, "MIB"):
		mult, s = 1024 * 1024, s[:len(s)-3]
	case strings.HasSuffix(upper, "KB"):
		mult, s = 1000, s[:len(s)-2]
	case strings.HasSuffix(upper, "MB"):
		mult, s = 1000 * 1000, s[:len(s)-2]
	case strings.HasSuffix(upper, "K"):
		mult, s = 1000, s[:len(s)-1]
	case strings.HasSuffix(upper, "M"):
		mult, s = 1000 * 1000, s[:len(s)-1]
	case strings.HasSuffix(upper, "G"):
		mult, s = 1000 * 1000 * 1000, s[:len(s)-1]
	}
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("bad rate %q: %w", s, err)
	}
	if n < 0 {
		return 0, fmt.Errorf("bad rate %d", n)
	}
	return n * mult, nil
}

// ParseCIDRs parses comma-separated IPs/CIDRs. Bare IP -> /32 or /128.
func ParseCIDRs(s string) ([]*net.IPNet, error) {
	var out []*net.IPNet
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if !strings.Contains(part, "/") {
			ip := net.ParseIP(part)
			if ip == nil {
				return nil, fmt.Errorf("bad IP %q", part)
			}
			if ip4 := ip.To4(); ip4 != nil {
				_, n, _ := net.ParseCIDR(ip4.String() + "/32")
				out = append(out, n)
			} else {
				_, n, _ := net.ParseCIDR(ip.String() + "/128")
				out = append(out, n)
			}
			continue
		}
		_, n, err := net.ParseCIDR(part)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}

func remoteIP(a net.Addr) net.IP {
	if a == nil {
		return nil
	}
	switch v := a.(type) {
	case *net.TCPAddr:
		return v.IP
	case *net.UDPAddr:
		return v.IP
	case *net.IPAddr:
		return v.IP
	}
	host, _, err := net.SplitHostPort(a.String())
	if err == nil {
		return net.ParseIP(host)
	}
	return net.ParseIP(a.String())
}

func inAny(ip net.IP, list []*net.IPNet) bool {
	for _, n := range list {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

// Allowed: deny wins; if allow-list non-empty, must match. Unix/nil IP -> allowed.
func Allowed(remote net.Addr) bool {
	ip := remoteIP(remote)
	if ip == nil {
		return true
	}
	if inAny(ip, DenyList) {
		return false
	}
	if len(AllowList) > 0 {
		return inAny(ip, AllowList)
	}
	return true
}

func ParseResolve(s string) error {
	ResolveMap = map[string]string{}
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			return fmt.Errorf("bad --resolve %q (want host=ip)", part)
		}
		ResolveMap[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
	}
	return nil
}

func ResolveHost(host string) string {
	if ip, ok := ResolveMap[host]; ok {
		return ip
	}
	return host
}

// ResolveHostTarget applies ResolveHost to the host part of "host:port".
func ResolveHostTarget(target string) string {
	h, p, err := net.SplitHostPort(target)
	if err != nil {
		return target
	}
	return net.JoinHostPort(ResolveHost(h), p)
}

func InitAudit(path string) error {
	if path == "" {
		return nil
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	auditFile = f
	return nil
}

// Audit writes one JSONL line: {"ts":...,"event":"connect","remote":...,"local":...}
func Audit(event, remote, local string) {
	if auditFile == nil {
		return
	}
	rec := map[string]any{
		"ts":     time.Now().UTC().Format(time.RFC3339Nano),
		"event":  event,
		"remote": remote,
		"local":  local,
	}
	b, _ := json.Marshal(rec)
	auditMu.Lock()
	auditFile.Write(append(b, '\n'))
	auditMu.Unlock()
}

func InitRecord(path string) error {
	if path == "" {
		return nil
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	recordFile = f
	return nil
}

// StartStats prints metrics.Snapshot() to stderr every StatsInterval seconds.
func StartStats() {
	if StatsInterval <= 0 {
		return
	}
	go func() {
		t := time.NewTicker(time.Duration(StatsInterval) * time.Second)
		defer t.Stop()
		for range t.C {
			fmt.Fprintf(os.Stderr, "e.cat: stats %s\n", metrics.Snapshot())
		}
	}()
}

// ApplyTCP sets keepalive/no-delay on the underlying *net.TCPConn if present.
func ApplyTCP(c net.Conn) {
	if c == nil || (!KeepAlive && !NoDelay) {
		return
	}
	tcp := underlyingTCP(c)
	if tcp == nil {
		return
	}
	if KeepAlive {
		tcp.SetKeepAlive(true)
		d := time.Duration(KeepIdleSec) * time.Second
		if d <= 0 {
			d = 60 * time.Second
		}
		tcp.SetKeepAlivePeriod(d)
	}
	if NoDelay {
		tcp.SetNoDelay(true)
	}
}

func underlyingTCP(c net.Conn) *net.TCPConn {
	for c != nil {
		if tc, ok := c.(*net.TCPConn); ok {
			return tc
		}
		// crypto/tls and our wrappers expose NetConn() or embed net.Conn
		type netConner interface{ NetConn() net.Conn }
		if nc2, ok := c.(netConner); ok {
			c = nc2.NetConn()
			continue
		}
		type connGetter interface{ Conn() net.Conn }
		if cg, ok := c.(connGetter); ok {
			c = cg.Conn()
			continue
		}
		return nil
	}
	return nil
}

// CloseWriteHelper closes write side if supported (TCP, TLS, wrappers).
func CloseWriteHelper(c net.Conn) {
	if cw, ok := c.(interface{ CloseWrite() error }); ok {
		cw.CloseWrite()
		return
	}
	if tc, ok := c.(*net.TCPConn); ok {
		tc.CloseWrite()
	}
}
