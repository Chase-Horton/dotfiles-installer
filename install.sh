#!/bin/sh
# Downloads the latest dotfiles-installer for Linux and runs it.
#   curl -fsSL https://raw.githubusercontent.com/Chase-Horton/dotfiles-installer/main/install.sh | sh
# Flags go after "sh -s --":
#   curl -fsSL https://raw.githubusercontent.com/Chase-Horton/dotfiles-installer/main/install.sh | sh -s -- -only shell
set -eu

url=https://github.com/Chase-Horton/dotfiles-installer/releases/latest/download/bootstrapper-linux

if [ "$(uname -m)" != x86_64 ]; then
	echo "dotfiles-installer: there is only an x86_64 build, and this machine is $(uname -m)" >&2
	exit 1
fi

dir="${XDG_CACHE_HOME:-$HOME/.cache}/dotfiles-installer"
bin="$dir/dotfiles-installer"
mkdir -p "$dir"

echo "Downloading dotfiles-installer..."
if command -v curl >/dev/null 2>&1; then
	curl -fsSL "$url" -o "$bin.tmp"
elif command -v wget >/dev/null 2>&1; then
	wget -qO "$bin.tmp" "$url"
else
	echo "dotfiles-installer: needs curl or wget to download" >&2
	exit 1
fi
chmod 755 "$bin.tmp"
mv "$bin.tmp" "$bin"

# Piped into sh, stdin is this script, so point the menu and prompts at the
# terminal. With no terminal, as in CI with -y -only, keep stdin as it is.
if [ ! -t 0 ] && (exec </dev/tty) 2>/dev/null; then
	exec "$bin" "$@" </dev/tty
fi
exec "$bin" "$@"
