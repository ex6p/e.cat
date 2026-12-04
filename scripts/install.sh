#!/usr/bin/env bash
set -euo pipefail

log() { printf '\033[1;32m[ecat]\033[0m %s\n' "$*"; }
warn() { printf '\033[1;33m[ecat]\033[0m %s\n' "$*" >&2; }
die() { printf '\033[1;31m[ecat]\033[0m %s\n' "$*" >&2; exit 1; }
have() { command -v "$1" >/dev/null 2>&1; }

run_root() {
  if [ "$(id -u)" -eq 0 ]; then
    "$@"
  elif have sudo; then
    sudo "$@"
  else
    die "need root for: $*"
  fi
}

download() {
  local url=$1 out=$2
  if have curl; then
    curl -fsSL "$url" -o "$out"
  elif have wget; then
    wget -qO "$out" "$url"
  elif have python3; then
    python3 - "$url" "$out" <<'PY'
import sys, urllib.request
urllib.request.urlretrieve(sys.argv[1], sys.argv[2])
PY
  else
    die "need curl, wget or python3"
  fi
}

# Map current OS/arch to GitHub release asset naming
release_arch() {
  case "$(uname -m)" in
    x86_64|amd64) echo "amd64" ;;
    aarch64|arm64) echo "arm64" ;;
    armv7l) echo "armv7l" ;;
    armv6l) echo "armv6l" ;;
    i386|i686) echo "386" ;;
    ppc64le) echo "ppc64le" ;;
    s390x) echo "s390x" ;;
    *) echo "" ;;
  esac
}

release_os() {
  case "$(uname -s)" in
    Linux) echo "linux" ;;
    Darwin) echo "darwin" ;;
    FreeBSD) echo "freebsd" ;;
    OpenBSD) echo "openbsd" ;;
    *) echo "" ;;
  esac
}

# Try to download prebuilt binary from GitHub releases
try_download_binary() {
  local os arch asset url
  os=$(release_os)
  arch=$(release_arch)
  [ -n "$os" ] && [ -n "$arch" ] || return 1

  asset="e.cat_${os}_${arch}"
  url="https://github.com/ex6p/e.cat/releases/latest/download/${asset}"

  log "trying prebuilt binary: $asset"
  tmp_bin=$(mktemp)
  if download "$url" "$tmp_bin" 2>/dev/null; then
    if [ -s "$tmp_bin" ] && file "$tmp_bin" | grep -q "executable"; then
      chmod +x "$tmp_bin"
      echo "$tmp_bin"
      return 0
    fi
  fi
  rm -f "$tmp_bin"
  return 1
}

detect_pm() {
  if have apt-get; then echo apt
  elif have dnf; then echo dnf
  elif have yum; then echo yum
  elif have pacman; then echo pacman
  elif have zypper; then echo zypper
  elif have apk; then echo apk
  elif have xbps-install; then echo xbps
  elif have emerge; then echo emerge
  elif have brew; then echo brew
  elif have pkg; then echo pkg
  elif have nix-env; then echo nix
  elif have guix; then echo guix
  elif have slackpkg; then echo slackpkg
  elif have port; then echo port
  elif have equo; then echo equo
  elif have tazpkg; then echo tazpkg
  elif have opkg; then echo opkg
  elif have urpmi; then echo urpmi
  elif have smart; then echo smart
  elif have pisi; then echo pisi
  elif have swupd; then echo swupd
  else echo unknown
  fi
}

go_ok() {
  have go || return 1
  local ver mm
  ver=$(go version 2>/dev/null | awk '{print $3}' | sed 's/^go//')
  [ -n "$ver" ] || return 1
  mm=$(printf '%s\n' "$ver" | cut -d. -f1,2)
  [ "$(printf '%s\n' 1.21 "$mm" | sort -V | head -n1)" = "1.21" ]
}

install_go_pkg() {
  case "$1" in
    apt) run_root apt-get update; run_root apt-get install -y golang-go ;;
    dnf) run_root dnf install -y golang ;;
    yum) run_root yum install -y golang ;;
    pacman)
      if have yay; then yay -S --noconfirm go
      elif have paru; then paru -S --noconfirm go
      else run_root pacman -Sy --noconfirm go
      fi
      ;;
    zypper) run_root zypper --non-interactive install go ;;
    apk) run_root apk add go ;;
    xbps) run_root xbps-install -Sy go ;;
    emerge) run_root emerge dev-lang/go ;;
    brew) brew install go ;;
    pkg) run_root pkg install -y go ;;
    nix) nix-env -iA nixpkgs.go ;;
    guix) guix install go ;;
    slackpkg) run_root slackpkg install go ;;
    port) run_root port install go ;;
    equo) run_root equo install dev-lang/go ;;
    tazpkg) run_root tazpkg -get go ;;
    opkg) run_root opkg update; run_root opkg install golang ;;
    urpmi) run_root urpmi go ;;
    smart) run_root smart install go ;;
    pisi) run_root pisi install go ;;
    swupd) run_root swupd bundle-add go ;;
    *) return 1 ;;
  esac
}

go_arch() {
  case "$(uname -m)" in
    x86_64|amd64) echo amd64 ;;
    aarch64|arm64) echo arm64 ;;
    armv7l) echo armv7l ;;
    armv6l) echo armv6l ;;
    i386|i686) echo 386 ;;
    ppc64le) echo ppc64le ;;
    s390x) echo s390x ;;
    *) die "unsupported CPU: $(uname -m)" ;;
  esac
}

