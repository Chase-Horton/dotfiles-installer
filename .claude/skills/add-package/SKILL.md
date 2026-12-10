---
name: add-package
description: How to add a new tool/package to this bootstrapper's installer (catalog entry, install script, download URL, bundle, README). Use this whenever the user asks to add, install, include, support, or swap the install method of any CLI tool, language, or app in the installer — e.g. "add btop", "can we install lazydocker too", "put zellij in the shell bundle", "install X from GitHub releases instead of apt". Read it BEFORE searching the codebase; it lists every file to touch so no exploration is needed.
---

# Adding a package to the bootstrapper

This skill exists so you don't have to explore the repo. Everything below is already verified against the code. Only open the files you are about to edit, and only the parts named here.

## First: is it an installer package at all?

Neovim plugins (anything `*.nvim` / a GitHub repo of Lua/Vimscript), zsh plugins, and tool *configuration* are **not** installer changes. They live in the separate dotfiles repo, cloned at `~/.dotfiles` (`~/.config/nvim` links into it):
- nvim plugin → new spec file `~/.dotfiles/nvim/lua/plugins/<name>.lua` (lazy.nvim; one `return { { ... } }` per file, end-of-line comments like the others). Lazy updates `nvim/lazy-lock.json` itself.
- keymaps → add a row to `~/.dotfiles/hotkeys.md`; leader groups are in `nvim/lua/plugins/which-key.lua` (`<leader>c` code, `g` git, `a` ai, `d` diagnostics…).
- Install/verify headlessly: `nvim --headless "+Lazy! install" +qa`, then `"+Lazy! build <plugin>"`. A `build = function() vim.fn["x#y"]() end` fails on lazy-loaded (`ft`/`cmd`) plugins with E117; use the plugin's shell build script instead.
- WSL facts the installer already guarantees: `wslview` is installed (base set), `appendWindowsPath=false` so Windows exes must be called by full `/mnt/c/...` path, and `networkingMode=mirrored` so Windows reaches WSL servers on `localhost`.

Only touch the installer if the plugin needs a new system binary (then add that binary as a package below).

## The files (and nothing else)

| # | File | When | What |
|---|---|---|---|
| 1 | `internal/catalog/catalog.go` | always | Add an entry to the `Tools` map |
| 2 | `internal/install/scripts/<id>.sh` | apt **or** pacman lacks a usable package | Install script, embedded automatically (`//go:embed scripts/*.sh` in `runner.go`) |
| 3 | `internal/config/config.go` | script downloads something | URL const in the `download urls` block **and** a `"NAME=" + Const` line in `ScriptEnv()` |
| 4 | `internal/catalog/catalog.go` → `Bundles` | tool belongs in `shell` or `full` | Append the ID to the bundle's `Packages` |
| 5 | `README.md` | always for visible tools | Row in the `### Tools` table; update `### Bundles` table if bundled; optional usage section |
| 6 | `internal/install/detect.go` → `extraDirs` | binary lands in a dir not already listed | Rarely needed: `~/.local/bin`, `~/.cargo/bin`, `~/go/bin`, `/usr/local/go/bin`, `/opt/nvim-linux-x86_64/bin` and `/usr/local/bin` (on PATH) are covered |
| 7 | `internal/config/config.go` → `Dotfiles` | tool has a config in the dotfiles repo | `{Name, Src, Link, Tool: "<id>"}` |

You do **not** need to touch: `runner.go`, `pkgmgr.go`, `cmd/linux/main.go`, the menu/UI, `build.sh`, the Windows build. The menu (`MenuTools`), dep ordering (`Resolve`), already-installed detection and script execution are all driven by the catalog entry.

## Step 1: the catalog entry

```go
type Tool struct {
	Name   string   // menu label, e.g. "rust (via rustup)"
	Bin    string   // binary looked up on PATH + extraDirs to decide "already installed"
	Apt    string   // space-separated apt packages ("" = none / unusable)
	Pacman string   // space-separated pacman packages
	Script string   // "<id>.sh" in internal/install/scripts/
	Deps   []string // catalog IDs installed first
	Hidden bool     // dependency only, not in the menu
	WSL    bool     // only on WSL
}
```

How the runner picks the install method (`runner.go: cmdFor`): **if the current distro's package field is non-empty it uses the package manager, otherwise it runs `Script`.** So:

- Package on both distros → set `Apt` + `Pacman`, no script. One-liner, goes in the `// --- cli tools ---` aligned block:
  `"jq": {Name: "jq", Bin: "jq", Apt: "jq", Pacman: "jq"},`
- Arch has it, Ubuntu's is missing/ancient/broken → set `Pacman`, leave `Apt` empty, add `Script`. Multi-line entry with a trailing comment saying *why* apt isn't used:
  ```go
  "yazi": {Name: "yazi", Bin: "yazi", Pacman: "yazi", Script: "yazi.sh",
  	Deps: []string{"curl", "unzip"}}, // terminal file manager; github release on ubuntu
  ```
- Script on every distro (e.g. upstream installer is the only good path) → no `Apt`/`Pacman`, just `Script`; comment why.

Rules that matter:
- `Bin` is the actual binary name (`git-delta` → `delta`, `ripgrep` → `rg`). Leave `Bin` empty only if the script is idempotent and a stale system copy must not count (see `node`).
- `Deps`: add `"curl"` if the script downloads, `"unzip"` for .zip assets, `"git"`, `"build"` (gcc/make), `"rust"` for `cargo install`, `"node"` for npm-based. Base packages (git, curl, unzip, build, wget, zip, tmux, btop, gh) are always installed first anyway, but list what the script really uses — it keeps the dep graph honest and the "skipped (needs X)" message correct.
- The map key is the ID (lowercase, hyphenated); `init()` copies it into `Tool.ID`. The script is named `<id>.sh` by convention.
- Ask yourself whether Ubuntu's apt version is actually usable (old versions are common: tealdeer, gopass, nodejs were all rejected). If unsure, say so to the user rather than guessing.

