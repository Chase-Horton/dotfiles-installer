// Package winterm edits Windows Terminal's settings.json.
package winterm

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/chase-horton/bootstrapper/internal/jsonc"
)

// SettingsFiles lists the settings.json of every Windows Terminal install
// found: store, preview, canary, and unpackaged (scoop/winget zip).
func SettingsFiles() []string {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return nil
	}
	var out []string
	for _, p := range []string{
		`Packages\Microsoft.WindowsTerminal_8wekyb3d8bbwe\LocalState\settings.json`,
		`Packages\Microsoft.WindowsTerminalPreview_8wekyb3d8bbwe\LocalState\settings.json`,
		`Packages\Microsoft.WindowsTerminalCanary_8wekyb3d8bbwe\LocalState\settings.json`,
		`Microsoft\Windows Terminal\settings.json`,
	} {
		f := filepath.Join(local, p)
		if _, err := os.Stat(f); err == nil {
			out = append(out, f)
		}
	}
	return out
}

// ErrNoProfile means settings.json has no profile named after the distro yet
// (Windows Terminal writes it the first time it runs after the distro appears).
var ErrNoProfile = errors.New("no profile for the distro")

// Profile is what to set on the distro's profile. Empty fields are left alone.
type Profile struct {
	Font              string // font.face
	StartingDirectory string // e.g. \\wsl$\Ubuntu\home\me: opens in the Linux home, not /mnt/c
	Default           bool   // make it the profile new windows and tabs open
}

// Apply sets want on every profile named distro and returns the new file and
// what changed, as short descriptions. Other settings keep their order; the
// legacy fontFace key is removed so it can't override font.face.
func Apply(settings []byte, distro string, want Profile) ([]byte, []string, error) {
	root, err := jsonc.Parse(settings)
	if err != nil {
		return nil, nil, err
	}
	obj, ok := root.(*jsonc.Object)
	if !ok {
		return nil, nil, errors.New("settings.json isn't an object")
	}
	var list []any
	switch p, _ := obj.Get("profiles"); p := p.(type) {
	case *jsonc.Object: // current format: {"defaults": {}, "list": [...]}
		l, _ := p.Get("list")
		list, _ = l.([]any)
	case []any: // old format: "profiles": [...]
		list = p
	}

	var changes []string
	note := func(c string) {
		if !slices.Contains(changes, c) {
			changes = append(changes, c)
		}
	}
	guid := ""
	found := false
	for _, e := range list {
		prof, ok := e.(*jsonc.Object)
		if !ok {
			continue
		}
		name, _ := prof.Get("name")
		if n, _ := name.(string); !strings.EqualFold(n, distro) {
			continue
		}
		found = true
		if g, _ := prof.Get("guid"); guid == "" && !isTrue(prof, "hidden") {
			guid, _ = g.(string)
		}
		if want.Font != "" && setFont(prof, want.Font) {
			note("font → " + want.Font)
		}
		if d := want.StartingDirectory; d != "" {
			if cur, _ := prof.Get("startingDirectory"); cur != d {
				prof.Set("startingDirectory", d)
				note("starts in " + d)
			}
		}
	}
	if !found {
		return nil, nil, ErrNoProfile
	}
	if want.Default && guid != "" {
		if cur, _ := obj.Get("defaultProfile"); !strings.EqualFold(fmt.Sprint(cur), guid) {
			obj.Set("defaultProfile", guid)
			note("default profile")
		}
	}
	if len(changes) == 0 {
		return settings, nil, nil
	}
	out, err := jsonc.Marshal(obj)
	return out, changes, err
}

// setFont sets font.face and drops the legacy fontFace; true if it changed.
func setFont(prof *jsonc.Object, face string) bool {
	font, _ := prof.Get("font")
	f, ok := font.(*jsonc.Object)
	if !ok {
		f = jsonc.NewObject()
	}
	cur, _ := f.Get("face")
	_, legacy := prof.Get("fontFace")
	if cur == face && !legacy {
		return false
	}
	f.Set("face", face)
	prof.Set("font", f)
	prof.Delete("fontFace")
	return true
}

func isTrue(o *jsonc.Object, k string) bool { v, _ := o.Get(k); return v == true }
