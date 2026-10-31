package llm

import (
	"context"
	"encoding/json"
)

// ToolSpec is the definition sent to a model; no execution code crosses this boundary.
type ToolSpec struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

type ToolCall struct {
	ID        string
	Name      string
	Arguments json.RawMessage
}

type ToolResult struct {
	CallID string
	Output string
}

type Request struct {
	Task       string
	PreviousID string
	Results    []ToolResult
	Tools      []ToolSpec
}

type Response struct {
	ID    string
	Text  string
	Calls []ToolCall
}

// Provider is independent of the HTTP or SDK format used by a model vendor.
type Provider interface {
	Next(context.Context, Request) (Response, error)
}