## Step 2: the install script (only if needed)

Conventions, copy them exactly:

```bash
#!/usr/bin/env bash
set -euo pipefail
# <one line: why a script, e.g. "ubuntu has no package; arch uses foo from pacman">
case "$(uname -m)" in x86_64) arch=x86_64 ;; aarch64) arch=aarch64 ;; *) echo "unsupported arch $(uname -m)" >&2; exit 1 ;; esac
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
curl -fsSL "${FOO_RELEASES:?run via bootstrapper}/foo-$arch.tar.gz" | tar -C "$tmp" -xz foo
install -Dm 755 "$tmp/foo" "$HOME/.local/bin/foo"
```

- **Never hardcode URLs.** Read them from env with `${VAR:?run via bootstrapper}`; the URL lives in `config.go`.
- Map `uname -m` to whatever the upstream asset names use (`amd64`/`arm64`, `x64`/`arm64`, rust triples like `x86_64-unknown-linux-gnu`, musl variants…).
- Install location: prefer `~/.local/bin` (no sudo). For `/usr/local/bin` use `SUDO=$([ "$(id -u)" -eq 0 ] || echo sudo)` and `$SUDO install -m 755 …`.
- Script runs with `bash -c`, cwd unspecified, stdin attached, output captured to the log (only last 15 lines shown on failure). It must be idempotent-safe to re-run.
- When the asset name contains a version (no stable `latest/download` URL), use the GitHub API pattern from `gopass.sh` / `lazygit.sh`:
  ```bash
  url=$(curl -fsSL "${FOO_API:?run via bootstrapper}" | grep -oE "https://[^\"]*-linux-$arch\.tar\.gz\"" | tr -d '"' | head -1)
  [ -n "$url" ] || { echo "no foo release asset for $arch" >&2; exit 1; }
  ```
- `cargo install`: use `"$HOME/.cargo/bin/cargo" install --locked --root "$HOME/.local" <crate>` (see `tokei.sh`); dep `"rust"`.
- If the tool depends on something just installed in `~/.local/bin`, `export PATH="$HOME/.local/bin:$PATH"` first (see `node.sh`).

Existing scripts to crib from (read one, not all): release `.tar.gz` → `pnpm.sh`; release `.zip` → `yazi.sh`; GitHub API lookup → `gopass.sh`; official `curl | sh` installer → `starship.sh` / `uv.sh`; cargo → `tokei.sh`.

## Step 3: the URL in config.go

Two edits in `internal/config/config.go`, both in existing blocks:

```go
// in the `// --- download urls ---` const block (keep the = column aligned, gofmt does it):
FooReleases = "https://github.com/owner/foo/releases/latest/download" // + /foo-<arch>.tar.gz

// in ScriptEnv(), append:
"FOO_RELEASES=" + FooReleases,
```

Naming: `<Tool>Releases` for a `latest/download` base, `<Tool>API` for the GitHub API `releases/latest` endpoint, `<Tool>Sh` for an installer script URL. Env var is the SCREAMING_SNAKE version. The trailing comment shows what the script appends.

## Step 4: bundles

In `catalog.go`, `Bundles`:
- `shell` = small everyday CLI tools.
- `full` = `shell` + languages/heavier tools (neovim, go, python, rust, tokei, gopass, pnpm).
Hidden deps don't go in bundles. If the user didn't say, pick the sensible bundle and mention it.

## Step 5: README.md

Grep for the headings rather than reading the whole file: `grep -n '^##' README.md`.
- `### Bundles` table: update the bundle's contents list if you added it to one.
- `### Tools` table: `| id | What it is (one short sentence; mention a differing binary name) | Where it comes from |`. "Where" phrasing used today: `Package` · `GitHub release, into ~/.local/bin. Package on Arch.` · `` `cargo install`, into ~/.local/bin. Installs rust first. Package on Arch. `` · `Official installer, into ~/.local/bin. Package on Arch.`
- If the tool needs a first-run step or shell hook, add a short section near `### First use of tldr, tokei and gopass` / `### Shell setup for the new tools`. Shell hooks themselves belong in the separate dotfiles repo (`.zshrc`), not here — tell the user if one is needed.

## Step 6: verify

```bash
gofmt -l ./internal          # must print nothing
go vet ./... && go test ./...
bash -n internal/install/scripts/<id>.sh   # syntax check
shellcheck internal/install/scripts/<id>.sh  # if installed
```

`catalog.Resolve` only catches a typo'd dep or bundle ID at runtime (`unknown tool or bundle "x"`), and no test covers it, so check by eye that every string you added to `Deps` or a bundle is a key in `Tools`.

Don't run the full installer to test (it needs sudo and changes the machine). If the user wants the script exercised, suggest running it by hand with the env var set, e.g. `FOO_RELEASES=https://… bash internal/install/scripts/foo.sh`.

## Checklist before finishing

- [ ] `Tools` entry: correct `Bin`, package names per distro, `Script`, `Deps`, why-comment if a package manager is skipped
- [ ] script (if any): `set -euo pipefail`, arch case, env-var URL with `:?`, temp dir trap, installs to `~/.local/bin` or `/usr/local/bin`
- [ ] `config.go`: const **and** `ScriptEnv()` line
- [ ] bundle updated (if applicable)
- [ ] README Tools row (+ Bundles row)
- [ ] gofmt / vet / test pass
