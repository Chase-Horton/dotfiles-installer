// Package files does the filesystem work of linking dotfiles into place:
// backups, recursive copy/delete, and symlinks. Paths may start with "~".
package files

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chase-horton/dotfiles/linux/internal/config"
)

// Backup copies src (file or folder, recursively) to the root of
// config.BackupDir under its own name and returns where it went. An earlier
// backup of the same name is never overwritten: the new one gets a timestamp.
func Backup(src string) (string, error) {
	src = abs(src)
	if _, err := os.Lstat(src); err != nil {
		return "", err
	}
	root := abs(config.BackupDir)
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", err
	}
	dst := filepath.Join(root, filepath.Base(src))
	if exists(dst) {
		dst += "." + time.Now().Format("20060102-150405")
	}
	return dst, Copy(src, dst)
}

// Delete removes path and everything under it. A missing path is not an
// error. It refuses "/", home, the dotfiles and backup folders, and any
// folder that contains one of them.
func Delete(path string) error {
	path = abs(path)
	home, _ := os.UserHomeDir()
	for _, keep := range []string{home, abs(config.DotfilesDir), abs(config.BackupDir)} {
		if keep != "" && within(keep, path) {
			return fmt.Errorf("refusing to delete %s: it holds %s", path, keep)
		}
	}
	if path == "/" {
		return errors.New("refusing to delete /")
	}
	return os.RemoveAll(path)
}

// Copy copies src to dst recursively, keeping permissions. Symlinks are
// copied as symlinks, not followed. Existing files in dst are replaced;
// other files already in dst are left alone.
func Copy(src, dst string) error {
	src, dst = abs(src), abs(dst)
	if within(dst, src) && src != dst {
		return fmt.Errorf("can't copy %s into itself (%s)", src, dst)
	}
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		out := filepath.Join(dst, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		switch {
		case d.IsDir():
			return os.MkdirAll(out, info.Mode().Perm()|0o700) // keep it writable so we can fill it
		case d.Type()&fs.ModeSymlink != 0:
			target, err := os.Readlink(p)
			if err != nil {
				return err
			}
			if err := removeFile(out); err != nil {
				return err
			}
			return os.Symlink(target, out)
		case d.Type().IsRegular():
			return copyFile(p, out, info.Mode().Perm())
		default:
			return nil // sockets, fifos, devices: nothing worth keeping
		}
	})
}

// Symlink makes link point at target. If link is already that symlink it does
// nothing. Anything else at link is backed up and removed first.
func Symlink(target, link string) error {
	target, link = abs(target), abs(link)
	if _, err := os.Stat(target); err != nil {
		return fmt.Errorf("symlink target: %w", err)
	}
	if cur, err := os.Readlink(link); err == nil {
		if !filepath.IsAbs(cur) {
			cur = filepath.Join(filepath.Dir(link), cur) // relative links resolve from their folder
		}
		if filepath.Clean(cur) == target {
			return nil
		}
	}
	if _, err := os.Lstat(link); err == nil {
		if _, err := Backup(link); err != nil {
			return fmt.Errorf("backing up %s: %w", link, err)
		}
		if err := Delete(link); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		return err
	}
	return os.Symlink(target, link)
}

func copyFile(src, dst string, perm fs.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if err := removeFile(dst); err != nil { // never write through an old symlink
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// removeFile deletes a file or symlink so it can be replaced; folders are left.
func removeFile(p string) error {
	fi, err := os.Lstat(p)
	if err != nil || fi.IsDir() {
		return nil
	}
	return os.Remove(p)
}

// within reports whether p is dir or inside it.
func within(p, dir string) bool {
	rel, err := filepath.Rel(dir, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, "../")
}

func exists(p string) bool { _, err := os.Lstat(p); return err == nil }

func abs(p string) string {
	a, err := filepath.Abs(config.Path(p))
	if err != nil {
		return filepath.Clean(config.Path(p))
	}
	return a
}
