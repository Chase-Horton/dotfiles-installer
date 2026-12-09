#!/usr/bin/env bash
set -euo pipefail
SUDO=$([ "$(id -u)" -eq 0 ] || echo sudo)
case "$(uname -m)" in x86_64) arch=x86_64 ;; aarch64) arch=arm64 ;; *) echo "unsupported arch $(uname -m)" >&2; exit 1 ;; esac
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
curl -fsSL "https://github.com/neovim/neovim/releases/latest/download/nvim-linux-$arch.tar.gz" -o "$tmp/nvim.tgz"
$SUDO rm -rf "/opt/nvim-linux-$arch"
$SUDO tar -C /opt -xzf "$tmp/nvim.tgz"           # -> /opt/nvim-linux-$arch
$SUDO ln -sf "/opt/nvim-linux-$arch/bin/nvim" /usr/local/bin/nvim
