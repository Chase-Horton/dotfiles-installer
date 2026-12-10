#!/usr/bin/env bash
set -euo pipefail
# no distro package: github release. On WSL it also runs `tk serve` (the API the
# windows desktop app talks to) as a systemd user service that starts with the distro.
SUDO=$([ "$(id -u)" -eq 0 ] || echo sudo)
case "$(uname -m)" in x86_64) arch=amd64 ;; aarch64) arch=arm64 ;; *) echo "unsupported arch $(uname -m)" >&2; exit 1 ;; esac
url=$(curl -fsSL "${TICK_API:?run via bootstrapper}" \
  | grep -oE "https://[^\"]*/tk_[^\"/]*_linux_$arch\.tar\.gz\"" | tr -d '"' | head -1)
[ -n "$url" ] || { echo "no tick release asset for $arch" >&2; exit 1; }
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
curl -fsSL "$url" | tar -C "$tmp" -xz --strip-components=1 --wildcards '*/tk'   # tk_<ver>_linux_<arch>/tk
install -Dm 755 "$tmp/tk" "$HOME/.local/bin/tk"

grep -qi microsoft /proc/sys/kernel/osrelease || exit 0   # the desktop app is windows-only

unit="$HOME/.config/systemd/user/tk-serve.service"
mkdir -p "$(dirname "$unit")" "$HOME/.config/systemd/user/default.target.wants"
cat > "$unit" <<'UNIT'
[Unit]
Description=tk serve: the API the tk Windows desktop app uses (127.0.0.1:7878)

[Service]
ExecStart=%h/.local/bin/tk serve
Restart=always
RestartSec=3

[Install]
WantedBy=default.target
UNIT
# what `systemctl --user enable` does, so it also works before systemd is running (wsl.conf just changed)
ln -sf "$unit" "$HOME/.config/systemd/user/default.target.wants/tk-serve.service"
# linger: the user's services start when the distro boots, not only once a terminal opens
$SUDO mkdir -p /var/lib/systemd/linger
$SUDO touch "/var/lib/systemd/linger/$(id -un)"

if systemctl --user show-environment >/dev/null 2>&1; then
  systemctl --user daemon-reload
  systemctl --user restart tk-serve.service   # picks up a new tk binary on re-runs
  echo "tk serve running (systemctl --user status tk-serve)"
else
  echo "systemd isn't running yet: tk serve starts after WSL restarts (wsl --shutdown)"
fi
