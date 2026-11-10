package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Six-row glyphs. Lowercase letters sit on the same baseline as the capital
// so the mark reads "Groot", not "GROOT".
var glyphs = map[rune][6]string{
	'G': {
		" ██████╗ ",
		"██╔════╝ ",
		"██║  ███╗",
		"██║   ██║",
		"╚██████╔╝",
		" ╚═════╝ ",
	},
	'r': {
		"        ",
		"        ",
		"██████╗ ",
		"██╔═══╝ ",
		"██║     ",
		"╚═╝     ",
	},
	'o': {
		"         ",
		"         ",
		" ██████╗ ",
		"██╔═══██╗",
		"╚██████╔╝",
		" ╚═════╝ ",
	},
	't': {
		"██╗     ",
		"██║     ",
		"██████╗ ",
		"██╔═══╝ ",
		"╚█████╗ ",
		" ╚════╝ ",
	},
}

func wordmarkRows(word string) []string {
	rows := make([]string, 6)
	n := 0
	for _, ch := range word {
		g, ok := glyphs[ch]
		if !ok {
			continue
		}
		for r := range rows {
			if n > 0 {
				rows[r] += " "
			}
			rows[r] += g[r]
		}
		n++
	}
	return rows
}

// renderWordmark paints solid blocks with a left-to-right gradient and the
// box-drawing shadow in a quiet tone, which gives the mark its depth.
func renderWordmark(word string) string {
	rows := wordmarkRows(word)
	colors := logoDark
	if !lipgloss.HasDarkBackground() {
		colors = logoLight
	}
	width := 0
	for _, r := range rows {
		width = max(width, len([]rune(r)))
	}
	var b strings.Builder
	for i, row := range rows {
		if i > 0 {
			b.WriteByte('\n')
		}
		for col, ch := range []rune(row) {
			switch ch {
			case ' ':
				b.WriteRune(ch)
			case '█':
				t := float64(col) / float64(max(width-1, 1))
				c := lipgloss.Color(lerpHex(colors[0], colors[1], t))
				b.WriteString(lipgloss.NewStyle().Foreground(c).Render(string(ch)))
			default:
				b.WriteString(faintStyle.Render(string(ch)))
			}
		}
	}
	return b.String()
}

func lerpHex(from, to string, t float64) string {
	fr, fg, fb := hexRGB(from)
	tr, tg, tb := hexRGB(to)
	mix := func(a, b int) int { return a + int(float64(b-a)*t+0.5) }
	return fmt.Sprintf("#%02X%02X%02X", mix(fr, tr), mix(fg, tg), mix(fb, tb))
}

func hexRGB(s string) (int, int, int) {
	var r, g, b int
	fmt.Sscanf(strings.TrimPrefix(s, "#"), "%02x%02x%02x", &r, &g, &b)
	return r, g, b
}
