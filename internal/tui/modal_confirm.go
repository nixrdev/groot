package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// confirmModal guards actions that discard or end something. Focus starts on
// Cancel so a stray Enter never destroys work.
type confirmModal struct {
	heading   string
	message   string
	label     string
	onConfirm tea.Msg
	confirm   bool
}

func newConfirm(heading, message, label string, onConfirm tea.Msg) modal {
	return confirmModal{heading: heading, message: message, label: label, onConfirm: onConfirm}
}

func (c confirmModal) title() string { return c.heading }

func (c confirmModal) hints() string { return "←→ choose · enter select · esc cancel" }

func (c confirmModal) width(int) int { return 58 }

func (c confirmModal) update(msg tea.KeyMsg, _ int) (modal, tea.Cmd) {
	switch msg.String() {
	case "left", "right", "tab", "shift+tab", "h", "l":
		c.confirm = !c.confirm
	case "y":
		return nil, send(c.onConfirm)
	case "n":
		return nil, nil
	case "enter":
		if c.confirm {
			return nil, send(c.onConfirm)
		}
		return nil, nil
	}
	return c, nil
}

func (c confirmModal) body(w, _ int) string {
	cancel, ok := buttonStyle, buttonStyle
	if c.confirm {
		ok = buttonFocusStyle
	} else {
		cancel = buttonFocusStyle
	}
	buttons := lipgloss.JoinHorizontal(lipgloss.Top, cancel.Render("Cancel"), "  ", ok.Render(c.label))
	return strings.Join([]string{
		"",
		titleStyle.Render(wrap(c.message, w)),
		"",
		spread("", buttons, w),
		"",
	}, "\n")
}
