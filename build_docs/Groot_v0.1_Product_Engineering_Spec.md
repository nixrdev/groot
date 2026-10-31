# GROOT v0.1 — First Shippable Coding Agent

**Product + Engineering Specification** · revision 2 · 2026-11-01

**Goal:** ship a complete local coding agent with a real TUI, reliable repository tools, safe execution, Git-aware editing, session persistence and verification, without adding multi-agent complexity too early.

**Core promise:** open Groot inside a repository, describe a coding task, and watch it inspect, edit, run commands, verify the result and show the diff. You can continue the same session later.

---

## 0. Glossary

| Term | Meaning |
| --- | --- |
| **Session** | A persisted conversation bound to one workspace. It holds many turns and can be resumed. |
| **Turn** | One user message plus all the agent work until a final answer, an interrupt or a failure. |
| **Step** | One model request/response inside a turn. Step limits count these. |
| **Call** | One tool invocation requested by the model. A step can contain several calls. |
| **Workspace** | The directory Groot operates on: the Git root when there is one, otherwise the launch directory. |
| **Durable event** | An event written to the session log. **Ephemeral** events (text/output deltas) go to the UI only. |

## 1. Starting Point

v0.1 builds on the harness already in this repository. It does not start from scratch.

| Existing | Today | v0.1 fate |
| --- | --- | --- |
| `internal/llm` | Non-streaming `Provider.Next`. Continuation through `PreviousID`. | Becomes `internal/model`, a streaming interface over a **locally owned transcript** (D1). |
| `internal/openai` | Responses API, `store: true`, `previous_response_id`, 2-minute total HTTP timeout. | Streaming SSE, `store: false`, full input each step, idle timeout instead of total timeout. |
| `internal/tools` | `Tool{Spec, Run, RequiresApproval}`. | `Tool{Spec, Classify, Execute}`. Policy replaces the boolean (§9). |
| `internal/agent` | Loop with step limit (default 12) and string events. | Turn loop with typed events, interrupts, limits and final-turn checks (§6). |
| `internal/workspace` | Path resolution plus `list_files`, `read_file`, `write_file`, `run_command`. | Split into `workspace` (resolution, protected/sensitive paths) and `tools/*`. |
| `cmd/groot` | One-shot CLI with y/N prompts and `--yes`. | `groot` opens the TUI. The current behaviour becomes `groot run` (headless). |

**Defects in the current code that v0.1 must fix:**

- `run_command` kills only `sh`, so grandchildren survive cancellation. It needs process-group kill and `cmd.WaitDelay`.
- The 30 s command timeout is too short for test suites.
- Child processes inherit `OPENAI_API_KEY`.
- The 2-minute total HTTP timeout will cut off long streaming responses.
- Session state lives on the provider (`store: true`), so resume and switching providers are impossible.
- Writes require approval but are not revertible. Command output is head-only, which loses the failure that usually sits at the end.

## 2. Product Definition

Groot v0.1 is the first usable local coding-agent release, not a prototype REPL. The intelligence can stay simple, but the product experience has to be complete enough to use on real repositories.

### What v0.1 must prove

- A user can launch Groot in a Git repository and work entirely from the terminal.
- Groot understands a task by inspecting the repository step by step. The user does not have to hand it files.
- Groot reads, searches, edits, creates and deletes files only inside the workspace.
- Groot runs development commands, sees failures, repairs code and runs verification again.
- A responsive TUI shows the user what Groot is doing, instead of a wall of raw logs.
- The user can review Groot's changes at any time, **revert them**, and interrupt the agent at any moment.
- A session survives exit or a crash and resumes with its transcript, tool history and repository state references.

### Primary user flow

```text
$ cd my-project
$ groot

┌──────────────────────────────────────────────────────────────┐
│ GROOT  my-project                         main • 3 modified  │
├─────────────────────────────┬────────────────────────────────┤
│ CHAT                        │ ACTIVITY                       │
│                             │                                │
│ > Fix refresh-token expiry  │ ✓ search_text "refresh"        │
│                             │ ✓ read internal/auth/token.go  │
│ Groot: The expiry is        │ ✓ edit internal/auth/token.go  │
│ compared in seconds but...  │ ● go test ./internal/auth/...  │
│                             │                                │
├─────────────────────────────┴────────────────────────────────┤
│ 2 files +14 −3 • gpt-x • ctx 23% • step 7/80 • Ctrl+P        │
└──────────────────────────────────────────────────────────────┘
```

### Platform support

| Platform | v0.1 status |
| --- | --- |
| Linux (x86-64, arm64) | First-class. Release-gated. |
| macOS (arm64) | Supported, tested before release. Not gated on every change. |
| Windows | Not supported. WSL works as Linux. |

## 3. Key Decisions

These choices shape the rest of the document. Each one has a reason so it can be revisited on purpose rather than drift.

**D1 — Groot owns conversation state.** The transcript is a projection of the local event log. Every step sends the full (bounded) transcript. Provider-side state (`previous_response_id`, `store: true`) is not used.
*Why:* resume, crash recovery, switching provider or model, and context budgeting all need the transcript locally. Provider-stored responses can expire and lock Groot to one vendor.

**D2 — Edits go straight to the working tree. Groot snapshots so they can be reviewed and reverted.** There is no staging area or "accept" step. At the start of each turn Groot takes a Git tree snapshot (§10.3). The **turn diff** (snapshot vs now) and **revert** come from that snapshot. Changes made by shell commands such as `gofmt -w` or codegen are captured too.
*Why:* an accept-before-write model breaks running tests on the edited code. Snapshots give the same safety without that friction.

**D3 — The editing primitive is exact string replacement.** `edit_file(path, old_string, new_string, replace_all?)` plus `write_file` for new files or full rewrites. There is no unified-diff `apply_patch` in v0.1.
*Why:* models get line numbers and hunk context wrong often. An exact, unique-match replacement fails loudly and is easy to retry.

