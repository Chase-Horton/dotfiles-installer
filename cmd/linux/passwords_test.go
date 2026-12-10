package main

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chase-horton/bootstrapper/internal/passstore"
)

// Two PCs share one store through a bare repo. PC b clones it, asks for
// access with a new key, PC a approves, and then b can read a secret.
func TestPasswordStoreAccessRequest(t *testing.T) {
	for _, bin := range []string{"gpg", "gopass", "git"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skip(bin + " is not installed")
		}
	}
	realAgent := sh(t, "", "gpgconf", "--list-dirs", "agent-socket")
	root := t.TempDir()
	remote := filepath.Join(root, "remote.git")
	sh(t, "", "git", "init", "-q", "--bare", "-b", "main", remote)

	// PC a: make a key and a store, save a secret, push.
	pc(t, root, "a", realAgent)
	sh(t, "", "gpg", "--batch", "--quick-gen-key", "tester (a) <t@example.com>", "default", "default", "never")
	fprA := strings.Split(sh(t, "", "sh", "-c", "gpg --list-secret-keys --with-colons 2>/dev/null | grep ^fpr | head -1"), ":")[9]
	if err := passstore.Create(fprA); err != nil {
		t.Fatal(err)
	}
	storeA := passstore.Dir()
	sh(t, "", "sh", "-c", "echo hunter2 | gopass insert -f web/site")
	sh(t, storeA, "git", "remote", "add", "origin", remote)
	sh(t, storeA, "git", "push", "-q", "-u", "origin", "main")

	// PC b: clone, then make a new key and ask for access.
	pc(t, root, "b", realAgent)
	answer(t, "1\n"+remote+"\n1\n")
	setupPasswords()
	storeB := passstore.Dir()
	host, _ := os.Hostname()
	if passstore.HasAccess(storeB) {
		t.Fatal("b can read the store before approval")
	}
	if !passstore.Requested(storeB, host) {
		t.Fatal("b's request branch is not on the remote")
	}

	// PC a: approve b.
	pc(t, root, "a", realAgent)
	answer(t, "1\n")
	approveRequests()
	if passstore.Requested(storeA, host) {
		t.Fatal("the request branch is still on the remote after approval")
	}

	// PC b: running setup again syncs, and b can read the secret.
	pc(t, root, "b", realAgent)
	answer(t, "")
	setupPasswords()
	if !passstore.HasAccess(storeB) {
		t.Fatal("b still can't read the store after approval")
	}
	if got := sh(t, "", "gopass", "show", "-o", "web/site"); got != "hunter2" {
		t.Fatalf("b read %q, want hunter2", got)
	}
}

// pc points gpg, gopass and git at PC name's own folders under root. Its gpg
// makes keys without a passphrase, so nothing waits on a prompt.
//
// The gpg home must not be $HOME/.gnupg: gpg treats that as the default home
// and talks to the user's real gpg-agent, which would keep the test's keys.
func pc(t *testing.T, root, name, realAgent string) {
	t.Helper()
	home := filepath.Join(root, name)
	gnupg := filepath.Join(home, "gnupg")
	if err := os.MkdirAll(gnupg, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gnupg, "gpg.conf"), []byte("pinentry-mode loopback\npassphrase-file /dev/null\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("GNUPGHOME", gnupg)
	t.Setenv("GOPASS_HOMEDIR", home)
	t.Setenv("GOPASS_NO_NOTIFY", "true")
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, ".gitconfig"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	sh(t, "", "git", "config", "--global", "user.name", "tester "+name)
	sh(t, "", "git", "config", "--global", "user.email", "t@example.com")
	sh(t, "", "git", "config", "--global", "init.defaultBranch", "main")
	if sh(t, "", "gpgconf", "--list-dirs", "agent-socket") == realAgent {
		t.Fatal("this PC's gpg would use the real gpg-agent")
	}
	t.Cleanup(func() { exec.Command("gpgconf", "--homedir", gnupg, "--kill", "all").Run() })
}

// answer feeds the prompts; the commands they start read an empty stdin.
func answer(t *testing.T, input string) {
	t.Helper()
	stdin = bufio.NewReader(strings.NewReader(input))
	devnull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	os.Stdin = devnull
	t.Cleanup(func() { os.Stdin = old; devnull.Close() })
}

func sh(t *testing.T, dir, name string, args ...string) string {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	return strings.TrimSpace(string(out))
}
