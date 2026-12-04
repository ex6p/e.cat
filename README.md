<div align="center">

# e.cat - evil concatenate

### Native netcat / ncat alternative in a single Go binary.

<p>
  <a href="https://go.dev"><img src="https://img.shields.io/badge/Go-1.21%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go"></a>
  <a href="https://www.kernel.org"><img src="https://img.shields.io/badge/Linux-PTY-2f9e44?style=for-the-badge&logo=linux&logoColor=white" alt="Linux"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/MIT-a7c080?style=for-the-badge" alt="MIT"></a>
  <a href="https://github.com/ex6p/e.cat/releases"><img src="https://img.shields.io/github/v/release/ex6p/e.cat?style=for-the-badge&color=db7f3f" alt="Release"></a>
  <a href="https://github.com/ex6p/e.cat/actions"><img src="https://img.shields.io/github/actions/workflow/status/ex6p/e.cat/release.yml?style=for-the-badge&label=build" alt="Build"></a>
</p>

<p>
  <a href="#quick-start"><img src="https://img.shields.io/badge/Quick%20start-Install-2f9e44?style=for-the-badge" alt="Quick start"></a>
  <a href="#usage"><img src="https://img.shields.io/badge/Usage-Examples-00ADD8?style=for-the-badge" alt="Usage"></a>
  <a href="#features"><img src="https://img.shields.io/badge/Features-Overview-a7c080?style=for-the-badge" alt="Features"></a>
  <a href="#interactive-mode"><img src="https://img.shields.io/badge/Interactive-File%20transfer-9a7fd1?style=for-the-badge" alt="Interactive"></a>
</p>

**PTY by default · Multi-accept listener · Encryption · HTTP masking · File transfer · TLS/SSL · Proxy support**

</div>

## Demo

https://github.com/user-attachments/assets/bdcb088c-ddc0-4c5c-924d-75199fcdf1d5

---

## Contents

