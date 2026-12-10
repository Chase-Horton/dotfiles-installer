#!/usr/bin/env bash
set -euo pipefail
SUDO=$([ "$(id -u)" -eq 0 ] || echo sudo)
case "$(uname -m)" in x86_64) arch=amd64 ;; aarch64) arch=arm64 ;; *) echo "unsupported arch $(uname -m)" >&2; exit 1 ;; esac
url=$(curl -fsSL "${GOPASS_API:?run via bootstrapper}" \
  | grep -oE "https://[^\"]*-linux-$arch\.tar\.gz\"" | tr -d '"' | head -1)   # trailing quote skips .sbom.json
[ -n "$url" ] || { echo "no gopass release asset for $arch" >&2; exit 1; }
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
curl -fsSL "$url" | tar -C "$tmp" -xz gopass
$SUDO install -m 755 "$tmp/gopass" /usr/local/bin/gopass
