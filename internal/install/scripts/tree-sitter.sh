#!/usr/bin/env bash
set -euo pipefail
# ubuntu has no package; arch uses tree-sitter-cli from pacman
case "$(uname -m)" in x86_64) arch=x64 ;; aarch64) arch=arm64 ;; *) echo "unsupported arch $(uname -m)" >&2; exit 1 ;; esac
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
curl -fsSL "${TREE_SITTER_RELEASES:?run via bootstrapper}/tree-sitter-linux-$arch.gz" | gunzip > "$tmp/tree-sitter"
install -Dm 755 "$tmp/tree-sitter" "$HOME/.local/bin/tree-sitter"
