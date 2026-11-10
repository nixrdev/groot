# Groot

Groot v0.1 is a coding agent in Go. Its product requirements, architecture, and build phases are defined in the v0.1 product and engineering spec (`build_docs/Groot_v0.1_Product_Engineering_Spec.md`, removed from the tree in `cd72005`; recover it with `git show cd72005^:build_docs/Groot_v0.1_Product_Engineering_Spec.md`).

## Run

```bash
go install ./cmd/groot   # puts `groot` in $(go env GOPATH)/bin
groot                    # opens the terminal UI in the current repository
```

During development, `go run ./cmd/groot` does the same without installing.

The terminal UI is a shell for now: no agent runtime is connected, so messages stay on screen. The main view is always the conversation. Anything that inspects or changes state opens as a modal on top of it:

| Key | Panel |
| --- | --- |
| `ctrl+p` | Command palette |
| `ctrl+g` | Changes in the working tree, with a per-file diff |
| `ctrl+o` | Activity |
| `ctrl+r` | Sessions |
| `?` | Shortcuts (when the prompt is empty) |
| `esc` | Close the top panel |

## Code

- `internal/tui`: the Bubble Tea front end (welcome screen, chat, composer, status line, modal system).
- `internal/model`: provider-neutral streaming and transcript types, plus a scripted provider for tests.
- `internal/events`: the versioned runtime event envelope.
- `internal/config`: layered configuration with repository trust handling.

Next, build the event-driven runtime and local session transcript described in Phases 0–1 of the spec, then connect it to the TUI.
