package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// modal is a panel drawn over the main view. Esc and Ctrl+C are handled by
// the root, which pops the top modal; everything else goes to update.
// update returns nil to close itself.
type modal interface {
	title() string
	hints() string
	width(screenW int) int
	body(innerW, maxH int) string
	update(msg tea.KeyMsg, maxH int) (modal, tea.Cmd)
}

func send(msg tea.Msg) tea.Cmd { return func() tea.Msg { return msg } }

// renderModal surrounds the frame with one blank cell on every side so the
// dimmed screen behind it never touches the border.
func (m Model) renderModal(md modal) string {
	outerW := min(md.width(m.width), m.width-4)
	framed := frameModal(md.title(), md.hints(), md.body(outerW-4, m.modalBodyMax()), outerW, m.height-2)
	blank := strings.Repeat(" ", outerW+2)
	lines := []string{blank}
	for _, ln := range splitLines(framed) {
		lines = append(lines, " "+ln+" ")
	}
	return strings.Join(append(lines, blank), "\n")
}

// frameModal draws a rounded box with the title set into the top border and
// key hints set into the bottom border.
func frameModal(title, hints, body string, outerW, maxOuterH int) string {
	innerW := outerW - 4
	dashes := max(outerW-5-ansi.StringWidth(title), 0)
	top := borderStyle.Render("╭─ ") + brandStyle.Render(title) + borderStyle.Render(" "+strings.Repeat("─", dashes)+"╮")

	lines := splitLines(strings.TrimRight(body, "\n"))
	if maxBody := max(maxOuterH-2, 0); len(lines) > maxBody {
		lines = lines[:maxBody]
	}
	out := []string{top}
	for _, ln := range lines {
		out = append(out, borderStyle.Render("│ ")+fit(ln, innerW)+borderStyle.Render(" │"))
	}

	if hints == "" {
		out = append(out, borderStyle.Render("╰"+strings.Repeat("─", outerW-2)+"╯"))
	} else {
		d := max(outerW-5-ansi.StringWidth(hints), 0)
		out = append(out, borderStyle.Render("╰"+strings.Repeat("─", d)+" ")+faintStyle.Render(hints)+borderStyle.Render(" ─╯"))
	}
	return strings.Join(out, "\n")
}

func listRow(label, right string, selected bool, width int) string {
	if selected {
		return spread(brandStyle.Render("▌ ")+selectedStyle.Render(label), right, width)
	}
	return spread("  "+titleStyle.Render(label), right, width)
}

// window returns the first visible row so that sel stays inside rows lines.
func window(sel, top, rows, total int) int {
	if rows <= 0 || total <= rows {
		return 0
	}
	if sel < top {
		top = sel
	}
	if sel >= top+rows {
		top = sel - rows + 1
	}
	return min(max(top, 0), total-rows)
}

func moveSelection(msg tea.KeyMsg, sel, total, page int) int {
	switch msg.String() {
	case "up", "k", "ctrl+k":
		sel--
	case "down", "j", "ctrl+n":
		sel++
	case "pgup":
		sel -= page
	case "pgdown":
		sel += page
	case "home":
		sel = 0
	case "end":
		sel = total - 1
	}
	return min(max(sel, 0), max(total-1, 0))
}
