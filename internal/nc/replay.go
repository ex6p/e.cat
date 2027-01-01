package nc

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// Replay reads a --record file and writes received ('<') payloads to stdout,
// honouring inter-record timing scaled by speed (1 = realtime, 0 = as fast as possible).
func Replay(path string, speed float64) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var prev int64
	first := true
	for {
		var hdr [13]byte
		if _, err := io.ReadFull(f, hdr[:]); err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				return nil
			}
			return err
		}
		ts := int64(binary.BigEndian.Uint64(hdr[0:8]))
		dir := hdr[8]
		n := binary.BigEndian.Uint32(hdr[9:13])
		if n > 1<<26 {
			return fmt.Errorf("bad record length %d", n)
		}
		payload := make([]byte, n)
		if _, err := io.ReadFull(f, payload); err != nil {
			return err
		}
		if !first && speed > 0 {
			d := time.Duration(float64(ts-prev) / speed)
			if d > 0 {
				time.Sleep(d)
			}
		}
		first = false
		prev = ts
		if dir == '<' {
			os.Stdout.Write(payload)
		}
	}
}

// LoadConfig parses simple key=value lines (also key: value / key value).
// # comments and blank lines ignored. Keys mirror long flag names.
func LoadConfig(path string) (map[string]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		sep := strings.IndexAny(line, "=:")
		var k, v string
		if sep >= 0 {
			k, v = strings.TrimSpace(line[:sep]), strings.TrimSpace(line[sep+1:])
		} else {
			f := strings.Fields(line)
			if len(f) < 2 {
				continue
			}
			k, v = f[0], strings.Join(f[1:], " ")
		}
		out[strings.TrimPrefix(k, "--")] = v
	}
	return out, nil
}

func ConfigBool(cfg map[string]string, key string, def bool) bool {
	v, ok := cfg[key]
	if !ok {
		return def
	}
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off", "":
		return false
	}
	return def
}
