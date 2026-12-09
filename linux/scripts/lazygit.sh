#!/usr/bin/env bash
set -euo pipefail
SUDO=$([ "$(id -u)" -eq 0 ] || echo sudo)
case "$(uname -m)" in x86_64) arch=x86_64 ;; aarch64) arch=arm64 ;; *) echo "unsupported arch $(uname -m)" >&2; exit 1 ;; esac
url=$(curl -fsSL https://api.github.com/repos/jesseduffield/lazygit/releases/latest \
  | grep -oiE "https://[^\"]*_linux_$arch\.tar\.gz" | head -1)   # asset case changed across releases
[ -n "$url" ] || { echo "no lazygit release asset for $arch" >&2; exit 1; }
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
curl -fsSL "$url" | tar -C "$tmp" -xz lazygit
$SUDO install -m 755 "$tmp/lazygit" /usr/local/bin/lazygit
