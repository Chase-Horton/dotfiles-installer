#!/usr/bin/env bash
set -euo pipefail
export PATH="$HOME/.local/bin:$PATH"   # fnm may have just been installed there
fnm install --lts                      # newest LTS; quick no-op when it's already there
fnm default lts-latest                 # what new shells get outside projects with a .nvmrc
