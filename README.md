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
| `-approve` | Add the keys of PCs that asked to read the password store, then exit. See [Password store](#password-store). |
| `-status`, `-from-windows` | Internal flags that the Windows build uses. |

## What gets installed

### Base set

Every run installs `git`, `curl`, `wget`, `unzip`, `zip`, the build tools, `tmux`, `btop` and `gh`, the GitHub CLI. The build tools are `build-essential` on Ubuntu and `base-devel` on Arch. On WSL the base set also includes `win32yank` and `wslview`, which the [WSL setup](#wsl-setup) section explains.

### Bundles

| Bundle | Contents |
|---|---|
| `shell` | zsh, fzf, zoxide, bat, eza, starship, tldr, jq, git-delta, direnv, shellcheck, just, yazi |
| `full` | Everything in `shell`, plus neovim, go, python, rust, tokei, gopass and pnpm |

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
| jq | Filters and formats JSON | Package |
| git-delta | Pager for git that adds syntax highlighting and line numbers to `git diff`, `git log -p` and `git show`. The binary is `delta`. | Package |
| direnv | Loads environment variables from a folder's `.envrc` when you `cd` into it | Package |
| shellcheck | Finds bugs in shell scripts | Package |
| just | Runs project commands defined in a `justfile` | Package |
| yazi | Terminal file manager with previews. Run `y` to browse, and the shell moves to the folder you were in when you quit. | GitHub release, into `~/.local/bin`. Package on Arch. |
| node | Node.js LTS and npm, installed by [fnm](https://github.com/Schniz/fnm). fnm switches Node versions when a project has a `.nvmrc` or `.node-version` file. | fnm from its GitHub release, into `~/.local/bin`. fnm package on Arch. |
| pnpm | Node package manager | Standalone GitHub release, into `~/.local/share/pnpm`, on every distro. Installs node first. |
| go | Go toolchain | Newest release from go.dev, into `/usr/local/go`. Package on Arch. |
| rust | rustup, cargo and rust-analyzer | rustup on every distro |
| python | Newest CPython, installed by `uv` | `uv python install --default` |
| lazygit | Git TUI | GitHub release. Package on Arch. |
| azure-cli | Azure CLI, run as `az`, with the `azure-devops` extension for `az boards`, `az repos` and `az pipelines` | `uv tool install`, into `~/.local/bin`, on every distro. Installs uv first. |
| tick | [tk](https://github.com/Chase-Horton/tick), a terminal todo tracker with a timer. The binary is `tk`. On WSL it also runs `tk serve` for the Windows desktop app, which [tick on WSL](#tick-on-wsl) explains. | GitHub release, into `~/.local/bin`, on every distro |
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

When gopass is in the plan, the installer sets up the password store after the install, as the [Password store](#password-store) section explains.

gpg must know which terminal to ask for your passphrase in. The dotfiles `.zshrc` sets `GPG_TTY` for that. Without it, passphrase prompts fail with "Inappropriate ioctl for device".

### First use of az boards

Sign in and set your organization and project once, so `az boards` commands don't need them each time:

```sh
az login                 # opens your Windows browser on WSL; use --use-device-code if it can't
az devops configure --defaults organization=https://dev.azure.com/<org> project=<project>
az boards work-item show --id 123
```

`az devops login` signs in with a personal access token instead of `az login`.

### Node versions with fnm

fnm installs the newest Node LTS and makes it the default. In a project with a `.nvmrc` or `.node-version` file, fnm switches to that version when you `cd` in. It installs a missing version after asking.

```sh
fnm install 22       # add another version
fnm use 22           # use it in this shell
fnm default 22       # use it in new shells
fnm list             # show installed versions
```

The installer doesn't use Ubuntu's `nodejs` package, because Ubuntu 24.04 ships Node 18, which is past end of life. If an older run installed it, `sudo apt remove nodejs npm` removes it.

### Shell setup for the new tools

The dotfiles `.zshrc` sets up the tools that need a shell hook:

- It adds `~/.local/bin`, `~/.cargo/bin`, `~/go/bin` and `$PNPM_HOME` to `PATH`, so tools from rustup, `cargo install`, `go install` and `pnpm add -g` run by name.
- It runs `fnm env` to put the right Node on `PATH`.
- It runs `direnv hook`. direnv loads a folder's `.envrc` only after you run `direnv allow` in that folder.
- It sets `GIT_PAGER=delta`, so git sends its diffs through delta.

## Dotfiles

The configs live in their own repo, [chase-horton/dotfiles](https://github.com/chase-horton/dotfiles). The program clones it to `~/.dotfiles` and symlinks each config to the path its app reads. When you edit `~/.config/nvim`, you edit the repo, so you can commit and push from `~/.dotfiles`.

- The program links only the configs for tools in the plan. Neovim's config links to `~/.config/nvim`, the zsh config links to `~/.zshrc`, and the tmux config links to `~/.config/tmux`.
- The repo's `reference.md` links to `hotkeys.md`, which lists the hotkeys for tmux, Neovim and zsh, and to `commands.md`, which lists useful shell commands.
- Before it replaces a file, the program copies it to `~/.dotfiles-backups`.
- Later runs pull the repo, unless it has local changes. A repo with local changes is left as it is.
- `-configs DIR` links from a local folder instead, and `-no-dotfiles` skips this whole step.

## Password store

When gopass is in the plan, the installer sets up a [gopass](https://github.com/gopasspw/gopass) password store after the install. Each PC gets its own GPG key, so no private key is ever copied between PCs. The step asks questions, so `-y` skips it.

On the first run the installer asks how to set up the store:

1. **Clone my password repo.** Give any git URL. For a GitHub URL, the installer runs `gh auth login` first if gh isn't signed in. If this PC already has a key the store is encrypted for, the store is ready. Otherwise the installer asks which key to use:
   - **Make a new key for this PC and ask for access.** The installer makes a GPG key named after your git identity and the PC's hostname, and gpg asks for its passphrase. Then it pushes the public key on a branch named `add-<hostname>`, opens a pull request when the repo is on GitHub, and prints the key's fingerprint.
   - **Import a key file I already have,** such as a backup made with `gpg --export-secret-keys --armor`.
2. **Create a new private repo on GitHub.** The installer makes a key for this PC, creates the store and pushes it to a new private repo, named `password-store` unless you choose another name.
3. **Skip.**

To let a new PC in, run the installer with `-approve` on a PC that can already read the store:

```sh
curl -fsSL https://raw.githubusercontent.com/Chase-Horton/dotfiles-installer/main/install.sh | sh -s -- -approve
```

It lists each `add-<hostname>` branch with its key's name and fingerprint. Check that the fingerprint matches what the new PC printed, then choose **Add this PC**. The installer re-encrypts every secret for the new key with `gopass recipients add`, pushes, and deletes the branch, which closes the pull request. On the new PC, run `gopass sync`, or run the installer again.

To remove a PC, such as a lost laptop, run `gopass recipients remove <key-id>` and then change the passwords that PC could read. Removing it only protects secrets you add or change afterward.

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

### tick on WSL

When `tick` is installed on WSL, the program keeps `tk serve` running so the tk Windows desktop app always has its API on `localhost:7878`. Three pieces do this:

- **A systemd user service.** The Linux build writes `~/.config/systemd/user/tk-serve.service`, enables it, and turns on lingering for your user, so the service starts when the distro boots, not only when a terminal opens. systemd restarts it if it exits. Check it with `systemctl --user status tk-serve` and read its log with `journalctl --user -u tk-serve`. If systemd was only just turned on in `/etc/wsl.conf`, the service starts after the next `wsl --shutdown`.
- **The desktop app.** The Windows build downloads the latest `tk-desktop` release to `%LOCALAPPDATA%\Programs\tk\tk-desktop.exe` and adds a `tk` Start menu shortcut. It downloads again only when a newer release exists. Close the app before you run the build to update it.
- **WSL kept running.** WSL stops an idle distro, and its services with it, once no Windows program is attached to it. The Windows build adds a `tk serve (WSL)` entry to `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`. At sign-in the entry starts a hidden `wsl.exe -d <distro> --exec sleep infinity`. The first time, the build also starts it straight away. To stop it, remove the entry in Task Manager > Startup apps.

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