**D4 — Command policy is a safeguard, not a sandbox.** Classifying shell commands catches obvious mistakes and puts approvals in front of the user. It cannot contain a determined or prompt-injected model, because an approved `make test` can run anything. Real isolation (sandbox or worktree) is planned for v0.2+. The docs must say this plainly.

**D5 — Repository content cannot grant permissions.** `.groot.toml` and `AGENTS.md` come from the repository and may be hostile. They can describe commands and make policy *stricter*. They can relax it only after the user explicitly trusts the repository (§9.6). The agent can never write `.groot.toml` or `.git/` without approval.

**D6 — Verification evidence comes from events, not the model's claims.** The end-of-turn summary of files changed, checks run after the last change, and exit codes is computed by the runtime from the event log. The model's prose sits next to it but is not the source of truth.

**D7 — Groot does not mutate Git state on its own.** There are no Git write tools. `commit`, `add`, `checkout`, `reset`, `stash`, `clean`, `rebase` and `push` through `run_command` always need approval. Groot uses the `git` CLI, not go-git.

**D8 — Tool calls run sequentially**, in the order the model gave them, even when a step contains several. Parallel execution comes later.

**D9 — Headless and TUI share one runtime.** `groot run "task"` runs the same runtime and prints events as text or JSONL. It is the main harness for tests and evals, which is why it moves up from P2 to P1.

## 4. v0.1 Feature Scope

| Area | Feature | v0.1 expectation | Priority |
| --- | --- | --- | --- |
| TUI | Interactive chat | Scrollable conversation, multiline input, streaming Markdown-ish output, keyboard navigation. | P0 |
| TUI | Activity feed | Live and past tool calls with status, duration and a one-line result. | P0 |
| TUI | Diff viewer | Changed-file list plus unified diff for the turn, session or working tree vs HEAD. Scrolling and file switching. | P0 |
| TUI | Permission modal | Exact action, reason, and the choices in §9.5. | P0 |
| TUI | Command output view | Full output of any command, including ones still running, from the stored artifact. | P0 |
| TUI | Command palette | Session, model, diff, revert, help and settings actions. | P1 |
| TUI | Status bar | Workspace, branch, dirty count, model, context usage, step counter, turn state. | P1 |
| Agent | Turn loop | Model → tool call → validate → policy → (approve) → execute → result → model. | P0 |
| Agent | Streaming | Assistant text and command output stream live. | P0 |
| Agent | Interrupt | Stops generation or kills the running command tree. The session stays consistent (§6.4). | P0 |
| Agent | Limits | Step limit, repeated-failure limit, identical-call limit (§6.3). | P0 |
| Agent | Final-turn checks | Runtime nudges for diff review and verification (§11). | P0 |
| Model | Provider interface | Provider-neutral, streaming, local transcript (D1). One provider ships. | P0 |
| Model | Retries & errors | Backoff on 429/5xx, clear auth/quota/context errors. | P0 |
| Workspace | Root detection | Git root. Without Git, the launch directory, with a warning. | P0 |
| Workspace | Ignore rules | `.gitignore` (through Git) plus `[workspace].ignore`. | P1 |
| Files | `read_file` | Line-numbered, ranged, binary-safe, bounded. | P0 |
| Files | `list_directory` | Bounded depth and entry count. Ignored directories shown collapsed. | P0 |
| Files | `edit_file` | Exact unique-match replace (D3). Stale-read protection. | P0 |
| Files | `write_file` | Create, or replace a file already read. | P0 |
| Files | `delete_file` | Always asks. | P1 |
| Search | `search_text` | ripgrep when present, Go fallback otherwise. Respects ignores. | P0 |
| Search | `find_files` | Glob over the tracked and untracked (non-ignored) file list. | P0 |
| Shell | `run_command` | cwd, timeout, combined ordered output, exit code, duration, termination reason. | P0 |
| Shell | Process control | Process-group kill, no orphans, no TTY or stdin. | P0 |
| Git | Status / diff / log | Read-only tools plus the runtime's turn snapshots (§10.3). | P0 / P0 / P1 |
| Git | Revert | Revert a turn's changes or a single file to the snapshot, after confirmation. | P0 |
| Safety | Action classes + policy | §9. | P0 |
| Safety | Workspace boundary | Centralised in `Workspace.Resolve`. Symlink-aware. | P0 |
| Safety | Protected & sensitive paths | `.git/` blocked. Secret-like files need approval to read. | P0 |
| Safety | Secret hygiene | Child-env scrubbing (P0). Output redaction (P1). | P0 / P1 |
| Session | Event log & persistence | Append-only JSONL. Crash-safe (§10). | P0 |
| Session | Resume | Picker in the TUI. `groot resume [id]`. Dangling-call recovery. | P0 |
| Verification | Command discovery | From `.groot.toml`, `AGENTS.md` and project metadata. | P1 |
| Verification | Evidence summary | Computed per turn (D6). | P0 |
| Context | Budgeting | Usage indicator plus elision of old tool output (§12). | P0 |
| Config | Global + repo config | §14. | P1 |
| UX | Onboarding & errors | First-run provider check, actionable error messages. | P1 |
| UX | `groot run` | Headless, same runtime, text or JSONL output (D9). | P1 |
| UX | Debug log | `--debug` writes to a log file, never to the terminal. | P1 |

## 5. TUI Specification

**Stack:** Bubble Tea, Bubbles and Lip Gloss. Use the Bubble Tea version with keyboard-enhancement support so Shift+Enter is detected where the terminal allows it (confirm in Phase 0).

The TUI turns runtime events into a view model and sends commands to the runtime. It holds no agent logic and never runs tools.

