package files

import (
	"os"
	"path/filepath"
	"testing"
)

// fakeHome points ~ at a temp dir so tests never touch the real home.
func fakeHome(t *testing.T) string {
	h := t.TempDir()
	t.Setenv("HOME", h)
	return h
}

func write(t *testing.T, p, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o640); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCopy(t *testing.T) {
	h := fakeHome(t)
	src := filepath.Join(h, "src")
	write(t, filepath.Join(src, "a.txt"), "a")
	write(t, filepath.Join(src, "deep/er/b.txt"), "b")
	os.Symlink("a.txt", filepath.Join(src, "link"))

	dst := filepath.Join(h, "dst")
	if err := Copy("~/src", "~/dst"); err != nil {
		t.Fatal(err)
	}
	if read(t, filepath.Join(dst, "deep/er/b.txt")) != "b" {
		t.Error("nested file not copied")
	}
	if fi, _ := os.Stat(filepath.Join(dst, "a.txt")); fi.Mode().Perm() != 0o640 {
		t.Errorf("perm = %v, want 0640", fi.Mode().Perm())
	}
	if l, err := os.Readlink(filepath.Join(dst, "link")); err != nil || l != "a.txt" {
		t.Errorf("symlink not kept as symlink: %q %v", l, err)
	}
	if err := Copy(src, filepath.Join(src, "inner")); err == nil {
		t.Error("copy into itself should fail")
	}
}

func TestBackup(t *testing.T) {
	h := fakeHome(t)
	write(t, filepath.Join(h, ".config/nvim/init.lua"), "v1")

	first, err := Backup("~/.config/nvim")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(h, ".dotfiles-backups/nvim"); first != want {
		t.Errorf("backup at %s, want %s", first, want)
	}
	write(t, filepath.Join(h, ".config/nvim/init.lua"), "v2")
	second, err := Backup("~/.config/nvim")
	if err != nil {
		t.Fatal(err)
	}
	if second == first || read(t, filepath.Join(first, "init.lua")) != "v1" ||
		read(t, filepath.Join(second, "init.lua")) != "v2" {
		t.Error("second backup clobbered the first")
	}
}

func TestDelete(t *testing.T) {
	h := fakeHome(t)
	write(t, filepath.Join(h, "junk/x/y.txt"), "y")
	if err := Delete("~/junk"); err != nil {
		t.Fatal(err)
	}
	if exists(filepath.Join(h, "junk")) {
		t.Error("not deleted")
	}
	if err := Delete("~/missing"); err != nil {
		t.Errorf("missing path: %v", err)
	}
	os.MkdirAll(filepath.Join(h, ".dotfiles"), 0o755)
	for _, p := range []string{"/", "~", "~/.dotfiles", "~/.dotfiles-backups", filepath.Dir(h)} {
		if err := Delete(p); err == nil {
			t.Errorf("Delete(%q) should be refused", p)
		}
	}
	if !exists(filepath.Join(h, ".dotfiles")) {
		t.Error("dotfiles dir was deleted")
	}
}

func TestSymlink(t *testing.T) {
	h := fakeHome(t)
	target := filepath.Join(h, ".dotfiles/configs/.zshrc")
	write(t, target, "new")
	write(t, filepath.Join(h, ".zshrc"), "old")

	if err := Symlink("~/.dotfiles/configs/.zshrc", "~/.zshrc"); err != nil {
		t.Fatal(err)
	}
	if l, _ := os.Readlink(filepath.Join(h, ".zshrc")); l != target {
		t.Errorf("link -> %q, want %q", l, target)
	}
	if read(t, filepath.Join(h, ".dotfiles-backups/.zshrc")) != "old" {
		t.Error("old file not backed up")
	}
	// again: already correct, so no new backup
	if err := Symlink(target, "~/.zshrc"); err != nil {
		t.Fatal(err)
	}
	if n, _ := os.ReadDir(filepath.Join(h, ".dotfiles-backups")); len(n) != 1 {
		t.Errorf("%d backups, want 1", len(n))
	}
	// parent folders are created
	if err := Symlink(target, "~/.config/new/dir/link"); err != nil {
		t.Fatal(err)
	}
	if err := Symlink("~/nope", "~/x"); err == nil {
		t.Error("missing target should fail")
	}
}
