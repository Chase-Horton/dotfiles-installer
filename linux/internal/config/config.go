// Package config holds every location and URL the bootstrapper uses.
package config

import (
	"os"
	"path/filepath"
	"strings"
)

// --- locations ("~" is expanded by Path) ---
const (
	DotfilesDir = "~/.dotfiles"         // the dotfiles repo checkout
	BackupDir   = "~/.dotfiles-backups" // anything replaced gets copied here first
)

// --- download urls ---
const (
	NeovimReleases = "https://github.com/neovim/neovim/releases/latest/download" // + /nvim-linux-<arch>.tar.gz
	StarshipSh     = "https://starship.rs/install.sh"
	LazygitAPI     = "https://api.github.com/repos/jesseduffield/lazygit/releases/latest" // tag -> asset url
	GoVersions     = "https://go.dev/dl/?mode=json"                                       // newest go version
	GoDownloads    = "https://go.dev/dl"                                                  // + /<ver>.linux-<arch>.tar.gz
	FiraCodeZip    = "https://github.com/ryanoasis/nerd-fonts/releases/latest/download/FiraCode.zip"
	RustupSh       = "https://sh.rustup.rs"
	UvSh           = "https://astral.sh/uv/install.sh"
)

// ScriptEnv is how the embedded scripts get the urls, so they live only here.
func ScriptEnv() []string {
	return []string{
		"NEOVIM_RELEASES=" + NeovimReleases,
		"STARSHIP_SH=" + StarshipSh,
		"LAZYGIT_API=" + LazygitAPI,
		"GO_VERSIONS=" + GoVersions,
		"GO_DOWNLOADS=" + GoDownloads,
		"FIRACODE_ZIP=" + FiraCodeZip,
		"RUSTUP_SH=" + RustupSh,
		"UV_SH=" + UvSh,
	}
}

// Path expands a leading "~" to the home directory.
func Path(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			return filepath.Join(home, p[1:])
		}
	}
	return p
}
