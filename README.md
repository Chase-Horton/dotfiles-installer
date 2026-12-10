# dotfiles-installer

dotfiles-installer sets up a fresh Linux or WSL machine from one menu. It installs a shell, dev tools and Neovim, and it links your dotfiles.

dotfiles-installer has a Linux build and a Windows build:

| Build | Release file | Runs on | What it does |
|---|---|---|---|
| Linux | `bootstrapper-linux` | Ubuntu, Debian or Arch, on bare metal or in WSL | Installs the tools, links the dotfiles and fixes the WSL settings. |
| Windows | `bootstrapper.exe` | Windows | Copies the Linux build into your WSL distro and runs it there. Then it sets up the Windows side: the font, Windows Terminal and `.wslconfig`. |

## Quick start

Each one-line command below downloads the latest release into a cache folder and runs it.

On Linux or inside WSL, run this in a terminal:

```sh
curl -fsSL https://raw.githubusercontent.com/Chase-Horton/dotfiles-installer/main/install.sh | sh
```

If the machine has no curl, use wget:

```sh
wget -qO- https://raw.githubusercontent.com/Chase-Horton/dotfiles-installer/main/install.sh | sh
```

On Windows, run this in PowerShell. WSL and a distro must already be installed, with `wsl --install`.

```powershell
irm https://raw.githubusercontent.com/Chase-Horton/dotfiles-installer/main/install.ps1 | iex
```

Pick tools in the menu, read the plan it prints, and answer `y`. You can run it again at any time. It skips anything already installed or linked.

### Passing flags

To pass flags through the Linux one-liner, put them after `sh -s --`:

```sh
curl -fsSL https://raw.githubusercontent.com/Chase-Horton/dotfiles-installer/main/install.sh | sh -s -- -only shell -dry-run
```

`irm | iex` can't pass flags, so on Windows turn the script into a script block and call it with the flags:

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/Chase-Horton/dotfiles-installer/main/install.ps1))) -only shell -dry-run
```

### Manual download

You can also download a build from the [latest release](https://github.com/Chase-Horton/dotfiles-installer/releases/latest) and run it yourself:

```sh
# Linux
chmod +x bootstrapper-linux && ./bootstrapper-linux
```

```powershell
# Windows
.\bootstrapper.exe
```

The install scripts save the Linux build as `~/.cache/dotfiles-installer/dotfiles-installer` and the Windows build as `%TEMP%\dotfiles-installer.exe`. Run those again to skip the download.

## Linux build

The Linux build supports Ubuntu and Debian, which use apt, and Arch, which uses pacman.

A run has six steps:

1. **Menu.** You pick bundles or single tools. The menu marks tools that are already installed.
2. **Plan.** The program prints the install order, including dependencies and the base set. Each line says whether the tool is present or will be installed. The plan also lists the dotfiles it will link and, on WSL, the `wsl.conf` changes.
3. **Confirm.** Nothing changes until you answer `y`.
4. **Install.** The program asks for your sudo password once and refreshes the package lists. Then it installs each tool and prints one status line per tool. When a tool fails, the program prints the last 15 lines of its output and skips every tool that depends on it.
5. **Dotfiles, git identity and WSL settings.**
6. **Log.** The full output of every command goes to `~/.cache/dotfiles-bootstrap.log`.

The program installs each tool with the distro's package manager when the package manager has it. Otherwise it runs a small install script built into the program, which uses the tool's official installer or GitHub release. Dependencies always install before the tools that need them.

### Linux flags

| Flag | Meaning |
|---|---|
| `-only shell,neovim` | Skip the menu and install these bundles or tools. |
| `-dry-run` | Print the plan and exit. |
| `-y` | Don't ask for confirmation. |
| `-list` | List the bundles and tools, then exit. |
| `-log FILE` | Write the full command output to FILE. The default is `~/.cache/dotfiles-bootstrap.log`. |
| `-no-dotfiles` | Install packages only and leave the configs alone. |
| `-configs DIR` | Link configs from a local folder instead of cloning the dotfiles repo. |
| `-repo URL` | Clone a different dotfiles repo into `~/.dotfiles`. |
| `-git-name`, `-git-email` | Set git's global `user.name` and `user.email`. |
| `-status`, `-from-windows` | Internal flags that the Windows build uses. |

## What gets installed

### Base set

Every run installs `git`, `curl`, `wget`, `unzip`, `zip`, the build tools, `tmux`, `btop` and `gh`, the GitHub CLI. The build tools are `build-essential` on Ubuntu and `base-devel` on Arch. On WSL the base set also includes `win32yank` and `wslview`, which the [WSL setup](#wsl-setup) section explains.

### Bundles

| Bundle | Contents |
|---|---|
| `shell` | zsh, fzf, zoxide, bat, eza, starship, tldr |
| `full` | Everything in `shell`, plus neovim, go, python, rust, tokei and gopass |

### Tools

| Tool | What it is | Where it comes from |
|---|---|---|
| zsh | Shell | Package |
| starship | Prompt | Official installer, into `~/.local/bin`. Package on Arch. |
| fzf | Fuzzy finder | Package |
| zoxide | `cd` that remembers folders, run as `z` | Package |
| ripgrep | Fast grep, run as `rg` | Package |
| fd | Fast find. The Ubuntu binary is `fdfind`. | Package |
| bat | `cat` with syntax highlighting. The Ubuntu binary is `batcat`. | Package |
| eza | `ls` replacement | Package |
| tldr | Short man pages built from examples, using the [tealdeer](https://github.com/tealdeer-rs/tealdeer) client | GitHub release, into `/usr/local/bin`. Package on Arch. |
| tokei | Counts lines of code per language | `cargo install`, into `~/.local/bin`. Installs rust first. Package on Arch. |
| gopass | Password manager that stores secrets with gpg and git | GitHub release, into `/usr/local/bin`. Installs gnupg first. Package on Arch. |
| node | Node.js and npm | Package |
| go | Go toolchain | Newest release from go.dev, into `/usr/local/go`. Package on Arch. |
| rust | rustup, cargo and rust-analyzer | rustup on every distro |
| python | Newest CPython, installed by `uv` | `uv python install --default` |
| lazygit | Git TUI | GitHub release. Package on Arch. |
| neovim | Editor. It also installs what the config needs: ripgrep, fd, node, the tree-sitter CLI, lazygit and the build tools. | GitHub release, into `/opt`. Package on Arch. |

### First use of tldr, tokei and gopass

tldr needs its pages downloaded once:

```sh
tldr --update
tldr tar
```

tokei runs in any project folder:

```sh
tokei .            # lines of code, comments and blanks per language
tokei -s code .    # sort by lines of code
```

gopass needs a GPG key and a password store. The [gopass setup docs](https://github.com/gopasspw/gopass/blob/master/docs/setup.md) cover every option.

```sh
# 1. Create a GPG key. Skip this if `gpg --list-secret-keys` already shows one.
gpg --full-generate-key          # RSA and RSA, 4096 bits, a strong passphrase

