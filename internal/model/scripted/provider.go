// Package scripted supplies deterministic model turns for runtime tests.
package scripted

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"

	"groot/internal/model"
)

type Step struct {
	Check  func(model.Request) error
	Chunks []model.Chunk
	Err    error // returned before a stream is created
}

type Provider struct {
	mu    sync.Mutex
	steps []Step
	next  int
}

func New(steps ...Step) *Provider { return &Provider{steps: steps} }

func (p *Provider) Stream(ctx context.Context, req model.Request) (model.Stream, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if p.next >= len(p.steps) {
		return nil, fmt.Errorf("scripted provider: unexpected request %d", p.next+1)
	}
	step := p.steps[p.next]
	p.next++
	if step.Check != nil {
		if err := step.Check(req); err != nil {
			return nil, fmt.Errorf("scripted provider step %d: %w", p.next, err)
		}
	}
	if step.Err != nil {
		return nil, step.Err
	}
	return &stream{ctx: ctx, chunks: step.Chunks}, nil
}

func (p *Provider) Remaining() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.steps) - p.next
}

type stream struct {
	ctx       context.Context
	chunks    []model.Chunk
	next      int
	completed bool
	closed    bool
}

func (s *stream) Next() (model.Chunk, error) {
	if s.closed {
		return model.Chunk{}, errors.New("scripted stream is closed")
	}
	if err := s.ctx.Err(); err != nil {
		return model.Chunk{}, err
	}
	if s.next == len(s.chunks) {
		if !s.completed {
			return model.Chunk{}, errors.New("scripted stream ended without completed chunk")
		}
		return model.Chunk{}, io.EOF
	}
	chunk := s.chunks[s.next]
	s.next++
	if s.completed {
		return model.Chunk{}, errors.New("scripted stream contains data after completed chunk")
	}
	if chunk.Kind == model.ChunkCompleted {
		s.completed = true
	}
	return chunk, nil
}

func (s *stream) Close() error { s.closed = true; return nil }
