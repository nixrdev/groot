package openai

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"groot/internal/llm"
)

func TestResponsesToolRoundTrip(t *testing.T) {
	requests := 0
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		requests++
		if r.URL.Path != "/responses" || r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("request: %s %s", r.URL.Path, r.Header.Get("Authorization"))
		}
		var body struct {
			Input      json.RawMessage `json:"input"`
			PreviousID string          `json:"previous_response_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		var response string
		if requests == 1 {
			if string(body.Input) != `"inspect"` || body.PreviousID != "" {
				t.Errorf("initial: %+v", body)
			}
			response = `{"id":"r1","status":"completed","output":[{"type":"function_call","call_id":"c1","name":"read_file","arguments":"{\"path\":\"main.go\"}"}]}`
		} else {
			if body.PreviousID != "r1" || string(body.Input) != `[{"call_id":"c1","output":"contents","type":"function_call_output"}]` {
				t.Errorf("follow-up: %+v", body)
			}
			response = `{"id":"r2","status":"completed","output":[{"type":"message","content":[{"type":"output_text","text":"done"}]}]}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(response)), Header: make(http.Header)}, nil
	})
	c := Client{APIKey: "test-key", Model: "test-model", BaseURL: "https://example.invalid", HTTP: &http.Client{Transport: transport}}
	spec := llm.ToolSpec{Name: "read_file", Parameters: json.RawMessage(`{"type":"object"}`)}
	first, err := c.Next(context.Background(), llm.Request{Task: "inspect", Tools: []llm.ToolSpec{spec}})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Calls) != 1 || string(first.Calls[0].Arguments) != `{"path":"main.go"}` {
		t.Fatalf("calls: %+v", first.Calls)
	}
	second, err := c.Next(context.Background(), llm.Request{PreviousID: first.ID, Results: []llm.ToolResult{{CallID: "c1", Output: "contents"}}, Tools: []llm.ToolSpec{spec}})
	if err != nil || second.Text != "done" || requests != 2 {
		t.Fatalf("response=%+v err=%v requests=%d", second, err, requests)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
