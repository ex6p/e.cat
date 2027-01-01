package nc

// Shell completions + man page (stdlib-only, generated as static text).

const CompletionBash = `# e.cat bash completion
_e_cat() {
    local cur prev
    COMPREPLY=()
    cur="${COMP_WORDS[COMP_CWORD]}"
    prev="${COMP_WORDS[COMP_CWORD-1]}"
    local opts="-l -p -u -U -z -w -v -n -k -s -4 -6 -N -q -i -o -e -c -L -X --encrypt --web --http --broker --chat --tty --pty --no-pty --shell --json --open-only --min-rate --max-rate --ssl --ssl-cert --ssl-key --ssl-ca --ssl-verify --ssl-servername --ssl-ciphers --ssl-alpn --proxy --proxy-type --proxy-auth --rate-limit --allow --deny --log-connections --resolve --compress --gzip --keepalive --keepidle --no-delay --checksum --metrics --record --replay --replay-speed --config --completion --socks5 --socks5-auth --stats-interval --man --up --help --version"
    case "$prev" in
        -p|-w|-s|-i|-o|-e|-c|-L|-X|--shell|--ssl-cert|--ssl-key|--ssl-ca|--ssl-servername|--ssl-ciphers|--ssl-alpn|--proxy|--proxy-type|--proxy-auth|--rate-limit|--allow|--deny|--log-connections|--resolve|--keepidle|--metrics|--record|--replay|--replay-speed|--config|--completion|--socks5-auth|--stats-interval|--min-rate|--max-rate)
            return 0 ;;
    esac
    COMPREPLY=( $(compgen -W "$opts" -- "$cur") )
    return 0
}
complete -F _e_cat e.cat
`

const CompletionZsh = `#compdef e.cat
_e_cat() {
  local -a opts
  opts=(
    '-l[listen]' '-p[local port]:port:' '-u[UDP]' '-U[unix socket]:path:_files'
    '-z[port scan]' '-w[timeout sec]:sec:' '-v[verbose]' '-n[no DNS]' '-k[keep open]'
    '-s[source]:addr:' '-4[IPv4 only]' '-6[IPv6 only]' '-N[shutdown write on EOF]'
    '-q[quit after first client]' '-i[input file]:file:_files' '-o[output file]:file:_files'
    '-e[exec]:cmd:' '-c[shell cmd]:cmd:' '-L[forward]:target:' '-X[encrypt password]:pass:'
    '--encrypt[encrypt password]:pass:' '--web[mask as HTTP]' '--http[alias web]'
    '--broker[chat relay]' '--chat[alias broker]' '--tty[stabilize shell]'
    '--pty[PTY]' '--no-pty[disable PTY]' '--shell[shell]:path:_files'
    '--json[JSON scan output]' '--open-only[only open ports]'
    '--min-rate[min rate]:n:' '--max-rate[max rate]:n:'
    '--ssl[TLS]' '--ssl-cert[cert]:file:_files' '--ssl-key[key]:file:_files'
    '--ssl-ca[CA]:file:_files' '--ssl-verify[verify]' '--ssl-servername[SNI]:name:'
    '--ssl-ciphers[ciphers]:list:' '--ssl-alpn[ALPN]:protos:'
    '--proxy[proxy]:addr:' '--proxy-type[type]:type:(http socks4 socks5)' '--proxy-auth[auth]:user:pass:'
    '--rate-limit[rate B/s or KB/MB]:rate:' '--allow[allow CIDR]:cidr:' '--deny[deny CIDR]:cidr:'
    '--log-connections[audit JSONL]:file:_files' '--resolve[host=ip]:map:'
    '--compress[gzip framing]' '--gzip[alias compress]' '--keepalive[TCP keepalive]'
    '--keepidle[keepalive idle sec]:sec:' '--no-delay[TCP_NODELAY]' '--checksum[sha256 on close]'
    '--metrics[metrics/health addr]:addr:' '--record[record session]:file:_files'
    '--replay[replay session]:file:_files' '--replay-speed[speed]:x:'
    '--config[config file]:file:_files' '--completion[print completion]:shell:(bash zsh fish)'
    '--socks5[SOCKS5 server]' '--socks5-auth[auth]:user:pass:' '--stats-interval[sec]:sec:'
    '--man[print man page]' '--up[update]' '--help[help]' '--version[version]'
  )
  _arguments $opts
}
_e_cat "$@"
`

