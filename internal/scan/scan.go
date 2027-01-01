package scan

import (
	"encoding/json"
	"fmt"
	"net"
	"sort"
	"strconv"
	"sync"
	"time"

	"ecat/internal/args"
	"ecat/internal/log"
	"ecat/internal/nc"
)

var CommonPorts = map[int]string{
	21: "ftp", 22: "ssh", 23: "telnet", 25: "smtp", 53: "domain",
	80: "http", 110: "pop3", 111: "rpcbind", 135: "msrpc", 139: "netbios-ssn",
	143: "imap", 443: "https", 445: "microsoft-ds", 465: "smtps", 587: "submission",
	993: "imaps", 995: "pop3s", 1433: "ms-sql-s", 1521: "oracle", 3306: "mysql",
	3389: "ms-wbt-server", 5432: "postgresql", 5900: "vnc", 6379: "redis",
	8080: "http-proxy", 8443: "https-alt", 9200: "elasticsearch", 27017: "mongodb",
}

type ScanResult struct {
	Port    int    `json:"port"`
	State   string `json:"state"`
	Service string `json:"service,omitempty"`
}

func ScanPorts(pos []string, timeout time.Duration, verbose, jsonOut, openOnly bool, minRate, maxRate int, udp bool) {
	if len(pos) < 2 {
		log.Warn("usage: e.cat -z <host> <port|range|list>")
		log.SetExit(2)
		return
	}
	host := nc.ResolveHost(pos[0])
	ports := args.ParsePortSpec(pos[1])
	if len(ports) == 0 {
		log.Warn("e.cat: no ports parsed from %q", pos[1])
		log.SetExit(2)
		return
	}
	if timeout == 0 {
		timeout = 2 * time.Second
	}
	sem := make(chan struct{}, 500)
	var wg sync.WaitGroup
	var mu sync.Mutex
	results := []ScanResult{}
	open := 0

	var limiter *time.Ticker
	if maxRate > 0 {
		limiter = time.NewTicker(time.Second / time.Duration(maxRate))
		defer limiter.Stop()
	}
	if minRate > 0 && minRate > maxRate {
		maxRate = minRate
		if limiter == nil {
			limiter = time.NewTicker(time.Second / time.Duration(maxRate))
			defer limiter.Stop()
		}
	}

	for _, p := range ports {
		wg.Add(1)
		sem <- struct{}{}
		go func(p int) {
			defer wg.Done()
			defer func() { <-sem }()
			if limiter != nil {
				<-limiter.C
			}
			addr := net.JoinHostPort(host, strconv.Itoa(p))
			proto, state := "tcp", ""
			if udp {
				proto, state = "udp", probeUDP(addr, timeout)
			} else if c, err := net.DialTimeout("tcp", addr, timeout); err == nil {
				c.Close()
				state = "open"
			} else {
				state = "closed"
			}
			if state == "open" || state == "open|filtered" {
				svc := CommonPorts[p]
				mu.Lock()
				open++
				results = append(results, ScanResult{Port: p, State: state, Service: svc})
				mu.Unlock()
				if !jsonOut {
					if svc != "" {
						fmt.Printf("  %s/%s %s  %s\n", addr, proto, state, svc)
					} else {
						fmt.Printf("  %s/%s %s\n", addr, proto, state)
					}
				}
			} else if verbose && !jsonOut {
				fmt.Printf("  %s/%s %s\n", addr, proto, state)
			}
		}(p)
	}
	wg.Wait()

	if jsonOut {
		sort.Slice(results, func(i, j int) bool { return results[i].Port < results[j].Port })
		b, _ := json.MarshalIndent(results, "", "  ")
		fmt.Println(string(b))
	} else if !openOnly || open > 0 {
		log.Info("e.cat: %d/%d ports open on %s", open, len(ports), host)
	}
	if open == 0 {
		log.SetExit(1)
	}
}

// probeUDP: connected UDP socket; reply -> open, timeout -> open|filtered,
// ECONNREFUSED on read (Linux) -> closed.
func probeUDP(addr string, timeout time.Duration) string {
	c, err := net.DialTimeout("udp", addr, timeout)
	if err != nil {
		return "closed"
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(timeout))
	if _, err := c.Write([]byte{0}); err != nil {
		return "closed"
	}
	buf := make([]byte, 1024)
	n, err := c.Read(buf)
	if n > 0 {
		return "open"
	}
	if ne, ok := err.(net.Error); ok && ne.Timeout() {
		return "open|filtered"
	}
	return "closed"
}