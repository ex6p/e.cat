package main

import (
	"bufio"
	"encoding/base64"
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

// fakeRemote emulates a POSIX shell on the far end of conn.
func fakeRemote(conn net.Conn, remoteFile string, remoteData []byte) {
	r := bufio.NewReader(conn)
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		cmd := strings.TrimSpace(line)
		switch {
		// download: echo START && base64 file && echo END
		case strings.HasPrefix(cmd, "echo START_") && strings.Contains(cmd, "&& base64") && strings.Contains(cmd, "echo END_"):
			parts := strings.Split(cmd, "&&")
			startTok := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(parts[0]), "echo "))
			endTok := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(parts[2]), "echo "))
			conn.Write([]byte("\n" + startTok + "\n"))
			conn.Write([]byte(base64.StdEncoding.EncodeToString(remoteData)))
			conn.Write([]byte("\n" + endTok + "\n"))
		// upload: heredoc cat > file.b64 << 'ECAT_EOF' ... ECAT_EOF then base64 -d < file.b64 > file
		case strings.HasPrefix(cmd, "cat > ") && strings.HasSuffix(cmd, "<< 'ECAT_EOF'"):
			var b strings.Builder
			for {
				l, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if strings.Contains(l, "ECAT_EOF") {
					break
				}
				b.WriteString(strings.TrimSpace(l))
			}
			// Read the base64 -d command
			for {
				l, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if strings.Contains(l, "base64 -d") {
					break
				}
			}
			data, _ := base64.StdEncoding.DecodeString(b.String())
			os.WriteFile(remoteFile, data, 0644)
			// Read the DONE echo
			dl, err := r.ReadString('\n')
			if err != nil {
				return
			}
			tok := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(dl), "echo "))
			conn.Write([]byte("\n" + tok + "\n"))
		case strings.HasPrefix(cmd, "echo DONE_"):
			tok := strings.TrimPrefix(cmd, "echo ")
			conn.Write([]byte("\n" + tok + "\n"))
		}
	}
}

func TestDownload(t *testing.T) {
	c, s := net.Pipe()
	remoteData := []byte("hello remote file\nsecond line\n")
	go fakeRemote(s, "", remoteData)
	defer c.Close()

	local := "/tmp/ecat_test_dl.bin"
	os.Remove(local)
	done := make(chan struct{})
	go func() {
		interactiveDownload(nil, c, false, []string{"/whatever", local})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("download timeout")
	}
	got, err := os.ReadFile(local)
	if err != nil {
		t.Fatalf("read local: %v", err)
	}
	if string(got) != string(remoteData) {
		t.Fatalf("mismatch: got %q want %q", got, remoteData)
	}
}

func TestUpload(t *testing.T) {
	c, s := net.Pipe()
	remoteFile := "/tmp/ecat_test_up.bin"
	os.Remove(remoteFile)
	local := "/tmp/ecat_test_up_src.bin"
	src := []byte("uploaded content \x00\x01\x02\n")
	os.WriteFile(local, src, 0644)
	go fakeRemote(s, remoteFile, nil)
	defer c.Close()

	done := make(chan struct{})
	go func() {
		interactiveUpload(nil, c, false, []string{local, remoteFile})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("upload timeout")
	}
	got, err := os.ReadFile(remoteFile)
	if err != nil {
		t.Fatalf("read remote: %v", err)
	}
	if string(got) != string(src) {
		t.Fatalf("mismatch: got %q want %q", got, src)
	}
}