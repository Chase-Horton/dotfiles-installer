#!/usr/bin/env bash
# Builds both programs into dist/:
#   bootstrapper-linux  run inside Linux/WSL directly
#   bootstrapper.exe    run on Windows; carries the Linux one and runs it in WSL
# Configs aren't built in: the program clones the dotfiles repo instead.
set -euo pipefail
cd "$(dirname "$0")"

mkdir -p dist
echo "linux     -> dist/bootstrapper-linux"
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o dist/bootstrapper-linux ./cmd/linux

echo "windows   -> dist/bootstrapper.exe"
cp dist/bootstrapper-linux cmd/windows/linux.bin
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o dist/bootstrapper.exe ./cmd/windows

ls -lh dist
