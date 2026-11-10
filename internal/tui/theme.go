package tui

import "github.com/charmbracelet/lipgloss"

var (
	accent   = lipgloss.AdaptiveColor{Light: "#1F7A4D", Dark: "#8FCBAA"}
	text     = lipgloss.AdaptiveColor{Light: "#1C1C1C", Dark: "#E8E8E8"}
	muted    = lipgloss.AdaptiveColor{Light: "#5F5F5F", Dark: "#9A9A9A"}
	faint    = lipgloss.AdaptiveColor{Light: "#8A8A8A", Dark: "#5E5E5E"}
	line     = lipgloss.AdaptiveColor{Light: "#D0D0D0", Dark: "#3A3A3A"}
	warn     = lipgloss.AdaptiveColor{Light: "#8A5A00", Dark: "#E0B15A"}
	danger   = lipgloss.AdaptiveColor{Light: "#B42318", Dark: "#F08A80"}
	added    = lipgloss.AdaptiveColor{Light: "#1A7F37", Dark: "#7FD18B"}
	hunk     = lipgloss.AdaptiveColor{Light: "#3B5BDB", Dark: "#8AA9F9"}
	onAccent = lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#0E2318"}
	subtle   = lipgloss.AdaptiveColor{Light: "#E6E6E6", Dark: "#2A2A2A"}

	brandStyle    = lipgloss.NewStyle().Bold(true).Foreground(accent)
	titleStyle    = lipgloss.NewStyle().Foreground(text)
	mutedStyle    = lipgloss.NewStyle().Foreground(muted)
	faintStyle    = lipgloss.NewStyle().Foreground(faint)
	warnStyle     = lipgloss.NewStyle().Foreground(warn)
	dangerStyle   = lipgloss.NewStyle().Foreground(danger)
	addedStyle    = lipgloss.NewStyle().Foreground(added)
	hunkStyle     = lipgloss.NewStyle().Foreground(hunk)
	ruleStyle     = lipgloss.NewStyle().Foreground(line)
	borderStyle   = lipgloss.NewStyle().Foreground(accent)
	headingStyle  = lipgloss.NewStyle().Bold(true).Foreground(muted)
	selectedStyle = lipgloss.NewStyle().Bold(true).Foreground(text)
	noteStyle     = lipgloss.NewStyle().Italic(true).Foreground(muted)

	composerBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(accent).
			Padding(0, 1)

	cardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(line).
			Padding(0, 1)

	buttonStyle      = lipgloss.NewStyle().Padding(0, 2).Foreground(muted).Background(subtle)
	buttonFocusStyle = lipgloss.NewStyle().Padding(0, 2).Bold(true).Foreground(onAccent).Background(accent)
)

// Wordmark gradient endpoints, picked per terminal background.
var (
	logoDark  = [2]string{"#C7EDA8", "#3FA578"}
	logoLight = [2]string{"#5AA02C", "#1B6B47"}
)
