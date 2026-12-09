package dotrepo

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func run(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}

func TestSync(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HOME", h)
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t"} {
		t.Setenv(k, v)
	}
	origin := filepath.Join(h, "origin")
	os.MkdirAll(origin, 0o755)
	run(t, origin, "init", "-q", "-b", "main")
	os.WriteFile(filepath.Join(origin, ".zshrc"), []byte("v1"), 0o644)
	run(t, origin, "add", ".")
	run(t, origin, "commit", "-qm", "v1")

	dir := filepath.Join(h, ".dotfiles")
	os.MkdirAll(dir, 0o755) // the old copied configs
	os.WriteFile(filepath.Join(dir, ".zshrc"), []byte("old copy"), 0o644)

	res, err := Sync(dir, origin)
	if err != nil || res.Action != "cloned" || res.Backup == "" {
		t.Fatalf("first sync: %+v %v", res, err)
	}
	if b, _ := os.ReadFile(filepath.Join(res.Backup, ".zshrc")); string(b) != "old copy" {
		t.Errorf("old copy not kept: %q", b)
	}

	if res, err := Sync(dir, origin); err != nil || res.Action != "up to date" {
		t.Errorf("second sync: %+v %v", res, err)
	}

	os.WriteFile(filepath.Join(origin, ".zshrc"), []byte("v2"), 0o644)
	run(t, origin, "commit", "-qam", "v2")
	if res, err := Sync(dir, origin); err != nil || res.Action != "updated" {
		t.Errorf("pull: %+v %v", res, err)
	}

	os.WriteFile(filepath.Join(dir, ".zshrc"), []byte("my edit"), 0o644)
	if res, err := Sync(dir, origin); err != nil || !strings.HasPrefix(res.Action, "local changes") {
		t.Errorf("dirty: %+v %v", res, err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, ".zshrc")); string(b) != "my edit" {
		t.Error("local edit lost")
	}
}
