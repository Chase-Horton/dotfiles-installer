package install

import (
	"bytes"
	"embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/chase-horton/dotfiles/linux/internal/catalog"
	"github.com/chase-horton/dotfiles/linux/internal/config"
	"github.com/chase-horton/dotfiles/linux/internal/pkgmgr"
)

var (
	green = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Render
	red   = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Render
	dim   = lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render
)

type Runner struct {
	PM      pkgmgr.Manager
	Scripts embed.FS  // the //go:embed scripts/*.sh
	Log     io.Writer // full output of every command
}

func (r *Runner) Run(plan []catalog.Tool) {
	var todo []catalog.Tool
	for _, t := range plan {
		if t.Apt != "" || t.Pacman != "" || t.Script != "" { // drop bundles, they install nothing
			todo = append(todo, t)
		}
	}

	if os.Geteuid() != 0 { // ask for the sudo password once, before output gets captured
		v := exec.Command("sudo", "-v")
		v.Stdin, v.Stdout, v.Stderr = os.Stdin, os.Stdout, os.Stderr
		v.Run()
	}

	n := len(todo)
	r.step(0, n, "package lists", "updated", r.PM.UpdateCmd())

	bad := map[string]bool{} // failed or skipped IDs
	var installed, present, failed, skipped int
	for i, t := range todo {
		label := header(i+1, n, t.Name)

		if dep := firstBad(t.Deps, bad); dep != "" {
			fmt.Println(label, dim("– skipped (needs "+dep+")"))
			bad[t.ID] = true
			skipped++
			continue
		}
		if IsInstalled(t, r.PM) {
			fmt.Println(label, dim("· already installed"))
			present++
			continue
		}
		if r.step(i+1, n, t.Name, "installed", r.cmdFor(t)) {
			installed++
		} else {
			bad[t.ID] = true
			failed++
		}
	}
	fmt.Printf("\nDone: %d installed, %d already there, %d failed, %d skipped.\n", installed, present, failed, skipped)
}

// step runs one command quietly and prints a single status line.
func (r *Runner) step(i, n int, name, verb string, cmd *exec.Cmd) bool {
	label := header(i, n, name)
	fmt.Print(label, dim(" working…"))

	var buf bytes.Buffer
	fmt.Fprintf(r.Log, "\n===== %s: %s =====\n", name, strings.Join(cmd.Args, " "))
	cmd.Stdout = io.MultiWriter(&buf, r.Log) // keep a copy for the error tail
	cmd.Stderr = cmd.Stdout
	cmd.Stdin = os.Stdin // sudo can still ask if its cache expired

	start := time.Now()
	err := cmd.Run()
	fmt.Print("\r\033[K") // wipe the "working…" line

	if err != nil {
		fmt.Println(label, red("✗ failed"))
		fmt.Println(dim(indent(tail(buf.String(), 15))))
		return false
	}
	fmt.Println(label, green("✓ "+verb), dim(fmt.Sprintf("(%.1fs)", time.Since(start).Seconds())))
	return true
}

// cmdFor picks the package manager if it has the tool, otherwise the embedded script.
func (r *Runner) cmdFor(t catalog.Tool) *exec.Cmd {
	if pkgs := strings.Fields(r.PM.Pkg(t)); len(pkgs) > 0 {
		return r.PM.InstallCmd(pkgs...)
	}
	body, err := r.Scripts.ReadFile("scripts/" + t.Script)
	if err != nil {
		return exec.Command("false") // missing script shows as a failure, not a crash
	}
	cmd := exec.Command("bash", "-c", string(body), t.Script) // $0 = script name in errors
	cmd.Env = append(os.Environ(), config.ScriptEnv()...)     // urls live in config, not the scripts
	return cmd
}

func header(i, n int, name string) string { return fmt.Sprintf("[%2d/%d] %-16s", i, n, name) }

func firstBad(deps []string, bad map[string]bool) string {
	for _, d := range deps {
		if bad[d] {
			return d
		}
	}
	return ""
}

func tail(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

func indent(s string) string { return "        " + strings.ReplaceAll(s, "\n", "\n        ") }
