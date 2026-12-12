package pushee

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// RecurrenceSchedule says when a recurring notification goes out: Frequency
// "daily", "weekly" (with Weekdays "mon" ... "sun") or "monthly" (with
// DayOfMonth), at Time "HH:MM" in Timezone, or in each subscriber's own
// timezone with LocalTime. StartDate and EndDate are "YYYY-MM-DD".
type RecurrenceSchedule struct {
	Frequency  string   `json:"frequency"`
	Time       string   `json:"time"`
	Weekdays   []string `json:"weekdays,omitempty"`
	DayOfMonth *int     `json:"day_of_month,omitempty"`
	Timezone   *string  `json:"timezone,omitempty"`
	LocalTime  bool     `json:"local_time,omitempty"`
	StartDate  *string  `json:"start_date,omitempty"`
	EndDate    *string  `json:"end_date,omitempty"`
	MaxRuns    *int     `json:"max_runs,omitempty"`
}

// RecurrenceTargeting describes the audience of a recurrence.
type RecurrenceTargeting struct {
	Type      string             `json:"type"` // all, segment, filters, external_ids or subscriber_ids
	SegmentID *string            `json:"segment_id,omitempty"`
	Filters   *SegmentDefinition `json:"filters,omitempty"`
	Count     *int               `json:"count,omitempty"`
}

// Recurrence is a recurring notification.
type Recurrence struct {
	ID                   string                      `json:"id"`
	Name                 string                      `json:"name"`
	Status               string                      `json:"status"` // active, paused or ended
	TemplateID           *string                     `json:"template_id"`
	Title                *string                     `json:"title"`
	Body                 *string                     `json:"body"`
	ImageURL             *string                     `json:"image_url"`
	Data                 map[string]any              `json:"data"`
	Actions              []Action                    `json:"actions"`
	CollapseID           *string                     `json:"collapse_id"`
	ThreadID             *string                     `json:"thread_id"`
	IOSInterruptionLevel *string                     `json:"ios_interruption_level"`
	AndroidChannelID     *string                     `json:"android_channel_id"`
	Localized            map[string]LocalizedContent `json:"localized"`
	Targeting            RecurrenceTargeting         `json:"targeting"`
	Schedule             RecurrenceSchedule          `json:"schedule"`
	RunCount             int                         `json:"run_count"`
	NextRunAt            *time.Time                  `json:"next_run_at"`
	LastRunAt            *time.Time                  `json:"last_run_at"`
	LastNotificationID   *string                     `json:"last_notification_id"`
	LastError            *string                     `json:"last_error"`
	LastErrorMessage     *string                     `json:"last_error_message"`
	CreatedAt            time.Time                   `json:"created_at"`
	UpdatedAt            time.Time                   `json:"updated_at"`

	// Raw is the JSON object as received.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON keeps the raw JSON in Raw.
func (r *Recurrence) UnmarshalJSON(b []byte) error {
	type alias Recurrence
	var a alias
	raw, err := keepRaw(b, &a)
	if err != nil {
		return err
	}
	*r = Recurrence(a)
	r.Raw = raw
	return nil
}

// RecurrenceParams is the body of POST /recurrences and PATCH
// /recurrences/{id}. Content is TemplateID or Title (and Body, ...); the
// audience is exactly one of All, SubscriberIDs, ExternalIDs, SegmentID or
// Filters. On update only the fields set are sent; send null through Extra to
// clear a field.
type RecurrenceParams struct {
	Name       string                      `json:"name,omitempty"`
	TemplateID string                      `json:"template_id,omitempty"`
	Title      string                      `json:"title,omitempty"`
	Body       string                      `json:"body,omitempty"`
	Data       map[string]any              `json:"data,omitempty"`
	Localized  map[string]LocalizedContent `json:"localized,omitempty"`

	All           bool               `json:"all,omitempty"`
	SubscriberIDs []string           `json:"subscriber_ids,omitempty"`
	ExternalIDs   []string           `json:"external_ids,omitempty"`
	SegmentID     string             `json:"segment_id,omitempty"`
	Filters       *SegmentDefinition `json:"filters,omitempty"`

	Schedule *RecurrenceSchedule `json:"schedule,omitempty"`

	// Extra holds additional fields; a nil value is sent as null.
	Extra map[string]any `json:"-"`
}

// MarshalJSON merges Extra.
func (p RecurrenceParams) MarshalJSON() ([]byte, error) {
	type alias RecurrenceParams
	return marshalWithExtra(alias(p), p.Extra)
}

// RecurrencesService handles /recurrences (recurring notifications).
type RecurrencesService struct{ c *Client }

// List returns every recurrence of the project.
func (s *RecurrencesService) List(ctx context.Context, opts ...RequestOption) ([]Recurrence, error) {
	out, err := callOne[struct {
		Data []Recurrence `json:"data"`
	}](ctx, s.c, http.MethodGet, "/recurrences", nil, nil, newRequestConfig(opts))
	if err != nil {
		return nil, err
	}
	return out.Data, nil
}

// Create creates a recurrence; it starts active.
func (s *RecurrencesService) Create(ctx context.Context, params *RecurrenceParams, opts ...RequestOption) (*Recurrence, error) {
	return s.one(ctx, http.MethodPost, "/recurrences", nonNil(params), opts)
}

// Get returns one recurrence.
func (s *RecurrencesService) Get(ctx context.Context, id string, opts ...RequestOption) (*Recurrence, error) {
	return s.one(ctx, http.MethodGet, "/recurrences/"+escapePath(id), nil, opts)
}

// Update changes the fields params sets (PATCH).
func (s *RecurrencesService) Update(ctx context.Context, id string, params *RecurrenceParams, opts ...RequestOption) (*Recurrence, error) {
	return s.one(ctx, http.MethodPatch, "/recurrences/"+escapePath(id), nonNil(params), opts)
}

// Delete deletes a recurrence. Notifications it already sent stay.
func (s *RecurrencesService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	return s.c.call(ctx, http.MethodDelete, "/recurrences/"+escapePath(id), nil, nil, nil, newRequestConfig(opts))
}

// Pause stops a recurrence until Resume.
func (s *RecurrencesService) Pause(ctx context.Context, id string, opts ...RequestOption) (*Recurrence, error) {
	return s.one(ctx, http.MethodPost, "/recurrences/"+escapePath(id)+"/pause", nil, opts)
}

// Resume restarts a paused recurrence from its next run.
func (s *RecurrencesService) Resume(ctx context.Context, id string, opts ...RequestOption) (*Recurrence, error) {
	return s.one(ctx, http.MethodPost, "/recurrences/"+escapePath(id)+"/resume", nil, opts)
}

func (s *RecurrencesService) one(ctx context.Context, method, path string, body any, opts []RequestOption) (*Recurrence, error) {
	return callOne[Recurrence](ctx, s.c, method, path, nil, body, newRequestConfig(opts))
}
