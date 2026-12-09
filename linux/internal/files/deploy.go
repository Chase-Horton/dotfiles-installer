package files

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/chase-horton/dotfiles/linux/internal/config"
)

// Deployed reports what Deploy did, for printing.
type Deployed struct {
	Dest    string   // the live copy in DotfilesDir
	Link    string   // the symlink pointing at Dest
	Backups []string // where replaced files went
}

// Deploy sets up one dotfile from the repo's configs folder:
//  1. back up what's at d.Link (and the old live copy, which edits went into)
//  2. delete them
//  3. copy configs/<Src> to DotfilesDir/<Src>
//  4. symlink d.Link -> DotfilesDir/<Src>
func Deploy(configsDir string, d config.Dotfile) (Deployed, error) {
	src := abs(filepath.Join(configsDir, d.Src))
	res := Deployed{Dest: abs(filepath.Join(config.DotfilesDir, d.Src)), Link: abs(d.Link)}

	if _, err := os.Lstat(src); err != nil {
		return res, fmt.Errorf("source missing: %w", err)
	}
	if within(src, res.Dest) || within(res.Dest, src) {
		return res, fmt.Errorf("source %s and copy %s overlap", src, res.Dest)
	}

	// what's at the link, unless it's already our symlink (then the old live copy holds it)
	old := []string{res.Dest}
	if !pointsAt(res.Link, res.Dest) {
		old = append([]string{res.Link}, old...)
	}
	for _, p := range old {
		if !exists(p) {
			continue
		}
		b, err := Backup(p)
		if err != nil {
			return res, fmt.Errorf("backing up %s: %w", p, err)
		}
		res.Backups = append(res.Backups, b)
		if err := Delete(p); err != nil {
			return res, err
		}
	}

	if err := Copy(src, res.Dest); err != nil {
		return res, fmt.Errorf("copying: %w", err)
	}
	return res, Symlink(res.Dest, res.Link)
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
