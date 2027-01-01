#!/usr/bin/env bash
set -euo pipefail

readonly SELF="${0##*/}"
readonly REPO="ex6p/e.cat"
readonly BINARY="e.cat"
readonly MIN_GO="1.21"

install_dir=""
force_build=0
tmp_root=""

log() { printf '\033[1;32m[%s]\033[0m %s\n' "$SELF" "$*" >&2; }
warn() { printf '\033[1;33m[%s]\033[0m %s\n' "$SELF" "$*" >&2; }
die() { printf '\033[1;31m[%s]\033[0m %s\n' "$SELF" "$*" >&2; exit 1; }
have() { command -v "$1" >/dev/null 2>&1; }

usage() {
  cat <<EOF
Usage: $SELF [options]

Install e.cat, a netcat/ncat alternative.

Options:
  --dir DIR    install into DIR (default: /usr/local/bin or ~/.local/bin)
  --build      build from source instead of downloading a prebuilt binary
  -h, --help   show this help and exit
EOF
}

cleanup() { [ -n "$tmp_root" ] && rm -rf "$tmp_root"; }
trap cleanup EXIT

while [ "$#" -gt 0 ]; do
  case "$1" in
    --dir)
      [ "$#" -ge 2 ] || die "--dir requires a directory"
      install_dir=$2
      shift 2
      ;;
    --dir=*)
      install_dir=${1#*=}
      shift
      ;;
    --build)
      force_build=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      die "unknown option: $1 (try --help)"
      ;;
  esac
done

tmp_root=$(mktemp -d)

download() {
  local url=$1 out=$2
  if have curl; then
    curl -fsSL "$url" -o "$out"
  elif have wget; then
    wget -qO "$out" "$url"
  elif have python3; then
    python3 -c 'import sys, urllib.request; urllib.request.urlretrieve(sys.argv[1], sys.argv[2])' "$url" "$out"
  else
    die "need curl, wget or python3 to download files"
  fi
}

detect_os() {
  case "$(uname -s)" in
    Linux) echo linux ;;
    Darwin) echo darwin ;;
    FreeBSD) echo freebsd ;;
    OpenBSD) echo openbsd ;;
    *) die "unsupported OS: $(uname -s)" ;;
  esac
}

detect_arch() {
  case "$(uname -m)" in
    x86_64|amd64) echo amd64 ;;
    aarch64|arm64) echo arm64 ;;
    armv7l|armv7) echo arm-v7 ;;
    i386|i686) echo 386 ;;
    loong64) echo loong64 ;;
    riscv64) echo riscv64 ;;
    *) echo "" ;;
  esac
}

go_arch() {
  case "$(uname -m)" in
    x86_64|amd64) echo amd64 ;;
    aarch64|arm64) echo arm64 ;;
    armv7l|armv7) echo armv7l ;;
    armv6l|armv6) echo armv6l ;;
    i386|i686) echo 386 ;;
    ppc64le) echo ppc64le ;;
    s390x) echo s390x ;;
    loong64) echo loong64 ;;
    riscv64) echo riscv64 ;;
    *) die "unsupported CPU: $(uname -m)" ;;
  esac
}

go_ok() {
  have go || return 1
  local ver
  ver=$(go version 2>/dev/null | awk '{print $3}' | sed 's/^go//')
  [ -n "$ver" ] || return 1
  [ "$(printf '%s\n' "$MIN_GO" "$ver" | sort -V | head -n1)" = "$MIN_GO" ]
}

run_root() {
  if [ "$(id -u)" -eq 0 ]; then
    "$@"
  elif have sudo; then
    sudo "$@"
  else
    die "root privileges are required for: $*"
  fi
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
  else echo ""
  fi
}

install_go_package() {
  case "$1" in
    apt) run_root apt-get update && run_root apt-get install -y golang-go ;;
    dnf|yum) run_root "$1" install -y golang ;;
    pacman) run_root pacman -Sy --noconfirm go ;;
    zypper) run_root zypper --non-interactive install go ;;
    apk) run_root apk add go ;;
    xbps) run_root xbps-install -Sy go ;;
    emerge) run_root emerge dev-lang/go ;;
    brew) brew install go ;;
    pkg) run_root pkg install -y go ;;
    nix) nix-env -iA nixpkgs.go ;;
    guix) guix install go ;;
    *) return 1 ;;
  esac
}

go_archive() {
  local os=$1 arch=$2 json
  json="$tmp_root/go.json"
  download "https://go.dev/dl/?mode=json" "$json"
  if have python3; then
    python3 -c '
import json, sys
os_name, arch, path = sys.argv[1], sys.argv[2], sys.argv[3]
for release in json.load(open(path)):
    for f in release["files"]:
        if f["os"] == os_name and f["arch"] == arch and f["kind"] == "archive":
            print(f["filename"])
            raise SystemExit
' "$os" "$arch" "$json"
  else
    grep -o "go[0-9.]*\.${os}-${arch}\.tar\.gz" "$json" | head -n1
  fi
}

