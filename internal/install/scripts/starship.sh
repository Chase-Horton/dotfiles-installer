#!/usr/bin/env bash
set -euo pipefail
curl -fsSL "${STARSHIP_SH:?run via bootstrapper}" | sh -s -- -y -b "$HOME/.local/bin"   # -y = no prompts; ~/.local/bin is on PATH via .zshrc, no sudo
