// Package probe is what the Windows program learns about the Linux side
// before showing the menu: the Linux binary prints it as JSON with -status.
package probe

import (
	"github.com/chase-horton/bootstrapper/internal/catalog"
	"github.com/chase-horton/bootstrapper/internal/install"
	"github.com/chase-horton/bootstrapper/internal/pkgmgr"
	"github.com/chase-horton/bootstrapper/internal/platform"
)

// ExitCancelled is the Linux program's exit code when the user says no at
// "Proceed?", so the Windows program knows to stop too.
const ExitCancelled = 3

type Report struct {
	OS        platform.OS     `json:"os"`
	Installed map[string]bool `json:"installed"` // catalog ID -> already installed
}

// Collect runs on Linux and checks every catalog tool.
func Collect() (Report, error) {
	o, err := platform.Detect()
	if err != nil {
		return Report{}, err
	}
	pm, err := pkgmgr.For(o)
	if err != nil {
		return Report{}, err
	}
	r := Report{OS: o, Installed: map[string]bool{}}
	for id, t := range catalog.Tools {
		r.Installed[id] = install.IsInstalled(t, pm)
	}
	return r, nil
}

// InstalledFunc turns a report into the menu's lookup.
func (r Report) InstalledFunc() func(catalog.Tool) bool {
	return func(t catalog.Tool) bool { return r.Installed[t.ID] }
}
