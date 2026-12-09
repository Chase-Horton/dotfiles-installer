// Package assets carries a copy of the repo's configs/ inside the binary, so
// dotfiles can be set up when the repo isn't on the machine (e.g. when the
// Windows program runs this in a fresh WSL). build.sh fills configs/.
package assets

import (
	"embed"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed all:configs
var configs embed.FS

// Extract writes the embedded configs to a temp folder and returns it; call
// cleanup when done. It fails if the binary was built without them.
func Extract() (dir string, cleanup func(), err error) {
	entries, _ := configs.ReadDir("configs")
	if len(entries) <= 1 { // just .keep
		return "", nil, errors.New("no configs embedded in this build (build with build.sh)")
	}
	dir, err = os.MkdirTemp("", "dotfiles-configs-")
	if err != nil {
		return "", nil, err
	}
	cleanup = func() { os.RemoveAll(dir) }
	err = fs.WalkDir(configs, "configs", func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == "configs" || p == "configs/.keep" {
			return err
		}
		out := filepath.Join(dir, p[len("configs/"):])
		if d.IsDir() {
			return os.MkdirAll(out, 0o755)
		}
		b, err := configs.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(out, b, 0o644) // embed drops modes; configs are plain files
	})
	if err != nil {
		cleanup()
		return "", nil, err
	}
	return dir, cleanup, nil
}
