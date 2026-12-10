// Package passstore sets up the gopass password store on this PC, with a gpg
// key of its own, and approves other PCs' requests to read it.
//
// A PC without access pushes its public key on a branch named add-<host>
// (and opens a pull request when the remote is on GitHub). A PC with access
// imports that key, re-encrypts the store for it with `gopass recipients add`,
// and deletes the branch, which also closes the pull request.
package passstore

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

const branchPrefix = "add-"

// Dir is where gopass keeps the root store.
func Dir() string {
	if out, err := output("", "gopass", "config", "mounts.path"); err == nil && out != "" {
		return expandHome(out)
	}
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		home, _ := os.UserHomeDir()
		data = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(data, "gopass", "stores", "root")
}

// Initialized reports whether dir holds a password store.
func Initialized(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".gpg-id"))
	return err == nil
}

// HasAccess reports whether one of this PC's secret keys is a recipient of the store.
func HasAccess(dir string) bool {
	ids, err := os.ReadFile(filepath.Join(dir, ".gpg-id"))
	if err != nil {
		return false
	}
	for _, id := range strings.Fields(string(ids)) {
		if exec.Command("gpg", "--list-secret-keys", id).Run() == nil {
			return true
		}
	}
	return false
}

// NewKey makes a gpg key for this PC. gpg asks for its passphrase.
func NewKey(name, email, host string) (fingerprint string, err error) {
	uid := fmt.Sprintf("%s (%s) <%s>", name, host, email)
	if err := interactive("", "gpg", "--batch", "--quick-gen-key", uid, "default", "default", "never"); err != nil {
		return "", err
	}
	out, err := output("", "gpg", "--list-secret-keys", "--with-colons", "="+uid)
	if err != nil {
		return "", err
	}
	if fpr := firstField(out, "fpr", 9); fpr != "" {
		return fpr, nil
	}
	return "", errors.New("gpg made the key but did not list it")
}

// Key is one of this PC's secret keys.
type Key struct{ Fingerprint, UID string }

// SecretKeys lists this PC's secret keys that can encrypt.
func SecretKeys() []Key {
	out, err := output("", "gpg", "--list-secret-keys", "--with-colons")
	if err != nil {
		return nil
	}
	var keys []Key
	for _, rec := range strings.Split(out, "\nsec:") {
		rec = strings.TrimPrefix(rec, "sec:")
		f := strings.Split(rec, ":")
		if len(f) < 11 || strings.Contains(f[0], "r") || strings.Contains(f[0], "e") || !strings.Contains(strings.ToUpper(f[10]), "E") {
			continue // revoked, expired, or no encryption subkey
		}
		if fpr, uid := firstField(rec, "fpr", 9), firstField(rec, "uid", 9); fpr != "" {
			keys = append(keys, Key{fpr, uid})
		}
	}
	return keys
}

// ImportKey adds a secret key file, such as a backup, and trusts it fully,
// since it is the user's own key.
func ImportKey(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	fpr, _, err := describe(data)
	if err != nil {
		return err
	}
	if err := interactiveIn(bytes.NewReader(data), "", "gpg", "--batch", "--import"); err != nil {
		return err
	}
	return run(strings.NewReader(fpr+":6:\n"), "", "gpg", "--import-ownertrust")
}

// Clone clones the store from url.
func Clone(url string) error {
	return interactive("", "gopass", "--yes", "clone", "--crypto", "gpgcli", url)
}

// Create makes a new store encrypted for fingerprint.
func Create(fingerprint string) error {
	return interactive("", "gopass", "--yes", "init", "--crypto", "gpgcli", "--storage", "gitfs", fingerprint)
}

// Request is one PC's pending request to read the store.
type Request struct {
	Branch      string // remote branch, e.g. origin/add-laptop
	KeyID       string // file name under .public-keys, e.g. 0x511C7AF6BCADDEDB
	Fingerprint string
	UID         string
	key         []byte
}

// RequestBranch is the branch this PC pushes its key on.
func RequestBranch(host string) string {
	return branchPrefix + regexp.MustCompile(`[^A-Za-z0-9._-]+`).ReplaceAllString(strings.ToLower(host), "-")
}

// Requested reports whether this PC's request branch is on the remote.
func Requested(dir, host string) bool {
	out, err := output(dir, "git", "ls-remote", "--heads", "origin", RequestBranch(host))
	return err == nil && out != ""
}

// RequestAccess pushes this PC's public key on its request branch, then
// switches back to the store's branch. It returns the branch name.
func RequestAccess(dir, fingerprint, host string) (string, error) {
	pub, err := output("", "gpg", "--export", "--armor", fingerprint)
	if err != nil || pub == "" {
		return "", fmt.Errorf("exporting the public key: %v", err)
	}
	base, err := output(dir, "git", "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", err
	}
	branch := RequestBranch(host)
	file := filepath.Join(".public-keys", keyID(fingerprint))
	defer output(dir, "git", "switch", "-q", base)
	if _, err := output(dir, "git", "switch", "-q", "-C", branch); err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Join(dir, ".public-keys"), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, file), []byte(pub+"\n"), 0o644); err != nil {
		return "", err
	}
	for _, args := range [][]string{
		{"add", file},
		{"commit", "-q", "-m", "Request access for " + host},
		{"push", "-q", "-f", "origin", branch},
	} {
		if _, err := output(dir, "git", args...); err != nil {
			return "", err
		}
	}
	return branch, nil
}

