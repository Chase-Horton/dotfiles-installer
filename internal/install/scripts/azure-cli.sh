#!/usr/bin/env bash
set -euo pipefail
# uv tool on every distro (apt needs microsoft's repo, arch only has it in the AUR), plus the azure-devops extension for `az boards`
export PATH="$HOME/.local/bin:$PATH"   # uv was just installed there; this shell's PATH doesn't know yet
# azure-cli pins a beta (azure-batch==15.0.0b1): without --prerelease uv silently picks 2019's 2.0.67, hence the floor too.
# pip: `az extension add` installs with it. --force: replaces the az wrapper below on re-runs.
uv tool install --force --upgrade --python 3.13 --prerelease=allow --with pip 'azure-cli>=2.90'
# uv's az launcher runs `python -m azure.cli` with whatever python is first on PATH; point it at the tool's own
rm -f "$HOME/.local/bin/az"
printf '#!/bin/sh\nexec "%s" -m azure.cli "$@"\n' "$(uv tool dir)/azure-cli/bin/python" > "$HOME/.local/bin/az"
chmod 755 "$HOME/.local/bin/az"
az extension add --upgrade --name azure-devops --only-show-errors
