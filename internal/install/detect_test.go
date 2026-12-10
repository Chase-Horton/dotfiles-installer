package install

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOnPathSkipsWindowsFolders(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "mytool")
	if err := os.WriteFile(exe, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", t.TempDir()) // keep the real ~/.local/bin out of it

	t.Setenv("PATH", dir)
	if !onPath("mytool") {
		t.Error("tool on PATH not found")
	}
	old := windowsDirs
	windowsDirs = dir
	t.Cleanup(func() { windowsDirs = old })
	if onPath("mytool") {
		t.Error("found a tool under /mnt/, which on WSL is a Windows folder")
	}
	t.Setenv("PATH", "")
	if onPath("mytool") {
		t.Error("found a tool that isn't on PATH")
	}
}
