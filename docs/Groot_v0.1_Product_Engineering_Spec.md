GROOT
v0.1 — First Shippable Coding Agent
Product + Engineering Specification
Goal: ship a complete local coding-agent product with a real TUI, reliable repository tools, safe execution, Git-aware editing, session persistence, and verification — without prematurely adding multi-agent complexity.
Core promise

Open Groot inside a repository → describe a coding task → watch it inspect, edit, run commands, verify the result, review the diff, and continue the same session later.

# 1. Product Definition
Groot v0.1 is not a prototype REPL. It is the first usable local coding-agent release. The intelligence can remain simple, but the product experience must be complete enough to use on real repositories.
## What v0.1 must prove
- A user can launch Groot from a Git repository and work entirely from the terminal.
- Groot can understand a task through iterative repository inspection rather than requiring the user to hand it files.
- Groot can safely read, search, patch, create and delete project files within a controlled workspace.
- Groot can run development commands, observe failures, repair code and rerun verification.
- The user can see what Groot is doing through a responsive TUI rather than a wall of raw logs.
- The user can inspect changes before accepting them and interrupt the agent at any time.
- A session can be resumed without losing the task transcript, tool history and repository state references.
## Primary user flow
$ cd my-project
$ groot

┌──────────────────────────────────────────────────────────────┐
│ GROOT                                      main • modified  │
├─────────────────────────────┬────────────────────────────────┤
│ CHAT                        │ ACTIVITY                       │
│                             │                                │
│ > Fix refresh-token expiry  │ ✓ searched auth               │
│                             │ ✓ read token service           │
│ Groot: I found the issue... │ ● running go test ./...        │
│                             │                                │
├─────────────────────────────┴────────────────────────────────┤
│ 2 files changed • model: default • Ctrl+P commands          │
└──────────────────────────────────────────────────────────────┘
# 2. v0.1 Feature Scope
| Area | Feature | v0.1 expectation | Priority |
| --- | --- | --- | --- |
| TUI | Interactive chat | Scrollable conversation, multiline prompt input, streaming responses and keyboard navigation. | P0 |
| TUI | Activity feed | Show current/previous tool calls, file reads, searches, commands, test results and failures. | P0 |
| TUI | Diff viewer | Review changed files and unified diffs without leaving Groot. | P0 |
| TUI | Permission modal | Interactive approve/deny flow for risky actions. | P0 |
| TUI | Command palette | Keyboard-driven access to session, model, diff, git, help and settings actions. | P1 |
| TUI | Status bar | Branch, dirty state, current model/provider, task state and context/session indicators. | P1 |
| Agent | Core tool loop | Model → structured tool call → policy check → execution → observation → model. | P0 |
| Agent | Streaming | Stream assistant text and live execution events into the UI. | P0 |
| Agent | Interrupt/cancel | User can halt generation or terminate a running command safely. | P0 |
| Agent | Iteration limits | Hard limits prevent accidental infinite agent loops. | P0 |
| Model | Provider interface | Provider-neutral interface; ship one high-quality provider first. | P0 |
| Model | Tool calling | Strong typed/JSON-schema tool invocation with validation. | P0 |
| Workspace | Repository root | Detect Git root and scope file operations to the workspace. | P0 |
| Workspace | Ignore rules | Respect .gitignore plus Groot-specific ignore patterns. | P1 |
| Files | Read file | Read full files or bounded ranges with size safeguards. | P0 |
| Files | List directory | Explore directories with bounded depth/results. | P0 |
| Files | Write/create file | Create or replace project files after policy validation. | P0 |
| Files | Apply patch | Prefer targeted patching over rewriting whole files. | P0 |
| Files | Delete file | Allowed only within workspace and behind elevated policy. | P1 |
| Search | Text search | Fast repository search, ideally backed by ripgrep when available. | P0 |
| Search | File discovery | Find files by name/glob/type without huge directory dumps. | P0 |
| Shell | Run command | Execute commands with cwd, timeout, stdout/stderr capture and exit status. | P0 |
| Shell | Process control | Kill commands on cancellation/timeout and avoid orphaned children. | P0 |
| Git | Status | Expose branch and working-tree state to agent and TUI. | P0 |
| Git | Diff | Read unstaged/staged diff and final diff before completion. | P0 |
| Git | History/context | Basic log/show access when the agent needs change history. | P1 |
| Safety | Action classification | Classify read/write/execute/network/destructive operations. | P0 |
| Safety | Approval policy | Auto-allow safe operations; ask for risky/destructive ones. | P0 |
| Safety | Workspace escape prevention | Block path traversal and writes outside repository boundary. | P0 |
| Safety | Secret hygiene | Avoid printing obvious secrets and exclude common credential paths from automatic reading. | P1 |
| Session | Persistence | Persist transcript, tool calls, events and task metadata locally. | P0 |
| Session | Resume | List and resume previous sessions for the repository. | P0 |
| Session | Event log | Every meaningful runtime action becomes a structured event. | P0 |
| Verification | Command discovery | Infer common test/build/lint/typecheck commands from project metadata. | P1 |
| Verification | Run verification | Run relevant checks before declaring success whenever practical. | P0 |
| Verification | Final diff review | Agent must inspect its own final diff before completion. | P0 |
| Verification | Uncertainty report | State checks not run, failures remaining, or assumptions made. | P0 |
| Config | Global config | Provider/model preferences and general defaults. | P1 |
| Config | Repo config | Repository-specific commands, ignore paths and permissions. | P1 |
| UX | Help/onboarding | Useful first-run/provider error messages and discoverable shortcuts. | P1 |
| UX | Non-interactive command | Optional `groot run "task"` pathway using the same runtime, primarily for testing/automation. | P2 |

