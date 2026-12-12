package pushee

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// InAppAudience says who sees an in-app message. JourneysOnly messages are
// shown only by a journey step.
type InAppAudience struct {
	JourneysOnly bool               `json:"journeys_only,omitempty"`
	SegmentID    *string            `json:"segment_id,omitempty"`
	Filters      *SegmentDefinition `json:"filters,omitempty"`
	Platforms    []string           `json:"platforms,omitempty"` // ios, android, web
}

// InAppTrigger is one condition of an in-app message: Type "session_start",
// "event" (with Name), "trigger" (with Key, Op eq/neq/gt/lt/exists and Value)
// or "session_time" (with Seconds).
type InAppTrigger struct {
	Type    string `json:"type"`
	Name    string `json:"name,omitempty"`
	Key     string `json:"key,omitempty"`
	Op      string `json:"op,omitempty"`
	Value   any    `json:"value,omitempty"`
	Seconds int    `json:"seconds,omitempty"`
}

// InAppFrequency says how often a device sees the message: Type "once",
// "every_session" or "interval" (with Hours), optionally capped by MaxTimes.
type InAppFrequency struct {
	Type     string `json:"type"`
	Hours    *int   `json:"hours,omitempty"`
	MaxTimes *int   `json:"max_times,omitempty"`
}

// InAppColors are the colors of an in-app message (CSS hex).
type InAppColors struct {
	Background       string `json:"background,omitempty"`
	Text             string `json:"text,omitempty"`
	ButtonBackground string `json:"button_background,omitempty"`
	ButtonText       string `json:"button_text,omitempty"`
	Overlay          string `json:"overlay,omitempty"`
}

// InAppAction is what a button does: Type "dismiss",
// "request_push_permission", "open_url" or "deep_link" (with URL), "set_tag"
// (with Key and Value) or "track_event" (with Name).
type InAppAction struct {
	Type  string `json:"type"`
	URL   string `json:"url,omitempty"`
	Key   string `json:"key,omitempty"`
	Value string `json:"value,omitempty"`
	Name  string `json:"name,omitempty"`
}

// InAppButton is a button of an in-app message.
type InAppButton struct {
	ID     string      `json:"id"`
	Label  string      `json:"label"`
	Style  string      `json:"style,omitempty"` // primary or secondary
	Action InAppAction `json:"action"`
}

// InAppContent is what an in-app message shows. Layout is "modal",
// "banner_top", "banner_bottom", "fullscreen" or "card".
type InAppContent struct {
	Layout              string         `json:"layout"`
	Title               string         `json:"title,omitempty"`
	Body                string         `json:"body,omitempty"`
	ImageURL            string         `json:"image_url,omitempty"`
	Colors              *InAppColors   `json:"colors,omitempty"`
	DarkColors          *InAppColors   `json:"dark_colors,omitempty"`
	Buttons             []InAppButton  `json:"buttons,omitempty"`
	CloseButton         *bool          `json:"close_button,omitempty"`
	DismissAfterSeconds *int           `json:"dismiss_after_seconds,omitempty"`
	Localized           map[string]any `json:"localized,omitempty"`
}

// InAppStats are the counts of an in-app message.
type InAppStats struct {
	Impressions int            `json:"impressions"`
	Clicks      int            `json:"clicks"`
	Dismissals  int            `json:"dismissals"`
	CTR         *float64       `json:"ctr"`
	Buttons     map[string]any `json:"buttons"`
}

// InAppMessage is an in-app message.
type InAppMessage struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Status    string         `json:"status"` // draft, active, paused or archived
	Priority  int            `json:"priority"`
	Audience  InAppAudience  `json:"audience"`
	Triggers  []InAppTrigger `json:"triggers"`
	Frequency InAppFrequency `json:"frequency"`
	StartsAt  *time.Time     `json:"starts_at"`
	EndsAt    *time.Time     `json:"ends_at"`
	Content   InAppContent   `json:"content"`
	Stats     InAppStats     `json:"stats"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`

	// Raw is the JSON object as received.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON keeps the raw JSON in Raw.