### 5.1 Views

- **Chat**: user messages, streaming assistant output, compact tool summaries, errors and the end-of-turn evidence card (§11).
- **Activity**: ordered event feed showing reading, searching, editing, running, waiting for approval, denied and interrupted. Selecting an item opens its detail.
- **Diff**: file list (+/− counts) and a unified diff. Three scopes: *this turn*, *this session*, *working tree vs HEAD*. Revert actions start here.
- **Command output**: full output of a command, live while it runs, read from its artifact file.
- **Permission dialog**: modal, with focus trapped until it is resolved.
- **Session picker**: sessions for this workspace, newest first.
- **Help overlay**: every shortcut, generated from the key map so it never goes stale.

### 5.2 Layout and rendering rules

- Minimum size is 80×24. Below 110 columns, Chat and Activity collapse into tabs. Below the minimum, show a "terminal too small" notice rather than a corrupted UI.
- Text and output deltas are coalesced and rendered at most about 30 times per second.
- While the TUI is running nothing writes to stdout or stderr except Bubble Tea. Logs go to the debug file.
- Long tool results show one line in Chat, with full detail in Activity or Command output.
- Colours degrade cleanly when `NO_COLOR` is set or the terminal is 16-colour.

### 5.3 Keyboard contract

| Shortcut | Action |
| --- | --- |
| Enter | Submit prompt / activate selection |
| Shift+Enter, Alt+Enter, Ctrl+J | New line in prompt. Ctrl+J always works, because many terminals cannot tell Shift+Enter apart from Enter. |
| Ctrl+C | See the state machine below |
| Esc | Close modal or overlay, go back |
| Tab / Shift+Tab | Cycle focus |
| Ctrl+P | Command palette |
| Ctrl+D | Toggle diff view (open question Q3) |
| Ctrl+O | Toggle activity / command output |
| Ctrl+G | Git status view |
| Ctrl+R | Session picker |
| ? (when the prompt is empty) | Help overlay |
| PgUp/PgDn, Ctrl+U/Ctrl+D in views | Scroll |

Avoid Ctrl+S, Ctrl+Q (terminal flow control) and Ctrl+Z (suspend).

**Ctrl+C state machine:**

1. Approval dialog open: **deny and interrupt** the turn.
2. Turn running (model or tool): **interrupt** the turn (§6.4). The UI shows "interrupting…" until it settles.
3. Idle with text in the prompt: clear the prompt.
4. Idle with an empty prompt: show "Press Ctrl+C again to exit". A second press within 2 s exits.

## 6. Agent Runtime

### 6.1 Turn loop

```text
on user message:
  emit TurnStarted; take turn snapshot (§10.3)
  loop:
    check limits                          → TurnFailed(limit) if exceeded
    build request (system + transcript, elided to budget §12)
    stream model                          → ModelTextDelta…, ModelResponseCompleted
    if no tool calls:
        run final-turn checks (§11)       → may append a nudge and continue (once per kind)
        emit TurnCompleted(evidence)      → done
    for each call, in order (D8):
        emit ToolRequested
        validate args (strict decode)     → invalid ⇒ error result to model
        action := tool.Classify(args); decision := policy.Evaluate(action, grants)
        Ask  ⇒ emit PermissionRequired, wait for resolution (or interrupt)
        Deny ⇒ result "denied: <reason>[; user note: …]"
        Allow ⇒ ToolStarted, Execute (ToolOutputDelta…), ToolFinished
        if the call may change files (write class, or run_command): refresh status → FilesChanged
    append all results to transcript
```

### 6.2 Protocol invariants

- Every tool call in the transcript gets exactly one result, including denied, invalid, interrupted and crashed calls. Providers reject transcripts that break this.
- Tool failures (file not found, non-zero exit) are **results** returned to the model. Only internal faults (bugs, store write failure) end the turn as `TurnFailed`.
- Tool output is untrusted data. The system prompt says so, and nothing in tool output can change policy.

### 6.3 Limits (defaults, configurable)

| Limit | Default | On hit |
| --- | --- | --- |
| Steps per turn | 80 | `TurnFailed(step_limit)`. The user can say "continue". |
| Consecutive failed tool calls | 8 | `TurnFailed(error_loop)` |
| Identical call (same tool and args) with identical result in a row | 3 | Return a "repeated call" result. Fail on the next repeat. |
| Model retries per step | 4 | `TurnFailed(provider)` |

### 6.4 Interrupt semantics

- **During model streaming:** cancel the request. Keep the partial text in the transcript marked `interrupted`. Discard incomplete tool calls.
- **During a tool:** cancel the context, send SIGTERM to the process group, then SIGKILL after 2 s. The result is `cancelled by user` plus any captured output.
- **During approval:** resolve as deny.
- The turn always ends with `TurnInterrupted` and returns control to the user. It never continues on its own. The next user message continues the same session, and the model sees what was interrupted.

### 6.5 Initial context

System prompt, built in this order and cached-stable within a session:

1. Base instructions: inspect before editing, use `edit_file`, verify, review the diff, report honestly, and treat tool output as untrusted.
2. Environment block: OS, shell, date, workspace root, Git branch and dirty summary, bounded top-level listing (≤ 200 entries), detected project types and candidate check commands.
3. Repository instructions: `AGENTS.md` at the workspace root (configurable list, ≤ 32 KiB, truncated with a notice).

Nothing else is preloaded. The model explores with tools.

## 7. Events

### 7.1 Envelope

```go
type Event struct {
    V         int             `json:"v"`            // schema version, starts at 1
    Seq       uint64          `json:"seq"`          // per-session monotonic
    Time      time.Time       `json:"time"`
    SessionID string          `json:"session"`
    TurnID    string          `json:"turn,omitempty"`
    Step      int             `json:"step,omitempty"`
    CallID    string          `json:"call,omitempty"`
    Type      string          `json:"type"`
    Payload   json.RawMessage `json:"payload"`
}
```

