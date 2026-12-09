package catalog

type Tool struct {
	Name   string   // menu label
	Bin    string   // binary to check if already installed
	Apt    string   // space-separated apt packages
	Pacman string   // space-separated pacman packages
	Script string   // embedded script when the repo lacks it
	Deps   []string // IDs installed before this one
	Hidden bool     // dependency only, not shown in the menu
}

var Tools = map[string]Tool{
	// --- hidden building blocks ---
	"git":   {Name: "git", Bin: "git", Apt: "git", Pacman: "git", Hidden: true},
	"curl":  {Name: "curl", Bin: "curl", Apt: "curl", Pacman: "curl", Hidden: true},
	"unzip": {Name: "unzip", Bin: "unzip", Apt: "unzip", Pacman: "unzip", Hidden: true},
	"build": {Name: "build tools", Bin: "make", Apt: "build-essential", Pacman: "base-devel", Hidden: true}, // gcc for treesitter parsers

	// --- cli tools ---
	"zsh":      {Name: "zsh", Bin: "zsh", Apt: "zsh", Pacman: "zsh"},
	"fzf":      {Name: "fzf", Bin: "fzf", Apt: "fzf", Pacman: "fzf"},
	"zoxide":   {Name: "zoxide", Bin: "zoxide", Apt: "zoxide", Pacman: "zoxide"},
	"ripgrep":  {Name: "ripgrep", Bin: "rg", Apt: "ripgrep", Pacman: "ripgrep"},
	"fd":       {Name: "fd", Bin: "fd", Apt: "fd-find", Pacman: "fd"}, // ubuntu binary is fdfind
	"bat":      {Name: "bat", Bin: "bat", Apt: "bat", Pacman: "bat"},  // ubuntu binary is batcat
	"eza":      {Name: "eza", Bin: "eza", Apt: "eza", Pacman: "eza"},
	"node":     {Name: "node", Bin: "node", Apt: "nodejs npm", Pacman: "nodejs npm"},
	"go":       {Name: "go", Bin: "go", Pacman: "go", Script: "go.sh", Deps: []string{"curl"}},
	"uv":       {Name: "uv", Bin: "uv", Pacman: "uv", Script: "uv.sh", Deps: []string{"curl"}, Hidden: true}, // arch repo; official installer on ubuntu
	"python":   {Name: "python (via uv)", Script: "python.sh", Deps: []string{"uv"}},
	"lazygit":  {Name: "lazygit", Bin: "lazygit", Pacman: "lazygit", Script: "lazygit.sh", Deps: []string{"git", "curl"}},
	"starship": {Name: "starship", Bin: "starship", Pacman: "starship", Script: "starship.sh", Deps: []string{"curl"}},
	"tree-sitter": {Name: "tree-sitter cli", Bin: "tree-sitter", Pacman: "tree-sitter-cli",
		Script: "tree-sitter.sh", Deps: []string{"node"}, Hidden: true}, // npm install on ubuntu

	// --- neovim and what the config needs ---
	"neovim": {Name: "neovim", Bin: "nvim", Pacman: "neovim", Script: "neovim.sh",
		Deps: []string{"git", "curl", "unzip", "build", "ripgrep", "fd", "node", "tree-sitter", "lazygit"}},
	//                lazy.nvim  mason  mason  parsers  telescope  telescope  copilot/LSPs  treesitter  lazygit.lua

	// --- bundles: no packages, just deps ---
}

type Bundle struct {
	Title    string
	Packages []string
}

var Base = Bundle{Title: "base", Packages: []string{"git", "curl", "unzip", "build"}}
var Bundles = map[string]Bundle{
	"shell": {Title: "★ shell setup", Packages: []string{"zsh", "fzf", "zoxide", "bat", "eza", "starship"}},
	"full":  {Title: "★ everything", Packages: []string{"shell", "neovim", "go"}},
}
