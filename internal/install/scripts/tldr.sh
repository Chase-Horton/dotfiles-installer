#!/usr/bin/env bash
set -euo pipefail
SUDO=$([ "$(id -u)" -eq 0 ] || echo sudo)
case "$(uname -m)" in x86_64) arch=x86_64 ;; aarch64) arch=aarch64 ;; *) echo "unsupported arch $(uname -m)" >&2; exit 1 ;; esac
asset="tealdeer-linux-$arch-musl"   # static binary, runs on any distro
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
curl -fsSL "${TEALDEER_RELEASES:?run via bootstrapper}/$asset" -o "$tmp/$asset"
curl -fsSL "$TEALDEER_RELEASES/$asset.sha256" -o "$tmp/$asset.sha256"
(cd "$tmp" && sha256sum -c "$asset.sha256" >/dev/null)
$SUDO install -m 755 "$tmp/$asset" /usr/local/bin/tldr
