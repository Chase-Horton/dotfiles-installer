#!/usr/bin/env bash
set -euo pipefail
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
curl -fsSL "${WIN32YANK_ZIP:?run via bootstrapper}" -o "$tmp/w.zip"
unzip -qo "$tmp/w.zip" win32yank.exe -d "$tmp"
install -Dm 755 "$tmp/win32yank.exe" "$HOME/.local/bin/win32yank.exe"   # nvim finds it on PATH for clipboard=unnamedplus
