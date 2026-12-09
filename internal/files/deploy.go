package files

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/chase-horton/bootstrapper/internal/config"
)

// Deployed reports what Deploy did, for printing.
type Deployed struct {
	Target  string   // the config in the dotfiles clone
	Link    string   // the symlink pointing at Target
	Already bool     // the link was already there; nothing changed
	Backups []string // where replaced files went
}

// Deploy links one dotfile to its file or folder in the dotfiles clone, so
// edits made through the link are in the repo, ready to commit. Whatever was
// at d.Link before is backed up first.
func Deploy(dotfilesDir string, d config.Dotfile) (Deployed, error) {
	res := Deployed{Target: abs(filepath.Join(dotfilesDir, d.Src)), Link: abs(d.Link)}
	if _, err := os.Lstat(res.Target); err != nil {
		return res, fmt.Errorf("not in the dotfiles repo: %w", err)
	}
	if within(res.Link, res.Target) || within(res.Target, res.Link) {
		return res, fmt.Errorf("link %s and config %s overlap", res.Link, res.Target)
	}
	if pointsAt(res.Link, res.Target) {
		res.Already = true
		return res, nil
	}
	if exists(res.Link) {
		b, err := Backup(res.Link)
		if err != nil {
			return res, fmt.Errorf("backing up %s: %w", res.Link, err)
		}
		res.Backups = append(res.Backups, b)
		if err := Delete(res.Link); err != nil {
			return res, err
		}
	}
	return res, Symlink(res.Target, res.Link)
}

// pointsAt reports whether link is a symlink to target.
func pointsAt(link, target string) bool {
	cur, err := os.Readlink(link)
	if err != nil {
		return false
	}
	if !filepath.IsAbs(cur) {
		cur = filepath.Join(filepath.Dir(link), cur)
	}
	return filepath.Clean(cur) == target
}
