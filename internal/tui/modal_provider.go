package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"groot/internal/config"
)

type providerOption struct {
	name string
	env  string
}

type providerModal struct {
	options []providerOption
	current string
	model   string
	sel     int
}

func newProviderModal(cfg config.Config, current string) modal {
	p := providerModal{
		options: []providerOption{
			{"openai", cfg.Providers.OpenAI.APIKeyEnv},
			{"openrouter", cfg.Providers.OpenRouter.APIKeyEnv},
		},
		current: current,
		model:   cfg.Model.Model,
	}
	for i, o := range p.options {
		if o.name == current {
			p.sel = i
		}
	}
	return p
}

func (p providerModal) title() string { return "Provider" }

func (p providerModal) hints() string { return "↑↓ move · enter use · esc close" }

func (p providerModal) width(int) int { return 64 }

func (p providerModal) update(msg tea.KeyMsg, maxH int) (modal, tea.Cmd) {
	if msg.String() == "enter" {
		return nil, send(setProviderMsg{name: p.options[p.sel].name})
	}
	p.sel = moveSelection(msg, p.sel, len(p.options), maxH)
	return p, nil
}

func (p providerModal) body(w, _ int) string {
	lines := []string{""}
	for i, o := range p.options {
		mark := "○ "
		if o.name == p.current {
			mark = "● "
		}
		lines = append(lines, listRow(mark+o.name, keyStatus(o.env), i == p.sel, w))
	}
	model := p.model
	if model == "" {
		model = "not set. Use GROOT_MODEL or [model].model in config."
	}
	lines = append(lines,
		"",
		faintStyle.Render("model  ")+mutedStyle.Render(model),
		faintStyle.Render("Applies to this session only."),
		"",
	)
	return strings.Join(lines, "\n")
}
