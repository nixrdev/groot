package events

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestEventRoundTrip(t *testing.T) {
	want := Event{
		V: Version, Seq: 7, Time: time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC),
		SessionID: "session-1", TurnID: "turn-2", Step: 3, CallID: "call-4",
		Type: ToolFinished, Payload: json.RawMessage(`{"status":"ok","model_text":"done"}`),
	}
	if err := want.Validate(); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var got Event
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if err := got.Validate(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v; want %+v", got, want)
	}
}

func TestEphemeralCannotBeStoredAsDurable(t *testing.T) {
	e := Event{V: Version, Seq: 1, Time: time.Now(), SessionID: "s", Type: ModelTextDelta, Payload: json.RawMessage(`{"text":"x"}`)}
	if err := e.Validate(); err == nil {
		t.Fatal("accepted sequenced ephemeral event")
	}
	e.Seq = 0
	if err := e.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestUnknownTypeRejected(t *testing.T) {
	e := Event{V: Version, Seq: 1, Time: time.Now(), SessionID: "s", Type: "Anything", Payload: json.RawMessage(`{}`)}
	if err := e.Validate(); err == nil {
		t.Fatal("accepted unknown type")
	}
}