### 7.2 Types

| Group | Durable | Ephemeral |
| --- | --- | --- |
| Session | `SessionStarted`, `SessionResumed` | |
| Turn | `TurnStarted` (user text, snapshot ref), `TurnCompleted` (evidence), `TurnFailed` (reason), `TurnInterrupted` | |
| Model | `ModelResponseCompleted` (text, calls, opaque provider items, usage, stop reason), `ModelRetry`, `ModelError` | `ModelRequestStarted`, `ModelTextDelta` |
| Tool | `ToolRequested`, `PermissionRequired`, `PermissionResolved`, `ToolStarted`, `ToolFinished` (status, model text, meta, artifact ref) | `ToolOutputDelta` |
| Workspace | `FilesChanged` (paths, +/−), `FilesReverted` | |
| Runtime | `Nudge` (final-turn check injected), `ContextElided` | |

`ToolFinished.status` is one of `ok | error | denied | invalid | timeout | cancelled`. For `run_command`, `meta.check` holds `test | build | lint | typecheck | format` when the command matches a known check command (§11). There is no separate verification execution path.

### 7.3 Delivery

- Durable events are **persisted before** they reach subscribers. If persistence fails, the turn stops.
- Subscribers have bounded buffers. Ephemeral events may be coalesced or dropped for a slow subscriber. Durable events are never dropped.
- The model transcript is rebuilt from durable events only (`TurnStarted`, `ModelResponseCompleted`, `ToolFinished`, `Nudge`, `ContextElided`).

## 8. Tool Contract

### 8.1 Rules

- Each tool has a stable snake_case name, a description aimed at the model, and a JSON Schema. Arguments are strictly decoded into a Go struct (unknown fields rejected). A test keeps the schema and the struct in sync.
- `Classify` decodes and validates the arguments, then describes the action for policy (§9) before anything runs.
- Results are bounded text for the model plus structured metadata for UI and events. Output over the limit is cut **head + tail** (default 8 KiB head + 24 KiB tail, a notice in the middle). The full output goes to a session artifact.
- Every path goes through `Workspace.Resolve`. Paths are relative to the workspace root.
- All tools honour `context.Context` cancellation.

### 8.2 Tools

| Tool | Class | Behaviour |
| --- | --- | --- |
| `read_file(path, start_line?, end_line?)` | read | Output is line-numbered (`  42→…`). Default cap 2,000 lines, 2,000 chars per line. Binary files (NUL in the first 8 KiB) are refused with their size. Records `(path, hash)` as "read". |
| `list_directory(path, depth?=2)` | read | ≤ 500 entries. Ignored directories show as `node_modules/ (ignored)` without being walked. |
| `find_files(pattern, path?, max_results?=200)` | read | Glob over `git ls-files -co --exclude-standard` (or a filtered walk without Git). |
| `search_text(query, path?, glob?, regex?=false, max_results?=100)` | read | `rg --json` when on PATH, Go fallback otherwise. Returns `path:line: text` with match counts. |
| `edit_file(path, old_string, new_string, replace_all?=false)` | write | `old_string` must occur exactly once (or `replace_all`). Fails with the occurrence count otherwise. The file must have been read in this session and be unchanged since (hash), or it fails with "file changed since last read". Returns a small diff. |
| `write_file(path, content)` | write | Creates a file (parent directories created inside the workspace). Replacing an existing file requires a prior read. Max 1 MiB. |
| `delete_file(path)` | destructive | Files only, no directories. |
| `run_command(command, cwd?, timeout_sec?)` | execute | §8.3 |
| `git_status()` | read | Branch, upstream ahead/behind, staged/unstaged/untracked lists (porcelain v2). |
| `git_diff(path?, staged?=false, scope?="worktree")` | read | `scope`: `worktree` (vs index/HEAD) or `turn` (vs turn snapshot). Bounded. |
| `git_log(limit?=20, path?)` | read | One line per commit. `git_show` is reached through `run_command`. |

The existing `list_files` is renamed `list_directory`.

### 8.3 `run_command` execution

- `sh -c <command>` in its own process group (`Setpgid`), cwd = workspace root or a resolved `cwd`, stdin = `/dev/null`, no TTY.
- Timeout: default 120 s, max 600 s, configurable. Cancellation and timeout send SIGTERM to the group, then SIGKILL after 2 s. `WaitDelay` stops pipes held by grandchildren from hanging Groot.
- Environment: inherited, **minus** Groot's provider key variables and `[shell].env_deny`, **plus** `PAGER=cat`, `GIT_PAGER=cat`, `GIT_TERMINAL_PROMPT=0`, `NO_COLOR=1`, `GROOT=1`.
- stdout and stderr are captured as one stream in order. ANSI escapes are stripped for the model and kept in the artifact.
- The result meta holds `exit_code`, `duration_ms`, `termination` (`exit | timeout | cancelled | signal`), `truncated` and `artifact`.
- Long-running or background processes (dev servers, watchers) are not supported in v0.1. The description tells the model so.

## 9. Safety and Permission Model

### 9.1 Classes and defaults

| Class | Examples | Default |
| --- | --- | --- |
| `read` | read/list/search/find, git read tools | allow (sensitive paths: ask) |
| `write` | `edit_file`, `write_file` inside the workspace | allow, visible and revertible (protected paths: deny or ask) |
| `execute` | `run_command` | allow if read-only-allowlisted, granted or a trusted check command. Otherwise ask. |
| `destructive` | `delete_file`, `rm -r`, Git state mutation, `git push` | ask |
| `blocked` | privilege escalation, disk/system commands, writes outside the workspace | deny, cannot be overridden in v0.1 |