# 3. TUI Specification
Recommended Go stack: Bubble Tea for the application model/update loop, Bubbles for reusable components and Lip Gloss for layout/styling. The TUI should subscribe to runtime events; it must not contain agent logic.
## Required views
- Chat view — user messages, assistant streaming output, concise tool result summaries and errors.
- Activity view — ordered live event feed: reading, searching, editing, executing, verifying and waiting for approval.
- Diff view — file list plus unified diff; support scrolling and switching files.
- Command output view — expandable terminal output for long-running commands.
- Permission dialog — operation, reason, target/command and choices such as allow once / deny.
- Session picker — recent sessions for the current repository.
- Help/shortcuts overlay — discoverability without leaving the app.
## Suggested keyboard contract
| Shortcut | Action |
| --- | --- |
| Ctrl+P | Command palette |
| Ctrl+D | Toggle diff view |
| Ctrl+G | Git/status view |
| Ctrl+O | File/activity panel |
| Ctrl+R | Session/resume picker |
| Ctrl+C | Interrupt current generation/process; second press exits when idle |
| Tab | Cycle focus |
| Esc | Close modal/back |
| Enter | Submit prompt / activate selection |
| Shift+Enter | New line in prompt |

# 4. v0.1 Architecture
                         ┌───────────────┐
                         │      TUI      │
                         └───────┬───────┘
                                 │ commands / events
                                 ▼
                         ┌───────────────┐
                         │ Agent Runtime │
                         └───────┬───────┘
             ┌───────────────────┼────────────────────┐
             ▼                   ▼                    ▼
         Model Layer         Tool Registry        Session Store
                                 │                    │
                      ┌──────────┼──────────┐          │
                      ▼          ▼          ▼          │
                    Files      Shell       Git         │
                      │          │          │          │
                      └──────────┴────┬─────┘          │
                                     ▼                │
                               Policy Engine           │
                                     │                │
                                     ▼                │
                                  Workspace            │
                                     │                │
                                     └──── Event Bus ─┘
## Architectural rules
1.  The TUI renders state and sends user commands; it never directly executes tools.
2.  The runtime owns the agent loop and is usable independently of the TUI.
3.  All tools implement one common typed interface and are registered through a tool registry.
4.  Every tool call passes through the policy engine before execution.
5.  Workspace path validation is centralized instead of duplicated inside every file tool.
6.  All meaningful actions emit structured events before/after execution.
7.  Sessions consume events for persistence; the TUI consumes the same events for presentation.
8.  Provider-specific model details stay behind the model adapter.
9.  Verification uses ordinary tools/runtime APIs rather than a second special execution path.

