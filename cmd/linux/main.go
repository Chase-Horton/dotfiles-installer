package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/chase-horton/bootstrapper/internal/catalog"
	"github.com/chase-horton/bootstrapper/internal/config"
	"github.com/chase-horton/bootstrapper/internal/dotrepo"
	"github.com/chase-horton/bootstrapper/internal/files"
	"github.com/chase-horton/bootstrapper/internal/install"
	"github.com/chase-horton/bootstrapper/internal/pkgmgr"
	"github.com/chase-horton/bootstrapper/internal/platform"
	"github.com/chase-horton/bootstrapper/internal/probe"
	"github.com/chase-horton/bootstrapper/internal/ui"
	"github.com/chase-horton/bootstrapper/internal/wsl"
)

func main() {
	only := flag.String("only", "", "comma-separated bundles/tools to install, skipping the menu (e.g. shell,neovim)")
	dryRun := flag.Bool("dry-run", false, "show the install plan and exit")
	yes := flag.Bool("y", false, "don't ask for confirmation")
	logPath := flag.String("log", defaultLog(), "file for full command output")
	list := flag.Bool("list", false, "list bundles and tools, then exit")
	configsFlag := flag.String("configs", "", "link configs from this local folder instead of cloning the dotfiles repo")
	repo := flag.String("repo", config.DotfilesRepo, "dotfiles repo to clone into "+config.DotfilesDir)
	noDotfiles := flag.Bool("no-dotfiles", false, "install packages only; don't touch configs")
	status := flag.Bool("status", false, "print distro and install status as JSON (used by the Windows program)")
	gitName := flag.String("git-name", "", "set git's global user.name (asked for by the Windows program)")
	gitEmail := flag.String("git-email", "", "set git's global user.email")
	fromWindows := flag.Bool("from-windows", false, "run by the Windows program, which restarts WSL itself")
	approve := flag.Bool("approve", false, "add the keys of PCs that asked to read the password store, then exit")
	flag.Parse()

	if *list {
		printCatalog()
		return
	}
	if *approve {
		approveRequests()
		return
	}
	if *status {
		rep, err := probe.Collect()
		if err != nil {
			fail("%v", err)
		}
		json.NewEncoder(os.Stdout).Encode(rep)
		return
	}

	osInfo, err := platform.Detect()
	if err != nil {
		fail("detecting platform: %v", err)
	}
	pm, err := pkgmgr.For(osInfo)
	if err != nil {
		fail("%v", err)
	}
	installed := func(t catalog.Tool) bool { return install.IsInstalled(t, pm) }

	header := ui.Banner(osInfo, "")

	var ids []string
	if *only != "" {
		fmt.Println(header)
		ids = splitList(*only)
	} else {
		var ok bool
		ids, ok, err = ui.Pick(header, osInfo.WSL, installed)
		if err != nil {
			fail("menu: %v", err)
		}
		if !ok {
			fmt.Println(ui.Dim.Render("Cancelled."))
			return
		}
		fmt.Println(header)
	}
	if len(ids) == 0 {
		fmt.Println(ui.Dim.Render("Nothing selected."))
		return
	}

	plan, err := catalog.Resolve(ids, osInfo.WSL)
	if err != nil {
		fail("%v", err)
	}
	printPlan(ids, plan, installed)

	var dots []config.Dotfile
	src := dotSource{dir: config.Path(config.DotfilesDir), repo: *repo}
	if *configsFlag != "" {
		if src.dir, err = filepath.Abs(*configsFlag); err != nil {
			fail("%v", err)
		}
		src.repo = "" // use the folder as it is
	}
	if !*noDotfiles {
		dots = dotfilesFor(plan)
		printDotfilePlan(dots, src)
	}
	git := gitIdentity{name: *gitName, email: *gitEmail}
	git.printPlan()
	passwords := slices.ContainsFunc(plan, func(t catalog.Tool) bool { return t.ID == "gopass" })
	if passwords {
		printPasswordPlan(*yes)
	}
	if osInfo.WSL {
		fmt.Println(ui.Title.Render("WSL"))
		for _, o := range wsl.Options() {
			fmt.Printf("  %-18s %s\n", "wsl.conf", o.String()+" "+ui.Dim.Render(wslWhy[o.Key]))
		}
		fmt.Println()
	}

	if *dryRun {
		return
	}
	if !*yes && !confirm("Proceed?") {
		fmt.Println(ui.Dim.Render("Cancelled."))
		os.Exit(probe.ExitCancelled)
	}

	logFile, err := openLog(*logPath)
	if err != nil {
		fail("opening log: %v", err)
	}
	defer logFile.Close()

	fmt.Println()
	r := install.Runner{PM: pm, Log: logFile}
	r.Run(plan)
	deployDotfiles(src, dots)
	git.apply()
	if passwords && !*yes {
		setupPasswords()
	}
	if osInfo.WSL {
		fixWSLConf(*fromWindows)
	}
	fmt.Println()
	fmt.Println(ui.Dim.Render("Full log: " + *logPath))
}

