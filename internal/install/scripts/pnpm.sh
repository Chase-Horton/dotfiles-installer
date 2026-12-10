#!/usr/bin/env bash
set -euo pipefail
case "$(uname -m)" in x86_64) arch=x64 ;; aarch64) arch=arm64 ;; *) echo "unsupported arch $(uname -m)" >&2; exit 1 ;; esac
dir="$HOME/.local/share/pnpm"          # PNPM_HOME, as pnpm's own installer uses; global packages land here too
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
curl -fsSL "${PNPM_RELEASES:?run via bootstrapper}/pnpm-linux-$arch.tar.gz" | tar -C "$tmp" -xz   # pnpm binary + dist/ it loads
mkdir -p "$dir" "$HOME/.local/bin"
rm -rf "$dir/dist"
mv "$tmp/pnpm" "$tmp/dist" "$dir/"
ln -sf "$dir/pnpm" "$HOME/.local/bin/pnpm"