// Requests lists the access requests on the remote that add a key.
func Requests(dir string) ([]Request, error) {
	if _, err := output(dir, "git", "fetch", "-q", "--prune", "origin"); err != nil {
		return nil, err
	}
	refs, err := output(dir, "git", "for-each-ref", "--format=%(refname:short)", "refs/remotes/origin/"+branchPrefix+"*")
	if err != nil {
		return nil, err
	}
	var out []Request
	for _, ref := range strings.Fields(refs) {
		added, err := output(dir, "git", "diff", "--name-only", "--diff-filter=A", "HEAD..."+ref, "--", ".public-keys")
		if err != nil {
			return nil, err
		}
		for _, f := range strings.Fields(added) {
			key, err := output(dir, "git", "show", ref+":"+f)
			if err != nil {
				return nil, err
			}
			fpr, uid, err := describe([]byte(key))
			if err != nil {
				return nil, fmt.Errorf("%s on %s: %w", f, ref, err)
			}
			out = append(out, Request{Branch: ref, KeyID: filepath.Base(f), Fingerprint: fpr, UID: uid, key: []byte(key)})
		}
	}
	return out, nil
}

// Approve re-encrypts the store for r's key, pushes, and deletes the request
// branch, which closes its pull request.
func Approve(dir string, r Request) error {
	if err := run(bytes.NewReader(r.key), "", "gpg", "--batch", "--import"); err != nil {
		return err
	}
	if err := interactive(dir, "gopass", "--yes", "recipients", "add", r.Fingerprint); err != nil {
		return err
	}
	if err := interactive(dir, "gopass", "sync"); err != nil {
		return err
	}
	return Dismiss(dir, r)
}

// Dismiss deletes r's request branch without adding its key.
func Dismiss(dir string, r Request) error {
	_, err := output(dir, "git", "push", "-q", "origin", "--delete", strings.TrimPrefix(r.Branch, "origin/"))
	return err
}

// Sync pulls and pushes the store.
func Sync() error { return interactive("", "gopass", "sync") }

// OnGitHub reports whether the store's remote is a GitHub repo.
func OnGitHub(dir string) bool {
	url, _ := output(dir, "git", "remote", "get-url", "origin")
	return strings.Contains(url, "github.com")
}

// OpenPullRequest opens a pull request from branch to the store's branch.
func OpenPullRequest(dir, branch, host, fingerprint string) (string, error) {
	body := fmt.Sprintf("Please add **%s** so it can read the password store.\n\n"+
		"Key fingerprint: `%s`\n\n"+
		"Check that the fingerprint matches what %s printed, then run the installer with `-approve` on a PC that already has access.",
		host, fingerprint, host)
	return output(dir, "gh", "pr", "create", "--head", branch, "--title", "Add "+host+" to the password store", "--body", body)
}

// CreateGitHubRepo makes a private GitHub repo from the store and pushes it.
func CreateGitHubRepo(dir, name string) error {
	return interactive(dir, "gh", "repo", "create", name, "--private", "--source", dir, "--remote", "origin", "--push")
}

// GitHubLogin runs `gh auth login` unless gh is signed in already.
func GitHubLogin() error {
	if exec.Command("gh", "auth", "status").Run() == nil {
		return nil
	}
	return interactive("", "gh", "auth", "login")
}

// describe returns the fingerprint and user ID of an armored key.
func describe(key []byte) (fingerprint, uid string, err error) {
	cmd := exec.Command("gpg", "--show-keys", "--with-colons")
	cmd.Stdin = bytes.NewReader(key)
	out, err := cmd.Output()
	if err != nil {
		return "", "", fmt.Errorf("not a gpg key: %w", err)
	}
	fingerprint, uid = firstField(string(out), "fpr", 9), firstField(string(out), "uid", 9)
	if fingerprint == "" {
		return "", "", errors.New("not a gpg key")
	}
	return fingerprint, uid, nil
}

// keyID is the name gopass gives a key's file in .public-keys.
func keyID(fingerprint string) string {
	if len(fingerprint) > 16 {
		fingerprint = fingerprint[len(fingerprint)-16:]
	}
	return "0x" + strings.ToUpper(fingerprint)
}

// firstField returns field i of the first --with-colons record of type kind.
func firstField(colons, kind string, i int) string {
	for _, line := range strings.Split(colons, "\n") {
		f := strings.Split(line, ":")
		if f[0] == kind && len(f) > i {
			return f[i]
		}
	}
	return ""
}

func expandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[1:])
		}
	}
	return p
}

// output runs a command and returns its trimmed stdout.
func output(dir, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s %s: %v %s", name, args[0], err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), nil
}

// run feeds stdin to a command and hides its output unless it fails.
func run(stdin io.Reader, dir, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir, cmd.Stdin = dir, stdin
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s %s: %v %s", name, args[0], err, strings.TrimSpace(string(out)))
	}
	return nil
}

// interactive runs a command on the terminal, for prompts such as gpg's passphrase.
func interactive(dir, name string, args ...string) error {
	return interactiveIn(os.Stdin, dir, name, args...)
}

func interactiveIn(stdin io.Reader, dir, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr = dir, stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s: %w", name, args[0], err)
	}
	return nil
}
