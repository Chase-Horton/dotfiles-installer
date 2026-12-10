// Package config holds every location and URL the bootstrapper uses.
package config

import (
	"os"
	"path/filepath"
	"strings"
)

// --- locations ("~" is expanded by Path) ---
const (
	DotfilesDir = "~/.dotfiles"         // git clone of DotfilesRepo; apps are symlinked into it
	BackupDir   = "~/.dotfiles-backups" // anything replaced gets copied here first
)

// DotfilesRepo holds only the configs, so ~/.dotfiles can be committed and
// pushed after editing a config.
const DotfilesRepo = "https://github.com/chase-horton/dotfiles.git"

// Dotfile is one config, a folder or a single file, in the dotfiles repo,
// symlinked to where its app reads it.
type Dotfile struct {
	Name string // label in the output
	Src  string // path inside the dotfiles repo
	Link string // where the app expects it
	Tool string // catalog ID: only set up when this tool is in the plan; "" = always
}

var Dotfiles = []Dotfile{
	{Name: "neovim", Src: "nvim", Link: "~/.config/nvim", Tool: "neovim"},
	{Name: "zsh", Src: ".zshrc", Link: "~/.zshrc", Tool: "zsh"},
	{Name: "tmux", Src: "tmux", Link: "~/.config/tmux", Tool: "tmux"},
}

// --- windows side ---
const (
	TerminalFont = "FiraCode Nerd Font Mono" // family set on the distro's Windows Terminal profile (Mono: icons stay one cell wide)
	FontPrefix   = "FiraCodeNerdFont"        // files installed from FiraCodeZip: FiraCodeNerdFont-*.ttf and FiraCodeNerdFontMono-*.ttf
)

// --- download urls ---
const (
	NeovimReleases     = "https://github.com/neovim/neovim/releases/latest/download" // + /nvim-linux-<arch>.tar.gz
	StarshipSh         = "https://starship.rs/install.sh"
	LazygitAPI         = "https://api.github.com/repos/jesseduffield/lazygit/releases/latest" // tag -> asset url
	GoVersions         = "https://go.dev/dl/?mode=json"                                       // newest go version
	GoDownloads        = "https://go.dev/dl"                                                  // + /<ver>.linux-<arch>.tar.gz
	FiraCodeZip        = "https://github.com/ryanoasis/nerd-fonts/releases/latest/download/FiraCode.zip"
	RustupSh           = "https://sh.rustup.rs"
	UvSh               = "https://astral.sh/uv/install.sh"
	TealdeerReleases   = "https://github.com/tealdeer-rs/tealdeer/releases/latest/download"    // + /tealdeer-linux-<arch>-musl
	FnmReleases        = "https://github.com/Schniz/fnm/releases/latest/download"              // + /fnm-linux.zip or /fnm-arm64.zip
	PnpmReleases       = "https://github.com/pnpm/pnpm/releases/latest/download"               // + /pnpm-linux-<arch>.tar.gz
	TreeSitterReleases = "https://github.com/tree-sitter/tree-sitter/releases/latest/download" // + /tree-sitter-linux-<arch>.gz
	GopassAPI          = "https://api.github.com/repos/gopasspw/gopass/releases/latest"        // tag -> asset url
	YaziReleases       = "https://github.com/sxyazi/yazi/releases/latest/download"             // + /yazi-<target>.zip
	Win32yankZip       = "https://github.com/equalsraf/win32yank/releases/latest/download/win32yank-x64.zip"
	TickAPI            = "https://api.github.com/repos/Chase-Horton/tick/releases/latest" // tag -> linux cli and windows desktop app urls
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
		"WIN32YANK_ZIP=" + Win32yankZip,
		"GOPASS_API=" + GopassAPI,
		"TEALDEER_RELEASES=" + TealdeerReleases,
		"FNM_RELEASES=" + FnmReleases,
		"PNPM_RELEASES=" + PnpmReleases,
		"TREE_SITTER_RELEASES=" + TreeSitterReleases,
		"YAZI_RELEASES=" + YaziReleases,
		"TICK_API=" + TickAPI,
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