const CompletionFish = `complete -c e.cat -s l -d 'listen mode'
complete -c e.cat -s p -d 'local port' -r -f
complete -c e.cat -s u -d 'UDP mode'
complete -c e.cat -s U -d 'unix socket' -r -f
complete -c e.cat -s z -d 'port scan'
complete -c e.cat -s w -d 'timeout seconds' -r -f
complete -c e.cat -s v -d 'verbose'
complete -c e.cat -s n -d 'no DNS resolution'
complete -c e.cat -s k -d 'keep open'
complete -c e.cat -s s -d 'source address' -r -f
complete -c e.cat -s 4 -d 'IPv4 only'
complete -c e.cat -s 6 -d 'IPv6 only'
complete -c e.cat -s N -d 'shutdown write after stdin EOF'
complete -c e.cat -s q -d 'quit after first client'
complete -c e.cat -s i -d 'input file' -r -f
complete -c e.cat -s o -d 'output file' -r -f
complete -c e.cat -s e -d 'execute on connect' -r -f
complete -c e.cat -s c -d 'shell command on connect' -r -f
complete -c e.cat -s L -d 'forwarder target' -r -f
complete -c e.cat -s X -d 'encrypt password' -r -f
complete -c e.cat -l encrypt -d 'encrypt password' -r -f
complete -c e.cat -l web -d 'mask as HTTP'
complete -c e.cat -l http -d 'alias for web'
complete -c e.cat -l broker -d 'chat relay'
complete -c e.cat -l chat -d 'alias for broker'
complete -c e.cat -l tty -d 'stabilize shell'
complete -c e.cat -l pty -d 'allocate PTY'
complete -c e.cat -l no-pty -d 'disable PTY'
complete -c e.cat -l shell -d 'shell path' -r -f
complete -c e.cat -l json -d 'JSON scan output'
complete -c e.cat -l open-only -d 'only open ports'
complete -c e.cat -l min-rate -d 'min scan rate' -r -f
complete -c e.cat -l max-rate -d 'max scan rate' -r -f
complete -c e.cat -l ssl -d 'enable TLS'
complete -c e.cat -l ssl-cert -d 'cert PEM' -r -f
complete -c e.cat -l ssl-key -d 'key PEM' -r -f
complete -c e.cat -l ssl-ca -d 'CA PEM' -r -f
complete -c e.cat -l ssl-verify -d 'verify peer'
complete -c e.cat -l ssl-servername -d 'SNI name' -r -f
complete -c e.cat -l ssl-ciphers -d 'ciphers' -r -f
complete -c e.cat -l ssl-alpn -d 'ALPN' -r -f
complete -c e.cat -l proxy -d 'proxy addr' -r -f
complete -c e.cat -l proxy-type -d 'http|socks4|socks5' -r -f -a 'http socks4 socks5'
complete -c e.cat -l proxy-auth -d 'proxy auth' -r -f
complete -c e.cat -l rate-limit -d 'rate bytes/sec or KB/MB' -r -f
complete -c e.cat -l allow -d 'allow CIDR list' -r -f
complete -c e.cat -l deny -d 'deny CIDR list' -r -f
complete -c e.cat -l log-connections -d 'audit JSONL file' -r -f
complete -c e.cat -l resolve -d 'host=ip overrides' -r -f
complete -c e.cat -l compress -d 'gzip framing'
complete -c e.cat -l gzip -d 'alias compress'
complete -c e.cat -l keepalive -d 'TCP keepalive'
complete -c e.cat -l keepidle -d 'keepalive idle sec' -r -f
complete -c e.cat -l no-delay -d 'TCP_NODELAY'
complete -c e.cat -l checksum -d 'print sha256 on close'
complete -c e.cat -l metrics -d 'metrics addr (:9090)' -r -f
complete -c e.cat -l record -d 'record session file' -r -f
complete -c e.cat -l replay -d 'replay session file' -r -f
complete -c e.cat -l replay-speed -d 'replay speed' -r -f
complete -c e.cat -l config -d 'config file' -r -f
complete -c e.cat -l completion -d 'bash|zsh|fish' -r -f -a 'bash zsh fish'
complete -c e.cat -l socks5 -d 'SOCKS5 server mode'
complete -c e.cat -l socks5-auth -d 'socks5 auth user:pass' -r -f
complete -c e.cat -l stats-interval -d 'stats interval sec' -r -f
complete -c e.cat -l man -d 'print man page'
complete -c e.cat -l up -d 'update from GitHub'
complete -c e.cat -l help -d 'show help'
complete -c e.cat -l version -d 'show version'
`

