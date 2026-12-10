#!/usr/bin/env bash
set -euo pipefail
# ubuntu has no package; arch uses yazi from pacman
case "$(uname -m)" in x86_64) target=x86_64-unknown-linux-gnu ;; aarch64) target=aarch64-unknown-linux-gnu ;; *) echo "unsupported arch $(uname -m)" >&2; exit 1 ;; esac
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
curl -fsSL "${YAZI_RELEASES:?run via bootstrapper}/yazi-$target.zip" -o "$tmp/yazi.zip"
unzip -qo "$tmp/yazi.zip" "yazi-$target/yazi" "yazi-$target/ya" -d "$tmp"
install -Dm 755 "$tmp/yazi-$target/yazi" "$HOME/.local/bin/yazi"
install -Dm 755 "$tmp/yazi-$target/ya" "$HOME/.local/bin/ya"   # ya: yazi's plugin and theme manager
