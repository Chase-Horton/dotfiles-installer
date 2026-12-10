package catalog

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

type Tool struct {
	ID     string
	Name   string   // menu label
	Bin    string   // binary to check if already installed
	Apt    string   // space-separated apt packages
	Pacman string   // space-separated pacman packages
	Script string   // embedded script when the repo lacks it
	Deps   []string // IDs installed before this one
	Hidden bool     // dependency only, not shown in the menu
	WSL    bool     // only installed when running under WSL
}

var Tools = map[string]Tool{
	// --- hidden building blocks ---
	"git":   {Name: "git", Bin: "git", Apt: "git", Pacman: "git", Hidden: true},
	"curl":  {Name: "curl", Bin: "curl", Apt: "curl", Pacman: "curl", Hidden: true},
	"unzip": {Name: "unzip", Bin: "unzip", Apt: "unzip", Pacman: "unzip", Hidden: true},
	"build": {Name: "build tools", Bin: "make", Apt: "build-essential", Pacman: "base-devel", Hidden: true}, // gcc for treesitter parsers
	"wget":  {Name: "wget", Bin: "wget", Apt: "wget", Pacman: "wget", Hidden: true},
	"zip":   {Name: "zip", Bin: "zip", Apt: "zip", Pacman: "zip", Hidden: true},
	"tmux":  {Name: "tmux", Bin: "tmux", Apt: "tmux", Pacman: "tmux", Hidden: true},
	"btop":  {Name: "btop", Bin: "btop", Apt: "btop", Pacman: "btop", Hidden: true},
	"gh":    {Name: "github cli", Bin: "gh", Apt: "gh", Pacman: "github-cli", Hidden: true},
	"gnupg": {Name: "gnupg", Bin: "gpg", Apt: "gnupg", Pacman: "gnupg", Hidden: true}, // gopass encrypts with gpg

	// --- wsl only ---
	"win32yank": {Name: "win32yank", Bin: "win32yank.exe", Script: "win32yank.sh",
		Deps: []string{"curl", "unzip"}, Hidden: true, WSL: true}, // nvim clipboard <-> windows
	"wslview": {Name: "wslview", Bin: "wslview", Apt: "wslu", Script: "wslview.sh",
		Hidden: true, WSL: true}, // open links in the windows browser (gh auth login); arch gets a small script

	// --- cli tools ---
	"zsh":        {Name: "zsh", Bin: "zsh", Apt: "zsh", Pacman: "zsh"},
	"fzf":        {Name: "fzf", Bin: "fzf", Apt: "fzf", Pacman: "fzf"},
	"zoxide":     {Name: "zoxide", Bin: "zoxide", Apt: "zoxide", Pacman: "zoxide"},
	"ripgrep":    {Name: "ripgrep", Bin: "rg", Apt: "ripgrep", Pacman: "ripgrep"},
	"fd":         {Name: "fd", Bin: "fd", Apt: "fd-find", Pacman: "fd"}, // ubuntu binary is fdfind
	"bat":        {Name: "bat", Bin: "bat", Apt: "bat", Pacman: "bat"},  // ubuntu binary is batcat
	"eza":        {Name: "eza", Bin: "eza", Apt: "eza", Pacman: "eza"},
	"jq":         {Name: "jq", Bin: "jq", Apt: "jq", Pacman: "jq"},
	"git-delta":  {Name: "git-delta", Bin: "delta", Apt: "git-delta", Pacman: "git-delta"},
	"direnv":     {Name: "direnv", Bin: "direnv", Apt: "direnv", Pacman: "direnv"},
	"shellcheck": {Name: "shellcheck", Bin: "shellcheck", Apt: "shellcheck", Pacman: "shellcheck"},
	"just":       {Name: "just", Bin: "just", Apt: "just", Pacman: "just"},
	"yazi": {Name: "yazi", Bin: "yazi", Pacman: "yazi", Script: "yazi.sh",
		Deps: []string{"curl", "unzip"}}, // terminal file manager; github release on ubuntu
	"fnm": {Name: "fnm", Bin: "fnm", Pacman: "fnm", Script: "fnm.sh",
		Deps: []string{"curl", "unzip"}, Hidden: true}, // node version manager; github release on ubuntu
	"node": {Name: "node (via fnm)", Script: "node.sh", Deps: []string{"fnm"}}, // no Bin: apt's node 18 mustn't count; the script is idempotent
	"pnpm": {Name: "pnpm", Bin: "pnpm", Script: "pnpm.sh",
		Deps: []string{"curl", "node"}}, // standalone build on every distro: arch's package pulls in system node
	"go": {Name: "go", Bin: "go", Pacman: "go", Script: "go.sh", Deps: []string{"curl"}},
	"rust": {Name: "rust (via rustup)", Bin: "cargo", Script: "rust.sh",
		Deps: []string{"curl", "build"}}, // rustup on every distro: arch's rust package can't add rust-analyzer; cc is the linker
	"uv":       {Name: "uv", Bin: "uv", Pacman: "uv", Script: "uv.sh", Deps: []string{"curl"}, Hidden: true}, // arch repo; official installer on ubuntu
	"python":   {Name: "python (via uv)", Script: "python.sh", Deps: []string{"uv"}},
	"lazygit":  {Name: "lazygit", Bin: "lazygit", Pacman: "lazygit", Script: "lazygit.sh", Deps: []string{"git", "curl"}},
	"starship": {Name: "starship", Bin: "starship", Pacman: "starship", Script: "starship.sh", Deps: []string{"curl"}},
	"tldr": {Name: "tldr (tealdeer)", Bin: "tldr", Pacman: "tealdeer", Script: "tldr.sh",
		Deps: []string{"curl"}}, // ubuntu's tealdeer 1.6 downloads pages from a url that's gone: github release
	"tokei": {Name: "tokei", Bin: "tokei", Pacman: "tokei", Script: "tokei.sh",
		Deps: []string{"rust"}}, // no apt package or release binaries: cargo install
	"gopass": {Name: "gopass", Bin: "gopass", Pacman: "gopass", Script: "gopass.sh",
		Deps: []string{"git", "curl", "gnupg"}}, // apt's gopass is ancient/unrelated: github release
	"tree-sitter": {Name: "tree-sitter cli", Bin: "tree-sitter", Pacman: "tree-sitter-cli",
		Script: "tree-sitter.sh", Deps: []string{"curl"}, Hidden: true}, // github release on ubuntu
	"azure-cli": {Name: "azure-cli (az + devops)", Bin: "az", Script: "azure-cli.sh",
		Deps: []string{"uv"}}, // uv tool on every distro: apt needs microsoft's repo, arch's is aur-only; adds the azure-devops extension
	"tick": {Name: "tick (tk)", Bin: "tk", Script: "tick.sh",
		Deps: []string{"curl"}}, // no distro package: github release; on WSL also a `tk serve` user service for the windows app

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

var Base = Bundle{Title: "base", Packages: []string{
	"git", "curl", "unzip", "build", "wget", "zip", "tmux", "btop", "gh",
	"win32yank", "wslview", // skipped outside WSL
}}
var Bundles = map[string]Bundle{
	"shell": {Title: "★ shell setup", Packages: []string{"zsh", "fzf", "zoxide", "bat", "eza", "starship", "tldr", "jq", "git-delta", "direnv", "shellcheck", "just", "yazi"}},
	"full":  {Title: "★ everything", Packages: []string{"shell", "neovim", "go", "python", "rust", "tokei", "gopass", "pnpm"}},
}

func init() { // map keys are the IDs; copy them in so a Tool knows its own
	for id, t := range Tools {
		t.ID = id
		Tools[id] = t
	}
}

// Resolve expands bundles and deps into an install order: Base first,
// every dependency before the tool that needs it, nothing twice.
// WSL-only tools are dropped unless wsl is true.
func Resolve(ids []string, wsl bool) ([]Tool, error) {
	var plan []Tool
	seen := map[string]bool{}
	visiting := map[string]bool{} // cycle guard

	var visit func(id string) error
	visit = func(id string) error {
		if seen[id] {
			return nil
		}
		if visiting[id] {
			return fmt.Errorf("dependency cycle at %q", id)
		}
		visiting[id] = true
		defer delete(visiting, id)

		if b, ok := Bundles[id]; ok {
			for _, p := range b.Packages {
				if err := visit(p); err != nil {
					return err
				}
			}
			seen[id] = true
			return nil
		}
		t, ok := Tools[id]
		if !ok {
			return fmt.Errorf("unknown tool or bundle %q", id)
		}
		if t.WSL && !wsl {
			seen[id] = true
			return nil
		}
		for _, d := range t.Deps {
			if err := visit(d); err != nil {
				return err
			}
		}
		seen[id] = true
		plan = append(plan, t)
		return nil
	}

	for _, id := range append(slices.Clone(Base.Packages), ids...) {
		if err := visit(id); err != nil {
			return nil, err
		}
	}
	return plan, nil
}

// MenuTools is every visible tool, sorted by ID.
func MenuTools() []Tool {
	var out []Tool
	for _, t := range Tools {
		if !t.Hidden {
			out = append(out, t)
		}
	}
	slices.SortFunc(out, func(a, b Tool) int { return strings.Compare(a.ID, b.ID) })
	return out
}

// BundleIDs returns bundle IDs, sorted.
func BundleIDs() []string {
	ids := slices.Collect(maps.Keys(Bundles))
	slices.Sort(ids)
	return ids
}
