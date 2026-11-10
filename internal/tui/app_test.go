package tui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"groot/internal/config"
)

func sized(t *testing.T, width, height int) Model {
	t.Helper()
	m := New(Options{
		Version:    "test",
		LoadConfig: func(string) (config.Config, error) { return config.Defaults(), nil },
	})
	return step(t, m, tea.WindowSizeMsg{Width: width, Height: height})
}

func step(t *testing.T, m Model, msg tea.Msg) Model {
	t.Helper()
	next, _ := m.Update(msg)
	return next.(Model)
}

// press sends a key and then delivers any message its command produces,
// which is how modals hand off to each other.
func press(t *testing.T, m Model, k tea.KeyMsg) Model {
	t.Helper()
	next, cmd := m.Update(k)
	m = next.(Model)
	if cmd == nil {
		return m
	}
	switch msg := cmd().(type) {
	case openModalMsg, replaceModalMsg, newSessionMsg, setProviderMsg:
		return step(t, m, msg)
	}
	return m
}

func keyRunes(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

// typeText skips the returned commands: they are cursor-blink timers.
func typeText(t *testing.T, m Model, s string) Model {
	t.Helper()
	for _, r := range s {
		m = step(t, m, keyRunes(string(r)))
	}
	return m
}

func TestWelcomeShowsWordmarkAndWorkspace(t *testing.T) {
	m := sized(t, 120, 40)
	view := ansi.Strip(m.View())
	for _, want := range []string{"██████╗", "A coding agent for your terminal", "workspace", "Try asking", "vtest"} {
		if !strings.Contains(view, want) {
			t.Fatalf("welcome missing %q:\n%s", want, view)
		}
	}
	assertFrame(t, m.View(), 120, 40)
}

func TestWelcomeDropsSectionsWhenShort(t *testing.T) {
	m := sized(t, 80, 24)
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "██████╗") {
		t.Fatalf("wordmark must survive at minimum size:\n%s", view)
	}
	if strings.Contains(view, "Try asking") {
		t.Fatalf("tips should be dropped first on a short terminal:\n%s", view)
	}
	assertFrame(t, m.View(), 80, 24)
}

func TestWordmarkSpellsGroot(t *testing.T) {
	rows := wordmarkRows("Groot")
	if len(rows) != 6 {
		t.Fatalf("got %d rows", len(rows))
	}
	w := len([]rune(rows[0]))
	for i, r := range rows {
		if len([]rune(r)) != w {
			t.Fatalf("row %d width %d, want %d", i, len([]rune(r)), w)
		}
	}
	// Lowercase letters leave the top two rows empty after the capital G.
	gw := len([]rune(glyphs['G'][0]))
	if strings.TrimSpace(string([]rune(rows[0])[gw:gw+9])) != "" {
		t.Fatalf("lowercase r should not reach the cap height: %q", rows[0])
	}
}

func TestFrameStaysExactAtCommonSizes(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {100, 30}, {200, 50}} {
		m := sized(t, size[0], size[1])
		assertFrame(t, m.View(), size[0], size[1])
		m = press(t, m, tea.KeyMsg{Type: tea.KeyCtrlP})
		assertFrame(t, m.View(), size[0], size[1])
	}
}

func TestTooSmall(t *testing.T) {
	m := sized(t, 60, 20)
	if !strings.Contains(m.View(), "Terminal too small") {
		t.Fatalf("expected size notice:\n%s", m.View())
	}
	assertFrame(t, m.View(), 60, 20)
}

func TestSubmitSwitchesToConversation(t *testing.T) {
	m := sized(t, 100, 30)
	m = typeText(t, m, "fix the expiry check")
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "› fix the expiry check") {
		t.Fatalf("message missing:\n%s", view)
	}
	if strings.Contains(view, "Try asking") {
		t.Fatalf("welcome should give way to the conversation:\n%s", view)
	}
	if !strings.Contains(view, "Groot  ") {
		t.Fatalf("header should appear once the conversation starts:\n%s", view)
	}
	if !m.promptEmpty() {
		t.Fatalf("prompt not cleared: %q", m.prompt.Value())
	}
	assertFrame(t, m.View(), 100, 30)
}

func TestPanelsOpenAsModalsAndEscCloses(t *testing.T) {
	cases := []struct {
		key  tea.KeyMsg
		want string
	}{
		{tea.KeyMsg{Type: tea.KeyCtrlP}, "Commands"},
		{tea.KeyMsg{Type: tea.KeyCtrlO}, "Nothing has run yet."},
		{tea.KeyMsg{Type: tea.KeyCtrlR}, "No saved sessions"},
		{tea.KeyMsg{Type: tea.KeyCtrlG}, "Changes"},
		{keyRunes("?"), "Shortcuts"},
	}
	for _, tc := range cases {
		m := sized(t, 100, 30)
		m = press(t, m, tc.key)
		if len(m.modals) != 1 {
			t.Fatalf("%s: expected one modal, got %d", tc.want, len(m.modals))
		}
		view := ansi.Strip(m.View())
		if !strings.Contains(view, tc.want) {
			t.Fatalf("%s: modal not drawn:\n%s", tc.want, view)
		}
		assertFrame(t, m.View(), 100, 30)
		m = press(t, m, tea.KeyMsg{Type: tea.KeyEsc})
		if len(m.modals) != 0 {
			t.Fatalf("%s: esc should close the modal", tc.want)
		}
	}
}

