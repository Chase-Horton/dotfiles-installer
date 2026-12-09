//go:build windows

package main

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"

	"github.com/chase-horton/bootstrapper/internal/ini"
)

// mirroredMinBuild is Windows 11 22H2, the first with mirrored networking.
const mirroredMinBuild = 22621

// wslconfigOptions is what %USERPROFILE%\.wslconfig should hold (it applies
// to every WSL 2 distro). The bool is false when mirrored networking was left
// out because this Windows is too old for it.
func wslconfigOptions() ([]ini.Option, bool) {
	opts := []ini.Option{
		{Section: "experimental", Key: "autoMemoryReclaim", Value: "gradual"}, // hand unused RAM back to Windows
	}
	if windows.RtlGetVersion().BuildNumber < mirroredMinBuild {
		return opts, false
	}
	// localhost works both ways, and VPNs and IPv6 behave as on Windows
	return append([]ini.Option{{Section: "wsl2", Key: "networkingMode", Value: "mirrored"}}, opts...), true
}

func wslconfigPath() string { return filepath.Join(os.Getenv("USERPROFILE"), ".wslconfig") }

// configureWSLConfig writes the options in and returns the ones it changed,
// keeping a timestamped copy of the old file.
func configureWSLConfig(opts []ini.Option) ([]ini.Option, string, error) {
	file := wslconfigPath()
	old, err := os.ReadFile(file)
	if err != nil && !os.IsNotExist(err) {
		return nil, "", err
	}
	updated, changed := ini.SetAll(string(old), opts)
	if len(changed) == 0 {
		return nil, "", nil
	}
	backup := ""
	if len(old) > 0 {
		backup = file + ".bak-" + stamp()
		if err := os.WriteFile(backup, old, 0o644); err != nil {
			return nil, "", err
		}
	}
	return changed, backup, writeAtomic(file, []byte(updated))
}
