package events

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

const SpecVersion = "1.0"

// Event represents a CloudEvents v1.0 compliant OENEXA domain event.
type Event struct {
	ID              string                 `json:"id"`
	Source          string                 `json:"source"`
	Type            string                 `json:"type"`
	SpecVersion     string                 `json:"specversion"`
	Time            time.Time              `json:"time"`
	DataContentType string                 `json:"datacontenttype"`
	Subject         string                 `json:"subject,omitempty"`
	TraceID         string                 `json:"trace_id,omitempty"`
	Data            map[string]interface{} `json:"data"`
}

// NewEvent constructs a validated CloudEvents v1.0 envelope.
func NewEvent(id, source, eventType, subject string, data map[string]interface{}) (*Event, error) {
	if id == "" || source == "" || eventType == "" {
		return nil, errors.New("event id, source, and type are mandatory")
	}
	if data == nil {
		data = map[string]interface{}{}
	}
	return &Event{
		ID:              id,
		Source:          source,
		Type:            eventType,
		SpecVersion:     SpecVersion,
		Time:            time.Now().UTC(),
		DataContentType: "application/json",
		Subject:         subject,
		Data:            data,
	}, nil
}

// Validate verifies structural compliance with the OENEXA event standard.
func (e *Event) Validate() error {
	if e == nil {
		return errors.New("event cannot be nil")
	}
	if e.ID == "" {
		return errors.New("missing event id")
	}
	if e.Source == "" {
		return errors.New("missing event source")
	}
	if e.Type == "" {
		return errors.New("missing event type")
	}
	if e.SpecVersion != SpecVersion {
		return fmt.Errorf("unsupported specversion: %s", e.SpecVersion)
	}
	return nil
}

// MarshalJSONBytes serializes the event deterministically after validation.
func (e *Event) MarshalJSONBytes() ([]byte, error) {
	if err := e.Validate(); err != nil {
		return nil, err
	}
	return json.Marshal(e)
}
