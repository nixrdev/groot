package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type paletteItem struct {
	label string
	hint  string
	open  func() modal
}

type paletteModal struct {
	input textinput.Model
	items []paletteItem
	shown []int
	sel   int
}

func newPalette(m Model) modal {
	in := textinput.New()
	in.Prompt = "› "
	in.PromptStyle = brandStyle
	in.TextStyle = titleStyle
	in.Placeholder = "Type a command"
	in.PlaceholderStyle = faintStyle
	in.Focus()

	cfg, provider, keys := m.cfg, m.provider, m.keys
	p := paletteModal{input: in, items: []paletteItem{
		{"New session", "", func() modal {
			return newConfirm("New session", "Clear this conversation and start over? Transcripts are not saved yet.", "Start new", newSessionMsg{})
		}},
		{"Switch provider", "", func() modal { return newProviderModal(cfg, provider) }},
		{"Review changes", keys.Changes.Help().Key, func() modal { return newChangesModal(inspectWorkspace()) }},
		{"Activity", keys.Activity.Help().Key, func() modal { return activityModal{} }},
		{"Sessions", keys.Sessions.Help().Key, func() modal { return sessionsModal{} }},
		{"Keyboard shortcuts", keys.Help.Help().Key, func() modal { return newHelpModal(keys) }},
		{"Quit Groot", "", func() modal { return newConfirm("Quit", "Close Groot?", "Quit", quitMsg{}) }},
	}}
	p.filter()
	return p
}

func (p paletteModal) title() string { return "Commands" }

func (p paletteModal) hints() string { return "↑↓ move · enter open · esc close" }

func (p paletteModal) width(int) int { return 62 }

func (p paletteModal) update(msg tea.KeyMsg, _ int) (modal, tea.Cmd) {
	switch msg.String() {
	case "ctrl+p":
		return nil, nil
	case "up", "ctrl+k":
		p.sel = max(p.sel-1, 0)
		return p, nil
	case "down", "ctrl+n":
		p.sel = min(p.sel+1, max(len(p.shown)-1, 0))
		return p, nil
	case "enter":
		if len(p.shown) == 0 {
			return p, nil
		}
		item := p.items[p.shown[p.sel]]
		return p, func() tea.Msg { return replaceModalMsg{item.open()} }
	}
	var cmd tea.Cmd
	p.input, cmd = p.input.Update(msg)
	p.filter()
	return p, cmd
}

func (p *paletteModal) filter() {
	q := strings.ToLower(strings.TrimSpace(p.input.Value()))
	p.shown = p.shown[:0]
	for i, it := range p.items {
		if subsequence(strings.ToLower(it.label), q) {
			p.shown = append(p.shown, i)
		}
	}
	p.sel = min(p.sel, max(len(p.shown)-1, 0))
}

func subsequence(s, q string) bool {
	i := 0
	for _, r := range s {
		if i < len(q) && rune(q[i]) == r {
			i++
		}
	}
	return i == len(q)
}

func (p paletteModal) body(w, maxH int) string {
	p.input.Width = w - 3
	lines := []string{"", p.input.View(), ruleStyle.Render(strings.Repeat("─", w))}
	if len(p.shown) == 0 {
		lines = append(lines, "  "+faintStyle.Render("No matching commands"))
	}
	rows := max(maxH-5, 1)
	top := window(p.sel, 0, rows, len(p.shown))
	for i := top; i < min(len(p.shown), top+rows); i++ {
		it := p.items[p.shown[i]]
		lines = append(lines, listRow(it.label, faintStyle.Render(it.hint), i == p.sel, w))
	}
	return strings.Join(append(lines, ""), "\n")
}
