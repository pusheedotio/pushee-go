package pushee

import (
	"context"
	"net/http"
)

// Event is a custom event reported from your server. Set exactly one of
// SubscriberID and ExternalID.
type Event struct {
	Name         string `json:"name"`
	SubscriberID string `json:"subscriber_id,omitempty"`
	ExternalID   string `json:"external_id,omitempty"`
	// Properties is flat: strings, numbers, booleans or nil.
	Properties map[string]any `json:"properties,omitempty"`
	Value      *float64       `json:"value,omitempty"`
	// Notification is the id of the notification the user opened the app from.
	Notification string         `json:"notification,omitempty"`
	Extra        map[string]any `json:"-"`
}

// MarshalJSON merges Extra.
func (e Event) MarshalJSON() ([]byte, error) {
	type alias Event
	return marshalWithExtra(alias(e), e.Extra)
}

// EventsResult is the answer of POST /events.
type EventsResult struct {
	Recorded int `json:"recorded"`
}

// EventsService handles /events.
type EventsService struct{ c *Client }

// Record stores 1 to 50 events, all or nothing.
func (s *EventsService) Record(ctx context.Context, events []Event, opts ...RequestOption) (*EventsResult, error) {
	if events == nil {
		events = []Event{}
	}
	body := struct {
		Events []Event `json:"events"`
	}{events}
	var out EventsResult
	if err := s.c.call(ctx, http.MethodPost, "/events", nil, body, &out, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	return &out, nil
}
