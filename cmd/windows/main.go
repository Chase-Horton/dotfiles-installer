//go:build windows

// The Windows side: finds the WSL distro, copies the Linux bootstrapper into
// it, asks it what's installed, shows the same menu, then runs the Linux
// program in the distro with the selection. All the installing happens there.
package main

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"unicode/utf16"

	"github.com/chase-horton/bootstrapper/internal/catalog"
	"github.com/chase-horton/bootstrapper/internal/probe"
	"github.com/chase-horton/bootstrapper/internal/ui"
)

//go:embed linux.bin
var linuxBin []byte // the cmd/linux build, put here by build.sh

const helperDir = "$HOME/.cache/dotfiles-bootstrap" // inside the distro

func main() {
	distroFlag := flag.String("distro", "", "WSL distro to set up (default: the default distro)")
	only := flag.String("only", "", "comma-separated bundles/tools, skipping the menu")
	dryRun := flag.Bool("dry-run", false, "show the plan in WSL and exit")
	yes := flag.Bool("y", false, "don't ask for confirmation in WSL")
	noDotfiles := flag.Bool("no-dotfiles", false, "install packages only; don't touch configs")
	noFont := flag.Bool("no-font", false, "skip the Nerd Font install and Windows Terminal font setting")
	noWindows := flag.Bool("no-windows", false, "change nothing on Windows (font, Windows Terminal, .wslconfig)")
	flag.Parse()

	if _, err := exec.LookPath("wsl.exe"); err != nil {
		fail("WSL isn't installed. In an admin terminal run:\n\n    wsl --install\n\nthen reboot and run this again.")
	}
	distro, err := pickDistro(*distroFlag)
	if err != nil {
		fail("%v", err)
	}

	fmt.Println(ui.Dim.Render("Copying the bootstrapper into " + distro + "…"))
	helper, err := installHelper(distro)
	if err != nil {
		fail("copying into %s: %v", distro, err)
	}

	fmt.Println(ui.Dim.Render("Checking what's installed in " + distro + "…"))
	rep, err := status(distro, helper)
	if err != nil {
		fail("%v", err)
	}

	ids := *only
	if ids == "" {
		header := ui.Banner(rep.OS, "from Windows → WSL distro "+distro)
		picked, ok, err := ui.Pick(header, rep.OS.WSL, rep.InstalledFunc())
		if err != nil {
			fail("menu: %v", err)
		}
		if !ok {
			fmt.Println(ui.Dim.Render("Cancelled."))
			return
		}
		if len(picked) == 0 {
			fmt.Println(ui.Dim.Render("Nothing selected."))
			return
		}
		ids = strings.Join(picked, ",")
	}

	// Hand over to the Linux program: it prints the plan, asks to proceed
	// (sudo password included), installs, and sets up dotfiles.
	args := []string{"-only", ids, "-from-windows"}
	if name, email := gitIdentity(distro, !*yes && !*dryRun); name != "" || email != "" {
		args = append(args, "-git-name", name, "-git-email", email)
	}
	if *dryRun {
		args = append(args, "-dry-run")
	}
	if *yes {
		args = append(args, "-y")
	}
	if *noDotfiles {
		args = append(args, "-no-dotfiles")
	}
	confBefore := readWSLConf(distro)
	cmd := wsl(distro, append([]string{helper}, args...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			os.Exit(exit.ExitCode()) // includes probe.ExitCancelled: no Windows changes either
		}
		fail("running in %s: %v", distro, err)
	}

	if *noWindows {
		return
	}
	o := windowsOpts{font: !*noFont, yes: *yes, tick: planHas(ids, "tick")}
	if *dryRun {
		printWindowsPlan(distro, o)
		return
	}
	runWindowsSteps(distro, o, readWSLConf(distro) != confBefore)
}

// planHas says whether the selection (bundles and deps expanded) installs id.
func planHas(ids, id string) bool {
	plan, _ := catalog.Resolve(strings.Split(ids, ","), true) // the Linux run already rejected bad ids
	for _, t := range plan {
		if t.ID == id {
			return true
		}
	}
	return false
}

