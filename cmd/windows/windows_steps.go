//go:build windows

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/chase-horton/bootstrapper/internal/config"
	"github.com/chase-horton/bootstrapper/internal/ui"
	"github.com/chase-horton/bootstrapper/internal/winterm"
)

func label(s string) string { return fmt.Sprintf("  %-18s", s) }

// windowsOpts says which Windows steps run.
type windowsOpts struct {
	font bool // install the Nerd Font and set it on the profile
	yes  bool // -y: never ask, so WSL isn't restarted (it closes open windows)
	tick bool // tick was installed in WSL: add the desktop app and keep tk serve up
}

// printWindowsPlan is the dry-run view of the Windows steps.
func printWindowsPlan(distro string, o windowsOpts) {
	fmt.Println(ui.Title.Render("Windows"))
	if o.font {
		fmt.Println(label("font"), config.TerminalFont, ui.Dim.Render("(installed for your user, no admin)"))
	}
	fmt.Println(label("terminal"), distro+" profile:", strings.Join(terminalPlan(o), ", "))
	opts, mirrored := wslconfigOptions()
	for _, opt := range opts {
		fmt.Println(label(".wslconfig"), opt.String())
	}
	if !mirrored {
		fmt.Println(label(".wslconfig"), ui.Dim.Render("· mirrored networking needs Windows 11 22H2 or newer; skipped"))
	}
	if o.tick {
		printTickPlan(distro)
	}
	fmt.Println(label("restart"), "wsl --shutdown if WSL settings changed", ui.Dim.Render("(asks first)"))
	fmt.Println()
}

func terminalPlan(o windowsOpts) []string {
	p := []string{"default profile", "starts in Linux home"}
	if o.font {
		p = append([]string{"font → " + config.TerminalFont}, p...)
	}
	return p
}

// runWindowsSteps does the Windows half after the Linux program has run.
// wslConfChanged says whether that run changed /etc/wsl.conf.
func runWindowsSteps(distro string, o windowsOpts, wslConfChanged bool) {
	fmt.Println()
	fmt.Println(ui.Title.Render("Windows"))

	fontOK, fontNew := false, false
	if o.font {
		fontOK, fontNew = stepFont()
	}
	termChanged := stepTerminal(distro, fontOK)
	wslconfigChanged := stepWSLConfig()
	if o.tick {
		stepTick(distro)
	}

	if termChanged || fontNew {
		fmt.Println(ui.Yellow.Render("  ! restart Windows Terminal to see the changes"))
	}
	if wslConfChanged || wslconfigChanged {
		stepRestartWSL(o.yes)
	}
}

func stepFont() (ok, installed bool) {
	fmt.Print(label("font"), ui.Dim.Render(" downloading…"))
	n, err := installFont()
	fmt.Print("\r\033[K")
	switch {
	case err != nil:
		fmt.Println(label("font"), ui.Red.Render("✗ "+err.Error()))
		return false, false
	case n == 0:
		fmt.Println(label("font"), ui.Dim.Render("· "+config.TerminalFont+" already installed"))
		return true, false
	default:
		fmt.Println(label("font"), ui.Green.Render(fmt.Sprintf("✓ %s installed (%d files)", config.TerminalFont, n)))
		return true, true
	}
}