# 2a. Create a new store. Give it an empty, private git remote to sync to.
gopass setup --crypto gpg --storage gitfs
# 2b. Or clone an existing store.
gopass clone git@github.com:you/passwords.git

# 3. Use it.
gopass insert web/example.com
gopass show -c web/example.com   # copy the password to the clipboard
gopass sync                      # push and pull the store
```

On WSL, gpg must know which terminal to ask for your passphrase in. If passphrase prompts fail with "Inappropriate ioctl for device", add this line to the `.zshrc` in your dotfiles repo:

```sh
export GPG_TTY=$(tty)
```

## Dotfiles

The configs live in their own repo, [chase-horton/dotfiles](https://github.com/chase-horton/dotfiles). The program clones it to `~/.dotfiles` and symlinks each config to the path its app reads. When you edit `~/.config/nvim`, you edit the repo, so you can commit and push from `~/.dotfiles`.

- The program links only the configs for tools in the plan. Neovim's config links to `~/.config/nvim`, and the zsh config links to `~/.zshrc`.
- Before it replaces a file, the program copies it to `~/.dotfiles-backups`.
- Later runs pull the repo, unless it has local changes. A repo with local changes is left as it is.
- `-configs DIR` links from a local folder instead, and `-no-dotfiles` skips this whole step.

## WSL setup

On WSL, both builds change a few WSL settings. Each build backs up a file before it edits it, and leaves settings that are already correct alone.

### Distro settings in /etc/wsl.conf

The Linux build writes these settings with sudo:

```ini
[interop]
appendWindowsPath=false
[boot]
systemd=true
```

- **`appendWindowsPath=false`.** By default WSL adds the whole Windows `PATH` to Linux. Tab completion then scans `/mnt/c` over the slow bridge to the Windows filesystem, and a Windows `node.exe` or `python.exe` can run instead of the Linux one. With this setting off, `PATH` holds only Linux folders. Windows programs such as `explorer.exe` or `code` no longer run by name. Run them by full path, such as `/mnt/c/Windows/explorer.exe`, or open links and files with `wslview`.
- **`systemd=true`.** Services such as docker, ssh and cron start through systemd, as on any Linux machine. The program sets this only when the distro has systemd.

The settings take effect after WSL restarts. Run `wsl --shutdown` in Windows, then open the terminal again.

### WSL helpers

- **win32yank.** It goes into `~/.local/bin`. Neovim uses it to share the clipboard with Windows, so text you yank in Neovim pastes with Ctrl+V in Windows, and the reverse.
- **wslview.** It opens a URL or file in its default Windows app. `gh auth login` uses it to open your Windows browser. On Ubuntu it comes from the `wslu` package. On Arch it is a short script built into the program, which runs `explorer.exe` by its full path because Windows folders are not on `PATH`.

### Windows settings in %USERPROFILE%\.wslconfig

The Windows build writes these settings. They apply to every WSL 2 distro.

```ini
[wsl2]
networkingMode=mirrored
[experimental]
autoMemoryReclaim=gradual
```

- **`networkingMode=mirrored`.** WSL shares the Windows network instead of running behind its own virtual NAT. `localhost` works in both directions, so a dev server in WSL opens in your Windows browser, and WSL reaches services running on Windows. VPNs and IPv6 work as they do on Windows. This setting needs Windows 11 22H2, build 22621, or newer. On older Windows the program skips it.
- **`autoMemoryReclaim=gradual`.** The WSL virtual machine returns unused memory, such as file cache, to Windows over time. Without it, WSL keeps the RAM a big build used.

### Restarting WSL

Changes to either file apply only after `wsl --shutdown`. When anything changed, the Windows build asks before it runs that command, because the command stops every distro and closes every open WSL window. With `-y` it never restarts WSL. It prints the command for you to run.

## Windows build

The Windows build installs nothing on its own. It finds the distro, runs the Linux build inside it, and then makes the Windows changes. A run has seven steps:

1. **Check for WSL.** If `wsl.exe` or a distro is missing, the program prints the `wsl --install` command to run.
2. **Pick the distro.** The program uses your default distro, or the one you name with `-distro NAME`. It ignores Docker Desktop's internal distros.
3. **Copy in the Linux build.** It copies the Linux build to `~/.cache/dotfiles-bootstrap/bootstrapper` in the distro and checks the copy's sha256 hash.
4. **Show the menu.** It asks the distro what's installed, then shows the same menu as the Linux build, with the distro name in the header.
5. **Ask for your git name and email.** It fills in each answer from the distro's git config, or from Windows' git config when the distro has none. Press Enter to keep the filled-in value.
6. **Run the Linux build** in the distro. That run prints the plan, asks for your sudo password, installs the tools and links the dotfiles.
7. **Make the Windows changes:**
   - **Font.** It installs FiraCode Nerd Font, in the regular and Mono variants, for your user only, so it needs no admin rights. The Mono variant keeps icons one cell wide in the terminal.
   - **Windows Terminal.** On the distro's profile it sets the font and the starting folder, and makes the profile the default. The starting folder is your Linux home, `\\wsl$\<distro>\home\you`, which is faster than a folder under `/mnt/c`. It edits every install it finds: Store, Preview, Canary and unpackaged. It backs up `settings.json` first. If the profile doesn't exist yet, open Windows Terminal once and run the program again.
   - **`.wslconfig`.** The [Windows settings](#windows-settings-in-userprofilewslconfig) section describes these.
   - **Restart.** It offers to run `wsl --shutdown` when any WSL setting changed.

If you cancel in WSL, the program changes nothing on Windows either.

### Windows flags

| Flag | Meaning |
|---|---|
| `-distro NAME` | Set up this distro instead of the default one. |
| `-only shell,neovim` | Skip the menu. |
| `-dry-run` | Show the Linux plan and the Windows plan, and change nothing. |
| `-y` | Skip confirmation prompts. The git name and email come from the existing config, and WSL never restarts. |
| `-no-dotfiles` | Leave the configs alone. |
| `-no-font` | Skip the Nerd Font install and the Windows Terminal font setting. |
| `-no-windows` | Change nothing on Windows: no font, Windows Terminal or `.wslconfig` changes. |

## Building and releasing

```sh
./build.sh        # writes dist/bootstrapper-linux and dist/bootstrapper.exe
go test ./...
```

`build.sh` compiles the Linux build first and embeds it in the Windows build. Always build with the script.

To release, push a tag such as `v0.2.0`. The GitHub workflow compiles both builds, runs `go vet` and the tests, and attaches both binaries to a new release. The install scripts in [Quick start](#quick-start) then download that release.

### Adding a tool

Add an entry to `internal/catalog/catalog.go`. Give it the apt package, the pacman package, or both. If a package manager lacks the tool, add a script to `internal/install/scripts/`. List the tool's dependencies in `Deps`, and add it to a bundle if it belongs in one. Download URLs go in `internal/config/config.go`, and the scripts read them from environment variables.
