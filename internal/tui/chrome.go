package tui

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	if !m.ready {
		return ""
	}
	if m.tooSmall() {
		msg := warnStyle.Render(fmt.Sprintf("Terminal too small (%d×%d). Groot needs %d×%d.", m.width, m.height, minWidth, minHeight))
		return fill([]string{"", "  " + msg}, m.width, m.height)
	}

	var lines []string
	if m.started() {
		lines = append(lines, m.headerLine(), ruleStyle.Render(strings.Repeat("─", m.width)))
		lines = append(lines, blockLines(m.chat.View(), m.width, m.bodyH)...)
	} else {
		lines = append(lines, blockLines(m.welcomeView(m.width, m.bodyH), m.width, m.bodyH)...)
	}
	lines = append(lines, splitLines(m.composerView())...)
	lines = append(lines, m.statusLine())

	if n := len(m.modals); n > 0 {
		for i := range lines {
			lines[i] = dim(lines[i])
		}
		lines = overlay(lines, m.renderModal(m.modals[n-1]), m.width)
	}
	return fill(lines, m.width, m.height)
}

func (m Model) headerLine() string {
	left := brandStyle.Render("Groot") + "  " + titleStyle.Render(m.ws.Name)
	return spread(left, m.branchText(), m.width)
}

func (m Model) branchText() string {
	switch {
	case !m.ws.InGit:
		return warnStyle.Render("not a git repository")
	case m.ws.Dirty == 0:
		return mutedStyle.Render(m.ws.Branch + " · clean")
	case m.ws.Dirty == 1:
		return mutedStyle.Render(m.ws.Branch + " · 1 modified")
	default:
		return mutedStyle.Render(fmt.Sprintf("%s · %d modified", m.ws.Branch, m.ws.Dirty))
	}
}

func (m Model) statusLine() string {
	sep := faintStyle.Render(" · ")
	left := faintStyle.Render("●") + " " + mutedStyle.Render("idle") +
		sep + mutedStyle.Render(m.provider) + sep + mutedStyle.Render(m.modelName()) +
		sep + mutedStyle.Render("ctx —") +
		sep + mutedStyle.Render(fmt.Sprintf("step 0/%d", m.cfg.Agent.MaxSteps))

	right := faintStyle.Render("ctrl+p commands · ? shortcuts")
	if m.quitArmed {
		right = warnStyle.Render("press ctrl+c again to exit")
	}
	return spread(left, right, m.width)
}

func (m Model) composerView() string {
	box := composerBox.Width(m.width - 2)
	if len(m.modals) > 0 {
		box = box.BorderForeground(line)
	}
	return box.Render(m.prompt.View())
}

func newComposer(k keyMap) textarea.Model {
	style := textarea.Style{
		Base:             lipgloss.NewStyle(),
		CursorLine:       lipgloss.NewStyle(),
		CursorLineNumber: lipgloss.NewStyle(),
		EndOfBuffer:      faintStyle,
		LineNumber:       faintStyle,
		Placeholder:      faintStyle,
		Prompt:           brandStyle,
		Text:             titleStyle,
	}
	ta := textarea.New()
	ta.Placeholder = "Ask Groot to change, explain or fix something…"
	ta.Prompt = "› "
	ta.ShowLineNumbers = false
	ta.CharLimit = 16_000
	ta.KeyMap.InsertNewline = k.Newline
	ta.FocusedStyle = style
	ta.BlurredStyle = style
	ta.SetHeight(1)
	ta.Focus()
	return ta
}

func renderTranscript(messages []message, width int) string {
	textW := max(width-6, 10)
	var b strings.Builder
	for i, msg := range messages {
		b.WriteString("\n")
		if i > 0 {
			b.WriteString("\n")
		}
		switch msg.role {
		case roleUser:
			lines := strings.Split(wrap(msg.text, textW), "\n")
			for j, ln := range lines {
				if j == 0 {
					b.WriteString("  " + brandStyle.Render("›") + " " + titleStyle.Render(ln))
				} else {
					b.WriteString("\n    " + titleStyle.Render(ln))
				}
			}
		default:
			b.WriteString(indent(noteStyle.Render(wrap(msg.text, textW)), 4))
		}
	}
	return b.String()
}

func (m Model) modelName() string {
	if m.cfg.Model.Model != "" {
		return m.cfg.Model.Model
	}
	return "no model"
}

func (m Model) keyEnv(provider string) string {
	if provider == "openrouter" {
		return m.cfg.Providers.OpenRouter.APIKeyEnv
	}
	return m.cfg.Providers.OpenAI.APIKeyEnv
}

func keyStatus(env string) string {
	if os.Getenv(env) != "" {
		return addedStyle.Render(env + " set")
	}
	return warnStyle.Render(env + " not set")
}
