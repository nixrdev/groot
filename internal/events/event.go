// Package events defines the versioned protocol shared by the runtime, store,
// headless printer and terminal UI.
package events

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

const Version = 1

type Type string

const (
	SessionStarted         Type = "SessionStarted"
	SessionResumed         Type = "SessionResumed"
	ResumeRevalidated      Type = "ResumeRevalidated"
	ModelSwitched          Type = "ModelSwitched"
	TurnStarted            Type = "TurnStarted"
	TurnCompleted          Type = "TurnCompleted"
	TurnFailed             Type = "TurnFailed"
	TurnInterrupted        Type = "TurnInterrupted"
	ModelResponseCompleted Type = "ModelResponseCompleted"
	ModelRetry             Type = "ModelRetry"
	ModelError             Type = "ModelError"
	ToolRequested          Type = "ToolRequested"
	PermissionRequired     Type = "PermissionRequired"
	PermissionResolved     Type = "PermissionResolved"
	ToolStarted            Type = "ToolStarted"
	ToolFinished           Type = "ToolFinished"
	FilesChanged           Type = "FilesChanged"
	FilesReverted          Type = "FilesReverted"
	Nudge                  Type = "Nudge"
	ContextElided          Type = "ContextElided"
	ModelRequestStarted    Type = "ModelRequestStarted"
	ModelTextDelta         Type = "ModelTextDelta"
	ToolOutputDelta        Type = "ToolOutputDelta"
)

var durable = map[Type]bool{
	SessionStarted: true, SessionResumed: true, ResumeRevalidated: true, ModelSwitched: true,
	TurnStarted: true, TurnCompleted: true, TurnFailed: true, TurnInterrupted: true,
	ModelResponseCompleted: true, ModelRetry: true, ModelError: true,
	ToolRequested: true, PermissionRequired: true, PermissionResolved: true,
	ToolStarted: true, ToolFinished: true, FilesChanged: true, FilesReverted: true,
	Nudge: true, ContextElided: true,
	ModelRequestStarted: false, ModelTextDelta: false, ToolOutputDelta: false,
}

type Event struct {
	V         int             `json:"v"`
	Seq       uint64          `json:"seq"`
	Time      time.Time       `json:"time"`
	SessionID string          `json:"session"`
	TurnID    string          `json:"turn,omitempty"`
	Step      int             `json:"step,omitempty"`
	CallID    string          `json:"call,omitempty"`
	Type      Type            `json:"type"`
	Payload   json.RawMessage `json:"payload"`
}

func (e Event) Durable() bool { return durable[e.Type] }

func (e Event) Validate() error {
	if e.V != Version {
		return fmt.Errorf("unsupported event version %d", e.V)
	}
	if _, known := durable[e.Type]; !known {
		return fmt.Errorf("unknown event type %q", e.Type)
	}
	if e.SessionID == "" || e.Time.IsZero() {
		return errors.New("event requires session and time")
	}
	if e.Durable() && e.Seq == 0 {
		return errors.New("durable event requires a sequence number")
	}
	if !e.Durable() && e.Seq != 0 {
		return errors.New("ephemeral event must not have a sequence number")
	}
	if e.Step < 0 {
		return errors.New("event step cannot be negative")
	}
	if len(e.Payload) == 0 || !json.Valid(e.Payload) {
		return errors.New("event requires a valid JSON payload")
	}
	return nil
}