v0.1 has no network tools. Network access by shell commands cannot be detected reliably (D4), so `network` is not a separate class in v0.1.

### 9.2 Command classification

Commands are parsed with a real shell parser (`mvdan.cc/sh/v3/syntax`). Text matching is not used.

- **Read-only allowlist** (auto-allow): the command parses into simple commands or pipelines that use only allowlisted programs, with no output redirection to files, no command substitution, no subshells and no `eval`/`exec`/`source`/`sh -c`. Initial list: `ls cat head tail wc grep rg find(without -exec/-delete) pwd echo which file stat diff sort uniq tr cut`, `git status|diff|log|show|branch(list)|rev-parse|ls-files|blame`, and `go list|vet|env`. Builds and tests are not read-only and come through trust or grants.
- **Blocked:** `sudo su doas pkexec`, `mkfs* fdisk parted`, `dd` with `of=/dev/*`, `shutdown reboot halt poweroff`, `chmod/chown -R` on `/` or `~`, `rm` whose target resolves outside the workspace or is `/`, `~`, `*` at the root.
- **Destructive (ask):** `rm -r`/`rm -rf` inside the workspace, `git reset|checkout --|restore|clean|stash|rebase|commit|add|push|merge`, `curl … | sh`-style pipes.
- **Unparseable** commands are **ask**, never allow.
- Any part of a compound command that is not allow makes the whole command at least ask.

### 9.3 Protected and sensitive paths

- **Protected** for writes: `.git/**` is **deny**, because writing hooks means code execution. `.groot.toml` and `.groot/**` are **ask**.
- **Sensitive** for reads (ask): `.env`, `.env.*` (except `.env.example`), `*.pem`, `*.key`, `id_rsa*`, `id_ed25519*`, `.npmrc`, `.pypirc`, `.netrc`, `*credentials*`, `*.kdbx`, plus `[permissions].sensitive`. The same rules apply to search hits: matches in sensitive files are hidden and reported as a count.

### 9.4 Secret hygiene

- P0: scrub the child-process environment (§8.3). Session files are created `0600` in `0700` directories.
- P1: redact high-confidence secret patterns (private key blocks, `AKIA…`, `ghp_…`/`github_pat_…`, `sk-…`, `xox[bp]-…`) in tool output before it reaches the model, events or artifacts, as `[REDACTED:<kind>]`. This is best effort and documented as such.

### 9.5 Approval dialog

The dialog shows the tool, the exact command or path, the model's stated reason, the policy rule that triggered **ask**, and (for `write_file`/`delete_file`) a diff or preview.

The choices:

- **Allow once**
- **Allow for this session**: the exact command string, or for a path "edits to this file".
- **Deny**
- **Deny with note**: free text returned to the model as part of the result.

Grants are session-scoped and recorded as `PermissionResolved` events. Persistent rules live only in user config, edited by the user.

In headless mode, **ask** resolves to deny unless `--yes` is given. `--yes` allows everything except **blocked**.

### 9.6 Repository trust

On first launch in a workspace whose `.groot.toml` defines `[commands]` or `[permissions]`, Groot shows those sections and asks whether to trust the repository. The answer is stored per repository in user state and asked again if the file's hash changes.

- **Trusted:** configured check commands run without asking. Repository `[permissions]` apply.
- **Untrusted:** check commands are still suggested to the model but ask. Repository `[permissions]` apply only where they are stricter.

## 10. Sessions and Persistence

### 10.1 Layout

```text
$XDG_STATE_HOME/groot/                       (default ~/.local/state/groot)
├── trust.json
└── repos/<repo-id>/
    ├── repo.json                            canonical root path, root commit, last seen
    └── sessions/<session-id>/
        ├── meta.json                        title, created, updated, state, model, turn count
        ├── events.jsonl                     durable events, append-only
        └── artifacts/<call-id>.log          full command / large outputs
```

- `repo-id` is the first 16 hex characters of the SHA-256 of the canonical (symlink-resolved) workspace root. `repo.json` records the root commit so a moved clone can be offered its old sessions.
- `session-id` sorts by time (timestamp plus random suffix).
- Each durable event is appended and fsynced. `meta.json` is rewritten atomically (temp file and rename) at turn boundaries.
- Groot never writes inside the workspace except through tools and revert.

### 10.2 Resume

1. Rebuild the transcript from `events.jsonl`. A truncated final line, left by a crash mid-write, is dropped with a warning.
2. A `ToolRequested` or `ToolStarted` with no `ToolFinished` gets a synthetic result: "interrupted: Groot exited before this call completed; its effects are unknown, re-inspect before relying on it." A pending `PermissionRequired` is resolved as deny.
3. Compare branch, HEAD and the dirty-file set with the last recorded state. If they differ, warn in Chat and append a note to the transcript so the model knows to re-read files.
4. Resuming with a different model or provider is allowed (D1). Opaque provider items from another provider are dropped.

The session picker shows title (first user message, trimmed), created time, last activity, turn count and the final state of the last turn.

### 10.3 Turn snapshots, diff and revert (Git workspaces)

- At `TurnStarted`, Groot copies `.git/index` to a temporary index, runs `git add -A` against it (`GIT_INDEX_FILE`, which also covers untracked non-ignored files) and `git write-tree`. The resulting tree id is the turn snapshot. The user's real index and working tree are not touched. Copying the index keeps the stat cache, so only changed files are hashed.
- **Turn diff** = snapshot tree vs a fresh snapshot of the current tree. **Session diff** = first turn's snapshot vs now.
- **Revert** (one file or the whole turn) restores paths from the snapshot tree and deletes files that did not exist in it. It always shows the diff to be undone and asks for confirmation, and warns when a file has been modified since Groot's last write.
- Snapshot objects are unreferenced and left to normal `git gc`.
- **Without Git:** Groot keeps pre-images of files changed through its own file tools, under the session directory. Changes made by shell commands are not tracked, and the UI says so.