func (m *InAppMessage) UnmarshalJSON(b []byte) error {
	type alias InAppMessage
	var a alias
	raw, err := keepRaw(b, &a)
	if err != nil {
		return err
	}
	*m = InAppMessage(a)
	m.Raw = raw
	return nil
}

// InAppMessageParams is the body of POST /in-app-messages (Name, Triggers,
// Frequency and Content required) and PATCH /in-app-messages/{id} (only the
// fields set are sent).
type InAppMessageParams struct {
	Name      string          `json:"name,omitempty"`
	Status    string          `json:"status,omitempty"`
	Priority  *int            `json:"priority,omitempty"`
	Audience  *InAppAudience  `json:"audience,omitempty"`
	Triggers  []InAppTrigger  `json:"triggers,omitempty"`
	Frequency *InAppFrequency `json:"frequency,omitempty"`
	StartsAt  *time.Time      `json:"starts_at,omitempty"`
	EndsAt    *time.Time      `json:"ends_at,omitempty"`
	Content   *InAppContent   `json:"content,omitempty"`

	// Extra holds additional fields; a nil value is sent as null.
	Extra map[string]any `json:"-"`
}

// MarshalJSON merges Extra.
func (p InAppMessageParams) MarshalJSON() ([]byte, error) {
	type alias InAppMessageParams
	return marshalWithExtra(alias(p), p.Extra)
}

// InAppMessageListParams filters GET /in-app-messages.
type InAppMessageListParams struct {
	Limit  int    // 1 to 100
	Cursor string // next_cursor of the previous page
	Status string // draft, active, paused or archived
}

// InAppMessagesService handles /in-app-messages.
type InAppMessagesService struct{ c *Client }

// List returns one page of in-app messages.
func (s *InAppMessagesService) List(ctx context.Context, params *InAppMessageListParams, opts ...RequestOption) (*Page[InAppMessage], error) {
	p := nonNil(params)
	q := newQuery().int("limit", p.Limit).str("cursor", p.Cursor).str("status", p.Status)
	return callOne[Page[InAppMessage]](ctx, s.c, http.MethodGet, "/in-app-messages", q.v, nil, newRequestConfig(opts))
}

// Iter walks every in-app message matching params, page by page.
func (s *InAppMessagesService) Iter(ctx context.Context, params *InAppMessageListParams, opts ...RequestOption) *Iter[InAppMessage] {
	p := *nonNil(params)
	return newIter(ctx, p.Cursor, func(ctx context.Context, cursor string) (*Page[InAppMessage], error) {
		p.Cursor = cursor
		return s.List(ctx, &p, opts...)
	})
}

// ListAll fetches every in-app message matching params.
func (s *InAppMessagesService) ListAll(ctx context.Context, params *InAppMessageListParams, opts ...RequestOption) ([]InAppMessage, error) {
	return collect(s.Iter(ctx, params, opts...))
}

// Create creates an in-app message.
func (s *InAppMessagesService) Create(ctx context.Context, params *InAppMessageParams, opts ...RequestOption) (*InAppMessage, error) {
	return s.one(ctx, http.MethodPost, "/in-app-messages", nonNil(params), opts)
}

// Get returns one in-app message with its stats.
func (s *InAppMessagesService) Get(ctx context.Context, id string, opts ...RequestOption) (*InAppMessage, error) {
	return s.one(ctx, http.MethodGet, "/in-app-messages/"+escapePath(id), nil, opts)
}

// Update changes the fields params sets (PATCH).
func (s *InAppMessagesService) Update(ctx context.Context, id string, params *InAppMessageParams, opts ...RequestOption) (*InAppMessage, error) {
	return s.one(ctx, http.MethodPatch, "/in-app-messages/"+escapePath(id), nonNil(params), opts)
}

// Delete deletes an in-app message.
func (s *InAppMessagesService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	return s.c.call(ctx, http.MethodDelete, "/in-app-messages/"+escapePath(id), nil, nil, nil, newRequestConfig(opts))
}

func (s *InAppMessagesService) one(ctx context.Context, method, path string, body any, opts []RequestOption) (*InAppMessage, error) {
	return callOne[InAppMessage](ctx, s.c, method, path, nil, body, newRequestConfig(opts))
}
