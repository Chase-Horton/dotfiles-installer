package files

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/chase-horton/dotfiles/linux/internal/config"
)

func TestDeployFolder(t *testing.T) {
	h := fakeHome(t)
	repo := filepath.Join(h, "repo/configs")
	write(t, filepath.Join(repo, "nvim/init.lua"), "repo")
	write(t, filepath.Join(h, ".config/nvim/init.lua"), "mine") // existing hand-made config
	d := config.Dotfile{Name: "neovim", Src: "nvim", Link: "~/.config/nvim"}

	res, err := Deploy(repo, d)
	if err != nil {
		t.Fatal(err)
	}
	link, dest := filepath.Join(h, ".config/nvim"), filepath.Join(h, ".dotfiles/nvim")
	if !pointsAt(link, dest) {
		t.Fatal("link not pointing at the live copy")
	}
	if read(t, filepath.Join(link, "init.lua")) != "repo" {
		t.Error("link doesn't show the repo config")
	}
	if len(res.Backups) != 1 || read(t, filepath.Join(res.Backups[0], "init.lua")) != "mine" {
		t.Fatalf("old config not backed up: %v", res.Backups)
	}

	// edits through the link land in the live copy; a re-run backs that up, not the symlink
	write(t, filepath.Join(link, "init.lua"), "edited")
	res, err = Deploy(repo, d)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Backups) != 1 || read(t, filepath.Join(res.Backups[0], "init.lua")) != "edited" {
		t.Errorf("re-run should back up only the edited live copy: %v", res.Backups)
	}
	if !pointsAt(link, dest) || read(t, filepath.Join(link, "init.lua")) != "repo" {
		t.Error("re-run didn't restore the repo config")
	}
}

func TestDeployFile(t *testing.T) {
	h := fakeHome(t)
	repo := filepath.Join(h, "repo/configs")
	write(t, filepath.Join(repo, ".zshrc"), "repo")
	d := config.Dotfile{Name: "zsh", Src: ".zshrc", Link: "~/.zshrc"}

	res, err := Deploy(repo, d) // nothing there yet: no backups
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Backups) != 0 || read(t, filepath.Join(h, ".zshrc")) != "repo" {
		t.Errorf("fresh file deploy wrong: %+v", res)
	}
	if _, err := Deploy(repo, config.Dotfile{Src: "missing", Link: "~/x"}); err == nil {
		t.Error("missing source should fail")
	}
	if _, err := os.Lstat(filepath.Join(h, "x")); err == nil {
		t.Error("failed deploy still created a link")
	}
}
