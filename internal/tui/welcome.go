package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const welcomeCardWidth = 60

// welcomeView fills the empty conversation. When the terminal is short it
// drops the least useful sections first, so the wordmark always fits.
func (m Model) welcomeView(width, height int) string {
	blocks := []string{
		m.logo,
		mutedStyle.Render("A coding agent for your terminal") + faintStyle.Render("   v"+m.version),
		m.infoCard(),
		tipsBlock(),
		faintStyle.Render("ctrl+p commands  ·  ctrl+g changes  ·  ? shortcuts"),
	}
	visible := []bool{true, true, true, true, true}
	render := func() string {
		var shown []string
		for i, b := range blocks {
			if visible[i] {
				shown = append(shown, b)
			}
		}
		return lipgloss.JoinVertical(lipgloss.Left, strings.Join(shown, "\n\n"))
	}
	out := render()
	for _, drop := range []int{3, 4, 2, 1} {
		if lipgloss.Height(out) <= height {
			break
		}
		visible[drop] = false
		out = render()
	}
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, out)
}

func (m Model) infoCard() string {
	innerW := welcomeCardWidth - 4
	row := func(label, value string) string {
		return fit(faintStyle.Render(padRight(label, 11))+value, innerW)
	}
	rows := []string{
		row("workspace", titleStyle.Render(tildePath(m.ws.Dir))),
		row("branch", m.branchText()),
		row("provider", titleStyle.Render(m.provider)+faintStyle.Render(" · ")+mutedStyle.Render(m.modelName())),
		row("api key", keyStatus(m.keyEnv(m.provider))),
	}
	if m.cfgErr != nil {
		rows = append(rows, row("config", warnStyle.Render(m.cfgErr.Error())))
	}
	return cardStyle.Width(welcomeCardWidth - 2).Render(strings.Join(rows, "\n"))
}

func tipsBlock() string {
	tips := []string{
		"explain how this repository is laid out",
		"add a test for config loading",
		"find and fix the failing tests",
	}
	lines := []string{headingStyle.Render("Try asking")}
	for _, t := range tips {
		lines = append(lines, "  "+brandStyle.Render("›")+" "+mutedStyle.Render(t))
	}
	return strings.Join(lines, "\n")
}

func padRight(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return s + strings.Repeat(" ", n-len(s))
}