const ManPage = `.TH E.CAT 1 "2026" "e.cat" "User Commands"
.SH NAME
e.cat \\- native netcat/ncat alternative (single binary, stdlib only)
.SH SYNOPSIS
.B e.cat
.RI [ options ] " host port"
.br
.B e.cat
.BI \-l
.RI [ options ] " \-p port"
.br
.B e.cat
.BI \-z
.RI [ \-u ] " host ports"
.br
.B e.cat
.BI \-\-socks5
.BI \-l
.BI \-p
.IR port
.SH DESCRIPTION
Listener stays open for multiple clients and allocates a PTY by default.
Supports TCP/UDP/Unix sockets, IPv4/IPv6, AES-256-GCM encryption (\-X),
HTTP masking (\-\-web), TLS (\-\-ssl), HTTP/SOCKS4/SOCKS5 client proxies,
port scanning, forwarding and a chat broker.
.SH OPTIONS
.TP
.BI \-l
Listen mode.
.TP
.BI \-p " port"
Local port.
.TP
.BI \-u
UDP mode (also UDP scan with \-z).
.TP
.BI \-U " path"
Unix socket mode.
.TP
.BI \-z
Zero-I/O port scan; ports as range/list (1-1000, 80,443). With \-u: UDP scan.
.TP
.BI \-w " sec"
Timeout seconds.
.TP
.B \-v, \-n, \-k, \-q, \-N, \-4, \-6
Verbose; no DNS (host must be IP); keep-open; quit after first client;
shutdown-write on EOF; IPv4/IPv6 only.
.TP
.BI \-s " src"
Source address/interface.
.TP
.BI \-i " file" ", " \-o " file"
Read file into socket / write socket to file (also < and > redirection).
.TP
.BI \-e " cmd" ", " \-c " cmd"
Execute program / shell command on connect.
.TP
.BI \-L " host:port"
TCP forwarder (with \-l \-p).
.TP
.BI \-X " password" ", " \-\-encrypt " password"
AES-256-GCM authenticated encryption.
.TP
.B \-\-web, \-\-http
Mask traffic as HTTP requests (base64 bodies).
.TP
.B \-\-broker, \-\-chat
Chat relay between clients.
.TP
.B \-\-tty, \-\-pty, \-\-no-pty, \-\-shell " path"
Shell stabilisation / PTY control / explicit shell.
.TP
.B \-\-json, \-\-open-only, \-\-min-rate " n" ", " \-\-max-rate " n"
Scan output and rate.
.TP
.B \-\-ssl, \-\-ssl-cert " f" ", " \-\-ssl-key " f" ", " \-\-ssl-ca " f"
TLS listener/client; \-\-ssl-verify (default true), \-\-ssl-servername,
\-\-ssl-ciphers, \-\-ssl-alpn.
.TP
.BI \-\-proxy " addr" ", " \-\-proxy-type " type" ", " \-\-proxy-auth " u:p"
Client proxy: http (CONNECT), socks4, socks5.
.TP
.BI \-\-socks5 ", " \-\-socks5-auth " u:p"
SOCKS5 server (CONNECT only) with optional auth.
.TP
.BI \-\-rate-limit " rate"
Throttle each direction; rate like 1024, 100KB/s, 1MB/s (KB=1000).
.TP
.BI \-\-allow " cidrs" ", " \-\-deny " cidrs"
Listener ACL: comma-separated IPs/CIDRs. Deny wins.
.TP
.BI \-\-log-connections " file"
Append JSONL audit events (connect/disconnect/rejected).
.TP
.BI \-\-resolve " host=ip,..."
DNS overrides for client/scan.
.TP
.B \-\-compress, \-\-gzip
Framed gzip stream (both ends must enable).
.TP
.B \-\-keepalive, \-\-keepidle " sec" ", " \-\-no-delay
TCP keepalive / idle period / NODELAY.
.TP
.B \-\-checksum
Print SHA-256 of sent/received plaintext on close (stderr).
.TP
.BI \-\-metrics " addr"
HTTP /metrics (Prometheus text) and /healthz, e.g. :9090.
.TP
.BI \-\-stats-interval " sec"
Periodically print counters to stderr.
.TP
.BI \-\-record " file" ", " \-\-replay " file" ", " \-\-replay-speed " x"
Record raw session frames; replay received payloads to stdout at speed x.
.TP
.BI \-\-config " file"
Defaults file: key=value lines using long flag names.
.TP
.BI \-\-completion " bash|zsh|fish"
Print shell completion and exit.
.TP
.B \-\-man
Print this man page and exit.
.TP
.B \-\-up, \-\-help, \-\-version
Self-update from GitHub; help; version.
.SH EXAMPLES
.nf
e.cat \-lvnp 4444
e.cat \-X pass \-\-web \-lvnp 4444
e.cat \-\-rate-limit 100KB \-i file.bin 10.0.0.1 4444
e.cat \-\-allow 10.0.0.0/24,\-\-deny 10.0.0.9 \-l \-p 4444
e.cat \-z \-u 10.0.0.1 53,161,500
e.cat \-\-socks5 \-l \-p 1080
.fi
.SH EXIT STATUS
0 success, 1 runtime failure, 2 usage error.
.SH SEE ALSO
nc(1), ncat(1), socat(1)
`
