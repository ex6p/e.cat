package args

import (
	"strconv"
	"strings"
	"time"
)

var ValueFlags = map[byte]bool{'p': true, 'w': true, 'e': true, 'c': true, 'i': true, 'o': true, 'L': true, 'X': true}
var ValueLongFlags = map[string]bool{
	"--min-rate": true, "--max-rate": true, "--encrypt": true, "--shell": true,
	"--ssl-cert": true, "--ssl-key": true, "--ssl-ca": true, "--ssl-servername": true,
	"--ssl-ciphers": true, "--ssl-alpn": true,
	"--proxy": true, "--proxy-type": true, "--proxy-auth": true,
	"--rate-limit": true, "--allow": true, "--deny": true, "--log-connections": true,
	"--resolve": true, "--keepidle": true, "--metrics": true, "--record": true,
	"--replay": true, "--replay-speed": true, "--config": true, "--completion": true,
	"--socks5-auth": true, "--stats-interval": true,
}

func Duration(sec int) time.Duration {
	if sec <= 0 {
		return 0
	}
	return time.Duration(sec) * time.Second
}

// ExpandShortFlags expands clustered short flags: -lvnp4444 -> -l -v -n -p 4444
func ExpandShortFlags(args []string) []string {
	var out []string
	for _, a := range args {
		if len(a) > 2 && a[0] == '-' && a[1] != '-' {
			body := a[1:]
			if ValueFlags[body[0]] {
				out = append(out, "-"+string(body[0]), body[1:])
				continue
			}
			for i := 0; i < len(body); i++ {
				c := body[i]
				if ValueFlags[c] {
					if i+1 < len(body) {
						out = append(out, "-"+string(c), body[i+1:])
					} else {
						out = append(out, "-"+string(c))
					}
					break
				}
				out = append(out, "-"+string(c))
			}
			continue
		}
		out = append(out, a)
	}
	return out
}

// ReorderArgs moves every flag (with its value) in front of positional args.
func ReorderArgs(args []string) []string {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if len(a) > 1 && a[0] == '-' && a != "--" {
			flags = append(flags, a)
			if !strings.HasPrefix(a, "--") && len(a) == 2 && ValueFlags[a[1]] {
				if i+1 < len(args) {
					flags = append(flags, args[i+1])
					i++
				}
			} else if strings.HasPrefix(a, "--") && ValueLongFlags[a] {
				if i+1 < len(args) {
					flags = append(flags, args[i+1])
					i++
				}
			}
			continue
		}
		pos = append(pos, a)
	}
	return append(flags, pos...)
}

// ExtractRedirects turns `< file` / `> file` into -i/-o.
func ExtractRedirects(args []string) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "<" || a == ">" {
			if i+1 < len(args) {
				if a == "<" {
					out = append(out, "-i", args[i+1])
				} else {
					out = append(out, "-o", args[i+1])
				}
				i++
			}
			continue
		}
		out = append(out, a)
	}
	return out
}

func ParsePortSpec(s string) []int {
	var ports []int
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if strings.Contains(part, "-") {
			ab := strings.SplitN(part, "-", 2)
			lo, _ := strconv.Atoi(strings.TrimSpace(ab[0]))
			hi, _ := strconv.Atoi(strings.TrimSpace(ab[1]))
			for p := lo; p <= hi; p++ {
				ports = append(ports, p)
			}
			continue
		}
		if p, err := strconv.Atoi(part); err == nil {
			ports = append(ports, p)
		}
	}
	return ports
}

// ParseCmd splits a command string honouring quotes and backslash escapes.
func ParseCmd(s string) []string {
	var out []string
	var cur strings.Builder
	var quote rune
	esc := false
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	for _, r := range s {
		if esc {
			cur.WriteRune(r)
			esc = false
			continue
		}
		switch {
		case r == '\\' && quote != '\'':
			esc = true
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '\'' || r == '"':
			quote = r
		case r == ' ' || r == '\t':
			flush()
		default:
			cur.WriteRune(r)
		}
	}
	flush()
	return out
}

func AtoiSh(s string) int {
	n, _ := strconv.Atoi(strings.TrimPrefix(s, "sh"))
	return n
}

func Join(a []string, sep string) string {
	return strings.Join(a, sep)
}