## 11. Verification Behaviour

v0.1 does not need the full "proof-carrying changes" system planned for later. It does set the rule that completion needs evidence.

**Check discovery.** Candidate commands come from `.groot.toml [commands]`, then `AGENTS.md`, then metadata:

- `go.mod` → `go build ./...`, `go test ./...`, `go vet ./...`
- `package.json` scripts: `test`, `build`, `lint`, `typecheck`
- `Cargo.toml` → `cargo build`, `cargo test`
- `pyproject.toml` → `pytest` / `ruff` when configured
- `Makefile` targets `test`, `build`, `lint`

The candidates go into the environment block. A `run_command` whose command matches one is tagged `meta.check`.

**Final-turn checks** run when the model ends a turn and the turn changed files. Each nudge is sent at most once per turn and counts as a step:

1. No `git_diff` (or turn-scope diff) since the last file change: inject a `Nudge` asking the model to review its diff.
2. Known checks exist and none ran after the last file change: inject a `Nudge` asking it to run the relevant ones, or to say why not.

**Evidence card** (D6), computed from events and shown at the end of every turn that changed files:

```text
Changed  3 files  +41 −12                       [d] diff  [r] revert
Checks after last change
  ✓ go build ./...           0.9s
  ✗ go test ./internal/...   4.2s  exit 1      [o] output
Not run   go vet ./...
Notes     1 command denied by you · 0 interrupted
```

The base instructions ask the model for a final message that separates what it verified from what it assumed. The card is the authority when the two disagree.

## 12. Context Management

- Never send the whole repository. Start from the system prompt (§6.5) and let the model explore.
- **Budget** = the model's context window (provider table or config) minus reserved output. Usage is taken from the provider's reported input tokens, plus an estimate (bytes/4) for new content. It shows in the status bar.
- **Above 70 % of budget:** elide the oldest tool results outside the last 2 turns. The call stays and the result becomes `[elided: <tool> output, N bytes — re-run or re-read if needed]` (event `ContextElided`). User messages, assistant text and the latest diff/check results are never elided. Elide in batches so the transcript prefix stays stable for prompt caching.
- **Above 90 % after elision:** end the turn with a clear message suggesting a new session. Summarising compaction is v0.2.
- On a context-length error from the provider, elide aggressively and retry once.
- Changed files and the turn diff are high-value context. The nudges in §11 keep them fresh.
- Semantic indexing, embeddings and AST graphs are left for later versions.

## 13. Model Provider

- **First provider:** OpenAI Responses API (existing adapter), extended to `stream: true` (SSE), `store: false`, full input each step, and `include: ["reasoning.encrypted_content"]` so reasoning items can be passed back as opaque transcript items (D1). `--base-url` still accepts compatible servers.
- **Timeouts:** connect at 30 s, idle at 90 s between stream events, no total timeout.
- **Retries:** 429, 500, 502, 503, 504 and connection resets before any tool call is emitted. Exponential backoff with jitter, `Retry-After` honoured, at most 4 attempts, each emitting `ModelRetry`. A mid-stream failure discards the partial step and retries.
- **Fatal with guidance:** 401/403 (key and how to set it), quota exceeded, unknown model.
- **Usage** (input, cached, output tokens) is recorded on `ModelResponseCompleted` and totalled per session.

## 14. Configuration

**Precedence:** flags > environment > repository `.groot.toml` (limited by §9.6) > user `~/.config/groot/config.toml` > defaults. API keys come only from the environment; config names the variable.

```toml
# ~/.config/groot/config.toml
[model]
provider      = "openai"
model         = "..."
api_key_env   = "OPENAI_API_KEY"
base_url      = "https://api.openai.com/v1"
context_window = 0            # 0 = use the provider's known value

[agent]
max_steps            = 80
max_consecutive_errors = 8
instruction_files    = ["AGENTS.md"]

[shell]
default_timeout_sec = 120
max_timeout_sec     = 600
env_deny            = ["AWS_SECRET_ACCESS_KEY"]

[permissions]
mode        = "default"       # default | strict (ask for all writes too) | auto (= --yes)
allow       = []              # extra auto-allowed command prefixes, e.g. "go test"
sensitive   = []              # extra sensitive globs

[ui]
theme = "auto"
```

```toml
# .groot.toml (optional, in the repository)
[commands]
test      = "go test ./..."
build     = "go build ./..."
lint      = "golangci-lint run"

[workspace]
ignore = ["vendor", "dist", ".cache"]

[permissions]                 # honoured only if trusted, or if stricter
sensitive = ["config/prod/**"]
```

## 15. Project Layout

```text
groot/
├── cmd/groot/main.go          flags, subcommands: (tui) | run | resume | sessions
├── internal/
│   ├── agent/                 turn loop, limits, nudges, transcript projection
│   ├── model/                 Provider, Request, Message, Chunk
│   │   └── openai/            Responses API adapter (moved from internal/openai)
│   ├── tools/                 Tool interface, registry, Result, truncation
│   │   ├── files/  search/  shell/  git/
│   ├── workspace/             Resolve, ignore, protected/sensitive paths
│   ├── policy/                classes, command parser rules, grants, trust
│   ├── snapshot/              turn snapshots, diff, revert
│   ├── events/                envelope, types, bus
│   ├── session/               JSONL store, resume, artifacts
│   ├── verify/                check discovery, evidence computation
│   ├── config/
│   └── tui/
├── testdata/                  fixture repos, recorded SSE streams
├── go.mod  README.md  LICENSE
```

**New dependencies (all justified):** bubbletea, bubbles, lipgloss (TUI), `mvdan.cc/sh/v3` (command parsing), a TOML library. Argument validation stays on the strict stdlib decode, with no JSON Schema validator. Raise the `go` directive as the dependencies need.

