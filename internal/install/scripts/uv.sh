#!/usr/bin/env bash
set -euo pipefail
curl -LsSf "${UV_SH:?run via bootstrapper}" | env UV_NO_MODIFY_PATH=1 sh   # installs to ~/.local/bin
