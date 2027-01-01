package nc

import (
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func mustCIDR(t *testing.T, s string) {
	t.Helper()
	v, err := ParseCIDRs(s)
	if err != nil {
		t.Fatal(err)
	}
	returnList = v
}

var returnList []*net.IPNet

func TestParseRate(t *testing.T) {
	cases := map[string]int64{
		"": 0, "1024": 1024, "100KB": 100000, "100K": 100000,
		"1MB": 1000000, "1MiB": 1048576, "2m": 2000000,
	}
	for in, want := range cases {
		got, err := ParseRate(in)
		if err != nil || got != want {
			t.Errorf("ParseRate(%q)=%d,%v want %d", in, got, err, want)
		}
	}
	if _, err := ParseRate("abc"); err == nil {
		t.Error("ParseRate(abc) should fail")
	}
}

func TestAllowed(t *testing.T) {
	defer func() { AllowList, DenyList = nil, nil }()
	mustCIDR(t, "127.0.0.0/8")
	AllowList = returnList
	if !Allowed(mustUDP(t, "127.0.0.5:9")) {
		t.Error("127.0.0.5 should be allowed")
	}
	if Allowed(mustUDP(t, "10.1.2.3:9")) {
		t.Error("10.1.2.3 should be denied (allow-list)")
	}
	mustCIDR(t, "127.0.0.5")
	DenyList = returnList
	if Allowed(mustUDP(t, "127.0.0.5:9")) {
		t.Error("127.0.0.5 should be denied (deny wins)")
	}
}

func mustUDP(t *testing.T, s string) net.Addr {
	t.Helper()
	a, err := net.ResolveUDPAddr("udp", s)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestCompressRoundTrip(t *testing.T) {
	a, b := net.Pipe()
	ca, cb := &compressConn{Conn: a}, &compressConn{Conn: b}
	srv := make(chan []byte, 1)
	go func() {
		buf := make([]byte, 5)
		out := []byte{}
		for len(out) < 11 {
			n, err := cb.Read(buf)
			if err != nil {
				break
			}
			out = append(out, buf[:n]...)
		}
		srv <- out
	}()
	go func() {
		ca.Write([]byte("hello "))
		ca.Write([]byte("world"))
	}()
	got := <-srv
	if string(got) != "hello world" {
		t.Fatalf("got %q", got)
	}
	a.Close()
	b.Close()
}

func TestLimiterWait(t *testing.T) {
	l := newLimiter(100000) // 100KB/s, bucket starts full (100KB burst)
	start := time.Now()
	l.Wait(50000)
	if d := time.Since(start); d > 300*time.Millisecond {
		t.Fatalf("first Wait should be burst-free, took %v", d)
	}
	start = time.Now()
	l.Wait(100000) // 50KB refill-remaining + 50KB must wait -> ~0.5s
	if d := time.Since(start); d < 300*time.Millisecond {
		t.Fatalf("second Wait too fast: %v", d)
	}
}

func TestResolveAndConfig(t *testing.T) {
	if err := ParseResolve("example.com=127.0.0.1,foo=10.0.0.2"); err != nil {
		t.Fatal(err)
	}
	if ResolveHost("example.com") != "127.0.0.1" || ResolveHost("bar") != "bar" {
		t.Fatal("ResolveHost wrong")
	}
	if ResolveHostTarget("example.com:443") != "127.0.0.1:443" {
		t.Fatal("ResolveHostTarget wrong")
	}
	p := filepath.Join(t.TempDir(), "cfg")
	os.WriteFile(p, []byte("# comment\nrate-limit=100KB\ncompress=true\nshell: /bin/bash\n"), 0644)
	cfg, err := LoadConfig(p)
	if err != nil {
		t.Fatal(err)
	}
	if cfg["rate-limit"] != "100KB" || !ConfigBool(cfg, "compress", false) || cfg["shell"] != "/bin/bash" {
		t.Fatalf("bad config: %#v", cfg)
	}
}
