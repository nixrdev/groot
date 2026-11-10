// Package tui is the Bubble Tea front end. It renders state and sends
// commands; it never runs tools or owns agent logic.
//
// The main view is always the conversation at full size. Anything that
// inspects or changes state (commands, provider, changes, sessions, approvals)
// opens as a modal on top of it.
package tui

import (
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"

	"groot/internal/config"
)

const (
	minWidth      = 80
	minHeight     = 24
	maxPromptRows = 6
)

type Options struct {
	Version string
	// LoadConfig defaults to config.Load for the workspace root.
	LoadConfig func(root string) (config.Config, error)
}

type role int

const (
	roleUser role = iota
	roleNote
)

type message struct {
	role role
	text string
}

type (
	openModalMsg    struct{ m modal }
	replaceModalMsg struct{ m modal }
	newSessionMsg   struct{}
	setProviderMsg  struct{ name string }
	quitMsg         struct{}
	disarmQuitMsg   struct{ gen int }
)

type Model struct {
	version  string
	ws       workspace
	cfg      config.Config
	cfgErr   error
	provider string
	keys     keyMap
	logo     string

	width  int
	height int
	ready  bool
	bodyH  int

	prompt   textarea.Model
	chat     viewport.Model
	messages []message
	modals   []modal

	quitArmed bool
	quitGen   int
}

func New(opts Options) Model {
	load := opts.LoadConfig
	if load == nil {
		load = func(root string) (config.Config, error) {
			return config.Load(config.Options{Root: root})
		}
	}
	version := opts.Version
	if version == "" {
		version = "dev"
	}
	ws := inspectWorkspace()
	cfg, err := load(ws.Dir)
	if err != nil {
		cfg = config.Defaults()
	}
	keys := defaultKeys()
	return Model{
		version:  version,
		ws:       ws,
		cfg:      cfg,
		cfgErr:   err,
		provider: cfg.Model.Provider,
		keys:     keys,
		logo:     renderWordmark("Groot"),
		prompt:   newComposer(keys),
		chat:     viewport.New(0, 0),
	}
}

// Run starts the interactive program and blocks until it exits.
func Run(opts Options) error {
	p := tea.NewProgram(New(opts), tea.WithAltScreen(), tea.WithMouseCellMotion())
	_, err := p.Run()
	return err
}

func (m Model) Init() tea.Cmd { return textarea.Blink }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height, m.ready = msg.Width, msg.Height, true
		m.layout()
		m.refreshChat(true)
		return m, nil

	case tea.KeyMsg:
		if !m.ready || m.tooSmall() {
			if key.Matches(msg, m.keys.Interrupt) {
				return m, tea.Quit
			}
			return m, nil
		}
		if len(m.modals) > 0 {
			return m.updateModal(msg)
		}
		return m.handleKey(msg)

	case tea.MouseMsg:
		if m.ready && len(m.modals) == 0 && m.started() {
			var cmd tea.Cmd
			m.chat, cmd = m.chat.Update(msg)
			return m, cmd
		}
		return m, nil

	case openModalMsg:
		return m.push(msg.m), nil

	case replaceModalMsg:
		m.modals = m.modals[:max(len(m.modals)-1, 0)]
		return m.push(msg.m), nil

	case newSessionMsg:
		m.modals = nil
		m.messages = nil
		m.prompt.Reset()
		m.layout()
		m.refreshChat(true)
		return m, nil

	case setProviderMsg:
		m.modals = nil
		m.provider = msg.name
		return m, nil

	case quitMsg:
		return m, tea.Quit

	case disarmQuitMsg:
		if msg.gen == m.quitGen {
			m.quitArmed = false
		}
		return m, nil
	}

	var cmd tea.Cmd
	m.prompt, cmd = m.prompt.Update(msg)
	return m, cmd
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	k := m.keys
	switch {
	case key.Matches(msg, k.Interrupt):
		return m.interrupt()
	case key.Matches(msg, k.Commands):
		return m.push(newPalette(m)), nil
	case key.Matches(msg, k.Changes):
		m.ws = inspectWorkspace()
		return m.push(newChangesModal(m.ws)), nil
	case key.Matches(msg, k.Activity):
		return m.push(activityModal{}), nil
	case key.Matches(msg, k.Sessions):
		return m.push(sessionsModal{}), nil
	case key.Matches(msg, k.Help) && m.promptEmpty():
		return m.push(newHelpModal(k)), nil
	case key.Matches(msg, k.PageUp):
		m.chat.HalfViewUp()
		return m, nil
	case key.Matches(msg, k.PageDown):
		m.chat.HalfViewDown()
		return m, nil
	case key.Matches(msg, k.Close):
		m.quitArmed = false
		return m, nil
	case key.Matches(msg, k.Send):
		return m.submit()
	}

	m.quitArmed = false
	var cmd tea.Cmd
	m.prompt, cmd = m.prompt.Update(msg)
	m.layout()
	return m, cmd
}

