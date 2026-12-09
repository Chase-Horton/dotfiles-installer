// Package wsl changes WSL's own settings in /etc/wsl.conf.
package wsl

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/chase-horton/bootstrapper/internal/files"
	"github.com/chase-horton/bootstrapper/internal/pkgmgr"
)

var ConfPath = "/etc/wsl.conf" // var so tests can point it elsewhere

// Result says what DisableWindowsPath did.
type Result struct {
	Changed bool   // false: the setting was already there
	Backup  string // copy of the old file, if there was one
}

// DisableWindowsPath sets [interop] appendWindowsPath=false so the Windows
// PATH stops being added to Linux (slow completion, wrong node/python).
// It takes effect after `wsl --shutdown`.
func DisableWindowsPath() (Result, error) {
	var res Result
	old, err := os.ReadFile(ConfPath)
	if err != nil && !os.IsNotExist(err) {
		return res, err
	}
	updated, changed := SetOption(string(old), "interop", "appendWindowsPath", "false")
	if !changed {
		return res, nil
	}
	if len(old) > 0 {
		if res.Backup, err = files.Backup(ConfPath); err != nil {
			return res, err
		}
	}
	tee := pkgmgr.Sudo("tee", ConfPath) // root-owned; sudo only when not root
	tee.Stdin = strings.NewReader(updated)
	var stderr bytes.Buffer
	tee.Stdout, tee.Stderr = io.Discard, &stderr // tee echoes the file; keep only errors
	if err := tee.Run(); err != nil {
		return res, fmt.Errorf("writing %s: %w %s", ConfPath, err, strings.TrimSpace(stderr.String()))
	}
	res.Changed = true
	return res, nil
}

// SetOption returns ini text with section.key = value, and whether anything
// changed. An existing key is rewritten in place; otherwise the key is added
// at the end of the section, or a new section is appended. Section and key
// names match case-insensitively; comments and other lines are kept as-is.
func SetOption(text, section, key, value string) (string, bool) {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if text == "" {
		lines = nil
	}
	want := key + "=" + value

	inSection, sectionEnd := false, -1 // index after the section's last non-blank line
	for i, line := range lines {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
			inSection = strings.EqualFold(strings.TrimSpace(t[1:len(t)-1]), section)
			if inSection {
				sectionEnd = i + 1
			}
			continue
		}
		if !inSection || t == "" {
			continue
		}
		sectionEnd = i + 1 // new key goes after the section's last line, comments included
		if strings.HasPrefix(t, "#") || strings.HasPrefix(t, ";") {
			continue
		}
		k, v, ok := strings.Cut(t, "=")
		if !ok || !strings.EqualFold(strings.TrimSpace(k), key) {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(v), value) {
			return text, false
		}
		lines[i] = want
		return strings.Join(lines, "\n") + "\n", true
	}

	if sectionEnd >= 0 { // section exists without the key
		lines = append(lines[:sectionEnd], append([]string{want}, lines[sectionEnd:]...)...)
	} else {
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, "["+section+"]", want)
	}
	return strings.Join(lines, "\n") + "\n", true
}