func printPlan(ids []string, plan []catalog.Tool, installed ui.InstalledFunc) {
	fmt.Println()
	fmt.Println(ui.Title.Render("Selected: ") + strings.Join(ids, ", "))
	fmt.Println(ui.Title.Render("Install plan"))
	n := 0
	for _, t := range plan {
		if t.Apt == "" && t.Pacman == "" && t.Script == "" {
			continue // bundle-like entries install nothing
		}
		n++
		status := ui.Yellow.Render("install")
		if installed(t) {
			status = ui.Green.Render("✓ present")
		}
		extra := ""
		if slices.Contains(catalog.Base.Packages, t.ID) {
			extra = ui.Dim.Render(" base")
		} else if t.Hidden {
			extra = ui.Dim.Render(" dependency")
		}
		fmt.Printf("  %s %-18s %s%s\n", ui.Dim.Render(fmt.Sprintf("%2d.", n)), t.Name, status, extra)
	}
	fmt.Println()
}

func printCatalog() {
	fmt.Println(ui.Title.Render("Bundles"))
	for _, id := range catalog.BundleIDs() {
		b := catalog.Bundles[id]
		fmt.Printf("  %-12s %s\n", id, ui.Dim.Render(strings.Join(b.Packages, ", ")))
	}
	fmt.Println(ui.Title.Render("Tools"))
	for _, t := range catalog.MenuTools() {
		fmt.Printf("  %-12s %s\n", t.ID, ui.Dim.Render(t.Name))
	}
}

var stdin = bufio.NewReader(os.Stdin) // one reader, so typed-ahead input isn't lost between prompts

func confirm(q string) bool {
	fmt.Print(q + ui.Dim.Render(" [y/N] "))
	line, _ := stdin.ReadString('\n')
	a := strings.ToLower(strings.TrimSpace(line))
	return a == "y" || a == "yes"
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func defaultLog() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "dotfiles-bootstrap.log")
}

func openLog(path string) (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	return os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
}

func fail(format string, a ...any) {
	fmt.Fprintln(os.Stderr, ui.Accent.Render("error: ")+fmt.Sprintf(format, a...))
	os.Exit(1)
}

// dotfilesFor keeps the configs whose tool is in the plan (or that have no tool).
func dotfilesFor(plan []catalog.Tool) []config.Dotfile {
	inPlan := map[string]bool{}
	for _, t := range plan {
		inPlan[t.ID] = true
	}
	var out []config.Dotfile
	for _, d := range config.Dotfiles {
		if d.Tool == "" || inPlan[d.Tool] {
			out = append(out, d)
		}
	}
	return out
}

// dotSource is where the configs are linked from: a clone of repo kept at
// dir, or (repo == "") a local folder used as-is.
type dotSource struct{ dir, repo string }

func printDotfilePlan(dots []config.Dotfile, src dotSource) {
	if len(dots) == 0 {
		return
	}
	from := tilde(src.dir)
	if src.repo != "" {
		from = src.repo + " → " + from + " (clone, or pull if no local changes)"
	}
	fmt.Println(ui.Title.Render("Dotfiles") + ui.Dim.Render(" from "+from))
	for _, d := range dots {
		fmt.Printf("  %-18s %s %s %s\n", d.Name, d.Link, ui.Dim.Render("→"), tilde(filepath.Join(src.dir, d.Src)))
	}
	fmt.Println(ui.Dim.Render("  anything replaced is backed up to " + config.BackupDir))
	fmt.Println()
}