func TestQuestionMarkTypesWhenPromptHasText(t *testing.T) {
	m := sized(t, 100, 30)
	m = typeText(t, m, "why?")
	if len(m.modals) != 0 {
		t.Fatal("? inside a prompt must not open shortcuts")
	}
	if m.prompt.Value() != "why?" {
		t.Fatalf("prompt = %q", m.prompt.Value())
	}
}

func TestPaletteFiltersAndOpensTarget(t *testing.T) {
	m := sized(t, 100, 30)
	m = press(t, m, tea.KeyMsg{Type: tea.KeyCtrlP})
	m = typeText(t, m, "prov")
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "Switch provider") || strings.Contains(view, "Quit Groot") {
		t.Fatalf("filter did not narrow the list:\n%s", view)
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.modals) != 1 || m.modals[0].title() != "Provider" {
		t.Fatalf("palette should be replaced by the provider modal, got %d modals", len(m.modals))
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyDown})
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.provider != "openrouter" || len(m.modals) != 0 {
		t.Fatalf("provider = %q, modals = %d", m.provider, len(m.modals))
	}
	if !strings.Contains(ansi.Strip(m.View()), "openrouter") {
		t.Fatal("status line should show the new provider")
	}
}

func TestNewSessionNeedsConfirmation(t *testing.T) {
	m := sized(t, 100, 30)
	m = typeText(t, m, "hello")
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})

	m = press(t, m, tea.KeyMsg{Type: tea.KeyCtrlP})
	m = typeText(t, m, "new")
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.modals) != 1 || m.modals[0].title() != "New session" {
		t.Fatal("expected the confirmation modal")
	}

	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if !m.started() {
		t.Fatal("enter on the default Cancel button must keep the conversation")
	}

	m = press(t, m, tea.KeyMsg{Type: tea.KeyCtrlP})
	m = typeText(t, m, "new")
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	m = press(t, m, tea.KeyMsg{Type: tea.KeyRight})
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.started() || len(m.modals) != 0 {
		t.Fatalf("confirmed new session should clear: started=%v modals=%d", m.started(), len(m.modals))
	}
}

func TestCtrlCClearsThenQuits(t *testing.T) {
	m := sized(t, 100, 30)
	m = typeText(t, m, "draft")
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	m = next.(Model)
	if cmd != nil || !m.promptEmpty() {
		t.Fatal("first ctrl+c with text should only clear the prompt")
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	m = next.(Model)
	if !m.quitArmed || !strings.Contains(m.View(), "press ctrl+c again") {
		t.Fatal("ctrl+c on an empty prompt should arm quit")
	}
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatal("second ctrl+c should quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("second ctrl+c should quit")
	}
}

func TestChangesAndDiffInGitRepo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	run := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.go", "package a\n\nfunc A() int { return 1 }\n")
	run("add", ".")
	run("commit", "-qm", "init")
	write("a.go", "package a\n\nfunc A() int { return 2 }\n")
	write("b.go", "package a\n")

	files, err := listChanges(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Fatalf("got %d changes: %+v", len(files), files)
	}
	byPath := map[string]change{}
	for _, f := range files {
		byPath[f.Path] = f
	}
	if f := byPath["a.go"]; f.Added != 1 || f.Deleted != 1 {
		t.Fatalf("a.go counts: %+v", f)
	}
	if f := byPath["b.go"]; !f.Untracked() || f.Added != 1 {
		t.Fatalf("b.go: %+v", f)
	}

	lines, err := loadDiff(dir, byPath["a.go"])
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, "+func A() int { return 2 }") || !strings.Contains(joined, "-func A() int { return 1 }") {
		t.Fatalf("unexpected diff:\n%s", joined)
	}
	lines, err = loadDiff(dir, byPath["b.go"])
	if err != nil || !strings.Contains(strings.Join(lines, "\n"), "+package a") {
		t.Fatalf("untracked diff: %v\n%v", err, lines)
	}

	m := sized(t, 120, 36)
	m = step(t, m, openModalMsg{changesModal{ws: workspace{Dir: dir, InGit: true}, files: files}})
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "a.go") || !strings.Contains(view, "new") {
		t.Fatalf("changes modal:\n%s", view)
	}
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.modals) != 2 || m.modals[1].title() != "Diff" {
		t.Fatalf("enter should stack the diff on top, got %d modals", len(m.modals))
	}
	assertFrame(t, m.View(), 120, 36)
	m = press(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	if len(m.modals) != 1 || m.modals[0].title() != "Changes" {
		t.Fatal("esc from the diff should return to the changes list")
	}
}

func assertFrame(t *testing.T, view string, width, height int) {
	t.Helper()
	lines := strings.Split(view, "\n")
	if len(lines) != height {
		t.Fatalf("got %d lines, want %d", len(lines), height)
	}
	for i, ln := range lines {
		if w := ansi.StringWidth(ln); w != width {
			t.Fatalf("line %d width %d, want %d: %q", i, w, width, ansi.Strip(ln))
		}
	}
}