go_file() {
  local os=$1 arch=$2 json
  json=$(mktemp)
  download "https://go.dev/dl/?mode=json" "$json"
  if have python3; then
    python3 -c '
import json,sys
os_name, arch = sys.argv[1], sys.argv[2]
for release in json.load(open(sys.argv[3])):
    for f in release["files"]:
        if f["os"] == os_name and f["arch"] == arch and f["kind"] == "archive":
            print(f["filename"])
            raise SystemExit
' "$os" "$arch" "$json"
  else
    grep -o "go[0-9.]*\.${os}-${arch}\.tar\.gz" "$json" | head -n1
  fi
  rm -f "$json"
}

install_go_user() {
  local os arch file tmp
  os=$(uname -s | tr '[:upper:]' '[:lower:]')
  arch=$(go_arch)
  file=$(go_file "$os" "$arch")
  [ -n "$file" ] || die "cannot find Go archive for $os/$arch"
  tmp=$(mktemp -d)
  log "downloading https://go.dev/dl/$file"
  download "https://go.dev/dl/$file" "$tmp/go.tgz"
  rm -rf "$HOME/.local/go"
  mkdir -p "$HOME/.local"
  tar -C "$HOME/.local" -xzf "$tmp/go.tgz"
  rm -rf "$tmp"

  export PATH="$HOME/.local/go/bin:$PATH"

  # Add to shell config files for persistence
  local go_path_line='export PATH="$HOME/.local/go/bin:$PATH"'
  # bash
  if [ -f "$HOME/.bashrc" ] && ! grep -qs "$HOME/.local/go/bin" "$HOME/.bashrc" 2>/dev/null; then
    printf '\n%s\n' "$go_path_line" >> "$HOME/.bashrc"
  fi
  # zsh
  if [ -f "$HOME/.zshrc" ] && ! grep -qs "$HOME/.local/go/bin" "$HOME/.zshrc" 2>/dev/null; then
    printf '\n%s\n' "$go_path_line" >> "$HOME/.zshrc"
  fi
  # fish
  if [ -f "$HOME/.config/fish/config.fish" ] && ! grep -qs "$HOME/.local/go/bin" "$HOME/.config/fish/config.fish" 2>/dev/null; then
    printf '\nset -gx PATH $HOME/.local/go/bin $PATH\n' >> "$HOME/.config/fish/config.fish"
  fi
  # profile (fallback)
  if [ -f "$HOME/.profile" ] && ! grep -qs "$HOME/.local/go/bin" "$HOME/.profile" 2>/dev/null; then
    printf '\n%s\n' "$go_path_line" >> "$HOME/.profile"
  fi

  log "Go installed to \$HOME/.local/go"
  log "Restart your shell or run: export PATH=\"\$HOME/.local/go/bin:\$PATH\""
}

build_from_source() {
  local work script_dir tmp
  script_dir=$(cd "$(dirname "$0")" && pwd)
  work=$script_dir
  tmp=""

  # Go up to project root if running from scripts/
  if [ ! -f "$script_dir/../go.mod" ] || [ ! -f "$script_dir/../Makefile" ]; then
    log "source not found next to installer, downloading GitHub repository"
    tmp=$(mktemp -d)
    # Cleanup temp dir on exit
    trap 'rm -rf "$tmp"' RETURN
    download "https://github.com/ex6p/e.cat/archive/refs/heads/main.tar.gz" "$tmp/src.tar.gz"
    tar -C "$tmp" -xzf "$tmp/src.tar.gz"
    work=$(find "$tmp" -maxdepth 1 -type d -name 'e.cat-*' | head -n1)
    [ -n "$work" ] || work=$tmp
  else
    work="$script_dir/.."
  fi

  cd "$work"

  if ! go_ok; then
    warn "Go 1.21+ not found"
    if ! install_go_pkg "$pm"; then
      warn "package install failed, using official Go archive"
      install_go_user
    fi
  fi

  go_ok || die "Go 1.21+ is still unavailable"
  log "using $(go version)"

  export CGO_ENABLED=0
  if have make; then
    make clean >/dev/null 2>&1 || true
    make
  else
    go build -trimpath -ldflags="-s -w" -o e.cat .
  fi

  echo "$work/e.cat"
}

# Main install flow
os=$(uname -s)
arch=$(uname -m)
pm=$(detect_pm)
log "system: $os/$arch"
log "package manager: $pm"

# Try prebuilt binary first
binary_path=""
tmp_binary=""
if binary_path=$(try_download_binary); then
  log "using prebuilt binary"
  tmp_binary="$binary_path"
else
  warn "no prebuilt binary for $os/$arch, building from source"
  binary_path=$(build_from_source)
fi

# Install binary
if [ "$(id -u)" -eq 0 ] || [ -w /usr/local/bin ]; then
  dest=/usr/local/bin
else
  dest="$HOME/.local/bin"
  mkdir -p "$dest"
fi

if have install; then
  install -Dm755 "$binary_path" "$dest/e.cat"
else
  cp "$binary_path" "$dest/e.cat"
  chmod 755 "$dest/e.cat"
fi

# Cleanup temp binary if it was downloaded
[ -n "$tmp_binary" ] && rm -f "$tmp_binary"

log "installed: $dest/e.cat"
"$dest/e.cat" --version