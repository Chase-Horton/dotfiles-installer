//go:build windows

package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/chase-horton/bootstrapper/internal/ui"
)

var stdin = bufio.NewReader(os.Stdin) // one reader, so typed-ahead input isn't lost between prompts

// gitIdentity asks for the git user.name and user.email to set in the distro.
// Each is pre-filled from the distro's git config, else Windows' (Enter
// keeps it). With ask false (-y, -dry-run) the defaults are used as-is.
// An empty result means leave that setting alone.
func gitIdentity(distro string, ask bool) (name, email string) {
	name = gitDefault(distro, "user.name")
	email = gitDefault(distro, "user.email")
	if !ask {
		return name, email
	}
	fmt.Println()
	fmt.Println(ui.Title.Render("Git identity") + ui.Dim.Render(" for commits in "+distro))
	name = prompt("  name ", name, nil)
	email = prompt("  email", email, func(s string) bool { return strings.Contains(s, "@") })
	return name, email
}

// gitDefault is key from the distro's global git config, else from Windows'.
func gitDefault(distro, key string) string {
	if out, err := wsl(distro, "git", "config", "--global", key).Output(); err == nil {
		if v := strings.TrimSpace(string(out)); v != "" {
			return v
		}
	}
	if out, err := exec.Command("git", "config", "--global", key).Output(); err == nil {
		return strings.TrimSpace(string(out))
	}
	return ""
}

// prompt reads a line; Enter keeps def. valid (if set) is re-asked until it
// passes or the answer is empty.
func prompt(q, def string, valid func(string) bool) string {
	for {
		hint := ""
		if def != "" {
			hint = " [" + def + "]"
		}
		fmt.Print(q + ui.Dim.Render(hint) + ": ")
		line, err := stdin.ReadString('\n')
		v := strings.TrimSpace(line)
		if v == "" {
			v = def
		}
		if v == "" || valid == nil || valid(v) || err != nil {
			return v
		}
		fmt.Println(ui.Red.Render("  that doesn't look right; try again (empty to skip)"))
	}
}
