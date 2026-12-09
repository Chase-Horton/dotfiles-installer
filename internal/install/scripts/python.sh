#!/usr/bin/env bash
set -euo pipefail
export PATH="$HOME/.local/bin:$PATH"             # uv was just installed there; this shell's PATH doesn't know yet
uv python install --default                      # newest cpython, also as python/python3 in ~/.local/bin
