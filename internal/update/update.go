package update

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"ecat/internal/log"
)

var Commit = "unknown"

type CommitInfo struct {
	SHA string `json:"sha"`
}

func HttpClient() *http.Client {
	return &http.Client{Timeout: 120 * time.Second}
}

func Fetch(url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "e-cat")
	resp, err := HttpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %s", resp.Status)
	}
	return io.ReadAll(resp.Body)
}

func FetchWithRetry(url string, maxRetries int) ([]byte, error) {
	var lastErr error
	for attempt := 1; attempt <= maxRetries; attempt++ {
		data, err := Fetch(url)
		if err == nil {
			return data, nil
		}
		lastErr = err
		if attempt < maxRetries {
			log.Warn("download attempt %d failed: %v, retrying...", attempt, err)
			time.Sleep(time.Duration(attempt) * 2 * time.Second)
		}
	}
	return nil, fmt.Errorf("after %d attempts: %v", maxRetries, lastErr)
}

func LatestCommit() (string, error) {
	if _, err := exec.LookPath("git"); err == nil {
		out, err := exec.Command("git", "ls-remote", "https://github.com/ex6p/e.cat", "refs/heads/main").Output()
		if err == nil {
			fields := strings.Fields(string(out))
			if len(fields) == 2 && len(fields[0]) == 40 {
				return fields[0], nil
			}
		}
	}

	data, err := Fetch("https://api.github.com/repos/ex6p/e.cat/commits/main")
	if err != nil {
		return "", err
	}
	var info CommitInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return "", err
	}
	if info.SHA == "" {
		return "", fmt.Errorf("empty commit")
	}
	return info.SHA, nil
}

func ExtractTarGz(data []byte, dir string) error {
	gz, err := gzip.NewReader(strings.NewReader(string(data)))
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		name := filepath.Join(dir, h.Name)
		if !strings.HasPrefix(name, filepath.Clean(dir)+string(os.PathSeparator)) {
			return fmt.Errorf("bad path: %s", h.Name)
		}
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(name, 0755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
				return err
			}
			f, err := os.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, os.FileMode(h.Mode))
			if err != nil {
				return err
			}
			if _, err := io.Copy(f, tr); err != nil {
				f.Close()
				return err
			}
			f.Close()
		}
	}
}

func FindRoot(dir string) string {
	// Check if dir is already the repo root (has go.mod)
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
		return dir
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return dir
	}
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), "e.cat-") {
			sub := filepath.Join(dir, e.Name())
			if _, err := os.Stat(filepath.Join(sub, "go.mod")); err == nil {
				return sub
			}
		}
	}
	return dir
}

func InstallBinary(src, dst string) error {
	dir := filepath.Dir(dst)
	tmp, err := os.CreateTemp(dir, ".e.cat-update-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	in, err := os.Open(src)
	if err != nil {
		tmp.Close()
		return err
	}
	defer in.Close()
	if _, err := io.Copy(tmp, in); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0755); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, dst)
}

func RunUpdate() {
	log.Info("current: e.cat %s commit %s", log.Version, Commit)
	sha, err := LatestCommit()
	if err != nil {
		log.Warn("update check failed: %v", err)
		log.SetExit(1)
		return
	}
	if Commit == sha {
		log.Info("already up to date: %s", sha)
		return
	}
	log.Info("update available: %s -> %s", Commit, sha)

	exe, err := os.Executable()
	if err != nil {
		log.Warn("cannot find executable: %v", err)
		log.SetExit(1)
		return
	}
	exe, _ = filepath.EvalSymlinks(exe)
	dir := filepath.Dir(exe)

	tmp, err := os.CreateTemp(dir, ".e.cat-update-*")
	if err != nil {
		log.Warn("cannot write to %s: %v", dir, err)
		log.SetExit(1)
		return
	}
	tmpName := tmp.Name()
	tmp.Close()
	os.Remove(tmpName)

	src, err := os.MkdirTemp("", "ecat-src-")
	if err != nil {
		log.Warn("temp dir: %v", err)
		log.SetExit(1)
		return
	}
	defer os.RemoveAll(src)

	log.Info("downloading source")
	data, err := FetchWithRetry("https://github.com/ex6p/e.cat/archive/refs/heads/main.tar.gz", 3)
	if err != nil {
		log.Warn("download: %v", err)
		log.SetExit(1)
		return
	}
	if err := ExtractTarGz(data, src); err != nil {
		log.Warn("extract: %v", err)
		log.SetExit(1)
		return
	}
	root := FindRoot(src)

	if _, err := exec.LookPath("go"); err != nil {
		log.Warn("Go is required to build the update")
		log.SetExit(1)
		return
	}

	log.Info("building update")
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w -X main.commit="+sha, "-o", tmpName, "./cmd/e.cat")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		log.Warn("build failed: %v\n%s", err, out)
		os.Remove(tmpName)
		log.SetExit(1)
		return
	}
	if err := os.Chmod(tmpName, 0755); err != nil {
		log.Warn("chmod: %v", err)
		os.Remove(tmpName)
		log.SetExit(1)
		return
	}

	targets := []string{exe}
	seen := map[string]bool{exe: true}
	addTarget := func(p string) {
		if p == "" {
			return
		}
		if abs, err := filepath.Abs(p); err == nil {
			p = abs
		}
		if seen[p] {
			return
		}
		if _, err := os.Stat(p); err == nil {
			seen[p] = true
			targets = append(targets, p)
		}
	}
	addTarget("/usr/local/bin/e.cat")
	if home := os.Getenv("HOME"); home != "" {
		addTarget(filepath.Join(home, ".local/bin/e.cat"))
	}
	if p, err := exec.LookPath("e.cat"); err == nil {
		addTarget(p)
	}

	failed := false
	for _, target := range targets {
		if err := InstallBinary(tmpName, target); err != nil {
			log.Warn("update %s: %v", target, err)
			failed = true
			continue
		}
		log.Info("updated: %s", target)
	}
	os.Remove(tmpName)
	if failed {
		log.SetExit(1)
	}
	log.Info("updated to %s", sha)
}