### 15.1 Core interfaces (stabilise in Phase 0)

```go
// model
type Provider interface {
    Stream(ctx context.Context, req Request) (Stream, error)
}
type Stream interface {
    Next() (Chunk, error) // io.EOF after the final Completed chunk
    Close() error
}
type Request struct {
    Model    string
    System   string
    Messages []Message
    Tools    []ToolSpec
}
type Message struct {
    Role       Role             // user | assistant | tool
    Text       string
    ToolCalls  []ToolCall       // assistant
    ToolResult *ToolResult      // tool
    Opaque     []OpaqueItem     // provider-specific items (e.g. reasoning), tagged with provider
}

// tools
type Tool interface {
    Spec() model.ToolSpec
    Classify(args json.RawMessage) (policy.Action, error) // decode + validate + describe
    Execute(ctx context.Context, args json.RawMessage, out OutputSink) (Result, error) // error = internal fault only
}
type Result struct {
    Status    Status         // ok | error | timeout | cancelled
    ModelText string         // bounded
    Meta      map[string]any // exit_code, duration_ms, files, truncated, check, ...
    Artifact  string         // full output path, if any
}

// policy
type Action struct {
    Tool    string
    Class   Class            // read | write | execute | destructive
    Paths   []string         // resolved
    Command string
    Reason  string           // from the model, shown in the dialog
}
type Decision struct {
    Verdict Verdict          // allow | ask | deny
    Rule    string           // which rule decided, shown to the user
    Reason  string
}
type Engine interface {
    Evaluate(a Action, g Grants) Decision
}

// workspace
type Workspace interface {
    Root() string
    Resolve(rel string, mode Access) (string, error) // Access: read | write
    Protected(abs string) Verdict
    Sensitive(abs string) bool
}

// events + session
type Bus interface {
    Publish(Event) error                 // durable: persisted first
    Subscribe(buf int) (<-chan Event, func())
}
type Store interface {
    Create(Meta) (SessionID, error)
    Append(SessionID, Event) error
    Load(SessionID) (Meta, []Event, error)
    List(repoID string) ([]Meta, error)
}

// runtime: what the TUI and headless runner call
type Runtime interface {
    Submit(session SessionID, text string) error
    Interrupt(session SessionID)
    Resolve(requestID string, choice Choice, note string)
    Revert(session SessionID, turn TurnID, paths []string) error
}
```

### 15.2 Architecture

```text
   ┌──────────────┐        ┌──────────────────────┐
   │     TUI      │        │ groot run (headless) │
   └──────┬───────┘        └──────────┬───────────┘
 commands │ ▲ events         commands │ ▲ events
          ▼ │                         ▼ │
   ┌───────────────────────────────────────────────┐
   │                 Agent Runtime                  │
   │  turn loop · transcript · limits · approvals   │
   └───┬──────────────┬──────────────┬─────────────┘
       │              │              │ Publish
       ▼              ▼              ▼
   Model          Policy Engine   Event Bus ──► Session Store (durable, first)
   adapter            │                     └──► subscribers (TUI / printer)
                      ▼
                Tool Registry ── files · search · shell · git
                      │
                      ▼
                  Workspace (Resolve, protected, sensitive) · Snapshot
```

### 15.3 Architectural rules

1. The TUI renders state and sends commands. It never runs tools.
2. The runtime owns the loop and works without the TUI (`groot run`).
3. All tools implement one interface and are registered in one registry.
4. Every call goes validate → classify → policy → (approve) → execute. No exceptions, including nudges and verification.
5. Path validation lives only in `Workspace`.
6. Every meaningful action emits events. Durable events are persisted before fan-out.
7. The model transcript is a projection of durable events (D1).
8. Provider details stay in the adapter. Opaque items pass through untouched.
9. Verification uses ordinary `run_command` calls. There is no second execution path.

## 16. Build Phases

Each phase ends with its exit criteria met in CI, through `groot run` and the scripted provider (§17) where possible.

| Phase | Scope | Exit criteria |
| --- | --- | --- |
| **0 — Contracts** | Interfaces in §15.1, event schema v1, config loading, scripted fake provider, package moves. | Existing tests pass on the new interfaces. Event round-trip tests. |
| **1 — Runtime on events** | Local transcript (D1), typed events, limits, interrupt plumbing, JSONL session store, `groot run --events jsonl`. | Scripted multi-step task runs headless. `kill -9` mid-turn then resume rebuilds a valid transcript. |
| **2 — Tools + policy** | `read_file`, `list_directory`, `find_files`, `search_text`, `edit_file`, `write_file`, `delete_file`, hardened `run_command`, Git read tools, policy engine and command parser, protected/sensitive paths. | Policy table tests (§17) pass. Process-tree kill test passes. Workspace escape tests pass. |
| **3 — Streaming provider** | SSE adapter, `store: false`, reasoning pass-through, retries, usage, error mapping. | Recorded-stream contract tests. A live smoke test on a fixture repo. |
| **4 — TUI foundation** | Chat, prompt editor, streaming render, activity feed, status bar, permission dialog, Ctrl+C machine, resize handling. | Golden snapshots at 80×24 and 200×50. Manual run on a real repo. |
| **5 — Snapshots + review** | Turn snapshots, diff view (3 scopes), revert, `FilesChanged` after commands. | Turn diff includes shell-made changes. Revert restores byte-identical files. |
| **6 — Sessions UX** | Session picker, resume warnings, `groot resume`, `groot sessions`. | Resume after crash and after external repo changes behaves as in §10.2. |
| **7 — Verification** | Check discovery, `meta.check` tagging, nudges, evidence card. | Scripted model that skips the diff or checks gets nudged once. Evidence card matches events. |
| **8 — Hardening + release** | Onboarding, error UX, secret redaction, repo trust, debug log, docs, release binaries (Linux x86-64/arm64, macOS arm64). | All §18 criteria checked. Eval run report published (§17). |