## Core interfaces to stabilize early
type Model interface {
    Stream(ctx context.Context, req ModelRequest) (<-chan ModelEvent, error)
}

type Tool interface {
    Definition() ToolDefinition
    Execute(ctx context.Context, input json.RawMessage) (ToolResult, error)
}

type PolicyEngine interface {
    Evaluate(ctx context.Context, action Action) Decision
}

type Workspace interface {
    Root() string
    Resolve(path string) (string, error)
}

type EventBus interface {
    Publish(Event)
    Subscribe() <-chan Event
}

type SessionStore interface {
    Create(SessionMeta) (SessionID, error)
    Append(SessionID, Event) error
    Load(SessionID) (Session, error)
}
# 5. Event-Driven Runtime
Introduce events in v0.1 because both the TUI and session persistence need a clean observable runtime. This is not over-engineering: it prevents the UI, logs and agent loop from becoming tightly coupled.
TaskStarted
ModelRequestStarted
ModelTextDelta
ToolRequested
PermissionRequired
PermissionResolved
ToolStarted
ToolOutputDelta
ToolFinished
FileChanged
VerificationStarted
VerificationFinished
AgentInterrupted
TaskCompleted
TaskFailed
# 6. Tool Contract
- Every tool has a stable name, human-readable description and JSON-schema input definition.
- Tool arguments are validated before policy evaluation and execution.
- Tool results include success/failure, structured metadata and a bounded text representation for the model.
- Large outputs are truncated or stored separately with a summary; never dump unbounded logs into model context.
- Tools accept context.Context so cancellation propagates immediately.
- Shell commands expose exit code, duration and whether termination was timeout/user cancellation.
- File tools resolve all paths through Workspace.Resolve().
## Initial tool list
read_file(path, start_line?, end_line?)
list_directory(path, depth?)
search_text(query, path?, glob?, max_results?)
find_files(pattern, path?, max_results?)
apply_patch(patch)
write_file(path, content)
delete_file(path)
run_command(command, cwd?, timeout?)
git_status()
git_diff(path?, staged?)
git_log(limit?, path?)
# 7. Safety and Permission Model
READ          → auto allow
SEARCH        → auto allow
WRITE         → allow within workspace, visible in activity
EXECUTE       → policy based on command
NETWORK       → explicit policy / preferably approval in v0.1
DESTRUCTIVE   → approval required or blocked
- Block writes outside the repository root by default.
- Block obvious destructive filesystem/system commands by default (for example broad rm operations, disk utilities, shutdown/reboot and privilege escalation).
- Never allow the model to bypass policy by invoking an alternate shell path; shell evaluation happens on the final command.
- Show approval prompts with the exact command/path and a short explanation of why it is needed.
- Keep approval decisions session-scoped in v0.1 unless explicitly configured otherwise.
# 8. Session and Persistence
- Store Groot data outside the repository by default, keyed by a stable repository identifier/path.
- A session contains task metadata, user/assistant transcript, tool invocations/results, events, model/provider info and timestamps.
- Do not copy the repository into the session store. Persist references and relevant state only.
- On resume, compare current Git/workspace state with the recorded state and warn if the repository changed significantly.
- Provide a session list with created time, latest activity, short task title and completion state.
# 9. Verification Behaviour
v0.1 does not need the full future “proof-carrying changes” system, but it should establish the habit that completion requires evidence.
1.  Inspect the final Git diff.
2.  Identify likely verification commands from package/project metadata or repository instructions.
3.  Run relevant tests/build/typecheck/lint when practical and permitted.
4.  If a verification step fails, feed the failure back to the agent and allow repair.
5.  Before completion, produce a concise verification report: checks passed, checks failed, checks not run and remaining uncertainty.
# 10. Context Management for v0.1
- Do not send the entire repository to the model.
- Start from task + small repository metadata, then let the model inspect via tools.
- Bound tool output aggressively and keep a short structured record of important observations.
- Avoid repeatedly reinserting enormous shell logs or unchanged file contents.
- Track changed files and current Git diff as high-value context.
- Leave advanced semantic indexing, embeddings and AST graphs for later versions.
# 11. Configuration
# ~/.config/groot/config.toml
[model]
provider = "..."
model = "..."