1. [What is e.cat](#what-is-e-cat)
2. [Why e.cat](#why-e-cat)
3. [Features](#features)
4. [Quick start](#quick-start)
5. [Install](#install)
6. [Build](#build)
7. [Usage](#usage)
8. [Options](#options)
9. [Modes](#modes)
10. [PTY](#pty)
11. [Interactive mode](#interactive-mode)
12. [Encryption](#encryption)
13. [Web masking](#web-masking)
14. [TLS/SSL](#tls-ssl)
15. [Proxy support](#proxy-support)
16. [Port scan](#port-scan)
17. [Forwarder](#forwarder)
18. [Chat relay](#chat-relay)
19. [Exec](#exec)
20. [Exit codes](#exit-codes)
21. [Recipes](#recipes)
22. [Update](#update)
23. [Security](#security)
24. [License](#license)
25. [Demo](#demo)

---

## What is e.cat

e.cat is a single-file Go replacement for netcat, ncat, socat and simple TCP/UDP relays. It keeps the listener open, accepts multiple clients, allocates a PTY by default, and can scan ports, forward traffic, relay chat, execute commands on connect, and transfer files.

It is designed for Linux, CTF, local labs, embedded devices and quick remote access. The binary has no runtime dependencies and uses only the Go standard library.

```text
e.cat <host> <port>                 # client
e.cat -l <port>                     # listener
e.cat -z <host> <ports>             # port scan
e.cat -L <host:port> -l -p <port>   # forwarder
e.cat --broker -l -p <port>         # chat relay
```

---

## Why e.cat

- **One binary**, no runtime dependencies.
- **PTY by default** — `vim`, `top`, `less`, `ssh`-style shells behave correctly.
- **Listener stays open** for multiple clients.
- **Short flag clusters** — `-lvnp4444`.
- **Flags before or after** positionals.
- **UDP, Unix socket, IPv4, IPv6.**
- **Encryption** (`-X`) and **HTTP masking** (`--web`).
- **TLS/SSL** (`--ssl`) with certs, CA, SNI, cipher selection, ALPN.
- **Proxy support** — HTTP, SOCKS4, SOCKS5 with auth.
- **File transfer** (`upload` / `download`) with progress.
- **Inject** — loads e.cat into remote RAM (`/dev/shm`).
- **JSON scan output**, open-only mode, proper exit codes.
- **No telemetry, no config file, no daemon.**

---

## Features

| Feature | Description |
|---|---|
| **PTY by default** | Full pseudo-terminal on the listener side, like SSH. |
| **Multi-accept** | Port stays open, multiple clients can connect. |
| **Encryption** | `-X <password>` — AES-256-GCM, per-record authenticated. |
| **Web masking** | `--web` — wraps the stream in HTTP-looking requests. |
| **TLS/SSL** | `--ssl` with `--ssl-cert`, `--ssl-key`, `--ssl-ca`, `--ssl-verify`, `--ssl-servername`, `--ssl-ciphers`, `--ssl-alpn`. |
| **Proxy support** | `--proxy` with `--proxy-type` (http, socks4, socks5) and `--proxy-auth`. |
| **File transfer** | Interactive `upload` / `download` with live progress. Works through encryption and web masking. |
| **Inject** | Loads e.cat into remote RAM (`/dev/shm`) via base64 with progress bar. |
| **UDP / Unix** | `-u` and `-U` modes. |
| **Port scan** | `-z` with ranges, lists, JSON and rate limits. |
| **Forwarder** | `-L` TCP port forwarding. |
| **Chat relay** | `--broker` relays data between clients. |
| **Exec** | `-e` / `-c` run commands on connect. |
| **PTY fallback** | `script` → `python3` → `python` → `ruby` → `perl` → `expect` → shell. |
| **IPv6** | `-4` / `-6`. |
| **Exit codes** | Proper non-zero on failure. |
| **Redirects** | `< file` and `> file` are translated to `-i` / `-o`. |
| **No DNS** | `-n` disables reverse DNS. |
| **Keep open** | `-k` keeps the listener after a client disconnects. |
| **Quit after one** | `-q` exits after the first client. |
| **Source address** | `-s` binds a source address or interface. |
| **Timeout** | `-w` sets a timeout in seconds. |

---

## Quick start

```sh
curl -fsSL https://raw.githubusercontent.com/ex6p/e.cat/main/install.sh -o install.sh
chmod +x install.sh
./install.sh
e.cat --version
```

Or grab a prebuilt binary from the [latest release](https://github.com/ex6p/e.cat/releases) for linux (amd64, arm64, armv7, 386, riscv64, loong64) and macOS (amd64, arm64).

The installer tries to download a prebuilt binary first; if none matches your platform, it falls back to building from source (requires Go 1.21+).

---

## Install

### Automatic

```sh
./install.sh
```

The script detects OS and CPU architecture, checks Go 1.21+, installs Go when needed, builds the binary and installs it into `/usr/local/bin` or `~/.local/bin`. It adds Go to PATH in `.bashrc`, `.zshrc`, `.config/fish/config.fish`, and `.profile`.

### Manual

```sh
make
sudo ./install.sh
```

### User install

```sh
make
mkdir -p ~/.local/bin
install -Dm755 e.cat ~/.local/bin/e.cat
export PATH="$HOME/.local/bin:$PATH"
```

---

## Build

```sh
make build
make clean
make install
```

The build command is:

```sh
go build -trimpath -ldflags="-s -w" -o e.cat ./cmd/e.cat
```

`-trimpath` removes local paths. `-ldflags="-s -w"` strips debug information. The result is a small static binary.

---

## Usage

```text
e.cat <host> <port>                 TCP client
e.cat -lvnp 4444                    listener + default PTY
e.cat -lvnp 4444 --shell /bin/fish  choose shell
e.cat -u -lvnp 5353                 UDP listener
e.cat -U /tmp/sock -l               Unix socket
e.cat -z 10.0.0.1 1-1000            port scan
e.cat -z 10.0.0.1 22,80,443 --json  JSON scan
e.cat -e /bin/sh -lvnp 4444         exec on connect
e.cat -c 'id; uname -a' -lvnp 4444  shell command
e.cat -L 8080:127.0.0.1:80 -l -p 8080
e.cat --broker -lvnp 4444           chat relay
e.cat -X pass -lvnp 4444            encrypted listener
e.cat --web -X pass -lvnp 4444      encrypted + HTTP-masked
e.cat --ssl --ssl-cert c.pem --ssl-key k.pem -lvnp 4444  TLS listener
e.cat --ssl --ssl-verify=false 127.0.0.1 4444  TLS client (no verify)
e.cat --proxy 127.0.0.1:8080 --proxy-type http example.com 443  HTTP proxy
e.cat --proxy 127.0.0.1:1080 --proxy-type socks5 --proxy-auth user:pass example.com 443  SOCKS5 proxy
```

Short clusters work: `-lvnp4444`, `-zv host 80`. Flags can appear before or after positionals.

---

## Options

| Flag | Description |
|---|---|
| `-l` | Listen mode. |
| `-p <port>` | Local port. |
| `-u` | UDP mode. |
| `-U <path>` | Unix socket mode. |
| `-z` | Zero-I/O port scan. |
| `-w <sec>` | Timeout in seconds. |
| `-v` | Verbose output. |
| `-n` | Disable DNS resolution. |
| `-k` | Keep listener open after client disconnects. |
| `-s <src>` | Source address/interface. |
| `-4` | Force IPv4. |
| `-6` | Force IPv6. |
| `-N` | Shutdown write after stdin EOF. |
| `-q` | Listener quits after first client. |
| `-i <file>` | Input file. |
| `-o <file>` | Output file. |
| `-e <cmd>` | Execute command on connect. |
| `-c <cmd>` | Execute shell command on connect. |
| `-L <host:port>` | TCP port forwarder. |
| `-X <password>` | Encrypt traffic (AES-256-GCM). |
| `--encrypt <password>` | Alias for `-X`. |
| `--web` | Mask traffic as HTTP requests. |
| `--http` | Alias for `--web`. |
| `--ssl` | Enable TLS/SSL. |
| `--ssl-cert <file>` | SSL certificate file (PEM). |
| `--ssl-key <file>` | SSL private key file (PEM). |
| `--ssl-ca <file>` | SSL CA certificate file (PEM). |
| `--ssl-verify` | Verify peer certificate (client, default true). |
| `--ssl-servername <name>` | SNI server name (client). |
| `--ssl-ciphers <list>` | Cipher suite list (comma-separated). |
| `--ssl-alpn <protos>` | ALPN protocols (comma-separated). |
| `--proxy <host:port>` | Proxy address. |
| `--proxy-type <type>` | Proxy type: http, socks4, socks5 (default: http). |
| `--proxy-auth <user:pass>` | Proxy authentication. |
| `--broker` | Chat relay between clients. |
| `--chat` | Alias for `--broker`. |
| `--tty` | Auto-stabilize incoming shell. |
| `--pty` | Allocate PTY on the listener side. |
| `--no-pty` | Disable default PTY. |
| `--shell <path>` | Explicit shell for PTY. |
| `--json` | JSON scan output. |
| `--open-only` | Print only open ports. |
| `--min-rate <n>` | Minimum scan rate. |
| `--max-rate <n>` | Maximum scan rate. |
| `--up` | Update from GitHub repository. |
| `--help` | Show help. |
| `--version` | Show version. |

---

## Modes

### Client

```sh
e.cat 127.0.0.1 4444
e.cat -n 127.0.0.1 4444
e.cat -4 127.0.0.1 4444
e.cat -6 ::1 4444
e.cat -w 5 127.0.0.1 4444
e.cat -i input.txt 127.0.0.1 4444
e.cat -o output.txt 127.0.0.1 4444
```

### Listener

```sh
e.cat -lvnp 4444
e.cat -lvnp 4444 -k
e.cat -lvnp 4444 -q
e.cat -lvnp 4444 --no-pty
e.cat -lvnp 4444 --shell /bin/bash
e.cat -lvnp 4444 -v
```

### UDP

```sh
e.cat -u -lvnp 5353
e.cat -u 127.0.0.1 5353
```

### Unix socket

```sh
e.cat -U /tmp/ecat.sock -l
e.cat -U /tmp/ecat.sock
```

---

## PTY

PTY is enabled by default on the listener side. It makes remote shells behave like real terminals. Disable it with `--no-pty`.

```sh
e.cat -lvnp 4444
e.cat -lvnp 4444 --no-pty
e.cat -lvnp 4444 --shell /bin/fish
```

Fallback order:

```text
script -> python3 -> python -> ruby -> perl -> expect -> shell
```

If no PTY helper exists, e.cat still starts the selected shell without a PTY.

---

## Interactive mode

While attached to a session, press `Ctrl+O` to open the e.cat interactive terminal. It provides `inject`, `upload` and `download`, plus `help` and `exit`. Press `exit` or `Enter` on an empty line to return to the session. Press `Ctrl+]` to detach on the client side; the remote session keeps running.

- `upload <local> [remote]` — send a local file to the remote side (default remote path `/tmp/<name>`).
- `download <remote> [local]` — fetch a remote file to your local machine (default local name = remote basename).
- `inject` — send the local e.cat binary to the remote side, assembled in RAM at `/dev/shm/.e.cat`.

All three show a live progress indicator (percent for `upload`/`inject`, bytes received for `download`). Transfers run over the existing session using base64 with start/end markers, so they also work through `-X` encryption and `--web` masking. The protocol uses heredoc (`cat > file.b64 << 'ECAT_EOF'`) for shell portability — works in bash, fish, zsh, sh, dash, etc.

```text
e.cat> help
commands: inject | upload <local> [remote] | download <remote> [local] | exit
e.cat> inject
e.cat> upload file.bin /tmp/file.bin
e.cat> download /etc/passwd ./passwd
```

`inject` sends the local e.cat binary to the remote side as base64 and assembles it in RAM under `/dev/shm` (tmpfs, no disk write), so e.cat is available on both ends for `upload`/`download`. Empty files transfer correctly (progress shows 0%).

---

## Encryption

`-X <password>` (alias `--encrypt`) encrypts the whole stream with AES-256-GCM. Both sides must use the same password. The key is derived from the password with SHA-256. Each chunk is an independent authenticated record, so tampering is detected and wrong passwords yield no plaintext.

```sh
e.cat -X hunter2 -lvnp 4444
e.cat -X hunter2 127.0.0.1 4444
```

---

## Web masking

`--web` (alias `--http`) wraps the stream in HTTP-looking requests so it blends with normal web traffic. Combine it with `-X` to both encrypt and disguise. Both sides must pass the same flags.

```sh
e.cat --web -X hunter2 -lvnp 4444
e.cat --web -X hunter2 127.0.0.1 4444
```

`-X` and `--web` apply to TCP and Unix sockets. They are ignored over UDP.

---

## TLS/SSL

`--ssl` enables TLS/SSL encryption using Go's standard library `crypto/tls`. Supports mutual TLS, custom cipher suites, ALPN, SNI, and certificate verification control.

### Listener (server)

```sh
# With cert/key files
e.cat -l --ssl --ssl-cert cert.pem --ssl-key key.pem -p 4444

# With client cert verification (mTLS)
e.cat -l --ssl --ssl-cert cert.pem --ssl-key key.pem --ssl-ca ca.pem -p 4444
```

### Client

```sh
# Verify server cert (default)
e.cat --ssl 127.0.0.1 4444

# Skip verification (self-signed certs)
e.cat --ssl --ssl-verify=false 127.0.0.1 4444

# Custom CA
e.cat --ssl --ssl-ca ca.pem 127.0.0.1 4444

# SNI
e.cat --ssl --ssl-servername example.com 127.0.0.1 4444

# Client cert (mTLS)
e.cat --ssl --ssl-cert client.pem --ssl-key client.key 127.0.0.1 4444

# Custom ciphers and ALPN
e.cat --ssl --ssl-ciphers TLS_AES_256_GCM_SHA384,TLS_CHACHA20_POLY1305_SHA256 --ssl-alpn h2,http/1.1 127.0.0.1 4444
```

TLS works with `-X` encryption and `--web` masking (order on wire: web(crypt(tls(conn)))).

---

## Proxy support

e.cat supports HTTP CONNECT, SOCKS4, and SOCKS5 proxies with optional authentication.

```sh
# HTTP proxy
e.cat --proxy 127.0.0.1:8080 --proxy-type http example.com 443

# HTTP proxy with auth
e.cat --proxy 127.0.0.1:8080 --proxy-type http --proxy-auth user:pass example.com 443

# SOCKS4
e.cat --proxy 127.0.0.1:1080 --proxy-type socks4 example.com 443

# SOCKS5
e.cat --proxy 127.0.0.1:1080 --proxy-type socks5 example.com 443

# SOCKS5 with auth
e.cat --proxy 127.0.0.1:1080 --proxy-type socks5 --proxy-auth user:pass example.com 443
```

Proxy works with TLS (`--ssl`) and encryption (`-X`). UDP and Unix sockets are not supported through proxy.

---

## Port scan

```sh
e.cat -z 127.0.0.1 1-1000
e.cat -z 127.0.0.1 22,80,443
e.cat -z 127.0.0.1 1-65535 --open-only
e.cat -z 127.0.0.1 1-1000 --json
e.cat -z 127.0.0.1 1-1000 --min-rate 100 --max-rate 1000
e.cat -z -w 2 127.0.0.1 1-1000
```

Port lists accept ranges and comma separated values. JSON output is useful for scripts.

---

## Forwarder

```sh
e.cat -L 8080:127.0.0.1:80 -l -p 8080
```

The forwarder listens on the local port and forwards to the target.

---

## Chat relay

```sh
e.cat --broker -lvnp 4444
e.cat --chat -lvnp 4444
```

Connect multiple clients and messages are relayed between them.

---

## Exec

```sh
e.cat -e /bin/sh -lvnp 4444
e.cat -c "id; uname -a" -lvnp 4444
e.cat -c "cat /etc/os-release" -lvnp 4444
```

`-e` executes a binary. `-c` executes a shell command line.

---

## Exit codes

```text
0  success
1  runtime failure
2  usage error
```

Scripts can rely on non-zero exit codes.

---

## Recipes

| # | Goal | Command |
|---|---|---|
| 1 | Send a file | `e.cat -lvnp 4444 > file.bin` |
| 2 | Receive a file | `e.cat -i file.bin 127.0.0.1 4444` |
| 3 | Remote shell | `e.cat -lvnp 4444` |
| 4 | Remote shell client | `e.cat 127.0.0.1 4444` |
| 5 | UDP listener | `e.cat -u -lvnp 5353` |
| 6 | UDP client | `e.cat -u 127.0.0.1 5353` |
| 7 | Unix listener | `e.cat -U /tmp/ecat.sock -l` |
| 8 | Unix client | `e.cat -U /tmp/ecat.sock` |
| 9 | Scan localhost | `e.cat -z 127.0.0.1 1-1000` |
| 10 | JSON scan | `e.cat -z 127.0.0.1 1-1000 --json` |
| 11 | Forward HTTP | `e.cat -L 8080:127.0.0.1:80 -l -p 8080` |
| 12 | Chat relay | `e.cat --broker -lvnp 4444` |
| 13 | Encrypted shell | `e.cat -X pass -lvnp 4444` |
| 14 | Masked + encrypted | `e.cat --web -X pass -lvnp 4444` |
| 15 | TLS shell | `e.cat --ssl --ssl-cert c.pem --ssl-key k.pem -lvnp 4444` |
| 16 | TLS client (no verify) | `e.cat --ssl --ssl-verify=false 127.0.0.1 4444` |
| 17 | Via HTTP proxy | `e.cat --proxy 127.0.0.1:8080 --proxy-type http example.com 443` |
| 18 | Via SOCKS5 | `e.cat --proxy 127.0.0.1:1080 --proxy-type socks5 example.com 443` |

---

## Update

```sh
e.cat --up
```

`--up` checks the latest commit, compares it with the commit embedded in the current binary, downloads the latest source, builds a new binary and replaces the running executable (and the system `e.cat` in `/usr/local/bin`, `~/.local/bin` and `PATH` when present).

---

## Security

e.cat is a power tool. It can expose shells and transfer files. Use it only on networks and hosts you own or are authorized to test.

- Prefer `--no-pty` when a shell is not required.
- Bind to `127.0.0.1` instead of `0.0.0.0` when possible.
- Use firewall rules.
- Do not expose e.cat to the public internet without authentication.
- Scan only authorized targets.
- Use TLS (`--ssl`) or encryption (`-X`) for sensitive traffic.

---

## License

MIT — see [LICENSE](LICENSE).

---
