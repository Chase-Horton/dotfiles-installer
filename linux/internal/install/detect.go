package install

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/chase-horton/dotfiles/linux/internal/catalog"
	"github.com/chase-horton/dotfiles/linux/internal/pkgmgr"
)

// installers put binaries here before your shell's PATH knows about them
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

func onPath(bin string) bool {
	if _, err := exec.LookPath(bin); err == nil {
		return true
	}
	home, _ := os.UserHomeDir()
	for _, d := range extraDirs {
		d = strings.Replace(d, "~", home, 1)
		if fi, err := os.Stat(filepath.Join(d, bin)); err == nil && !fi.IsDir() {
			return true
		}
	}
	return false
}
