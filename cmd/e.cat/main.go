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
	"ecat/internal/logo"
	"ecat/internal/log"
	"ecat/internal/scan"
	"ecat/internal/update"
)

const Version = "0.1.14"

func main() {
	logo.PrintLogo()
	log.Version = Version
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
	_ = n
	_ = k
	_ = noshut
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
		scan.ScanPorts(pos, timeout, *v, *jsonOut, *openOnly, *minRate, *maxRate)
	case *fwd != "":
		forward.StartForward(port, *fwd, *v)
	case *l:
		ptyOn := *ptyFlg && !*noPty
		listener.StartListener(host, port, network, *v, *eCmd, *cCmd, *tty, ptyOn, *shellPath, brokerOn, *iFile, *oFile, *src, *quit, password, webMask, *ssl, tlsCfg)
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
  e.cat --up                         update from GitHub repository

flags:
  -l -p <port> -u -U -z -w <sec> -v -n -k -s <src>
  -4 -6 -N -q -i <file> -o <file> -e <cmd> -c <cmd> -L <host:port>
  -X <password> --web --http
  --broker --chat --tty --pty --no-pty --shell PATH
  --json --open-only --min-rate N --max-rate N
  --ssl --ssl-cert --ssl-key --ssl-ca --ssl-verify --ssl-servername --ssl-ciphers --ssl-alpn
  --proxy --proxy-type --proxy-auth
  --up --help --version
clusters: -lvnp4444, -zv host 80 (flags before/after positionals)`)
}