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

## License

MIT — see [LICENSE](LICENSE).

1. `e.cat 127.0.0.1 22`
2. `e.cat -n 127.0.0.1 22`
3. `e.cat -4 127.0.0.1 22`
4. `e.cat -6 127.0.0.1 22`
5. `e.cat -v 127.0.0.1 22`
6. `e.cat 127.0.0.1 80`
7. `e.cat -n 127.0.0.1 80`
8. `e.cat -4 127.0.0.1 80`
9. `e.cat -6 127.0.0.1 80`
10. `e.cat -v 127.0.0.1 80`
11. `e.cat 127.0.0.1 443`
12. `e.cat -n 127.0.0.1 443`
13. `e.cat -4 127.0.0.1 443`
14. `e.cat -6 127.0.0.1 443`
15. `e.cat -v 127.0.0.1 443`
16. `e.cat 127.0.0.1 4444`
17. `e.cat -n 127.0.0.1 4444`
18. `e.cat -4 127.0.0.1 4444`
19. `e.cat -6 127.0.0.1 4444`
20. `e.cat -v 127.0.0.1 4444`
21. `e.cat 127.0.0.1 5353`
22. `e.cat -n 127.0.0.1 5353`
23. `e.cat -4 127.0.0.1 5353`
24. `e.cat -6 127.0.0.1 5353`
25. `e.cat -v 127.0.0.1 5353`
26. `e.cat 127.0.0.1 8080`
27. `e.cat -n 127.0.0.1 8080`
28. `e.cat -4 127.0.0.1 8080`
29. `e.cat -6 127.0.0.1 8080`
30. `e.cat -v 127.0.0.1 8080`
31. `e.cat 127.0.0.1 9000`
32. `e.cat -n 127.0.0.1 9000`
33. `e.cat -4 127.0.0.1 9000`
34. `e.cat -6 127.0.0.1 9000`
35. `e.cat -v 127.0.0.1 9000`
36. `e.cat 127.0.0.1 1337`
37. `e.cat -n 127.0.0.1 1337`
38. `e.cat -4 127.0.0.1 1337`
39. `e.cat -6 127.0.0.1 1337`
40. `e.cat -v 127.0.0.1 1337`
41. `e.cat 127.0.0.1 31337`
42. `e.cat -n 127.0.0.1 31337`
43. `e.cat -4 127.0.0.1 31337`
44. `e.cat -6 127.0.0.1 31337`
45. `e.cat -v 127.0.0.1 31337`
46. `e.cat 127.0.0.1 65535`
47. `e.cat -n 127.0.0.1 65535`
48. `e.cat -4 127.0.0.1 65535`
49. `e.cat -6 127.0.0.1 65535`
50. `e.cat -v 127.0.0.1 65535`
51. `e.cat localhost 22`
52. `e.cat -n localhost 22`
53. `e.cat -4 localhost 22`
54. `e.cat -6 localhost 22`
55. `e.cat -v localhost 22`
56. `e.cat localhost 80`
57. `e.cat -n localhost 80`
58. `e.cat -4 localhost 80`
59. `e.cat -6 localhost 80`
60. `e.cat -v localhost 80`
61. `e.cat localhost 443`
62. `e.cat -n localhost 443`
63. `e.cat -4 localhost 443`
64. `e.cat -6 localhost 443`
65. `e.cat -v localhost 443`
66. `e.cat localhost 4444`
67. `e.cat -n localhost 4444`
68. `e.cat -4 localhost 4444`
69. `e.cat -6 localhost 4444`
70. `e.cat -v localhost 4444`
71. `e.cat localhost 5353`
72. `e.cat -n localhost 5353`
73. `e.cat -4 localhost 5353`
74. `e.cat -6 localhost 5353`
75. `e.cat -v localhost 5353`
76. `e.cat localhost 8080`
77. `e.cat -n localhost 8080`
78. `e.cat -4 localhost 8080`
79. `e.cat -6 localhost 8080`
80. `e.cat -v localhost 8080`
81. `e.cat localhost 9000`
82. `e.cat -n localhost 9000`
83. `e.cat -4 localhost 9000`
84. `e.cat -6 localhost 9000`
85. `e.cat -v localhost 9000`
86. `e.cat localhost 1337`
87. `e.cat -n localhost 1337`
88. `e.cat -4 localhost 1337`
89. `e.cat -6 localhost 1337`
90. `e.cat -v localhost 1337`
91. `e.cat localhost 31337`
92. `e.cat -n localhost 31337`
93. `e.cat -4 localhost 31337`
94. `e.cat -6 localhost 31337`
95. `e.cat -v localhost 31337`
96. `e.cat localhost 65535`
97. `e.cat -n localhost 65535`
98. `e.cat -4 localhost 65535`
99. `e.cat -6 localhost 65535`
100. `e.cat -v localhost 65535`
101. `e.cat 192.168.1.1 22`
102. `e.cat -n 192.168.1.1 22`
103. `e.cat -4 192.168.1.1 22`
104. `e.cat -6 192.168.1.1 22`
105. `e.cat -v 192.168.1.1 22`
106. `e.cat 192.168.1.1 80`
107. `e.cat -n 192.168.1.1 80`
108. `e.cat -4 192.168.1.1 80`
109. `e.cat -6 192.168.1.1 80`
110. `e.cat -v 192.168.1.1 80`
111. `e.cat 192.168.1.1 443`
112. `e.cat -n 192.168.1.1 443`
113. `e.cat -4 192.168.1.1 443`
114. `e.cat -6 192.168.1.1 443`
115. `e.cat -v 192.168.1.1 443`
116. `e.cat 192.168.1.1 4444`
117. `e.cat -n 192.168.1.1 4444`
118. `e.cat -4 192.168.1.1 4444`
119. `e.cat -6 192.168.1.1 4444`
120. `e.cat -v 192.168.1.1 4444`
121. `e.cat 192.168.1.1 5353`
122. `e.cat -n 192.168.1.1 5353`
123. `e.cat -4 192.168.1.1 5353`
124. `e.cat -6 192.168.1.1 5353`
125. `e.cat -v 192.168.1.1 5353`
126. `e.cat 192.168.1.1 8080`
127. `e.cat -n 192.168.1.1 8080`
128. `e.cat -4 192.168.1.1 8080`
129. `e.cat -6 192.168.1.1 8080`
130. `e.cat -v 192.168.1.1 8080`
131. `e.cat 192.168.1.1 9000`
132. `e.cat -n 192.168.1.1 9000`
133. `e.cat -4 192.168.1.1 9000`
134. `e.cat -6 192.168.1.1 9000`
135. `e.cat -v 192.168.1.1 9000`
136. `e.cat 192.168.1.1 1337`
137. `e.cat -n 192.168.1.1 1337`
138. `e.cat -4 192.168.1.1 1337`
139. `e.cat -6 192.168.1.1 1337`
140. `e.cat -v 192.168.1.1 1337`
141. `e.cat 192.168.1.1 31337`
142. `e.cat -n 192.168.1.1 31337`
143. `e.cat -4 192.168.1.1 31337`
144. `e.cat -6 192.168.1.1 31337`
145. `e.cat -v 192.168.1.1 31337`
146. `e.cat 192.168.1.1 65535`
147. `e.cat -n 192.168.1.1 65535`
148. `e.cat -4 192.168.1.1 65535`
149. `e.cat -6 192.168.1.1 65535`
150. `e.cat -v 192.168.1.1 65535`
151. `e.cat 10.0.0.1 22`
152. `e.cat -n 10.0.0.1 22`
153. `e.cat -4 10.0.0.1 22`
154. `e.cat -6 10.0.0.1 22`
155. `e.cat -v 10.0.0.1 22`
156. `e.cat 10.0.0.1 80`
157. `e.cat -n 10.0.0.1 80`
158. `e.cat -4 10.0.0.1 80`
159. `e.cat -6 10.0.0.1 80`
160. `e.cat -v 10.0.0.1 80`
161. `e.cat 10.0.0.1 443`
162. `e.cat -n 10.0.0.1 443`
163. `e.cat -4 10.0.0.1 443`
164. `e.cat -6 10.0.0.1 443`
165. `e.cat -v 10.0.0.1 443`
166. `e.cat 10.0.0.1 4444`
167. `e.cat -n 10.0.0.1 4444`
168. `e.cat -4 10.0.0.1 4444`
169. `e.cat -6 10.0.0.1 4444`
170. `e.cat -v 10.0.0.1 4444`
171. `e.cat 10.0.0.1 5353`
172. `e.cat -n 10.0.0.1 5353`
173. `e.cat -4 10.0.0.1 5353`
174. `e.cat -6 10.0.0.1 5353`
175. `e.cat -v 10.0.0.1 5353`
176. `e.cat 10.0.0.1 8080`
177. `e.cat -n 10.0.0.1 8080`
178. `e.cat -4 10.0.0.1 8080`
179. `e.cat -6 10.0.0.1 8080`
180. `e.cat -v 10.0.0.1 8080`
181. `e.cat 10.0.0.1 9000`
182. `e.cat -n 10.0.0.1 9000`
183. `e.cat -4 10.0.0.1 9000`
184. `e.cat -6 10.0.0.1 9000`
185. `e.cat -v 10.0.0.1 9000`
186. `e.cat 10.0.0.1 1337`
187. `e.cat -n 10.0.0.1 1337`
188. `e.cat -4 10.0.0.1 1337`
189. `e.cat -6 10.0.0.1 1337`
190. `e.cat -v 10.0.0.1 1337`
191. `e.cat 10.0.0.1 31337`
192. `e.cat -n 10.0.0.1 31337`
193. `e.cat -4 10.0.0.1 31337`
194. `e.cat -6 10.0.0.1 31337`
195. `e.cat -v 10.0.0.1 31337`
196. `e.cat 10.0.0.1 65535`
197. `e.cat -n 10.0.0.1 65535`
198. `e.cat -4 10.0.0.1 65535`
199. `e.cat -6 10.0.0.1 65535`
200. `e.cat -v 10.0.0.1 65535`
201. `e.cat 172.16.0.1 22`
202. `e.cat -n 172.16.0.1 22`
203. `e.cat -4 172.16.0.1 22`
204. `e.cat -6 172.16.0.1 22`
205. `e.cat -v 172.16.0.1 22`
206. `e.cat 172.16.0.1 80`
207. `e.cat -n 172.16.0.1 80`
208. `e.cat -4 172.16.0.1 80`
209. `e.cat -6 172.16.0.1 80`
210. `e.cat -v 172.16.0.1 80`
211. `e.cat 172.16.0.1 443`
212. `e.cat -n 172.16.0.1 443`
213. `e.cat -4 172.16.0.1 443`
214. `e.cat -6 172.16.0.1 443`
215. `e.cat -v 172.16.0.1 443`
216. `e.cat 172.16.0.1 4444`
217. `e.cat -n 172.16.0.1 4444`
218. `e.cat -4 172.16.0.1 4444`
219. `e.cat -6 172.16.0.1 4444`
220. `e.cat -v 172.16.0.1 4444`
221. `e.cat 172.16.0.1 5353`
222. `e.cat -n 172.16.0.1 5353`
223. `e.cat -4 172.16.0.1 5353`
224. `e.cat -6 172.16.0.1 5353`
225. `e.cat -v 172.16.0.1 5353`
226. `e.cat 172.16.0.1 8080`
227. `e.cat -n 172.16.0.1 8080`
228. `e.cat -4 172.16.0.1 8080`
229. `e.cat -6 172.16.0.1 8080`
230. `e.cat -v 172.16.0.1 8080`
231. `e.cat 172.16.0.1 9000`
232. `e.cat -n 172.16.0.1 9000`
233. `e.cat -4 172.16.0.1 9000`
234. `e.cat -6 172.16.0.1 9000`
235. `e.cat -v 172.16.0.1 9000`
236. `e.cat 172.16.0.1 1337`
237. `e.cat -n 172.16.0.1 1337`
238. `e.cat -4 172.16.0.1 1337`
239. `e.cat -6 172.16.0.1 1337`
240. `e.cat -v 172.16.0.1 1337`
241. `e.cat 172.16.0.1 31337`
242. `e.cat -n 172.16.0.1 31337`
243. `e.cat -4 172.16.0.1 31337`
244. `e.cat -6 172.16.0.1 31337`
245. `e.cat -v 172.16.0.1 31337`
246. `e.cat 172.16.0.1 65535`
247. `e.cat -n 172.16.0.1 65535`
248. `e.cat -4 172.16.0.1 65535`
249. `e.cat -6 172.16.0.1 65535`
250. `e.cat -v 172.16.0.1 65535`
251. `e.cat ::1 22`
252. `e.cat -n ::1 22`
253. `e.cat -4 ::1 22`
254. `e.cat -6 ::1 22`
255. `e.cat -v ::1 22`
256. `e.cat ::1 80`
257. `e.cat -n ::1 80`
258. `e.cat -4 ::1 80`
259. `e.cat -6 ::1 80`
260. `e.cat -v ::1 80`
261. `e.cat ::1 443`
262. `e.cat -n ::1 443`
263. `e.cat -4 ::1 443`
264. `e.cat -6 ::1 443`
265. `e.cat -v ::1 443`
266. `e.cat ::1 4444`
267. `e.cat -n ::1 4444`
268. `e.cat -4 ::1 4444`
269. `e.cat -6 ::1 4444`
270. `e.cat -v ::1 4444`
271. `e.cat ::1 5353`
272. `e.cat -n ::1 5353`
273. `e.cat -4 ::1 5353`
274. `e.cat -6 ::1 5353`
275. `e.cat -v ::1 5353`
276. `e.cat ::1 8080`
277. `e.cat -n ::1 8080`
278. `e.cat -4 ::1 8080`
279. `e.cat -6 ::1 8080`
280. `e.cat -v ::1 8080`
281. `e.cat ::1 9000`
282. `e.cat -n ::1 9000`
283. `e.cat -4 ::1 9000`
284. `e.cat -6 ::1 9000`
285. `e.cat -v ::1 9000`
286. `e.cat ::1 1337`
287. `e.cat -n ::1 1337`
288. `e.cat -4 ::1 1337`
289. `e.cat -6 ::1 1337`
290. `e.cat -v ::1 1337`
291. `e.cat ::1 31337`
292. `e.cat -n ::1 31337`
293. `e.cat -4 ::1 31337`
294. `e.cat -6 ::1 31337`
295. `e.cat -v ::1 31337`
296. `e.cat ::1 65535`
297. `e.cat -n ::1 65535`
298. `e.cat -4 ::1 65535`
299. `e.cat -6 ::1 65535`
300. `e.cat -v ::1 65535`
301. `e.cat 0.0.0.0 22`
302. `e.cat -n 0.0.0.0 22`
303. `e.cat -4 0.0.0.0 22`
304. `e.cat -6 0.0.0.0 22`
305. `e.cat -v 0.0.0.0 22`
306. `e.cat 0.0.0.0 80`
307. `e.cat -n 0.0.0.0 80`
308. `e.cat -4 0.0.0.0 80`
309. `e.cat -6 0.0.0.0 80`
310. `e.cat -v 0.0.0.0 80`
311. `e.cat 0.0.0.0 443`
312. `e.cat -n 0.0.0.0 443`
313. `e.cat -4 0.0.0.0 443`
314. `e.cat -6 0.0.0.0 443`
315. `e.cat -v 0.0.0.0 443`
316. `e.cat 0.0.0.0 4444`
317. `e.cat -n 0.0.0.0 4444`
318. `e.cat -4 0.0.0.0 4444`
319. `e.cat -6 0.0.0.0 4444`
320. `e.cat -v 0.0.0.0 4444`
321. `e.cat 0.0.0.0 5353`
322. `e.cat -n 0.0.0.0 5353`
323. `e.cat -4 0.0.0.0 5353`
324. `e.cat -6 0.0.0.0 5353`
325. `e.cat -v 0.0.0.0 5353`
326. `e.cat 0.0.0.0 8080`
327. `e.cat -n 0.0.0.0 8080`
328. `e.cat -4 0.0.0.0 8080`
329. `e.cat -6 0.0.0.0 8080`
330. `e.cat -v 0.0.0.0 8080`
331. `e.cat 0.0.0.0 9000`
332. `e.cat -n 0.0.0.0 9000`
333. `e.cat -4 0.0.0.0 9000`
334. `e.cat -6 0.0.0.0 9000`
335. `e.cat -v 0.0.0.0 9000`
336. `e.cat 0.0.0.0 1337`
337. `e.cat -n 0.0.0.0 1337`
338. `e.cat -4 0.0.0.0 1337`
339. `e.cat -6 0.0.0.0 1337`
340. `e.cat -v 0.0.0.0 1337`
341. `e.cat 0.0.0.0 31337`
342. `e.cat -n 0.0.0.0 31337`
343. `e.cat -4 0.0.0.0 31337`
344. `e.cat -6 0.0.0.0 31337`
345. `e.cat -v 0.0.0.0 31337`
346. `e.cat 0.0.0.0 65535`
347. `e.cat -n 0.0.0.0 65535`
348. `e.cat -4 0.0.0.0 65535`
349. `e.cat -6 0.0.0.0 65535`
350. `e.cat -v 0.0.0.0 65535`
351. `e.cat host.local 22`
352. `e.cat -n host.local 22`
353. `e.cat -4 host.local 22`
354. `e.cat -6 host.local 22`
355. `e.cat -v host.local 22`
356. `e.cat host.local 80`
357. `e.cat -n host.local 80`
358. `e.cat -4 host.local 80`
359. `e.cat -6 host.local 80`
360. `e.cat -v host.local 80`
361. `e.cat host.local 443`
362. `e.cat -n host.local 443`
363. `e.cat -4 host.local 443`
364. `e.cat -6 host.local 443`
365. `e.cat -v host.local 443`
366. `e.cat host.local 4444`
367. `e.cat -n host.local 4444`
368. `e.cat -4 host.local 4444`
369. `e.cat -6 host.local 4444`
370. `e.cat -v host.local 4444`
371. `e.cat host.local 5353`
372. `e.cat -n host.local 5353`
373. `e.cat -4 host.local 5353`
374. `e.cat -6 host.local 5353`
375. `e.cat -v host.local 5353`
376. `e.cat host.local 8080`
377. `e.cat -n host.local 8080`
378. `e.cat -4 host.local 8080`
379. `e.cat -6 host.local 8080`
380. `e.cat -v host.local 8080`
381. `e.cat host.local 9000`
382. `e.cat -n host.local 9000`
383. `e.cat -4 host.local 9000`
384. `e.cat -6 host.local 9000`
385. `e.cat -v host.local 9000`
386. `e.cat host.local 1337`
387. `e.cat -n host.local 1337`
388. `e.cat -4 host.local 1337`
389. `e.cat -6 host.local 1337`
390. `e.cat -v host.local 1337`
391. `e.cat host.local 31337`
392. `e.cat -n host.local 31337`
393. `e.cat -4 host.local 31337`
394. `e.cat -6 host.local 31337`
395. `e.cat -v host.local 31337`
396. `e.cat host.local 65535`
397. `e.cat -n host.local 65535`
398. `e.cat -4 host.local 65535`
399. `e.cat -6 host.local 65535`
400. `e.cat -v host.local 65535`
401. `e.cat example.com 22`
402. `e.cat -n example.com 22`
403. `e.cat -4 example.com 22`
404. `e.cat -6 example.com 22`
405. `e.cat -v example.com 22`
406. `e.cat example.com 80`
407. `e.cat -n example.com 80`
408. `e.cat -4 example.com 80`
409. `e.cat -6 example.com 80`
410. `e.cat -v example.com 80`
411. `e.cat example.com 443`
412. `e.cat -n example.com 443`
413. `e.cat -4 example.com 443`
414. `e.cat -6 example.com 443`
415. `e.cat -v example.com 443`
416. `e.cat example.com 4444`
417. `e.cat -n example.com 4444`
418. `e.cat -4 example.com 4444`
419. `e.cat -6 example.com 4444`
420. `e.cat -v example.com 4444`
421. `e.cat example.com 5353`
422. `e.cat -n example.com 5353`
423. `e.cat -4 example.com 5353`
424. `e.cat -6 example.com 5353`
425. `e.cat -v example.com 5353`
426. `e.cat example.com 8080`
427. `e.cat -n example.com 8080`
428. `e.cat -4 example.com 8080`
429. `e.cat -6 example.com 8080`
430. `e.cat -v example.com 8080`
431. `e.cat example.com 9000`
432. `e.cat -n example.com 9000`
433. `e.cat -4 example.com 9000`
434. `e.cat -6 example.com 9000`
435. `e.cat -v example.com 9000`
436. `e.cat example.com 1337`
437. `e.cat -n example.com 1337`
438. `e.cat -4 example.com 1337`
439. `e.cat -6 example.com 1337`
440. `e.cat -v example.com 1337`
441. `e.cat example.com 31337`
442. `e.cat -n example.com 31337`
443. `e.cat -4 example.com 31337`
444. `e.cat -6 example.com 31337`
445. `e.cat -v example.com 31337`

