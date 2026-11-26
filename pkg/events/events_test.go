package events

import (
	"encoding/json"
	"testing"
)

func TestNewEventAndValidation(t *testing.T) {
	ev, err := NewEvent("ev-1", "ox-engine", "com.ox.engine.started.v1", "kernel", map[string]interface{}{"version": "1.0.0"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := ev.Validate(); err != nil {
		t.Fatalf("expected valid event: %v", err)
	}
	raw, err := ev.MarshalJSONBytes()
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded Event
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.SpecVersion != SpecVersion {
		t.Fatalf("expected specversion %s, got %s", SpecVersion, decoded.SpecVersion)
	}

	if _, err := NewEvent("", "src", "type", "", nil); err == nil {
		t.Fatalf("expected error for empty id")
	}

	ev2, _ := NewEvent("ev-2", "ox-engine", "com.ox.test.v1", "", nil)
	ev2.SpecVersion = "0.9"
	if err := ev2.Validate(); err == nil {
		t.Fatalf("expected error for bad specversion")
	}
	var nilEv *Event
	if err := nilEv.Validate(); err == nil {
		t.Fatalf("expected error for nil event")
	}
	for _, mutate := range []func(*Event){
		func(e *Event) { e.ID = "" },
		func(e *Event) { e.Source = "" },
		func(e *Event) { e.Type = "" },
	} {
		bad, _ := NewEvent("id", "src", "type", "", nil)
		mutate(bad)
		if err := bad.Validate(); err == nil {
			t.Fatalf("expected validation error")
		}
		if _, err := bad.MarshalJSONBytes(); err == nil {
			t.Fatalf("expected marshal error on invalid event")
		}
	}
}
