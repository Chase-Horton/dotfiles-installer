package pkgmgr

import (
	"fmt"

	"github.com/chase-horton/dotfiles/linux/internal/platform"
	"os"
	"os/exec"
	"strings"

	"github.com/chase-horton/dotfiles/linux/internal/catalog"
)

type Manager interface {
	UpdateCmd() *exec.Cmd
	InstallCmd(pkgs ...string) *exec.Cmd
	Has(pkgs ...string) bool   // all packages installed?
	Pkg(t catalog.Tool) string // this manager's package names
}

type apt struct{}

func (apt) UpdateCmd() *exec.Cmd { return Sudo("apt-get", "update") }
func (apt) InstallCmd(p ...string) *exec.Cmd {
	args := append([]string{"DEBIAN_FRONTEND=noninteractive", "apt-get", "install", "-y"}, p...)
	return Sudo("env", args...) // env survives sudo; stops tzdata-style prompts hanging
}
func (apt) Has(p ...string) bool {
	for _, pkg := range p {
		out, err := exec.Command("dpkg-query", "-W", "-f=${Status}", pkg).Output()
		if err != nil || !strings.Contains(string(out), "install ok installed") {
			return false
		}
	}
	return true
}
func (apt) Pkg(t catalog.Tool) string { return t.Apt }

type pacman struct{}

func (pacman) UpdateCmd() *exec.Cmd { return Sudo("pacman", "-Syu", "--noconfirm") }
func (pacman) InstallCmd(p ...string) *exec.Cmd {
	return Sudo("pacman", append([]string{"-S", "--needed", "--noconfirm"}, p...)...)
}
func (pacman) Has(p ...string) bool {
	return exec.Command("pacman", append([]string{"-Q"}, p...)...).Run() == nil // exit 0 = all installed
}
func (pacman) Pkg(t catalog.Tool) string { return t.Pacman }

// Sudo builds a command, prefixed with sudo only when not root.
func Sudo(name string, args ...string) *exec.Cmd {
	if os.Geteuid() != 0 {
		return exec.Command("sudo", append([]string{name}, args...)...)
	}
	return exec.Command(name, args...)
}

// For picks the manager for a distro, or an error if it isn't supported.
func For(o platform.OS) (Manager, error) {
	switch {
	case o.Is("arch"):
		return pacman{}, nil
	case o.Is("debian"), o.Is("ubuntu"):
		return apt{}, nil
	}
	return nil, fmt.Errorf("unsupported distro %q", o.ID)
}
