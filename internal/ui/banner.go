package ui

import "github.com/chase-horton/bootstrapper/internal/platform"

// Banner is the boxed header: program name, the distro, and an optional note.
func Banner(o platform.OS, note string) string {
	distro := o.ID
	if o.Like != "" {
		distro += Dim.Render(" (like " + o.Like + ")")
	}
	if o.WSL {
		distro += Yellow.Render(" · WSL")
	}
	body := Title.Render("dotfiles bootstrapper") + "\n" + distro
	if note != "" {
		body += "\n" + Dim.Render(note)
	}
	return Box.Render(body)
}
