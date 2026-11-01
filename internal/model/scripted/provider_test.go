package scripted

import (
	"context"
	"errors"
	"io"
	"testing"

	"groot/internal/model"
)

func TestProviderChecksRequestAndReplaysChunks(t *testing.T) {
	p := New(Step{
		Check: func(req model.Request) error {
			if req.Model != "fixture" || len(req.Messages) != 1 || req.Messages[0].Role != model.RoleUser {
				return errors.New("unexpected request")
			}
			return nil
		},
		Chunks: []model.Chunk{
			{Kind: model.ChunkTextDelta, Text: "hello"},
			{Kind: model.ChunkCompleted, Completion: &model.Completion{StopReason: "stop"}},
		},
	})
	stream, err := p.Stream(context.Background(), model.Request{Model: "fixture", Messages: []model.Message{{Role: model.RoleUser, Text: "hi"}}})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	if chunk, err := stream.Next(); err != nil || chunk.Text != "hello" {
		t.Fatalf("first: %+v, %v", chunk, err)
	}
	if chunk, err := stream.Next(); err != nil || chunk.Kind != model.ChunkCompleted {
		t.Fatalf("second: %+v, %v", chunk, err)
	}
	if _, err := stream.Next(); err != io.EOF {
		t.Fatalf("end: %v", err)
	}
	if p.Remaining() != 0 {
		t.Fatal("scripted step was not consumed")
	}
}

func TestProviderRejectsUnexpectedRequest(t *testing.T) {
	p := New()
	if _, err := p.Stream(context.Background(), model.Request{}); err == nil {
		t.Fatal("accepted unexpected request")
	}
}
