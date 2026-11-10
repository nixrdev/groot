package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// changesModal lists the working tree against HEAD. Turn and session scopes
// plug in here once the runtime takes snapshots.
type changesModal struct {
	ws    workspace
	files []change
	err   error
	sel   int
	top   int
}

func newChangesModal(ws workspace) modal {
	c := changesModal{ws: ws}
	if ws.InGit {
		c.files, c.err = listChanges(ws.Dir)
	}
	return c
}

func (c changesModal) title() string { return "Changes" }

func (c changesModal) hints() string { return "↑↓ move · enter diff · esc close" }

func (c changesModal) width(screenW int) int { return min(screenW-8, 100) }

// Rows not used by the file list: padding, summary, spacer, range line, note.
const changesChrome = 7

func (c changesModal) update(msg tea.KeyMsg, maxH int) (modal, tea.Cmd) {
	switch msg.String() {
	case "ctrl+g":
		return nil, nil
	case "enter":
		if len(c.files) == 0 {
			return c, nil
		}
		dir, f := c.ws.Dir, c.files[c.sel]
		return c, func() tea.Msg { return openModalMsg{newDiffModal(dir, f)} }
	}
	rows := max(maxH-changesChrome, 1)
	c.sel = moveSelection(msg, c.sel, len(c.files), rows)
	c.top = window(c.sel, c.top, rows, len(c.files))
	return c, nil
}

func (c changesModal) body(w, maxH int) string {
	lines := []string{""}
	switch {
	case !c.ws.InGit:
		lines = append(lines, mutedStyle.Render("Not a Git repository. Reviewing changes needs Git."))
	case c.err != nil:
		lines = append(lines, warnStyle.Render("git: "+c.err.Error()))
	case len(c.files) == 0:
		lines = append(lines, mutedStyle.Render("Working tree is clean."))
	default:
		add, del := 0, 0
		for _, f := range c.files {
			add += f.Added
			del += f.Deleted
		}
		summary := fmt.Sprintf("%d files  ", len(c.files))
		lines = append(lines,
			spread(mutedStyle.Render("Working tree vs HEAD"), faintStyle.Render(summary)+addedStyle.Render(fmt.Sprintf("+%d", add))+" "+dangerStyle.Render(fmt.Sprintf("−%d", del)), w),
			"",
		)
		rows := max(maxH-changesChrome, 1)
		top := window(c.sel, c.top, rows, len(c.files))
		for i := top; i < min(len(c.files), top+rows); i++ {
			lines = append(lines, changeRow(c.files[i], i == c.sel, w))
		}
		if len(c.files) > rows {
			lines = append(lines, faintStyle.Render(fmt.Sprintf("  %d–%d of %d", top+1, min(len(c.files), top+rows), len(c.files))))
		}
	}
	lines = append(lines, "", faintStyle.Render("Turn and session scopes arrive with snapshots."))
	return strings.Join(lines, "\n")
}

func changeRow(f change, selected bool, w int) string {
	var counts string
	switch {
	case f.Binary:
		counts = faintStyle.Render("binary")
	case f.Added == 0 && f.Deleted == 0:
		counts = ""
	default:
		counts = addedStyle.Render(fmt.Sprintf("+%d", f.Added)) + " " + dangerStyle.Render(fmt.Sprintf("−%d", f.Deleted))
	}
	label := statusTag(f) + "  " + f.Path
	return listRow(label, counts, selected, w)
}

func statusTag(f change) string {
	code := f.Code
	if f.Untracked() {
		return addedStyle.Render("new")
	}
	if code == "" {
		return "   "
	}
	switch code[0] {
	case 'A':
		return addedStyle.Render("add")
	case 'D':
		return dangerStyle.Render("del")
	case 'R':
		return warnStyle.Render("ren")
	case 'U':
		return dangerStyle.Render("con")
	default:
		return warnStyle.Render("mod")
	}
}

type diffModal struct {
	file  change
	lines []string
	err   error
	top   int
}

func newDiffModal(dir string, f change) modal {
	lines, err := loadDiff(dir, f)
	return diffModal{file: f, lines: lines, err: err}
}

func (d diffModal) title() string { return "Diff" }

func (d diffModal) hints() string { return "↑↓ scroll · pgup/pgdn page · esc back" }

func (d diffModal) width(screenW int) int { return min(screenW-4, 140) }

// Rows not used by diff text: padding, file header, rule, position line.
const diffChrome = 4

func (d diffModal) update(msg tea.KeyMsg, maxH int) (modal, tea.Cmd) {
	view := max(maxH-diffChrome, 1)
	maxTop := max(len(d.lines)-view, 0)
	switch msg.String() {
	case "up", "k":
		d.top--
	case "down", "j":
		d.top++
	case "pgup", "b":
		d.top -= view
	case "pgdown", " ", "f":
		d.top += view
	case "home", "g":
		d.top = 0
	case "end", "G":
		d.top = maxTop
	}
	d.top = min(max(d.top, 0), maxTop)
	return d, nil
}

func (d diffModal) body(w, maxH int) string {
	counts := ""
	if d.file.Added > 0 || d.file.Deleted > 0 {
		counts = addedStyle.Render(fmt.Sprintf("+%d", d.file.Added)) + " " + dangerStyle.Render(fmt.Sprintf("−%d", d.file.Deleted))
	}
	lines := []string{
		"",
		spread(statusTag(d.file)+"  "+selectedStyle.Render(d.file.Path), counts, w),
		ruleStyle.Render(strings.Repeat("─", w)),
	}
	switch {
	case d.err != nil:
		return strings.Join(append(lines, warnStyle.Render("git: "+d.err.Error())), "\n")
	case len(d.lines) == 0:
		return strings.Join(append(lines, mutedStyle.Render("No textual changes.")), "\n")
	}
	view := max(maxH-diffChrome, 1)
	top := min(d.top, max(len(d.lines)-view, 0))
	end := min(len(d.lines), top+view)
	for _, ln := range d.lines[top:end] {
		lines = append(lines, diffLine(ln, w))
	}
	return strings.Join(append(lines, faintStyle.Render(fmt.Sprintf("lines %d–%d of %d", top+1, end, len(d.lines)))), "\n")
}

func diffLine(ln string, w int) string {
	ln = fit(ln, w)
	switch {
	case strings.HasPrefix(ln, "+++"), strings.HasPrefix(ln, "---"),
		strings.HasPrefix(ln, "diff "), strings.HasPrefix(ln, "index "),
		strings.HasPrefix(ln, "new file"), strings.HasPrefix(ln, "deleted file"):
		return faintStyle.Render(ln)
	case strings.HasPrefix(ln, "@@"):
		return hunkStyle.Render(ln)
	case strings.HasPrefix(ln, "+"):
		return addedStyle.Render(ln)
	case strings.HasPrefix(ln, "-"):
		return dangerStyle.Render(ln)
	default:
		return titleStyle.Render(ln)
	}
}
