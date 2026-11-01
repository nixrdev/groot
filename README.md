# Groot

Groot v0.1 is a coding agent in Go. Its product requirements, architecture, and build phases are defined in [the v0.1 product and engineering spec](build_docs/Groot_v0.1_Product_Engineering_Spec.md).

The legacy one-shot CLI and its provider-owned conversation loop have been removed. There is no runnable agent yet. The code retained for the v0.1 foundation is:

- `internal/model`: provider-neutral streaming and transcript types, plus a scripted provider for tests.
- `internal/events`: the versioned runtime event envelope.
- `internal/config`: layered configuration with repository trust handling.

Next, build the event-driven runtime and local session transcript described in Phases 0–1 of the spec. The spec's “Starting Point” table documents the previous harness and is historical after this cleanup.

