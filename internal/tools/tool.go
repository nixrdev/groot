package tools

import (
	"context"
	"encoding/json"

	"groot/internal/llm"
)

// Tool is executable local capability exposed to a model through its Spec.
type Tool interface {
	Spec() llm.ToolSpec
	Run(context.Context, json.RawMessage) (string, error)
	RequiresApproval() bool
}
