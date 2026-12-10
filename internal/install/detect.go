package install

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/chase-horton/bootstrapper/internal/catalog"
	"github.com/chase-horton/bootstrapper/internal/pkgmgr"
)

// installers put binaries here before your shell's PATH knows about them
// windowsDirs is where WSL mounts Windows drives; a var so tests can move it
var windowsDirs = "/mnt/"

var extraDirs = []string{"~/.local/bin", "~/.cargo/bin", "~/go/bin", "/usr/local/go/bin", "/opt/nvim-linux-x86_64/bin"}

func IsInstalled(t catalog.Tool, pm pkgmgr.Manager) bool {
	if t.Bin != "" && onPath(t.Bin) {
		return true
	}
	if pkgs := strings.Fields(pm.Pkg(t)); len(pkgs) > 0 {
		return pm.Has(pkgs...) // e.g. fd-find installed but binary is fdfind
	}
	return false // script-only with no Bin (python): the script is idempotent
}

// onPath looks for bin in PATH and extraDirs. It skips folders under /mnt/:
// on WSL those are Windows folders, and a Windows pnpm.exe or npm shim is not
// the Linux tool. They show up until WSL restarts with appendWindowsPath=false.
func onPath(bin string) bool {
	home, _ := os.UserHomeDir()
	dirs := filepath.SplitList(os.Getenv("PATH"))
	for _, d := range extraDirs {
		dirs = append(dirs, strings.Replace(d, "~", home, 1))
	}
	for _, d := range dirs {
		if d == "" || strings.HasPrefix(d, windowsDirs) {
			continue
		}
		if fi, err := os.Stat(filepath.Join(d, bin)); err == nil && !fi.IsDir() && fi.Mode()&0o111 != 0 {
			return true
		}
	}
	return false
}
