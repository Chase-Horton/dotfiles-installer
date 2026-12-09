#!/usr/bin/env bash
set -euo pipefail
SUDO=$([ "$(id -u)" -eq 0 ] || echo sudo)
$SUDO npm install -g tree-sitter-cli             # ubuntu has no package; arch uses tree-sitter-cli from pacman
