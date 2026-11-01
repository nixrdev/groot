// Package model defines the provider-neutral conversation and streaming contract.
// Provider adapters translate these values to their own wire protocols.
package model

import (
	"context"
	"encoding/json"
)

type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

type ToolSpec struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

type ToolCall struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

type ToolResult struct {
	CallID string `json:"call_id"`
	Output string `json:"output"`
}

// OpaqueItem preserves provider-specific data, such as reasoning items, across
// turns without requiring the agent runtime to understand its wire format.
type OpaqueItem struct {
	Provider string          `json:"provider"`
	Data     json.RawMessage `json:"data"`
}

type Message struct {
	Role       Role         `json:"role"`
	Text       string       `json:"text,omitempty"`
	ToolCalls  []ToolCall   `json:"tool_calls,omitempty"`
	ToolResult *ToolResult  `json:"tool_result,omitempty"`
	Opaque     []OpaqueItem `json:"opaque,omitempty"`
}

type Request struct {
	Model    string     `json:"model"`
	System   string     `json:"system"`
	Messages []Message  `json:"messages"`
	Tools    []ToolSpec `json:"tools"`
}

type Usage struct {
	InputTokens  int      `json:"input_tokens"`
	CachedTokens int      `json:"cached_tokens"`
	OutputTokens int      `json:"output_tokens"`
	CostUSD      *float64 `json:"cost_usd,omitempty"`
}

type ChunkKind string

const (
	ChunkTextDelta ChunkKind = "text_delta"
	ChunkToolCall  ChunkKind = "tool_call"
	ChunkCompleted ChunkKind = "completed"
)

type Completion struct {
	StopReason string       `json:"stop_reason"`
	Usage      Usage        `json:"usage"`
	Opaque     []OpaqueItem `json:"opaque,omitempty"`
}

// Each tool call chunk contains a complete call with valid JSON arguments.
// Exactly one completed chunk ends a successful stream.
type Chunk struct {
	Kind       ChunkKind   `json:"kind"`
	Text       string      `json:"text,omitempty"`
	ToolCall   *ToolCall   `json:"tool_call,omitempty"`
	Completion *Completion `json:"completion,omitempty"`
}

type Stream interface {
	Next() (Chunk, error) // io.EOF follows the completed chunk
	Close() error
}

type Provider interface {
	Stream(ctx context.Context, req Request) (Stream, error)
}
