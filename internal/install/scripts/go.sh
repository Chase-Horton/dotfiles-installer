#!/usr/bin/env bash
set -euo pipefail
SUDO=$([ "$(id -u)" -eq 0 ] || echo sudo)
case "$(uname -m)" in x86_64) arch=amd64 ;; aarch64) arch=arm64 ;; *) echo "unsupported arch $(uname -m)" >&2; exit 1 ;; esac
ver=$(curl -fsSL "${GO_VERSIONS:?run via bootstrapper}" | grep -om1 '"version": *"go[0-9.]*"' | grep -o 'go[0-9.]*')  # first entry = newest stable
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
curl -fsSL "${GO_DOWNLOADS:?run via bootstrapper}/$ver.linux-$arch.tar.gz" -o "$tmp/go.tgz"
$SUDO rm -rf /usr/local/go                       # go docs: never extract over an old install
$SUDO tar -C /usr/local -xzf "$tmp/go.tgz"
$SUDO ln -sf /usr/local/go/bin/go /usr/local/go/bin/gofmt /usr/local/bin/   # on PATH without touching .zshrc
