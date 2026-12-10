package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/chase-horton/bootstrapper/internal/passstore"
	"github.com/chase-horton/bootstrapper/internal/ui"
)

const approveHint = "on a PC that can read the store, run the installer with -approve"

func printPasswordPlan(yes bool) {
	fmt.Println(ui.Title.Render("Passwords"))
	if yes {
		fmt.Printf("  %-18s %s\n", "gopass store", ui.Dim.Render("skipped with -y; run again without -y to set it up"))
	} else {
		fmt.Printf("  %-18s %s\n", "gopass store", "clone your password repo or create one")
	}
	fmt.Println()
}

// setupPasswords gets this PC a password store it can read: an existing
// store, a clone of the user's repo, or a new private GitHub repo.
func setupPasswords() {
	fmt.Println()
	fmt.Println(ui.Title.Render("Passwords"))
	setGPGTTY()
	host, _ := os.Hostname()
	dir := passstore.Dir()
	label := fmt.Sprintf("  %-18s", "gopass store")

	if passstore.Initialized(dir) {
		hadAccess := passstore.HasAccess(dir)
		if !hadAccess {
			passstore.Sync() // an approval may have arrived since the last run
		}
		switch {
		case hadAccess:
			fmt.Println(label, ui.Dim.Render("· already set up"), tilde(dir))
		case passstore.HasAccess(dir):
			fmt.Println(label, ui.Green.Render("✓ access granted"), tilde(dir))
		case passstore.Requested(dir, host):
			fmt.Println(label, ui.Yellow.Render("! waiting for access: "+approveHint+", then run `gopass sync` here"))
		default:
			getAccess(dir, host)
		}
		return
	}

	switch choose("Set up the password store?", "Clone my password repo", "Create a new private repo on GitHub", "Skip") {
	case 0:
		url := ask("Repo URL", "")
		if url == "" {
			fmt.Println(label, ui.Dim.Render("· skipped"))
			return
		}
		if strings.Contains(url, "github.com") && !step("GitHub login", passstore.GitHubLogin()) {
			return
		}
		if !step("clone", passstore.Clone(url)) {
			return
		}
		if passstore.HasAccess(dir) {
			fmt.Println(label, ui.Green.Render("✓ cloned"), tilde(dir))
			return
		}
		getAccess(dir, host)
	case 1:
		if !step("GitHub login", passstore.GitHubLogin()) {
			return
		}
		fpr, ok := pickKey(host)
		if !ok || !step("create store", passstore.Create(fpr)) {
			return
		}
		name := ask("Repo name", "password-store")
		if step("GitHub repo", passstore.CreateGitHubRepo(dir, name)) {
			fmt.Println(label, ui.Green.Render("✓ created"), tilde(dir), ui.Dim.Render("→ private repo "+name))
		}
	default:
		fmt.Println(label, ui.Dim.Render("· skipped"))
	}
}

// getAccess runs when this PC has the store but no key that can read it.
func getAccess(dir, host string) {
	fmt.Println(ui.Yellow.Render("  ! this PC has no key that can read the store"))
	if choose("Which key should this PC use?", "Make a new key for this PC and ask for access", "Import a key file I already have") == 1 {
		path := ask("Path to the key file", "")
		if path == "" || !step("import key", passstore.ImportKey(expandTilde(path))) {
			return
		}
		if passstore.HasAccess(dir) {
			fmt.Printf("  %-18s %s\n", "gopass store", ui.Green.Render("✓ ready"))
		} else {
			fmt.Println(ui.Red.Render("  ✗ that key isn't one the store is encrypted for"))
		}
		return
	}
	fpr, ok := newKey(host)
	if !ok {
		return
	}
	branch, err := passstore.RequestAccess(dir, fpr, host)
	if !step("access request", err) {
		return
	}
	fmt.Printf("  %-18s %s\n", "access request", ui.Green.Render("✓ pushed branch "+branch))
	if passstore.OnGitHub(dir) {
		url, err := passstore.OpenPullRequest(dir, branch, host, fpr)
		if step("pull request", err) {
			fmt.Printf("  %-18s %s\n", "pull request", ui.Green.Render("✓ "+url))
		}
	}
	fmt.Printf("  %-18s %s\n", "fingerprint", fpr)
	fmt.Println(ui.Yellow.Render("  ! next: " + approveHint + " and check the fingerprint above, then run `gopass sync` here"))
}

