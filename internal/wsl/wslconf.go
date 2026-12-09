// Package wsl changes WSL's own settings in /etc/wsl.conf.
package wsl

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/chase-horton/bootstrapper/internal/files"
	"github.com/chase-horton/bootstrapper/internal/ini"
	"github.com/chase-horton/bootstrapper/internal/pkgmgr"
)

var ConfPath = "/etc/wsl.conf" // var so tests can point it elsewhere

// Result says what Configure did.
type Result struct {
	Changed []ini.Option // empty: everything was already set
	Backup  string       // copy of the old file, if there was one
}

// Options is what wsl.conf should hold:
//   - appendWindowsPath=false keeps the Windows PATH out of Linux (slow
//     completion, wrong node/python);
//   - systemd=true, when the distro has systemd, so services start normally.
func Options() []ini.Option {
	opts := []ini.Option{{Section: "interop", Key: "appendWindowsPath", Value: "false"}}
	for _, p := range []string{"/usr/lib/systemd/systemd", "/lib/systemd/systemd"} {
		if _, err := os.Stat(p); err == nil {
			opts = append(opts, ini.Option{Section: "boot", Key: "systemd", Value: "true"})
			break
		}
	}
	return opts
}

// Configure writes Options into wsl.conf. Changes take effect after
// `wsl --shutdown`.
func Configure() (Result, error) {
	var res Result
	old, err := os.ReadFile(ConfPath)
	if err != nil && !os.IsNotExist(err) {
		return res, err
	}
	updated, changed := ini.SetAll(string(old), Options())
	if len(changed) == 0 {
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
	res.Changed = changed
	return res, nil
}
