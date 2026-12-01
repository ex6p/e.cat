#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"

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

detect_pm() {
  if have apt-get; then echo apt
  elif have dnf; then echo dnf
  elif have pacman; then echo pacman
  elif have zypper; then echo zypper
  elif have apk; then echo apk
  elif have xbps-install; then echo xbps
  elif have emerge; then echo emerge
  elif have brew; then echo brew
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
    apt)
      run_root apt-get update
      run_root apt-get install -y golang-go
      ;;
    dnf)
      run_root dnf install -y golang
      ;;
    pacman)
      if have yay; then
        yay -S --noconfirm go
      else
        run_root pacman -Sy --noconfirm go
      fi
      ;;
    zypper)
      run_root zypper --non-interactive install go
      ;;
    apk)
      run_root apk add go
      ;;
    xbps)
      run_root xbps-install -Sy go
      ;;
    emerge)
      run_root emerge dev-lang/go
      ;;
    brew)
      brew install go
      ;;
    *)
      return 1
      ;;
  esac
}

install_go_user() {
  have curl || die "curl is required"
  have python3 || die "python3 is required for Go auto-install"
  local arch url tmp
  case "$(uname -m)" in
    x86_64|amd64) arch=amd64 ;;
    aarch64|arm64) arch=arm64 ;;
    armv7l|armv6l) arch=armv6l ;;
    i386|i686) arch=386 ;;
    *) die "unsupported CPU: $(uname -m)" ;;
  esac
  url=$(curl -fsSL https://go.dev/dl/?mode=json | python3 -c '
import json,sys
arch=sys.argv[1]
for release in json.load(sys.stdin):
    for f in release["files"]:
        if f["os"]=="linux" and f["arch"]==arch and f["kind"]=="archive":
            print(f["filename"]); raise SystemExit
' "$arch")
  [ -n "$url" ] || die "cannot find Go archive for linux/$arch"
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  log "downloading $url"
  curl -fsSL "https://go.dev/dl/$url" -o "$tmp/go.tgz"
  rm -rf "$HOME/.local/go"
  mkdir -p "$HOME/.local"
  tar -C "$HOME/.local" -xzf "$tmp/go.tgz"
  export PATH="$HOME/.local/go/bin:$PATH"
  if ! grep -qs "$HOME/.local/go/bin" "$HOME/.profile" 2>/dev/null; then
    printf '\nexport PATH="$HOME/.local/go/bin:$PATH"\n' >> "$HOME/.profile"
  fi
  log "Go installed to $HOME/.local/go"
}

os=$(uname -s)
arch=$(uname -m)
pm=$(detect_pm)
log "system: $os/$arch"
log "package manager: $pm"

if ! go_ok; then
  warn "Go 1.21+ not found"
  if ! install_go_pkg "$pm"; then
    warn "package install failed, using user install"
    install_go_user
  fi
fi

go_ok || die "Go 1.21+ is still unavailable"
log "using $(go version)"

make clean >/dev/null 2>&1 || true
make

if [ "$(id -u)" -eq 0 ] || [ -w /usr/local/bin ]; then
  dest=/usr/local/bin
else
  dest="$HOME/.local/bin"
  mkdir -p "$dest"
fi

install -Dm755 e.cat "$dest/e.cat"
log "installed: $dest/e.cat"
"$dest/e.cat" --version