#!/usr/bin/env bash
set -euo pipefail
case "$(uname -m)" in x86_64) asset=fnm-linux.zip ;; aarch64) asset=fnm-arm64.zip ;; *) echo "unsupported arch $(uname -m)" >&2; exit 1 ;; esac
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
curl -fsSL "${FNM_RELEASES:?run via bootstrapper}/$asset" -o "$tmp/fnm.zip"
unzip -qo "$tmp/fnm.zip" fnm -d "$tmp"
install -Dm 755 "$tmp/fnm" "$HOME/.local/bin/fnm"   # .zshrc runs `fnm env` to put node on PATH
