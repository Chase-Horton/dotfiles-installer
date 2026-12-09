#!/usr/bin/env bash
set -euo pipefail
curl -fsSL https://starship.rs/install.sh | sh -s -- -y -b "$HOME/.local/bin"   # -y = no prompts; ~/.local/bin is on PATH via .zshrc, no sudo
