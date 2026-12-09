#!/usr/bin/env bash
# Builds both programs into dist/:
#   bootstrapper-linux  run inside Linux/WSL directly
#   bootstrapper.exe    run on Windows; carries the Linux one and runs it in WSL
# Both carry a copy of ../configs so dotfiles work without the repo present.
set -euo pipefail
cd "$(dirname "$0")"

echo "configs   <- ../configs"
find internal/assets/configs -mindepth 1 ! -name .keep -exec rm -rf {} +
cp -rL ../configs/. internal/assets/configs/   # -L: embed can't hold symlinks

mkdir -p dist
echo "linux     -> dist/bootstrapper-linux"
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o dist/bootstrapper-linux ./cmd/linux

echo "windows   -> dist/bootstrapper.exe"
cp dist/bootstrapper-linux cmd/windows/linux.bin
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o dist/bootstrapper.exe ./cmd/windows

ls -lh dist
