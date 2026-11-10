package tui

import "github.com/charmbracelet/bubbles/key"

type keyMap struct {
	Send      key.Binding
	Newline   key.Binding
	Commands  key.Binding
	Changes   key.Binding
	Activity  key.Binding
	Sessions  key.Binding
	Help      key.Binding
	Close     key.Binding
	PageUp    key.Binding
	PageDown  key.Binding
	Interrupt key.Binding
}

func defaultKeys() keyMap {
	return keyMap{
		Send:      key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "send")),
		Newline:   key.NewBinding(key.WithKeys("ctrl+j", "shift+enter", "alt+enter"), key.WithHelp("ctrl+j", "new line")),
		Commands:  key.NewBinding(key.WithKeys("ctrl+p"), key.WithHelp("ctrl+p", "command palette")),
		Changes:   key.NewBinding(key.WithKeys("ctrl+g"), key.WithHelp("ctrl+g", "review changes")),
		Activity:  key.NewBinding(key.WithKeys("ctrl+o"), key.WithHelp("ctrl+o", "activity")),
		Sessions:  key.NewBinding(key.WithKeys("ctrl+r"), key.WithHelp("ctrl+r", "sessions")),
		Help:      key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "shortcuts (empty prompt)")),
		Close:     key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "close a panel")),
		PageUp:    key.NewBinding(key.WithKeys("pgup"), key.WithHelp("pgup", "scroll up")),
		PageDown:  key.NewBinding(key.WithKeys("pgdown"), key.WithHelp("pgdn", "scroll down")),
		Interrupt: key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "clear prompt, twice to quit")),
	}
}

type keyGroup struct {
	name     string
	bindings []key.Binding
}

// groups feeds the shortcuts panel, so help always matches the real bindings.
func (k keyMap) groups() []keyGroup {
	return []keyGroup{
		{"Prompt", []key.Binding{k.Send, k.Newline}},
		{"Panels", []key.Binding{k.Commands, k.Changes, k.Activity, k.Sessions, k.Help, k.Close}},
		{"Chat", []key.Binding{k.PageUp, k.PageDown}},
		{"Exit", []key.Binding{k.Interrupt}},
	}
}