// stepTerminal sets the distro's Windows Terminal profile: font (only if the
// font is installed), starting folder, and default profile.
func stepTerminal(distro string, setFont bool) bool {
	files := winterm.SettingsFiles()
	if len(files) == 0 {
		fmt.Println(label("terminal"), ui.Dim.Render("· Windows Terminal not found; skipped"))
		return false
	}
	want := winterm.Profile{Default: true}
	if setFont {
		want.Font = config.TerminalFont
	}
	if home, err := linuxHome(distro); err != nil {
		fmt.Println(label("terminal"), ui.Red.Render("✗ finding your Linux home: "+err.Error()))
	} else {
		// wsl.exe --cd gets this from Windows Terminal: a fast Linux folder, not /mnt/c
		want.StartingDirectory = `\\wsl$\` + distro + strings.ReplaceAll(home, "/", `\`)
	}

	changed, profiles := false, 0
	for _, f := range files {
		changes, err := applyProfile(f, distro, want)
		if !errors.Is(err, winterm.ErrNoProfile) {
			profiles++
		}
		switch {
		case errors.Is(err, winterm.ErrNoProfile): // e.g. an install that's never been opened
		case err != nil:
			fmt.Println(label("terminal"), ui.Red.Render("✗ "+err.Error()))
		case len(changes) == 0:
			fmt.Println(label("terminal"), ui.Dim.Render("· "+distro+" profile already set up"))
		default:
			changed = true
			for _, c := range changes {
				fmt.Println(label("terminal"), ui.Green.Render("✓ "+distro+" "+c))
			}
			fmt.Println(ui.Dim.Render(label("") + "   " + f))
		}
	}
	if profiles == 0 {
		fmt.Println(label("terminal"), ui.Yellow.Render("! no "+distro+" profile yet: open Windows Terminal once, then run this again"))
	}
	return changed
}

// linuxHome is $HOME inside the distro.
func linuxHome(distro string) (string, error) {
	out, err := wsl(distro, "sh", "-c", `printf %s "$HOME"`).Output()
	home := strings.TrimSpace(string(out))
	if err == nil && !strings.HasPrefix(home, "/") {
		err = fmt.Errorf("unexpected $HOME %q", home)
	}
	return home, err
}

// applyProfile edits one settings.json, keeping a timestamped copy first.
func applyProfile(file, distro string, want winterm.Profile) ([]string, error) {
	old, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	updated, changes, err := winterm.Apply(old, distro, want)
	if err != nil || len(changes) == 0 {
		return nil, err
	}
	if err := os.WriteFile(file+".bak-"+stamp(), old, 0o644); err != nil {
		return nil, fmt.Errorf("backing up settings: %w", err)
	}
	return changes, writeAtomic(file, updated) // terminal reloads settings when the file changes
}

func stepWSLConfig() bool {
	opts, mirrored := wslconfigOptions()
	changed, backup, err := configureWSLConfig(opts)
	switch {
	case err != nil:
		fmt.Println(label(".wslconfig"), ui.Red.Render("✗ "+err.Error()))
	case len(changed) == 0:
		fmt.Println(label(".wslconfig"), ui.Dim.Render("· already set up"))
	default:
		for _, c := range changed {
			fmt.Println(label(".wslconfig"), ui.Green.Render("✓ "+c.String()))
		}
		if backup != "" {
			fmt.Println(ui.Dim.Render(label("") + "   backup: " + backup))
		}
	}
	if !mirrored {
		fmt.Println(label(".wslconfig"), ui.Dim.Render("· mirrored networking needs Windows 11 22H2 or newer; skipped"))
	}
	return len(changed) > 0
}

// stepRestartWSL applies WSL setting changes. `wsl --shutdown` stops every
// distro and closes every open WSL window, so it always asks; with -y it
// only says what to run.
func stepRestartWSL(yes bool) {
	const hint = "  ! WSL settings changed: run `wsl --shutdown` to apply (closes open WSL windows)"
	if yes {
		fmt.Println(ui.Yellow.Render(hint))
		return
	}
	fmt.Println()
	fmt.Print("Restart WSL now to apply the new settings? This closes every open WSL window." + ui.Dim.Render(" [y/N] "))
	line, _ := stdin.ReadString('\n')
	if a := strings.ToLower(strings.TrimSpace(line)); a != "y" && a != "yes" {
		fmt.Println(ui.Yellow.Render(hint))
		return
	}
	if out, err := exec.Command("wsl.exe", "--shutdown").CombinedOutput(); err != nil {
		fmt.Println(label("restart"), ui.Red.Render("✗ "+err.Error()+" "+strings.TrimSpace(decode(out))))
		return
	}
	fmt.Println(label("restart"), ui.Green.Render("✓ WSL stopped; it starts with the new settings next time you open it"))
}

func stamp() string { return time.Now().Format("20060102-150405") }

func writeAtomic(file string, b []byte) error {
	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}
