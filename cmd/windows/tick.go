//go:build windows

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows/registry"

	"github.com/chase-horton/bootstrapper/internal/config"
	"github.com/chase-horton/bootstrapper/internal/ui"
)

// The Linux side installs tk and its `tk serve` user service; this half puts
// the desktop app on Windows and keeps WSL running from sign-in, so the
// service is always up for the app.

const (
	runKey      = `Software\Microsoft\Windows\CurrentVersion\Run`
	keepAliveID = "tk serve (WSL)" // value name under HKCU\...\Run
)

func tickDir() string { return filepath.Join(os.Getenv("LOCALAPPDATA"), `Programs\tk`) }
func tickExe() string { return filepath.Join(tickDir(), "tk-desktop.exe") }
func tickShortcut() string {
	return filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs\tk.lnk`)
}

// keepAlive is a hidden wsl.exe that never exits: WSL stops an idle distro
// (and its systemd services) once no Windows process is attached to it.
func keepAlive(distro string) []string {
	return []string{"conhost.exe", "--headless", "wsl.exe", "-d", distro, "--exec", "sleep", "infinity"}
}

func printTickPlan(distro string) {
	fmt.Println(label("tk desktop"), tickExe(), ui.Dim.Render("+ Start menu shortcut"))
	fmt.Println(label("tk serve"), "keep "+distro+" running from sign-in", ui.Dim.Render("(HKCU Run: "+keepAliveID+")"))
}

func stepTick(distro string) {
	switch ver, err := installTickDesktop(); {
	case err != nil:
		fmt.Println(label("tk desktop"), ui.Red.Render("✗ "+err.Error()))
	case ver == "":
		fmt.Println(label("tk desktop"), ui.Dim.Render("· already up to date"))
	default:
		fmt.Println(label("tk desktop"), ui.Green.Render("✓ "+ver+" installed, in the Start menu as tk"))
	}
	switch changed, err := setKeepAlive(distro); {
	case err != nil:
		fmt.Println(label("tk serve"), ui.Red.Render("✗ "+err.Error()))
	case !changed:
		fmt.Println(label("tk serve"), ui.Dim.Render("· "+distro+" already kept running from sign-in"))
	default:
		fmt.Println(label("tk serve"), ui.Green.Render("✓ "+distro+" kept running from sign-in, so tk serve is always up"))
	}
}

// installTickDesktop downloads the latest desktop app unless that version is
// already there. Returns the version installed, "" when nothing changed.
func installTickDesktop() (string, error) {
	tag, url, err := tickDesktopAsset()
	if err != nil {
		return "", err
	}
	stampFile := filepath.Join(tickDir(), "version")
	if b, err := os.ReadFile(stampFile); err == nil && strings.TrimSpace(string(b)) == tag {
		if _, err := os.Stat(tickExe()); err == nil {
			return "", nil
		}
	}
	if err := os.MkdirAll(tickDir(), 0o755); err != nil {
		return "", err
	}
	tmp := tickExe() + ".tmp"
	if err := fetch(url, tmp); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, tickExe()); err != nil {
		os.Remove(tmp)
		return "", fmt.Errorf("replacing %s (close the tk app and run again): %w", tickExe(), err)
	}
	if err := os.WriteFile(stampFile, []byte(tag), 0o644); err != nil {
		return "", err
	}
	return tag, makeShortcut(tickShortcut(), tickExe())
}

// tickDesktopAsset finds the release's tk-desktop_<ver>_windows_amd64.exe.
func tickDesktopAsset() (tag, url string, err error) {
	resp, err := http.Get(config.TickAPI)
	if err != nil {
		return "", "", fmt.Errorf("finding the latest release: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("finding the latest release: %s", resp.Status)
	}
	var rel struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return "", "", fmt.Errorf("reading the latest release: %w", err)
	}
	for _, a := range rel.Assets {
		if strings.HasPrefix(a.Name, "tk-desktop_") && strings.HasSuffix(a.Name, "_windows_amd64.exe") {
			return rel.Tag, a.URL, nil
		}
	}
	return "", "", fmt.Errorf("release %s has no windows desktop app", rel.Tag)
}

func fetch(url, dst string) error {
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("downloading: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("downloading: %s", resp.Status)
	}
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		os.Remove(dst)
		return fmt.Errorf("downloading: %w", err)
	}
	return f.Close()
}

// makeShortcut writes a .lnk through the WScript.Shell COM object.
func makeShortcut(lnk, target string) error {
	q := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
	ps := "$s=(New-Object -ComObject WScript.Shell).CreateShortcut(" + q(lnk) + ");" +
		"$s.TargetPath=" + q(target) + ";$s.WorkingDirectory=" + q(filepath.Dir(target)) + ";$s.Save()"
	if out, err := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", ps).CombinedOutput(); err != nil {
		return fmt.Errorf("start menu shortcut: %v %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// setKeepAlive registers the keep-alive to run at sign-in and, when it's new
// or changed, starts it now too. Reports whether anything changed.
func setKeepAlive(distro string) (bool, error) {
	argv := keepAlive(distro)
	want := strings.Join(argv, " ") // distro names have no spaces
	key, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return false, fmt.Errorf("opening the Run registry key: %w", err)
	}
	defer key.Close()
	if cur, _, err := key.GetStringValue(keepAliveID); err == nil && cur == want {
		return false, nil
	}
	if err := key.SetStringValue(keepAliveID, want); err != nil {
		return false, fmt.Errorf("adding the sign-in entry: %w", err)
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	const detachedProcess = 0x00000008
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: detachedProcess | syscall.CREATE_NEW_PROCESS_GROUP}
	if err := cmd.Start(); err != nil {
		return true, fmt.Errorf("starting it now (it still runs at next sign-in): %w", err)
	}
	return true, cmd.Process.Release()
}
