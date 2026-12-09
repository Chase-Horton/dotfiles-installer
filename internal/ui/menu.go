package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/chase-horton/bootstrapper/internal/catalog"
)

var (
	Title    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12"))
	Accent   = lipgloss.NewStyle().Foreground(lipgloss.Color("13"))
	Green    = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	Yellow   = lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	Red      = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	Dim      = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	Box      = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("8")).Padding(0, 1)
	cursorSt = lipgloss.NewStyle().Foreground(lipgloss.Color("13")).Bold(true)
)

type item struct {
	id, label, desc string
	bundle          bool
	installed       bool
}

type model struct {
	header     string
	wsl        bool // include WSL-only base tools in the counts
	items      []item
	cursor     int
	picked     map[string]bool
	have       map[string]bool // install status of every catalog tool, checked once
	done, quit bool
}

// Item status lookup, supplied by main so the menu stays free of pkgmgr.
type InstalledFunc func(catalog.Tool) bool

// Pick shows the menu and returns the chosen IDs; ok is false if the user quit.
func Pick(header string, wsl bool, installed InstalledFunc) (ids []string, ok bool, err error) {
	m := model{header: header, wsl: wsl, picked: map[string]bool{}, have: map[string]bool{}}
	for id, t := range catalog.Tools {
		m.have[id] = installed(t)
	}
	for _, id := range catalog.BundleIDs() {
		b := catalog.Bundles[id]
		m.items = append(m.items, item{id: id, label: b.Title, desc: strings.Join(b.Packages, ", "), bundle: true})
	}
	for _, t := range catalog.MenuTools() {
		desc := ""
		if len(t.Deps) > 0 {
			desc = "needs " + strings.Join(t.Deps, ", ")
		}
		m.items = append(m.items, item{id: t.ID, label: t.Name, desc: desc, installed: m.have[t.ID]})
	}

	res, err := tea.NewProgram(m).Run()
	if err != nil {
		return nil, false, err
	}
	fm := res.(model)
	if fm.quit {
		return nil, false, nil
	}
	for _, it := range fm.items { // keep menu order
		if fm.picked[it.id] {
			ids = append(ids, it.id)
		}
	}
	return ids, true, nil
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch k.String() {
	case "ctrl+c", "q", "esc":
		m.quit = true
		return m, tea.Quit
	case "up", "k":
		m.cursor = (m.cursor - 1 + len(m.items)) % len(m.items)
	case "down", "j":
		m.cursor = (m.cursor + 1) % len(m.items)
	case "home", "g":
		m.cursor = 0
	case "end", "G":
		m.cursor = len(m.items) - 1
	case " ", "x":
		id := m.items[m.cursor].id
		m.picked[id] = !m.picked[id]
	case "a": // toggle all tools that aren't installed yet
		all := true
		for _, it := range m.items {
			if !it.bundle && !it.installed && !m.picked[it.id] {
				all = false
			}
		}
		for _, it := range m.items {
			if !it.bundle && !it.installed {
				m.picked[it.id] = !all
			}
		}
	case "n":
		m.picked = map[string]bool{}
	case "enter":
		m.done = true
		return m, tea.Quit
	}
	return m, nil
}

func (m model) selected() []string {
	var ids []string
	for id, on := range m.picked {
		if on {
			ids = append(ids, id)
		}
	}
	return ids
}

func (m model) View() string {
	if m.done || m.quit {
		return "" // leave the terminal clean for the install output
	}
	// tools pulled in by a selected bundle or as a dependency
	covered := map[string]bool{}
	plan, _ := catalog.Resolve(m.selected(), m.wsl)
	for _, t := range plan {
		covered[t.ID] = true
	}

	var b strings.Builder
	b.WriteString(m.header + "\n\n")
	section := ""
	for i, it := range m.items {
		s := "Tools"
		if it.bundle {
			s = "Bundles"
		}
		if s != section {
			if section != "" {
				b.WriteString("\n")
			}
			b.WriteString(Title.Render(s) + "\n")
			section = s
		}

		cur := "  "
		if i == m.cursor {
			cur = cursorSt.Render("❯ ")
		}
		box := Dim.Render("[ ]")
		switch {
		case m.picked[it.id]:
			box = Green.Render("[x]")
		case covered[it.id]:
			box = Accent.Render("[+]") // included by something else
		}
		label := fmt.Sprintf("%-18s", it.label)
		if i == m.cursor {
			label = lipgloss.NewStyle().Bold(true).Render(label)
		}
		note := Dim.Render(it.desc)
		if it.installed {
			note = Green.Render("✓ installed") + " " + note
		}
		b.WriteString(cur + box + " " + label + " " + note + "\n")
	}

	todo, present := 0, 0
	for _, t := range plan {
		switch {
		case t.Apt == "" && t.Pacman == "" && t.Script == "":
		case m.have[t.ID]:
			present++
		default:
			todo++
		}
	}
	b.WriteString("\n" + Yellow.Render(fmt.Sprintf("%d to install", todo)) +
		Dim.Render(fmt.Sprintf(", %d already present (base tools always included)", present)) + "\n")
	b.WriteString(Dim.Render("↑/↓ move · space toggle · a all · n none · enter install · q quit") + "\n")
	return b.String()
}
