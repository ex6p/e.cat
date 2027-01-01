package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"ecat/internal/args"
	"ecat/internal/client"
	"ecat/internal/crypto"
	"ecat/internal/forward"
	"ecat/internal/listener"
	"ecat/internal/log"
	"ecat/internal/logo"
	"ecat/internal/metrics"
	"ecat/internal/nc"
	"ecat/internal/scan"
	"ecat/internal/socks5"
	"ecat/internal/update"
)

const Version = "0.1.37"

var commit = "unknown"

func main() {
	machineOut := false
	for _, a := range os.Args[1:] {
		if a == "--completion" || a == "--man" || a == "--replay" || a == "--help" || a == "--version" ||
			strings.HasPrefix(a, "--completion=") || strings.HasPrefix(a, "--replay=") {
			machineOut = true
		}
	}
	if !machineOut {
		logo.PrintLogo(Version)
	}
	log.Version = Version
	update.Commit = commit
	rawArgs := args.ExtractRedirects(os.Args[1:])
	expanded := args.ReorderArgs(args.ExpandShortFlags(rawArgs))

	fs := flag.NewFlagSet("e.cat", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	l := fs.Bool("l", false, "listen mode")
	p := fs.Int("p", 0, "local port")
	u := fs.Bool("u", false, "UDP")
	unix := fs.Bool("U", false, "unix socket")
	z := fs.Bool("z", false, "zero-I/O port scan")
	w := fs.Int("w", 0, "timeout in seconds")
	v := fs.Bool("v", false, "verbose")
	n := fs.Bool("n", false, "no DNS resolution")
	k := fs.Bool("k", false, "keep-open (default for listener)")
	eCmd := fs.String("e", "", "execute program on connect")
	cCmd := fs.String("c", "", "execute shell command on connect")
	iFile := fs.String("i", "", "read file into socket")
	oFile := fs.String("o", "", "write socket to file")
	fwd := fs.String("L", "", "forward to host:port")
	src := fs.String("s", "", "source address/interface")
	four := fs.Bool("4", false, "IPv4 only")
	six := fs.Bool("6", false, "IPv6 only")
	noshut := fs.Bool("N", false, "shutdown write after stdin EOF")
	quit := fs.Bool("q", false, "listener quits after first client")
	broker := fs.Bool("broker", false, "chat relay server")
	chat := fs.Bool("chat", false, "alias for --broker")
	tty := fs.Bool("tty", false, "stabilize incoming shell")
	ptyFlg := fs.Bool("pty", true, "allocate a PTY on the listener side (default)")
	noPty := fs.Bool("no-pty", false, "disable the default PTY")
	shellPath := fs.String("shell", "", "shell to spawn in the PTY (default: auto)")
	jsonOut := fs.Bool("json", false, "JSON output for -z")
	openOnly := fs.Bool("open-only", false, "only print open ports")
	minRate := fs.Int("min-rate", 0, "minimum scan rate (ports/sec)")
	maxRate := fs.Int("max-rate", 0, "maximum scan rate (ports/sec)")
	help := fs.Bool("help", false, "show help")
	showVer := fs.Bool("version", false, "show version")
	up := fs.Bool("up", false, "update from GitHub repository")
	enc := fs.String("X", "", "encrypt traffic with password (AES-256-GCM)")
	encLong := fs.String("encrypt", "", "encrypt traffic with password (AES-256-GCM)")
	web := fs.Bool("web", false, "mask traffic as HTTP")
	webLong := fs.Bool("http", false, "mask traffic as HTTP (alias)")

	// TLS/SSL flags
	ssl := fs.Bool("ssl", false, "enable TLS/SSL")
	sslCert := fs.String("ssl-cert", "", "SSL certificate file (PEM)")
	sslKey := fs.String("ssl-key", "", "SSL private key file (PEM)")
	sslCA := fs.String("ssl-ca", "", "SSL CA certificate file (PEM)")
	sslVerify := fs.Bool("ssl-verify", true, "verify peer certificate (client)")
	sslServerName := fs.String("ssl-servername", "", "SNI server name (client)")
	sslCiphers := fs.String("ssl-ciphers", "", "cipher suite list (comma-separated)")
	sslALPN := fs.String("ssl-alpn", "", "ALPN protocols (comma-separated)")

	// Proxy flags
	proxy := fs.String("proxy", "", "proxy address (host:port)")
	proxyType := fs.String("proxy-type", "http", "proxy type: http, socks4, socks5")
	proxyAuth := fs.String("proxy-auth", "", "proxy authentication (user:pass)")

	// netcat-level extras (stdlib only)
	rateLimit := fs.String("rate-limit", "", "throttle bytes/sec per direction (e.g. 100KB, 1MB)")
	allow := fs.String("allow", "", "allow IPs/CIDRs, comma-separated (listener ACL)")
	deny := fs.String("deny", "", "deny IPs/CIDRs, comma-separated (listener ACL)")
	logConns := fs.String("log-connections", "", "append JSONL audit log file")
	resolveF := fs.String("resolve", "", "host=ip overrides, comma-separated")
	compressF := fs.Bool("compress", false, "gzip-frame the stream (both ends)")
	gzipF := fs.Bool("gzip", false, "alias for --compress")
	keepalive := fs.Bool("keepalive", false, "enable TCP keepalive")
	keepidle := fs.Int("keepidle", 0, "TCP keepalive idle seconds (default 60)")
	noDelay := fs.Bool("no-delay", false, "set TCP_NODELAY")
	checksumF := fs.Bool("checksum", false, "print sha256 of tx/rx plaintext on close")
	metricsAddr := fs.String("metrics", "", "serve /metrics and /healthz on addr (e.g. :9090)")
	recordF := fs.String("record", "", "record session frames to file")
	replayF := fs.String("replay", "", "replay recorded session ('<' payloads to stdout)")
	replaySpeed := fs.Float64("replay-speed", 1, "replay speed multiplier")
	configPath := fs.String("config", "", "config file (key=value, long flag names)")
	completion := fs.String("completion", "", "print shell completion: bash|zsh|fish")
	manF := fs.Bool("man", false, "print man page")
	socks5Mode := fs.Bool("socks5", false, "run as SOCKS5 server (with -l -p)")
	socks5Auth := fs.String("socks5-auth", "", "SOCKS5 server auth user:pass")
	statsInterval := fs.Int("stats-interval", 0, "print stats to stderr every N seconds")

	if err := fs.Parse(expanded); err != nil {
		log.SetExit(2)
		return
	}
	if *help {
		Usage()
		return
	}
	if *showVer {
		fmt.Printf("e.cat %s\n", Version)
		return
	}
	if *up {
		update.RunUpdate()
		return
	}
	if *completion != "" {
		switch *completion {
		case "bash":
			fmt.Print(nc.CompletionBash)
		case "zsh":
			fmt.Print(nc.CompletionZsh)
		case "fish":
			fmt.Print(nc.CompletionFish)
		default:
			fmt.Fprintf(os.Stderr, "e.cat: unknown completion %q (bash|zsh|fish)\n", *completion)
			os.Exit(2)
		}
		return
	}
	if *manF {
		fmt.Print(nc.ManPage)
		return
	}
	if *replayF != "" {
		if err := nc.Replay(*replayF, *replaySpeed); err != nil {
			log.Errp("e.cat: replay: %v", err)
			os.Exit(1)
		}
		return
	}
	_ = k
	_ = noshut

	cfg := map[string]string{}
	if *configPath != "" {
		c, cerr := nc.LoadConfig(*configPath)
		if cerr != nil {
			log.Errp("e.cat: --config: %v", cerr)
			os.Exit(2)
		}
		cfg = c
	}
	strOr := func(key, flagVal string) string {
		if flagVal != "" {
			return flagVal
		}
		return cfg[key]
	}
	nc.NoDNS = *n
	nc.Compress = *compressF || *gzipF || nc.ConfigBool(cfg, "compress", false) || nc.ConfigBool(cfg, "gzip", false)
	nc.KeepAlive = *keepalive || nc.ConfigBool(cfg, "keepalive", false)
	nc.NoDelay = *noDelay || nc.ConfigBool(cfg, "no-delay", false)
	nc.Checksum = *checksumF || nc.ConfigBool(cfg, "checksum", false)
	nc.KeepIdleSec = *keepidle
	if nc.KeepIdleSec == 0 && cfg["keepidle"] != "" {
		if iv, cerr := strconv.Atoi(cfg["keepidle"]); cerr == nil {
			nc.KeepIdleSec = iv
		}
	}
	nc.StatsInterval = *statsInterval
	if nc.StatsInterval == 0 && cfg["stats-interval"] != "" {
		if iv, cerr := strconv.Atoi(cfg["stats-interval"]); cerr == nil {
			nc.StatsInterval = iv
		}
	}
	if rate := strOr("rate-limit", *rateLimit); rate != "" {
		r, rerr := nc.ParseRate(rate)
		if rerr != nil {
			log.Errp("e.cat: --rate-limit: %v", rerr)
			os.Exit(2)
		}
		nc.RateLimitBps = r
	}
	if v := strOr("allow", *allow); v != "" {
		list, cerr := nc.ParseCIDRs(v)
		if cerr != nil {
			log.Errp("e.cat: --allow: %v", cerr)
			os.Exit(2)
		}
		nc.AllowList = list
	}
	if v := strOr("deny", *deny); v != "" {
		list, cerr := nc.ParseCIDRs(v)
		if cerr != nil {
			log.Errp("e.cat: --deny: %v", cerr)
			os.Exit(2)
		}
		nc.DenyList = list
	}
	if v := strOr("resolve", *resolveF); v != "" {
		if rerr := nc.ParseResolve(v); rerr != nil {
			log.Errp("e.cat: --resolve: %v", rerr)
			os.Exit(2)
		}
	}
	if err := nc.InitAudit(strOr("log-connections", *logConns)); err != nil {
		log.Errp("e.cat: --log-connections: %v", err)
		os.Exit(2)
	}
	if err := nc.InitRecord(strOr("record", *recordF)); err != nil {
		log.Errp("e.cat: --record: %v", err)
		os.Exit(2)
	}
	if mAddr := strOr("metrics", *metricsAddr); mAddr != "" {
		metrics.Start(mAddr)
	}
	nc.StartStats()
	shellVal := strOr("shell", *shellPath)
	password := *enc
	if password == "" {
		password = *encLong
	}
	webMask := *web || *webLong
	brokerOn := *broker || *chat
	pos := fs.Args()

	timeout := args.Duration(*w)
	network := "tcp"
	if *u {
		network = "udp"
	}
	if *unix {
		network = "unix"
	}
	if *four {
		network = "tcp4"
		if *u {
			network = "udp4"
		}
	}
	if *six {
		network = "tcp6"
		if *u {
			network = "udp6"
		}
	}

	port := *p
	host := ""
	if len(pos) > 0 {
		if *p == 0 && len(pos) >= 2 {
			host = pos[0]
			if pp, err := strconv.Atoi(pos[1]); err == nil {
				port = pp
			}
		} else if *p == 0 && len(pos) == 1 {
			if pp, err := strconv.Atoi(pos[0]); err == nil {
				port = pp
			} else {
				host = pos[0]
			}
		}
	}

	// Build TLS config
	tlsCfg := crypto.TLSConfig{
		CertFile:   *sslCert,
		KeyFile:    *sslKey,
		CAFile:     *sslCA,
		Insecure:   !*sslVerify,
		ServerName: *sslServerName,
		Ciphers:    *sslCiphers,
		ALPN:       *sslALPN,
	}

	// Build proxy config
	proxyCfg := crypto.ProxyConfig{}
	if *proxy != "" {
		proxyCfg.Address = *proxy
		proxyCfg.Type = *proxyType
		if *proxyAuth != "" {
			parts := strings.SplitN(*proxyAuth, ":", 2)
			proxyCfg.Username = parts[0]
			if len(parts) > 1 {
				proxyCfg.Password = parts[1]
			}
		}
	}

	switch {
	case *z:
		scan.ScanPorts(pos, timeout, *v, *jsonOut, *openOnly, *minRate, *maxRate, *u)
	case *socks5Mode:
		socks5.Serve(port, *socks5Auth, *v)
	case *fwd != "":
		forward.StartForward(port, *fwd, *v)
	case *l:
		ptyOn := *ptyFlg && !*noPty
		listener.StartListener(host, port, network, *v, *eCmd, *cCmd, *tty, ptyOn, shellVal, brokerOn, *iFile, *oFile, *src, *quit, password, webMask, *ssl, tlsCfg)
	default:
		if host == "" || (port == 0 && network != "unix") {
			log.Warn("usage: e.cat [-lvnpuzw] <host> <port> | e.cat -l [-p port> | e.cat --help")
			log.SetExit(2)
			return
		}
		client.RunClient(network, host, port, timeout, *v, *iFile, *oFile, *eCmd, *cCmd, *src, password, webMask, *ssl, tlsCfg, proxyCfg)
	}
	os.Exit(log.ExitCode)
}

func Usage() {
	fmt.Println(`e.cat — native netcat/ncat alternative (stdlib only)

  e.cat <host> <port>              TCP client
  e.cat -l [-p <port>]             multi-accept listener (port stays open)
  e.cat -u ...                     UDP mode
  e.cat -U <socket> -l             unix-socket listener
  e.cat -z <host> <port|list|range>  zero-I/O port scan (1-1000, 80,443)
  e.cat -e <cmd> | -c <cmd>        bind/reverse exec on connect
  e.cat -L <host:port> -l -p <p>   TCP port forwarder
  e.cat --broker -l -p <p>         chat relay between clients
  e.cat --tty -l -p <p>            auto-stabilize incoming shell
  e.cat -X <password> ...          encrypt traffic (AES-256-GCM)
  e.cat --web ...                  mask traffic as HTTP
  e.cat --ssl ...                  TLS/SSL encryption
  e.cat --proxy ...                proxy support (HTTP, SOCKS4, SOCKS5)
  e.cat --socks5 -l -p 1080        SOCKS5 server
  e.cat -z -u <host> <ports>       UDP port scan
  e.cat --compress ...             gzip-frame the stream (both ends)
  e.cat --rate-limit 100KB ...     throttle B/s per direction (KB=1000)
  e.cat --allow 10.0.0.0/24 ...    listener ACL (--deny too)
  e.cat --log-connections f.jsonl  JSONL audit of connections
  e.cat --metrics :9090 ...        prometheus /metrics + /healthz
  e.cat --record f.bin ...         record session; --replay f.bin replays it
  e.cat --up                         update from GitHub repository

flags:
  -l -p <port> -u -U -z -w <sec> -v -n -k -s <src>
  -4 -6 -N -q -i <file> -o <file> -e <cmd> -c <cmd> -L <host:port>
  -X <password> --web --http
  --broker --chat --tty --pty --no-pty --shell PATH
  --json --open-only --min-rate N --max-rate N
  --ssl --ssl-cert --ssl-key --ssl-ca --ssl-verify --ssl-servername --ssl-ciphers --ssl-alpn
  --proxy --proxy-type --proxy-auth
  --rate-limit --allow --deny --log-connections --resolve
  --compress --gzip --keepalive --keepidle N --no-delay --checksum
  --metrics ADDR --record FILE --replay FILE --replay-speed X
  --config FILE --completion bash|zsh|fish --man
  --socks5 --socks5-auth user:pass --stats-interval N
  --up --help --version
clusters: -lvnp4444, -zv host 80 (flags before/after positionals)`)
}
