package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// fit pads or truncates s to exactly width cells. Every rendered row goes
// through it so the frame never wraps or tears.
func fit(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if ansi.StringWidth(s) > width {
		s = ansi.Truncate(s, width, "")
	}
	if pad := width - ansi.StringWidth(s); pad > 0 {
		s += strings.Repeat(" ", pad)
	}
	return s
}

func spread(left, right string, width int) string {
	lw, rw := ansi.StringWidth(left), ansi.StringWidth(right)
	if lw+rw+1 > width {
		left = ansi.Truncate(left, max(width-rw-1, 0), "…")
		lw = ansi.StringWidth(left)
		if lw+rw+1 > width {
			return fit(left+right, width)
		}
	}
	return left + strings.Repeat(" ", width-lw-rw) + right
}

func fill(lines []string, width, height int) string {
	if len(lines) > height {
		lines = lines[:height]
	}
	out := make([]string, height)
	for i := range out {
		if i < len(lines) {
			out[i] = fit(lines[i], width)
		} else {
			out[i] = strings.Repeat(" ", width)
		}
	}
	return strings.Join(out, "\n")
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

func blockLines(s string, width, height int) []string {
	raw := splitLines(strings.TrimRight(s, "\n"))
	out := make([]string, height)
	for i := range out {
		if i < len(raw) {
			out[i] = fit(raw[i], width)
		} else {
			out[i] = strings.Repeat(" ", width)
		}
	}
	return out
}

func wrap(s string, width int) string {
	width = max(width, 8)
	var paras []string
	for _, para := range strings.Split(s, "\n") {
		paras = append(paras, strings.Join(wrapPara(para, width), "\n"))
	}
	return strings.Join(paras, "\n")
}

func wrapPara(s string, width int) []string {
	words := strings.Fields(s)
	if len(words) == 0 {
		return []string{""}
	}
	var lines []string
	cur := words[0]
	for _, w := range words[1:] {
		if ansi.StringWidth(cur)+1+ansi.StringWidth(w) > width {
			lines = append(lines, cur)
			cur = w
			continue
		}
		cur += " " + w
	}
	return append(lines, cur)
}

func indent(s string, n int) string {
	pad := strings.Repeat(" ", n)
	parts := strings.Split(s, "\n")
	for i, p := range parts {
		parts[i] = pad + p
	}
	return strings.Join(parts, "\n")
}

func dim(s string) string { return faintStyle.Render(ansi.Strip(s)) }

// overlay centers card on base without changing the number or width of rows.
func overlay(base []string, card string, width int) []string {
	cardLines := splitLines(strings.TrimRight(card, "\n"))
	if len(cardLines) == 0 || len(base) == 0 {
		return base
	}
	cardW := 0
	for _, ln := range cardLines {
		cardW = max(cardW, ansi.StringWidth(ln))
	}
	cardW = min(cardW, width)
	if len(cardLines) > len(base) {
		cardLines = cardLines[:len(base)]
	}
	top := (len(base) - len(cardLines)) / 2
	left := max((width-cardW)/2, 0)
	out := append([]string(nil), base...)
	for i, ln := range cardLines {
		out[top+i] = splice(out[top+i], fit(ln, cardW), left, width)
	}
	return out
}

func splice(base, card string, left, width int) string {
	cardW := ansi.StringWidth(card)
	if left+cardW > width {
		card = ansi.Truncate(card, width-left, "")
		cardW = ansi.StringWidth(card)
	}
	prefix := ansi.Cut(base, 0, left)
	if pw := ansi.StringWidth(prefix); pw < left {
		prefix += strings.Repeat(" ", left-pw)
	}
	return fit(prefix+card+ansi.Cut(base, left+cardW, width), width)
}