func deployDotfiles(src dotSource, dots []config.Dotfile) {
	if len(dots) == 0 {
		return
	}
	fmt.Println()
	fmt.Println(ui.Title.Render("Dotfiles"))
	if src.repo != "" {
		label := fmt.Sprintf("  %-18s", "repo")
		res, err := dotrepo.Sync(src.dir, src.repo)
		if err != nil {
			fmt.Println(label, ui.Red.Render("✗ "+err.Error()))
			fmt.Println(ui.Yellow.Render("  ! dotfiles skipped; fix the above and run again"))
			return
		}
		switch {
		case res.Warn != "":
			fmt.Println(label, ui.Yellow.Render("! "+res.Action+": "+res.Warn))
		case res.Action == "up to date" || strings.HasPrefix(res.Action, "local changes"):
			fmt.Println(label, ui.Dim.Render("· "+tilde(src.dir)+" "+res.Action))
		default:
			fmt.Println(label, ui.Green.Render("✓ "+res.Action), tilde(src.dir))
		}
		if res.Backup != "" {
			fmt.Println(ui.Dim.Render(fmt.Sprintf("  %-18s   old copy moved to: %s", "", tilde(res.Backup))))
		}
	}
	for _, d := range dots {
		res, err := files.Deploy(src.dir, d)
		label := fmt.Sprintf("  %-18s", d.Name)
		switch {
		case err != nil:
			fmt.Println(label, ui.Red.Render("✗ "+err.Error()))
			continue
		case res.Already:
			fmt.Println(label, ui.Dim.Render("· already linked"), tilde(res.Link))
		default:
			fmt.Println(label, ui.Green.Render("✓ linked"), tilde(res.Link), ui.Dim.Render("→"), tilde(res.Target))
		}
		for _, b := range res.Backups {
			fmt.Println(ui.Dim.Render(fmt.Sprintf("  %-18s   backup: %s", "", tilde(b))))
		}
	}
}

// tilde shortens paths under home to ~/… for display.
func tilde(p string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return p
	}
	if p == home {
		return "~"
	}
	if strings.HasPrefix(p, home+"/") {
		return "~" + p[len(home):]
	}
	return p
}

var wslWhy = map[string]string{
	"appendWindowsPath": "(keeps Windows PATH out of Linux)",
	"systemd":           "(services start normally)",
}

func fixWSLConf(fromWindows bool) {
	fmt.Println()
	fmt.Println(ui.Title.Render("WSL"))
	label := fmt.Sprintf("  %-18s", "wsl.conf")
	res, err := wsl.Configure()
	switch {
	case err != nil:
		fmt.Println(label, ui.Red.Render("✗ "+err.Error()))
	case len(res.Changed) == 0:
		fmt.Println(label, ui.Dim.Render("· already set up"))
	default:
		for _, o := range res.Changed {
			fmt.Println(label, ui.Green.Render("✓ "+o.String()))
		}
		if res.Backup != "" {
			fmt.Println(ui.Dim.Render(fmt.Sprintf("  %-18s   backup: %s", "", tilde(res.Backup))))
		}
		if !fromWindows { // the Windows program offers to restart WSL itself
			fmt.Println(ui.Yellow.Render("  ! restart WSL to apply: run `wsl --shutdown` in Windows, then reopen the terminal"))
		}
	}
}

// gitIdentity is the user.name / user.email to set; empty values are skipped.
type gitIdentity struct{ name, email string }

func (g gitIdentity) settings() [][2]string {
	var out [][2]string
	if g.name != "" {
		out = append(out, [2]string{"user.name", g.name})
	}
	if g.email != "" {
		out = append(out, [2]string{"user.email", g.email})
	}
	return out
}

func (g gitIdentity) printPlan() {
	if len(g.settings()) == 0 {
		return
	}
	fmt.Println(ui.Title.Render("Git"))
	for _, s := range g.settings() {
		fmt.Printf("  %-18s %s\n", s[0], s[1])
	}
	fmt.Println()
}

// apply runs after the install, so git (in the base bundle) is there.
func (g gitIdentity) apply() {
	if len(g.settings()) == 0 {
		return
	}
	fmt.Println()
	fmt.Println(ui.Title.Render("Git"))
	for _, s := range g.settings() {
		label := fmt.Sprintf("  %-18s", s[0])
		cur, _ := exec.Command("git", "config", "--global", s[0]).Output()
		if strings.TrimSpace(string(cur)) == s[1] {
			fmt.Println(label, ui.Dim.Render("· already "+s[1]))
			continue
		}
		if out, err := exec.Command("git", "config", "--global", s[0], s[1]).CombinedOutput(); err != nil {
			fmt.Println(label, ui.Red.Render("✗ "+err.Error()+" "+strings.TrimSpace(string(out))))
			continue
		}
		fmt.Println(label, ui.Green.Render("✓ "+s[1]))
	}
}
