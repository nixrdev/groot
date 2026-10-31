package agent

import (
	"context"
	"encoding/json"
	"testing"

	"groot/internal/llm"
	"groot/internal/tools"
)

type modelFunc func(llm.Request) (llm.Response, error)

func (f modelFunc) Next(_ context.Context, req llm.Request) (llm.Response, error) { return f(req) }

type testTool struct{ calls int }

func (t *testTool) Spec() llm.ToolSpec {
	return llm.ToolSpec{Name: "edit", Parameters: json.RawMessage(`{"type":"object"}`)}
}
func (t *testTool) RequiresApproval() bool { return true }
func (t *testTool) Run(_ context.Context, _ json.RawMessage) (string, error) {
	t.calls++
	return "done", nil
}

func TestRunnerReturnsToolOutputToModel(t *testing.T) {
	tool := &testTool{}
	turn := 0
	runner := Runner{Tools: []tools.Tool{tool}, Approve: func(llm.ToolCall) bool { return true }}
	runner.Model = modelFunc(func(req llm.Request) (llm.Response, error) {
		turn++
		if turn == 1 {
			if req.Task != "change it" || len(req.Tools) != 1 {
				t.Fatalf("first request: %+v", req)
			}
			return llm.Response{ID: "resp-1", Calls: []llm.ToolCall{{ID: "call-1", Name: "edit", Arguments: json.RawMessage(`{}`)}}}, nil
		}
		if req.PreviousID != "resp-1" || len(req.Results) != 1 || req.Results[0] != (llm.ToolResult{CallID: "call-1", Output: "done"}) {
			t.Fatalf("continuation: %+v", req)
		}
		return llm.Response{ID: "resp-2", Text: "finished"}, nil
	})
	answer, err := runner.Run(context.Background(), "change it")
	if err != nil || answer != "finished" || tool.calls != 1 {
		t.Fatalf("answer=%q err=%v calls=%d", answer, err, tool.calls)
	}
}

func TestRunnerDeclinedCallIsReturnedAsResult(t *testing.T) {
	tool := &testTool{}
	turn := 0
	runner := Runner{Tools: []tools.Tool{tool}, Approve: func(llm.ToolCall) bool { return false }}
	runner.Model = modelFunc(func(req llm.Request) (llm.Response, error) {
		turn++
		if turn == 1 {
			return llm.Response{ID: "r", Calls: []llm.ToolCall{{ID: "c", Name: "edit"}}}, nil
		}
		if len(req.Results) != 1 || req.Results[0].Output != "error: user declined this tool call" {
			t.Fatalf("results: %+v", req.Results)
		}
		return llm.Response{Text: "understood"}, nil
	})
	if _, err := runner.Run(context.Background(), "change it"); err != nil {
		t.Fatal(err)
	}
	if tool.calls != 0 {
		t.Fatal("declined tool executed")
	}
}
