//go:build windows

package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows/registry"

	"github.com/chase-horton/bootstrapper/internal/config"
)

const fontsKey = `Software\Microsoft\Windows NT\CurrentVersion\Fonts` // under HKCU: per-user fonts

var (
	gdi32               = syscall.NewLazyDLL("gdi32.dll")
	user32              = syscall.NewLazyDLL("user32.dll")
	procAddFontResource = gdi32.NewProc("AddFontResourceW")
	procPostMessage     = user32.NewProc("PostMessageW")
)

// installFont installs the Nerd Font for the current user (no admin), the way
// "Install" in a font's right-click menu does. Returns how many files were
// added; 0 with no error means it was already installed.
func installFont() (int, error) {
	dir := filepath.Join(os.Getenv("LOCALAPPDATA"), `Microsoft\Windows\Fonts`)
	key, _, err := registry.CreateKey(registry.CURRENT_USER, fontsKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return 0, fmt.Errorf("opening font registry key: %w", err)
	}
	defer key.Close()

	if fontPresent(dir) {
		return 0, nil
	}
	registered := registeredPaths(key)

	zr, err := download(config.FiraCodeZip)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, err
	}
	n := 0
	for _, f := range zr.File {
		name := path.Base(f.Name)
		if !wanted(name) {
			continue
		}
		dst := filepath.Join(dir, name)
		if fi, err := os.Stat(dst); err != nil || fi.Size() != int64(f.UncompressedSize64) {
			if err := extract(f, dst); err != nil { // a loaded font is locked, so same-size files are left alone
				return n, fmt.Errorf("writing %s: %w", name, err)
			}
		}
		if !registered[strings.ToLower(dst)] && !registered[strings.ToLower(name)] {
			if err := key.SetStringValue(valueName(name), dst); err != nil {
				return n, fmt.Errorf("registering %s: %w", name, err)
			}
		}
		p, _ := syscall.UTF16PtrFromString(dst)
		procAddFontResource.Call(uintptr(unsafe.Pointer(p))) // usable now, not just after sign-in
		n++
	}
	if n == 0 {
		return 0, fmt.Errorf("no %s fonts in the download", config.FontPrefix)
	}
	const hwndBroadcast, wmFontChange = 0xffff, 0x001D
	procPostMessage.Call(hwndBroadcast, wmFontChange, 0, 0) // tell running apps
	return n, nil
}

// fontPresent: both families' Regular files are in the user or system font
// folder, however they got there (this program, or right-click > Install).
func fontPresent(userDir string) bool {
	for _, f := range []string{config.FontPrefix + "-Regular.ttf", config.FontPrefix + "Mono-Regular.ttf"} {
		_, errUser := os.Stat(filepath.Join(userDir, f))
		_, errSys := os.Stat(filepath.Join(os.Getenv("WINDIR"), "Fonts", f))
		if errUser != nil && errSys != nil {
			return false
		}
	}
	return true
}

// registeredPaths is every file the per-user font key already points at
// (full paths, or bare names), lowercased, so nothing is registered twice.
func registeredPaths(key registry.Key) map[string]bool {
	out := map[string]bool{}
	names, _ := key.ReadValueNames(0)
	for _, n := range names {
		if v, _, err := key.GetStringValue(n); err == nil {
			out[strings.ToLower(v)] = true
		}
	}
	return out
}

// wanted keeps the regular and Mono families; Propo is for proportional text.
func wanted(name string) bool {
	return strings.HasSuffix(name, ".ttf") &&
		(strings.HasPrefix(name, config.FontPrefix+"-") || strings.HasPrefix(name, config.FontPrefix+"Mono-"))
}

func valueName(file string) string { return strings.TrimSuffix(file, ".ttf") + " (TrueType)" }

func download(url string) (*zip.Reader, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("downloading font: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("downloading font: %s", resp.Status)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("downloading font: %w", err)
	}
	return zip.NewReader(bytes.NewReader(b), int64(len(b)))
}

func extract(f *zip.File, dst string) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	tmp := dst + ".tmp"
	w, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(w, r); err != nil {
		w.Close()
		os.Remove(tmp)
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}
