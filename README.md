<div align="center">

# e.cat

### Native netcat/ncat alternative in one Go binary.

<p>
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

https://github.com/user-attachments/assets/02680ab0-4e8f-466a-9131-37a91b52ffce


<br>

**PTY by default. Listener keeps the port open. Multiple clients.**

</div>

---

## Contents

1. [Quick start](#quick-start)
2. [What is e.cat](#what-is-e.cat)
3. [Why e.cat](#why-e.cat)
4. [Features](#features)
5. [Install](#install)
6. [Build](#build)
7. [Usage](#usage)
8. [Options](#options)
9. [Modes](#modes)
10. [PTY](#pty)
11. [Port scan](#port-scan)
12. [Forwarder](#forwarder)
13. [Chat relay](#chat-relay)
14. [Exec](#exec)
15. [UDP](#udp)
16. [Unix socket](#unix-socket)
17. [Exit codes](#exit-codes)
18. [Examples](#examples)
19. [Recipes](#recipes)
20. [Troubleshooting](#troubleshooting)
21. [Security](#security)
22. [License](#license)

---

## Quick start

```sh
curl -fsSL https://raw.githubusercontent.com/ex6p/e.cat/main/install.sh -o install.sh
wget -q https://raw.githubusercontent.com/ex6p/e.cat/main/install.sh
chmod +x install.sh
./install.sh
e.cat --version
```

The installer detects the OS, checks Go 1.21+, installs Go when needed, builds the binary and installs it into `/usr/local/bin` or `~/.local/bin`.

---

## What is e.cat

e.cat is a single-file Go replacement for netcat, ncat, socat and simple TCP/UDP relays. It keeps the listener open, accepts multiple clients, allocates a PTY by default and can scan ports, forward traffic, relay chat and execute commands on connect.

It is designed for Linux, CTF, local labs, embedded devices and quick remote access. The binary has no runtime dependencies and uses only the Go standard library.


```text
e.cat < client mode
e.cat -l < listener mode
e.cat -z < port scan>
e.cat -L < forwarder>
e.cat --broker < chat relay>
```

---

## Why e.cat

- One binary, no runtime dependencies.
- PTY works by default, so `vim`, `top`, `less` and `ssh` style shells behave correctly.
- Listener stays open for multiple clients.
- Short flags and clusters: `-lvnp4444`.
- Flags can appear before or after positionals.
- UDP, Unix socket, IPv4 and IPv6.
- JSON scan output and open-only mode.
- Proper exit codes for scripts.
- No telemetry, no config file, no daemon.

---

## Features

| Feature | Description |
|---|---|
| **PTY by default** | Full pseudo-terminal on the listener side, like SSH. |
| **Multi-accept** | Port stays open, multiple clients can connect. |
| **UDP / Unix** | -u and -U modes. |
| **Port scan** | -z with ranges, lists, JSON and rate limits. |
| **Forwarder** | -L TCP/UDP port forwarding. |
| **Chat relay** | --broker relays data between clients. |
| **Exec** | -e / -c run commands on connect. |
| **PTY fallback** | script, python3, python, ruby, perl, expect, shell. |
| **IPv6** | -4 / -6. |
| **Exit codes** | Proper non-zero on failure. |
| **Redirects** | < file and > file are translated to -i / -o. |
| **No DNS** | -n disables reverse DNS. |
| **Keep open** | -k keeps the listener after a client disconnects. |
| **Quit after one** | -q exits after the first client. |
| **Source address** | -s binds a source address or interface. |
| **Timeout** | -w sets a timeout in seconds. |

---

## Install

### Automatic

```sh
./install.sh
```

The script performs these steps:

1. Detect OS and CPU architecture.
2. Detect package manager: apt, dnf, pacman, zypper, apk, xbps, emerge or brew.
3. Check `go version` and require Go 1.21 or newer.
4. Install Go from the distribution repository when possible.
5. Use AUR helper `yay` on Arch when available.
6. Fall back to the official Go archive in `~/.local/go` without root.
7. Build with `make` and trimmed flags.
8. Install to `/usr/local/bin` when writable, otherwise `~/.local/bin`.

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

### Build requirements

- Go 1.21 or newer.
- GNU make or BSD make.
- A POSIX shell.

---

## Build

```sh
make build
make clean
make install
```

The build command is:

```sh
go build -trimpath -ldflags="-s -w" -o e.cat .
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
| `-L <host:port>` | TCP/UDP port forwarder. |
| `-X <password>` | Encrypt traffic with a password (AES-256-GCM). |
| `--encrypt <password>` | Alias for `-X`. |
| `--web` | Mask traffic as HTTP requests. |
| `--http` | Alias for `--web`. |
| `--broker` | Chat relay between clients. |
| `--chat` | Alias for --broker. |
| `--tty` | Auto-stabilize incoming shell. |
| `--pty` | Allocate PTY on listener side. |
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

PTY is enabled by default on the listener side. It makes remote shells behave like a real terminal. Disable it with `--no-pty`.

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

### Interactive mode

While attached to a session, press `Ctrl+[` to open the e.cat interactive terminal. It provides `inject`, `upload` and `download`, plus `help` and `exit`. Press `exit` or `Enter` on an empty line to return to the session. Press `Ctrl+C` to detach on the client side; the remote session keeps running.

- `upload <local> [remote]` sends a local file to the remote side (default remote path `/tmp/<name>`).
- `download <remote> [local]` fetches a remote file to your local machine (default local name = remote basename).

Both show a live progress indicator (percent for `upload`, bytes received for `download`).
- `inject` sends the local e.cat binary to the remote side as base64 and assembles it in RAM under `/dev/shm` (tmpfs, no disk write), so e.cat is available on both ends for `upload`/`download`.

Transfers run over the existing session using base64 with start/end markers, so they work through `-X` encryption and `--web` masking too.

```text
e.cat> help
commands: inject | upload <local> [remote] | download <remote> [local] | exit
e.cat> inject
e.cat> upload file.bin /tmp/file.bin
e.cat> download /etc/passwd ./passwd
```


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
e.cat -L 5353:127.0.0.1:53 -u -l -p 5353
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

## Exit codes

```text
0  success
1  runtime failure
2  usage error
```

Scripts can rely on non-zero exit codes.


---

## Examples

1. `e.cat 127.0.0.1 4444`
2. `e.cat -n 127.0.0.1 4444`
3. `e.cat -4 127.0.0.1 4444`
4. `e.cat -6 ::1 4444`
5. `e.cat -w 5 127.0.0.1 4444`
6. `e.cat -i in.txt 127.0.0.1 4444`
7. `e.cat -o out.txt 127.0.0.1 4444`
8. `e.cat -lvnp 4444`
9. `e.cat -lvnp 4444 -k`
10. `e.cat -lvnp 4444 -q`
11. `e.cat -lvnp 4444 --no-pty`
12. `e.cat -lvnp 4444 --shell /bin/bash`
13. `e.cat -lvnp 4444 -v`
14. `e.cat -u -lvnp 5353`
15. `e.cat -u 127.0.0.1 5353`
16. `e.cat -U /tmp/ecat.sock -l`
17. `e.cat -U /tmp/ecat.sock`
18. `e.cat -z 127.0.0.1 1-1000`
19. `e.cat -z 127.0.0.1 22,80,443`
20. `e.cat -z 127.0.0.1 1-65535 --open-only`
21. `e.cat -z 127.0.0.1 1-1000 --json`
22. `e.cat -L 8080:127.0.0.1:80 -l -p 8080`
23. `e.cat -L 5353:127.0.0.1:53 -u -l -p 5353`
24. `e.cat --broker -lvnp 4444`
25. `e.cat --chat -lvnp 4444`
26. `e.cat -e /bin/sh -lvnp 4444`
27. `e.cat -c "id; uname -a" -lvnp 4444`

### Copy a file

```sh
e.cat -lvnp 4444 > file.bin
e.cat -i file.bin 127.0.0.1 4444
```

### Remote shell

```sh
e.cat -lvnp 4444
e.cat 127.0.0.1 4444
```

### Port forward

```sh
e.cat -L 8080:127.0.0.1:80 -l -p 8080
```

### Chat

```sh
e.cat --broker -lvnp 4444
e.cat 127.0.0.1 4444
```

---

## Recipes

1. **Quick file transfer**

```sh
e.cat -lvnp 4444 > file.bin
```

2. **Quick file receive**

```sh
e.cat -i file.bin 127.0.0.1 4444
```

3. **Remote shell**

```sh
e.cat -lvnp 4444
```

4. **Remote shell client**

```sh
e.cat 127.0.0.1 4444
```

5. **UDP listener**

```sh
e.cat -u -lvnp 5353
```

6. **UDP client**

```sh
e.cat -u 127.0.0.1 5353
```

7. **Unix listener**

```sh
e.cat -U /tmp/ecat.sock -l
```

8. **Unix client**

```sh
e.cat -U /tmp/ecat.sock
```

9. **Scan localhost**

```sh
e.cat -z 127.0.0.1 1-1000
```

10. **Scan JSON**

```sh
e.cat -z 127.0.0.1 1-1000 --json
```

11. **Forward HTTP**

```sh
e.cat -L 8080:127.0.0.1:80 -l -p 8080
```

12. **Chat relay**

```sh
e.cat --broker -lvnp 4444
```

13. **Exec shell**

```sh
e.cat -e /bin/sh -lvnp 4444
```

14. **Exec command**

```sh
e.cat -c "id" -lvnp 4444
```

---

## Troubleshooting

1. **Go not found**: Run ./install.sh. It installs Go from the package manager or ~/.local/go.
2. **Permission denied**: Install to ~/.local/bin or use sudo.
3. **Address already in use**: Choose another port with -p.
4. **No PTY**: Install script, python3, ruby, perl or expect.
5. **Shell exits immediately**: Use --shell /bin/bash or --no-pty.
6. **UDP no output**: Use -u on both sides.
7. **Unix socket path too long**: Use a short path under /tmp.
8. **Scan slow**: Increase --max-rate or reduce the port range.
9. **JSON parse error**: Use --json with -z only.
10. **IPv6 fails**: Use -6 and an IPv6 address.

---

## Security

e.cat is a power tool. It can expose shells and transfer files. Use it only on networks and hosts you own or are authorized to test.

- Prefer `--no-pty` when a shell is not required.
- Bind to `127.0.0.1` instead of `0.0.0.0` when possible.
- Use firewall rules.
- Do not expose e.cat to the public internet without authentication.
- Scan only authorized targets.

---

---

## Update

```sh
e.cat --up
```

`--up` checks the latest commit in the GitHub repository, compares it with the commit embedded in the current binary, downloads the latest source, builds a new binary and replaces the running executable and also updates the system `e.cat` in `/usr/local/bin`, `~/.local/bin` and `PATH` when present. Temporary source and build files are removed after the update.

Requirements:

- Go 1.21+ must be installed.
- The current user must have write access to the executable and system binary directories.

Example:

```text
$ e.cat --up
[ecat] current: e.cat 0.1.1 commit unknown
[ecat] update available: unknown -> 1234567
[ecat] downloading source
[ecat] building update
[ecat] updated to 1234567
```

---

## License

MIT — see [LICENSE](LICENSE).
