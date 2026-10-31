package agent

import (
	"context"
	"errors"
	"fmt"

	"groot/internal/llm"
	"groot/internal/tools"
)

type ApproveFunc func(llm.ToolCall) bool
type EventFunc func(string)

type Runner struct {
	Model    llm.Provider
	Tools    []tools.Tool
	Approve  ApproveFunc
	Event    EventFunc
	MaxSteps int
}

var ErrStepLimit = errors.New("agent reached its step limit")

func (r Runner) Run(ctx context.Context, task string) (string, error) {
	if r.Model == nil || task == "" {
		return "", errors.New("model and task are required")
	}
	maxSteps := r.MaxSteps
	if maxSteps <= 0 {
		maxSteps = 12
	}
	byName := make(map[string]tools.Tool, len(r.Tools))
	specs := make([]llm.ToolSpec, 0, len(r.Tools))
	for _, tool := range r.Tools {
		spec := tool.Spec()
		if spec.Name == "" || byName[spec.Name] != nil {
			return "", fmt.Errorf("invalid or duplicate tool name %q", spec.Name)
		}
		byName[spec.Name] = tool
		specs = append(specs, spec)
	}

	req := llm.Request{Task: task, Tools: specs}
	for step := 0; step < maxSteps; step++ {
		response, err := r.Model.Next(ctx, req)
		if err != nil {
			return "", fmt.Errorf("model step %d: %w", step+1, err)
		}
		if len(response.Calls) == 0 {
			if response.Text == "" {
				return "", errors.New("model returned neither text nor tool calls")
			}
			return response.Text, nil
		}
		if response.ID == "" {
			return "", errors.New("model returned tool calls without a response ID")
		}
		if step == maxSteps-1 {
			return "", ErrStepLimit
		}
		req = llm.Request{PreviousID: response.ID, Tools: specs}
		for _, call := range response.Calls {
			if call.ID == "" {
				return "", errors.New("model returned a tool call without an ID")
			}
			tool := byName[call.Name]
			var result string
			switch {
			case tool == nil:
				result = "error: unknown tool " + call.Name
			case tool.RequiresApproval() && (r.Approve == nil || !r.Approve(call)):
				result = "error: user declined this tool call"
			default:
				result, err = tool.Run(ctx, call.Arguments)
				if err != nil {
					result = "error: " + err.Error()
				}
			}
			if r.Event != nil {
				r.Event(fmt.Sprintf("%s -> %s", call.Name, result))
			}
			req.Results = append(req.Results, llm.ToolResult{CallID: call.ID, Output: result})
		}
	}
	return "", ErrStepLimit
}