// readWSLConf is the distro's /etc/wsl.conf ("" if missing), read before and
// after the Linux program so we know whether WSL needs a restart.
func readWSLConf(distro string) string {
	out, _ := wsl(distro, "cat", "/etc/wsl.conf").Output()
	return string(out)
}

// wsl runs argv directly in the distro (--exec: no shell, args kept as-is).
func wsl(distro string, argv ...string) *exec.Cmd {
	return exec.Command("wsl.exe", append([]string{"-d", distro, "--exec"}, argv...)...)
}

// pickDistro returns the requested distro, or the default one. Docker
// Desktop's internal distros are never picked.
func pickDistro(want string) (string, error) {
	out, err := exec.Command("wsl.exe", "-l", "-v").Output()
	if err != nil {
		return "", fmt.Errorf("listing WSL distros: %v", err)
	}
	var names []string
	def := ""
	for i, line := range strings.Split(decode(out), "\n") {
		f := strings.Fields(strings.ReplaceAll(line, "*", " * "))
		if i == 0 || len(f) == 0 { // header: NAME STATE VERSION
			continue
		}
		star := f[0] == "*"
		if star {
			f = f[1:]
		}
		if len(f) == 0 || strings.HasPrefix(f[0], "docker-desktop") {
			continue
		}
		names = append(names, f[0])
		if star {
			def = f[0]
		}
	}
	if len(names) == 0 {
		return "", errors.New("no WSL distro installed. Run:\n\n    wsl --install -d Ubuntu\n\nfinish its first-time setup (username/password), then run this again.")
	}
	if want != "" {
		for _, n := range names {
			if strings.EqualFold(n, want) {
				return n, nil
			}
		}
		return "", fmt.Errorf("no distro %q; installed: %s", want, strings.Join(names, ", "))
	}
	if def == "" {
		def = names[0] // default was docker-desktop
	}
	return def, nil
}

// installHelper copies the Linux binary into the distro through stdin and
// returns its path there. The hash check catches a mangled copy.
func installHelper(distro string) (string, error) {
	script := `set -e
d="` + helperDir + `"
mkdir -p "$d"
cat > "$d/bootstrapper.tmp"
chmod 755 "$d/bootstrapper.tmp"
mv "$d/bootstrapper.tmp" "$d/bootstrapper"
echo "$d/bootstrapper"
sha256sum "$d/bootstrapper" | cut -d' ' -f1`
	cmd := wsl(distro, "sh", "-c", script)
	cmd.Stdin = bytes.NewReader(linuxBin)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%v %s", err, strings.TrimSpace(stderr.String()))
	}
	lines := strings.Fields(string(out))
	if len(lines) != 2 {
		return "", fmt.Errorf("unexpected output: %q", out)
	}
	sum := sha256.Sum256(linuxBin)
	if lines[1] != hex.EncodeToString(sum[:]) {
		return "", errors.New("copy is corrupt (checksum mismatch)")
	}
	return lines[0], nil
}

// status asks the Linux binary for distro info and install state.
func status(distro, helper string) (probe.Report, error) {
	var rep probe.Report
	cmd := wsl(distro, helper, "-status")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return rep, fmt.Errorf("checking %s: %v %s", distro, err, strings.TrimSpace(stderr.String()))
	}
	if err := json.Unmarshal(out, &rep); err != nil {
		return rep, fmt.Errorf("reading status from %s: %v", distro, err)
	}
	return rep, nil
}

// decode reads wsl.exe's own output, which is UTF-16LE.
func decode(b []byte) string {
	b = bytes.TrimPrefix(b, []byte{0xff, 0xfe}) // BOM
	if len(b) < 2 || b[1] != 0 {
		return strings.ReplaceAll(string(b), "\r", "") // already UTF-8 (WSL_UTF8=1)
	}
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = uint16(b[2*i]) | uint16(b[2*i+1])<<8
	}
	return strings.ReplaceAll(string(utf16.Decode(u)), "\r", "")
}

func fail(format string, a ...any) {
	fmt.Fprintln(os.Stderr, ui.Accent.Render("error: ")+fmt.Sprintf(format, a...))
	os.Exit(1)
}
