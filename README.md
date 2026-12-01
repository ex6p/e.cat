<div align="center">

# e.cat

### Native netcat/ncat alternative in one Go binary.

<p>

https://github.com/user-attachments/assets/b5728c43-e554-4422-a91e-82597f9c5135


  <a href="https://go.dev"><img src="https://img.shields.io/badge/Go-1.21%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go"></a>
  <a href="https://www.kernel.org"><img src="https://img.shields.io/badge/Linux-PTY-2f9e44?style=for-the-badge&logo=linux&logoColor=white" alt="Linux"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/MIT-a7c080?style=for-the-badge" alt="MIT"></a>
  <a href="https://github.com/ex6p/e.cat"><img src="https://img.shields.io/badge/binary-1%20file-db7f3f?style=for-the-badge" alt="Binary"></a>
</p>

<p>
  <a href="#quick-start"><img src="https://img.shields.io/badge/Quick%20start-Install-2f9e44?style=for-the-badge" alt="Quick start"></a>
  <a href="#usage"><img src="https://img.shields.io/badge/Usage-Examples-00ADD8?style=for-the-badge" alt="Usage"></a>
  <a href="#features"><img src="https://img.shields.io/badge/Features-Overview-a7c080?style=for-the-badge" alt="Features"></a>
</p>

<br>



https://github.com/user-attachments/assets/8813e933-d30a-4a2d-a8df-0b12cd9e5ad9


<br>

**PTY by default. Listener keeps the port open. Multiple clients.**

</div>

---

## Quick start

```sh
make
sudo ./install.sh
e.cat --version
```

---

## Usage

```sh
e.cat <host> <port>                 # TCP client
e.cat -lvnp 4444                    # listener + default PTY
e.cat -lvnp 4444 --shell /bin/fish  # choose shell
e.cat -u -lvnp 5353                 # UDP listener
e.cat -U /tmp/sock -l               # unix socket
e.cat -z 10.0.0.1 1-1000            # port scan
e.cat -z 10.0.0.1 22,80,443 --json  # JSON scan
e.cat -e /bin/sh -lvnp 4444         # exec on connect
e.cat -c 'id; uname -a' -lvnp 4444  # shell command
e.cat -L 8080:127.0.0.1:80 -l -p 8080
e.cat --broker -lvnp 4444           # chat relay
```

Short clusters: `-lvnp4444`, `-zv host 80`.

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
| `-4` / `-6` | Force IPv4 / IPv6. |
| `-N` | Shutdown write after stdin EOF. |
| `-q` | Listener quits after first client. |
| `-i <file>` | Input file (stdin replacement). |
| `-o <file>` | Output file (stdout replacement). |
| `-e <cmd>` | Execute command on connect. |
| `-c <cmd>` | Execute shell command on connect. |
| `-L <host:port>` | TCP/UDP port forwarder. |
| `--broker` / `--chat` | Chat relay between clients. |
| `--tty` | Auto-stabilize incoming shell. |
| `--pty` | Allocate PTY on listener side (default). |
| `--no-pty` | Disable default PTY. |
| `--shell <path>` | Explicit shell for PTY. |
| `--json` | JSON scan output. |
| `--open-only` | Print only open ports. |
| `--min-rate <n>` | Minimum scan rate. |
| `--max-rate <n>` | Maximum scan rate. |
| `--help` | Show help. |
| `--version` | Show version. |

Short clusters work: `-lvnp4444`, `-zv host 80`. Flags can appear before or after positionals.

---

## Features

| Feature | Description |
|---|---|
| **PTY by default** | Full pseudo-terminal on the listener side, like SSH. |
| **Multi-accept** | Port stays open, multiple clients can connect. |
| **UDP / Unix** | `-u` and `-U` modes. |
| **Port scan** | `-z` with ranges, lists, JSON, rate limit. |
| **Forwarder** | `-L` TCP/UDP port forwarding. |
| **Chat relay** | `--broker` relays data between clients. |
| **Exec** | `-e` / `-c` run commands on connect. |
| **PTY fallback** | `script` → `python3` → `python` → `ruby` → `perl` → `expect` → shell. |
| **IPv6** | `-4` / `-6`. |
| **Exit codes** | Proper non-zero on failure. |

---

## Install

```sh
sudo ./install.sh
```

Manual:

```sh
go build -trimpath -ldflags="-s -w" -o e.cat .
sudo install -Dm755 e.cat /usr/local/bin/e.cat
```

---

## License

MIT — see [LICENSE](LICENSE).
