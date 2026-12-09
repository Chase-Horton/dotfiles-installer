// Package dotrepo keeps DotfilesDir a git clone of the dotfiles repo, so
// configs edited on this machine can be committed and pushed from there.
package dotrepo

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/chase-horton/bootstrapper/internal/config"
)

// Result says what Sync did.
type Result struct {
	Action string // "cloned", "updated", "up to date", or "local changes, not pulled"
	Warn   string // pull failed (e.g. diverged); the existing files are still used
	Backup string // where an old non-git DotfilesDir was moved
}

// Sync makes dir a clone of url:
//   - missing: clone it;
//   - a clone with no local changes: pull (fast-forward only);
//   - a clone with local changes: leave it alone, so nothing is lost;
//   - any other folder (the old copied configs): move it to BackupDir, then clone.
func Sync(dir, url string) (Result, error) {
	var res Result
	switch fi, err := os.Stat(dir); {
	case os.IsNotExist(err):
	case err != nil:
		return res, err
	case !fi.IsDir():
		return res, fmt.Errorf("%s is a file, not a folder", dir)
	case isRepo(dir):
		return pull(dir)
	default:
		if res.Backup, err = moveAside(dir); err != nil {
			return res, fmt.Errorf("moving the old %s aside: %w", dir, err)
		}
	}
	if _, err := git("", "clone", "--quiet", url, dir); err != nil {
		return res, err
	}
	res.Action = "cloned"
	return res, nil
}

func pull(dir string) (Result, error) {
	var res Result
	status, err := git(dir, "status", "--porcelain")
	if err != nil {
		return res, err
	}
	if status != "" {
		res.Action = "local changes, not pulled"
		return res, nil
	}
	before, _ := git(dir, "rev-parse", "HEAD")
	if _, err := git(dir, "pull", "--quiet", "--ff-only"); err != nil {
		res.Action = "not pulled"
		res.Warn = err.Error()
		return res, nil
	}
	if after, _ := git(dir, "rev-parse", "HEAD"); after != before {
		res.Action = "updated"
	} else {
		res.Action = "up to date"
	}
	return res, nil
}

func isRepo(dir string) bool {
	top, err := git(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return false
	}
	a, _ := filepath.EvalSymlinks(top)
	b, _ := filepath.EvalSymlinks(dir)
	return a == b // dir itself, not a folder inside some other repo
}

// moveAside renames dir into BackupDir (same name, timestamped if taken).
func moveAside(dir string) (string, error) {
	root := config.Path(config.BackupDir)
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", err
	}
	dst := filepath.Join(root, filepath.Base(dir))
	if _, err := os.Lstat(dst); err == nil {
		dst += "." + time.Now().Format("20060102-150405")
	}
	return dst, os.Rename(dir, dst)
}

// git runs git in dir ("" = current dir) and returns trimmed stdout.
func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0") // fail instead of asking for a password
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %v %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), nil
}
