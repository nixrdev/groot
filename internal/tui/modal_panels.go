package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type activityModal struct{}

func (activityModal) title() string { return "Activity" }

func (activityModal) hints() string { return "esc close" }

func (activityModal) width(int) int { return 62 }

func (a activityModal) update(msg tea.KeyMsg, _ int) (modal, tea.Cmd) {
	if msg.String() == "ctrl+o" {
		return nil, nil
	}
	return a, nil
}

func (activityModal) body(w, _ int) string {
	return strings.Join([]string{
		"",
		mutedStyle.Render("Nothing has run yet."),
		"",
		faintStyle.Render(wrap("Reads, searches, edits and commands appear here with their status and duration once the agent runtime is connected.", w)),
		"",
	}, "\n")
}

type sessionsModal struct{}

func (sessionsModal) title() string { return "Sessions" }

func (sessionsModal) hints() string { return "esc close" }

func (sessionsModal) width(int) int { return 62 }

func (s sessionsModal) update(msg tea.KeyMsg, _ int) (modal, tea.Cmd) {
	if msg.String() == "ctrl+r" {
		return nil, nil
	}
	return s, nil
}

func (sessionsModal) body(w, _ int) string {
	return strings.Join([]string{
		"",
		mutedStyle.Render("No saved sessions for this workspace yet."),
		"",
		faintStyle.Render(wrap("Sessions are listed here, newest first, once the session log is in place. Pick one to resume it.", w)),
		"",
	}, "\n")
}

type helpModal struct{ keys keyMap }

func newHelpModal(k keyMap) modal { return helpModal{keys: k} }

func (helpModal) title() string { return "Shortcuts" }

func (helpModal) hints() string { return "esc close" }

func (helpModal) width(int) int { return 58 }

func (h helpModal) update(msg tea.KeyMsg, _ int) (modal, tea.Cmd) {
	if msg.String() == "?" || msg.String() == "enter" {
		return nil, nil
	}
	return h, nil
}

func (h helpModal) body(int, int) string {
	lines := []string{""}
	for i, g := range h.keys.groups() {
		if i > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, headingStyle.Render(g.name))
		for _, b := range g.bindings {
			help := b.Help()
			lines = append(lines, "  "+mutedStyle.Render(padRight(help.Key, 10))+titleStyle.Render(help.Desc))
		}
	}
	return strings.Join(append(lines, ""), "\n")
}