func (m Model) updateModal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	n := len(m.modals)
	if key.Matches(msg, m.keys.Close) || key.Matches(msg, m.keys.Interrupt) {
		m.modals = m.modals[:n-1]
		return m, nil
	}
	next, cmd := m.modals[n-1].update(msg, m.modalBodyMax())
	stack := append([]modal(nil), m.modals[:n-1]...)
	if next != nil {
		stack = append(stack, next)
	}
	m.modals = stack
	return m, cmd
}

func (m Model) push(md modal) Model {
	m.quitArmed = false
	m.modals = append(append([]modal(nil), m.modals...), md)
	return m
}

func (m Model) interrupt() (tea.Model, tea.Cmd) {
	if !m.promptEmpty() {
		m.prompt.Reset()
		m.quitArmed = false
		m.layout()
		return m, nil
	}
	if m.quitArmed {
		return m, tea.Quit
	}
	m.quitArmed = true
	m.quitGen++
	gen := m.quitGen
	return m, tea.Tick(2*time.Second, func(time.Time) tea.Msg { return disarmQuitMsg{gen: gen} })
}

func (m Model) submit() (tea.Model, tea.Cmd) {
	text := strings.TrimSpace(m.prompt.Value())
	m.quitArmed = false
	if text == "" {
		return m, nil
	}
	first := !m.started()
	m.messages = append(m.messages, message{role: roleUser, text: text})
	if first {
		m.messages = append(m.messages, message{
			role: roleNote,
			text: "Groot is not connected to a model yet. Messages stay on this screen for now.",
		})
	}
	m.prompt.Reset()
	m.layout()
	m.refreshChat(true)
	return m, nil
}

func (m *Model) layout() {
	rows := min(max(m.prompt.LineCount(), 1), maxPromptRows)
	chrome := 1 + rows + 2 // status line and the bordered composer
	if m.started() {
		chrome += 2 // header and its rule
	}
	m.bodyH = max(m.height-chrome, 1)
	m.prompt.SetWidth(max(m.width-4, 8))
	m.prompt.SetHeight(rows)
	m.chat.Width = m.width
	m.chat.Height = m.bodyH
}

func (m *Model) refreshChat(stick bool) {
	atBottom := m.chat.AtBottom()
	m.chat.SetContent(renderTranscript(m.messages, m.width))
	if stick || atBottom {
		m.chat.GotoBottom()
	}
}

// modalBodyMax leaves room for the frame border and the blank margin.
func (m Model) modalBodyMax() int { return max(m.height-6, 3) }

func (m Model) started() bool { return len(m.messages) > 0 }

func (m Model) promptEmpty() bool { return strings.TrimSpace(m.prompt.Value()) == "" }

func (m Model) tooSmall() bool { return m.width < minWidth || m.height < minHeight }
