#!/usr/bin/env bash
set -euo pipefail
# no apt package and the releases have no binaries, so build it. --root puts it
# in ~/.local/bin, which .zshrc already has on PATH (~/.cargo/bin may not be).
"$HOME/.cargo/bin/cargo" install --locked --root "$HOME/.local" tokei