install_go_official() {
  local os arch file gopath line
  os=$(detect_os)
  arch=$(go_arch)
  file=$(go_archive "$os" "$arch")
  [ -n "$file" ] || die "cannot find a Go archive for $os/$arch"

  gopath="$HOME/.local/go"
  log "downloading Go: $file"
  download "https://go.dev/dl/$file" "$tmp_root/go.tgz"
  rm -rf "$gopath"
  mkdir -p "$HOME/.local"
  tar -C "$HOME/.local" -xzf "$tmp_root/go.tgz"
  export PATH="$gopath/bin:$PATH"

  line="export PATH=\"$gopath/bin:\$PATH\""
  if [ -f "$HOME/.bashrc" ] && ! grep -qsF "$gopath/bin" "$HOME/.bashrc"; then
    printf '\n%s\n' "$line" >> "$HOME/.bashrc"
  fi
  if [ -f "$HOME/.zshrc" ] && ! grep -qsF "$gopath/bin" "$HOME/.zshrc"; then
    printf '\n%s\n' "$line" >> "$HOME/.zshrc"
  fi
  if [ -f "$HOME/.profile" ] && ! grep -qsF "$gopath/bin" "$HOME/.profile"; then
    printf '\n%s\n' "$line" >> "$HOME/.profile"
  fi
  if [ -f "$HOME/.config/fish/config.fish" ] && ! grep -qsF "$gopath/bin" "$HOME/.config/fish/config.fish"; then
    printf '\nset -gx PATH %s $PATH\n' "$gopath/bin" >> "$HOME/.config/fish/config.fish"
  fi

  log "Go installed to $gopath"
  log "restart your shell or run: export PATH=\"$gopath/bin:\$PATH\""
}

build_from_source() {
  local work commit ldflags pm script_dir
  script_dir=$(cd "$(dirname "$0")" && pwd)

  if [ -f "$script_dir/go.mod" ] && [ -f "$script_dir/Makefile" ]; then
    work=$script_dir
  elif [ -f "$script_dir/../go.mod" ] && [ -f "$script_dir/../Makefile" ]; then
    work=$(cd "$script_dir/.." && pwd)
  else
    log "downloading source"
    download "https://github.com/${REPO}/archive/refs/heads/main.tar.gz" "$tmp_root/src.tar.gz"
    tar -C "$tmp_root" -xzf "$tmp_root/src.tar.gz"
    work=$(find "$tmp_root" -maxdepth 1 -type d -name 'e.cat-*' | head -n1)
    [ -n "$work" ] || work=$tmp_root
  fi

  if ! go_ok; then
    warn "Go $MIN_GO+ not found"
    pm=$(detect_pm)
    if [ -n "$pm" ] && install_go_package "$pm" && go_ok; then
      log "Go installed via the package manager"
    else
      warn "package manager installation failed, using the official Go archive"
      install_go_official
    fi
  fi
  go_ok || die "Go $MIN_GO+ is required to build e.cat"

  log "building with $(go version)"
  commit=$(git -C "$work" rev-parse --short HEAD 2>/dev/null || true)
  ldflags="-s -w"
  if [ -n "$commit" ]; then
    ldflags="$ldflags -X main.commit=$commit"
  fi

  cd "$work"
  CGO_ENABLED=0 go build -trimpath -ldflags="$ldflags" -o "$tmp_root/e.cat" ./cmd/e.cat
  printf '%s\n' "$tmp_root/e.cat"
}

is_executable_file() {
  local magic
  magic=$(head -c 4 "$1" | od -An -tx1 | tr -d ' \n')
  case "$magic" in
    7f454c46|feedface|feedfacf|cffaedfe|cefaedfe|cafebabe) return 0 ;;
  esac
  return 1
}

try_prebuilt() {
  local os arch asset
  os=$(detect_os)
  arch=$(detect_arch)
  [ -n "$arch" ] || return 1

  asset="e.cat-${os}-${arch}"
  log "downloading prebuilt binary: $asset"
  if download "https://github.com/${REPO}/releases/latest/download/${asset}" "$tmp_root/prebuilt" 2>/dev/null &&
     [ -s "$tmp_root/prebuilt" ] &&
     is_executable_file "$tmp_root/prebuilt"; then
    chmod +x "$tmp_root/prebuilt"
    printf '%s\n' "$tmp_root/prebuilt"
    return 0
  fi

  rm -f "$tmp_root/prebuilt"
  return 1
}

main() {
  local binary_path dest pm

  log "system: $(uname -s)/$(uname -m)"

  if [ "$force_build" -eq 1 ]; then
    log "building from source"
    binary_path=$(build_from_source)
  elif binary_path=$(try_prebuilt); then
    log "using prebuilt binary"
  else
    warn "no prebuilt binary for $(uname -s)/$(uname -m), building from source"
    binary_path=$(build_from_source)
  fi

  if [ -n "$install_dir" ]; then
    dest=$install_dir
  elif [ "$(id -u)" -eq 0 ] || [ -w /usr/local/bin ]; then
    dest=/usr/local/bin
  else
    dest="$HOME/.local/bin"
  fi

  mkdir -p "$dest"
  cp "$binary_path" "$dest/$BINARY"
  chmod 755 "$dest/$BINARY"

  case ":$PATH:" in
    *":$dest:"*) ;;
    *) warn "$dest is not in PATH; add it with: export PATH=\"$dest:\$PATH\"" ;;
  esac

  log "installed: $dest/$BINARY"
  "$dest/$BINARY" --version
}

main "$@"