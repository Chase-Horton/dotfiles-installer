package files

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/chase-horton/bootstrapper/internal/config"
)

func TestDeployFolder(t *testing.T) {
	h := fakeHome(t)
	dots := filepath.Join(h, ".dotfiles")
	write(t, filepath.Join(dots, "nvim/init.lua"), "repo")
	write(t, filepath.Join(h, ".config/nvim/init.lua"), "mine") // existing hand-made config
	d := config.Dotfile{Name: "neovim", Src: "nvim", Link: "~/.config/nvim"}

	res, err := Deploy(dots, d)
	if err != nil {
		t.Fatal(err)
	}
	link, target := filepath.Join(h, ".config/nvim"), filepath.Join(dots, "nvim")
	if !pointsAt(link, target) || read(t, filepath.Join(link, "init.lua")) != "repo" {
		t.Fatal("link not pointing at the repo config")
	}
	if len(res.Backups) != 1 || read(t, filepath.Join(res.Backups[0], "init.lua")) != "mine" {
		t.Fatalf("old config not backed up: %v", res.Backups)
	}

	// edits through the link land in the repo; a re-run changes nothing
	write(t, filepath.Join(link, "init.lua"), "edited")
	res, err = Deploy(dots, d)
	if err != nil || !res.Already || len(res.Backups) != 0 {
		t.Fatalf("re-run should be a no-op: %+v %v", res, err)
	}
	if read(t, filepath.Join(target, "init.lua")) != "edited" {
		t.Error("edit didn't land in the repo")
	}
}

func TestDeployFile(t *testing.T) {
	h := fakeHome(t)
	dots := filepath.Join(h, ".dotfiles")
	write(t, filepath.Join(dots, ".zshrc"), "repo")
	d := config.Dotfile{Name: "zsh", Src: ".zshrc", Link: "~/.zshrc"}

	res, err := Deploy(dots, d) // nothing there yet: no backups
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Backups) != 0 || read(t, filepath.Join(h, ".zshrc")) != "repo" {
		t.Errorf("fresh file deploy wrong: %+v", res)
	}
	if _, err := Deploy(dots, config.Dotfile{Src: "missing", Link: "~/x"}); err == nil {
		t.Error("missing source should fail")
	}
	if _, err := os.Lstat(filepath.Join(h, "x")); err == nil {
		t.Error("failed deploy still created a link")
	}
}
