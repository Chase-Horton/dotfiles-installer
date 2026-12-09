#!/usr/bin/env bash
set -euo pipefail
curl --proto '=https' --tlsv1.2 -sSf "${RUSTUP_SH:?run via bootstrapper}" | sh -s -- -y --no-modify-path  # -y = no prompts; .zshrc handles PATH
"$HOME/.cargo/bin/rustup" component add rust-analyzer   # LSP for neovim