[agent]
max_steps = 80

[permissions]
network = "ask"
destructive = "ask"

# .groot.toml (optional repository config)
[commands]
test = "go test ./..."
build = "go build ./..."

[workspace]
ignore = ["vendor", "dist", ".cache"]

# 12. Suggested Go Project Layout
groot/
├── cmd/groot/
│   └── main.go
├── internal/
│   ├── agent/
│   ├── model/
│   ├── tools/
│   │   ├── files/
│   │   ├── search/
│   │   ├── shell/
│   │   └── git/
│   ├── workspace/
│   ├── policy/
│   ├── session/
│   ├── events/
│   ├── verify/
│   ├── config/
│   └── tui/
├── go.mod
├── README.md
└── LICENSE
# 13. Recommended Build Phases
Phase 0 — contracts
Set up repository, config loading, core types, event model, Model/Tool/Workspace/Policy interfaces and test scaffolding. No agent intelligence yet.
Phase 1 — workspace + tools
Implement workspace boundary, read/list/search/write/patch tools, shell execution and Git status/diff. Validate cancellation and output limits.
Phase 2 — model + agent loop
Connect the first model provider, implement streaming tool-calling loop, step limits, error recovery and interrupt support.
Phase 3 — TUI foundation
Build chat, prompt editor, streaming renderer, focus/navigation, status bar and activity feed. Drive it entirely from runtime events.
Phase 4 — permissions
Add policy classification, approval modals, destructive-command protection and workspace escape prevention.
Phase 5 — sessions
Persist events/transcript, recent-session picker and resume behavior.
Phase 6 — Git review
Build diff viewer, changed-file list and final review workflow.
Phase 7 — verification
Discover/run project checks, feed failures back to agent and generate final verification report.
Phase 8 — product hardening
First-run experience, error UX, terminal resizing, large outputs, command cancellation, provider failures, documentation, packaging and release binaries.
# 14. v0.1 Release Acceptance Criteria
- ☐ `groot` launched inside a normal Git repository opens the TUI and detects repository/branch state.
- ☐ A user can submit a natural-language coding task and receive streamed output.
- ☐ The agent can inspect files/directories and search the repository without manual file selection.
- ☐ The agent can apply targeted edits and the TUI reflects changed files.
- ☐ The agent can execute a project command and observe stdout, stderr, exit code and timeout.
- ☐ Risky/destructive actions cannot execute without the configured policy decision.
- ☐ The user can cancel a running generation/command without leaving orphaned processes.
- ☐ The user can open a diff view before task completion.
- ☐ The agent inspects its final diff and attempts relevant verification before saying the task is complete.
- ☐ The final message clearly distinguishes verified success from unverified assumptions.
- ☐ Session data survives process exit and can be resumed from the TUI.
- ☐ Terminal resizing and common errors do not corrupt or crash the UI.
- ☐ At least Linux is treated as a first-class release target; platform support is stated explicitly.
- ☐ Installation and provider configuration are documented well enough for a new user to run a task.
# 15. Explicitly Out of Scope for v0.1
- Multi-agent orchestration and autonomous subagents.
- Vector databases, repository embeddings or semantic RAG infrastructure.
- Full AST dependency graph / repository intelligence engine.
- MCP ecosystem support.
- Browser automation or general web research.
- Cloud/remote execution workers.
- IDE extensions or desktop GUI.
- Automatic PR creation / GitHub issue orchestration.
- Long-term cross-repository user memory.
- Formal evidence graph / proof-carrying changes system.
- Complex planning-agent hierarchies.

# 16. What v0.1 Should Prepare for Next
- v0.2 event replay and richer execution traces.
- Requirements/acceptance-criteria tracking.
- Repository intelligence and symbol awareness.
- Context compiler/compaction.
- Stronger verification and evidence graph.
- Isolated worktrees/sandboxes.
- MCP and LSP integration.
- Parallel/subagent execution only after the single-agent runtime is proven reliable.
v0.1 principle: small intelligence surface, complete coding-agent experience. Groot should already feel like a product someone can live in for a coding session, while keeping the internals clean enough for the reliability-first architecture planned for later versions.