// pickKey uses one of this PC's keys, or makes a new one.
func pickKey(host string) (string, bool) {
	keys := passstore.SecretKeys()
	if len(keys) == 0 {
		return newKey(host)
	}
	var options []string
	for _, k := range keys {
		options = append(options, "Use "+k.UID+" ("+k.Fingerprint[len(k.Fingerprint)-16:]+")")
	}
	i := choose("Which key should the store use?", append(options, "Make a new key for this PC")...)
	if i == len(keys) {
		return newKey(host)
	}
	return keys[i].Fingerprint, true
}

// newKey makes this PC's gpg key, named after the git identity and the host.
func newKey(host string) (string, bool) {
	name, email := gitConfig("user.name"), gitConfig("user.email")
	if name == "" {
		name = ask("Name for the key", "")
	}
	if email == "" {
		email = ask("Email for the key", "")
	}
	if name == "" || email == "" {
		fmt.Println(ui.Red.Render("  ✗ a key needs a name and an email"))
		return "", false
	}
	fmt.Println(ui.Dim.Render("  gpg will ask for a passphrase for this PC's key"))
	fpr, err := passstore.NewKey(name, email, host)
	if !step("new key", err) {
		return "", false
	}
	fmt.Printf("  %-18s %s\n", "new key", ui.Green.Render("✓ "+fpr))
	return fpr, true
}

// approveRequests is -approve: add the keys of PCs that asked for access.
func approveRequests() {
	dir := passstore.Dir()
	if !passstore.HasAccess(dir) {
		fail("this PC can't read the password store at %s, so it can't approve others", tilde(dir))
	}
	setGPGTTY()
	reqs, err := passstore.Requests(dir)
	if err != nil {
		fail("%v", err)
	}
	if len(reqs) == 0 {
		fmt.Println(ui.Dim.Render("No PCs are waiting for access."))
		return
	}
	for _, r := range reqs {
		fmt.Println()
		fmt.Println(ui.Title.Render(strings.TrimPrefix(r.Branch, "origin/add-")))
		fmt.Printf("  %-12s %s\n", "key", r.UID)
		fmt.Printf("  %-12s %s\n", "fingerprint", r.Fingerprint)
		switch choose("Check the fingerprint matches what that PC printed.", "Add this PC", "Leave the request for later", "Delete the request") {
		case 0:
			if step("approve", passstore.Approve(dir, r)) {
				fmt.Println(ui.Green.Render("  ✓ added; on that PC, run `gopass sync`"))
			}
		case 2:
			if step("delete", passstore.Dismiss(dir, r)) {
				fmt.Println(ui.Dim.Render("  · request deleted"))
			}
		}
	}
}

// step prints err under label and reports whether there was none.
func step(label string, err error) bool {
	if err != nil {
		fmt.Printf("  %-18s %s\n", label, ui.Red.Render("✗ "+err.Error()))
		return false
	}
	return true
}

// choose asks for one of options by number; the first is the default.
func choose(q string, options ...string) int {
	fmt.Println(q)
	for i, o := range options {
		fmt.Printf("  %d. %s\n", i+1, o)
	}
	n, err := strconv.Atoi(ask("Choice", "1"))
	if err != nil || n < 1 || n > len(options) {
		return 0
	}
	return n - 1
}

func ask(q, def string) string {
	if def != "" {
		q += ui.Dim.Render(" [" + def + "]")
	}
	fmt.Print(q + ": ")
	line, _ := stdin.ReadString('\n')
	if a := strings.TrimSpace(line); a != "" {
		return a
	}
	return def
}

func gitConfig(key string) string {
	out, _ := exec.Command("git", "config", "--global", key).Output()
	return strings.TrimSpace(string(out))
}

// setGPGTTY tells gpg-agent which terminal to ask for passphrases on.
func setGPGTTY() {
	cmd := exec.Command("tty")
	cmd.Stdin = os.Stdin
	if out, err := cmd.Output(); err == nil {
		os.Setenv("GPG_TTY", strings.TrimSpace(string(out)))
	}
}

func expandTilde(p string) string {
	if strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return home + p[1:]
		}
	}
	return p
}
