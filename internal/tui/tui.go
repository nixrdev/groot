// Package tui is the Bubble Tea front end. It renders state and sends
// commands; it never runs tools or owns agent logic.
package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	minWidth  = 80
	minHeight = 24
)

var (
	brandStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("48"))
	mutedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	warnStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	barStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
)

type Model struct {
	workspace string
	width     int
	height    int
	ready     bool
}

func New() Model {
	wd, err := os.Getwd()
	if err != nil {
		wd = "."
	}
	return Model{workspace: wd}
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m Model) View() string {
	if !m.ready {
		return ""
	}
	if m.width < minWidth || m.height < minHeight {
		return warnStyle.Render(fmt.Sprintf(
			"terminal too small (%dx%d); need at least %dx%d",
			m.width, m.height, minWidth, minHeight,
		))
	}

	name := filepath.Base(m.workspace)
	header := lipgloss.JoinHorizontal(
		lipgloss.Top,
		brandStyle.Render("GROOT"),
		"  ",
		mutedStyle.Render(name),
	)
	header = lipgloss.PlaceHorizontal(m.width, lipgloss.Left, header)

	body := mutedStyle.Render("TUI shell — agent runtime not wired yet.\nPress q or Ctrl+C to quit.")
	body = lipgloss.NewStyle().
		Width(m.width).
		Height(m.height - 3).
		Align(lipgloss.Left, lipgloss.Center).
		Render(body)

	footer := barStyle.Render(strings.TrimSpace(fmt.Sprintf(
		"%s  •  q / Ctrl+C quit",
		m.workspace,
	)))
	footer = lipgloss.PlaceHorizontal(m.width, lipgloss.Left, footer)

	return lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
}

// Run starts the interactive program and blocks until it exits.
func Run() error {
	p := tea.NewProgram(New(), tea.WithAltScreen())
	_, err := p.Run()
	return err
}