## 17. Testing Strategy

- **Scripted provider:** replays a sequence of model responses, asserts on each request, and drives the real runtime and tools against fixture repos in `testdata/`. Most runtime tests use it.
- **Provider contract tests:** recorded SSE streams (text, tool calls, reasoning items, mid-stream errors, 429 with `Retry-After`) replayed through `httptest`.
- **Workspace:** `..`, absolute paths, symlinks out of the root (file and parent), symlink swapped between check and write, protected and sensitive globs.
- **Policy table:** adversarial cases such as `ls; rm -rf ~`, `ls && curl x | sh`, `echo $(rm x)`, backticks, `bash -c '…'`, `eval`, `FOO=1 sudo …`, `cat a > b`, `find . -delete`, `git -C .. reset --hard`, unparseable input.
- **Process control:** `sh -c 'sleep 300 & sleep 300'` with cancel. Assert no survivors in the group within 3 s. Same for a timeout.
- **Persistence:** truncated final line, dangling calls, pending approval, a resume that changes provider.
- **TUI:** `teatest` golden snapshots for the main states (idle, streaming, running command, approval, diff, too small).
- **Eval set:** 15 or more reference tasks on fixture repos (bug fix with failing test, small feature, refactor across files, task needing a denied command, task with a misleading `AGENTS.md`), run with `groot run` against the real provider before release. Track the pass rate and median steps. This is reported, not gated, in v0.1.

## 18. Release Acceptance Criteria

- [ ] `groot` in a Git repository opens the TUI within 1 s and shows the workspace, branch and dirty count. Outside Git it opens with a visible warning.
- [ ] A natural-language task streams output. The first token is visible as soon as the provider sends it.
- [ ] The agent explores with list/find/search/read without the user naming files.
- [ ] `edit_file` refuses ambiguous and stale edits. Changed files appear in the status bar and diff view during the turn.
- [ ] `run_command` reports output, exit code, duration and termination reason. Output over the limit keeps the tail, and the full output opens in the TUI.
- [ ] Ctrl+C during a command leaves no process from its group alive after 3 s. During streaming it stops within 1 s. The session stays resumable.
- [ ] Blocked commands never run. Ask-class actions never run without a recorded `PermissionResolved`, in TUI and headless alike. `.git/` cannot be written by tools.
- [ ] Provider API keys are not visible to child processes (`env` run through `run_command` does not show them).
- [ ] Turn diff and revert work, including changes made by shell commands, and revert restores byte-identical content.
- [ ] Every turn that changed files ends with an evidence card computed from events. The model is nudged when it skipped the diff review or known checks.
- [ ] After `kill -9` at any point, `groot resume` restores the session with a valid transcript and warns about repository changes.
- [ ] Resizing down to 80×24 and back, and provider errors (bad key, 429, network drop), do not crash or corrupt the UI.
- [ ] Linux release binaries are published. macOS arm64 is tested. Platform support is stated in the README.
- [ ] A new user can install Groot, set a key and complete a task from the README alone. The README states that command policy is not a sandbox (D4).

## 19. Out of Scope for v0.1

- Multi-agent orchestration, subagents and planning hierarchies.
- Vector databases, embeddings, semantic RAG, AST dependency graphs.
- MCP and LSP integration.
- Browser automation, web search, network tools.
- Process sandboxing or isolated worktrees (D4 explains the stance).
- Background or long-running processes (dev servers, watchers).
- Cloud or remote execution, IDE extensions, desktop GUI.
- Commits, PR creation, issue orchestration (D7).
- Summarising context compaction (only elision in v0.1).
- Cross-repository long-term memory.
- A formal evidence graph or proof-carrying changes system.
- Windows native support.
- Telemetry of any kind.

## 20. What v0.1 Prepares For

| Next | v0.1 foundation it uses |
| --- | --- |
| Event replay and richer traces (v0.2) | Versioned envelope, durable event log, artifacts |
| Context compaction | Transcript as an event projection, `ContextElided` |
| Sandboxes and isolated worktrees | Single `run_command` path, policy `Action`, snapshots |
| Stronger verification and evidence graph | `meta.check` tags, evidence computed from events |
| Requirements and acceptance tracking | Turn/session structure, evidence card |
| Repository intelligence, LSP | Tool registry, `find_files`/`search_text` contracts |
| MCP tools | Tool interface with `Classify` → policy |
| Parallel and sub-agents | Only after the single-agent runtime meets §18 reliably |

## 21. Open Questions

| # | Question | Proposed default |
| --- | --- | --- |
| Q1 | First provider: keep OpenAI Responses (existing adapter) or another? | Keep OpenAI. The interface is neutral. |
| Q2 | Bubble Tea major version: is the newer API with keyboard enhancements stable enough? | Decide in Phase 0 with a Shift+Enter spike. |
| Q3 | Ctrl+D for the diff view clashes with the "Ctrl+D quits" habit and with scrolling in views. | Use Ctrl+D for diff only when focus is on the prompt. Revisit after dogfooding. |
| Q4 | Auto-allow writes (this spec) vs the current CLI's approve-every-write. | Auto-allow with snapshots. `permissions.mode = "strict"` brings approval back. |
| Q5 | Should "Allow for session" on a command allow the exact string or a prefix (e.g. `go test`)? | Exact string in the dialog. Prefixes only through config `allow`. |
| Q6 | License. | Undecided. |

---

**v0.1 principle:** small intelligence surface, complete coding-agent experience. Groot should already feel like a product someone can live in for a coding session, with internals clean enough for the reliability-first architecture planned for later versions.
