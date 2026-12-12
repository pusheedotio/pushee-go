package pushee

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// LiveActivityAlert is the alert shown with a Live Activity push.
type LiveActivityAlert struct {
	Title string `json:"title"`
	Body  string `json:"body,omitempty"`
	Sound string `json:"sound,omitempty"`
}

// LiveActivityStartParams is the body of POST /live-activities/{type}/start
// (push-to-start, iOS 17.2+). ActivityID is the id the started activity will
// have. The audience is exactly one of All, SubscriberIDs, ExternalIDs or
// SegmentID. StaleDate is a Unix time; Priority is 5 or 10.
type LiveActivityStartParams struct {
	ActivityID     string             `json:"activity_id"`
	Attributes     map[string]any     `json:"attributes,omitempty"`
	ContentState   map[string]any     `json:"content_state"`
	Alert          *LiveActivityAlert `json:"alert,omitempty"`
	StaleDate      *int64             `json:"stale_date,omitempty"`
	RelevanceScore *float64           `json:"relevance_score,omitempty"`
	Priority       int                `json:"priority,omitempty"`

	All           bool     `json:"all,omitempty"`
	SubscriberIDs []string `json:"subscriber_ids,omitempty"`
	ExternalIDs   []string `json:"external_ids,omitempty"`
	SegmentID     string   `json:"segment_id,omitempty"`

	Extra map[string]any `json:"-"`
}

// MarshalJSON merges Extra.
func (p LiveActivityStartParams) MarshalJSON() ([]byte, error) {
	type alias LiveActivityStartParams
	return marshalWithExtra(alias(p), p.Extra)
}

// LiveActivityUpdateParams is the body of POST /live-activities/{id}/update.
type LiveActivityUpdateParams struct {
	ContentState   map[string]any     `json:"content_state"`
	Alert          *LiveActivityAlert `json:"alert,omitempty"`
	StaleDate      *int64             `json:"stale_date,omitempty"`
	RelevanceScore *float64           `json:"relevance_score,omitempty"`
	Priority       int                `json:"priority,omitempty"`
	Extra          map[string]any     `json:"-"`
}

// MarshalJSON merges Extra.
func (p LiveActivityUpdateParams) MarshalJSON() ([]byte, error) {
	type alias LiveActivityUpdateParams
	return marshalWithExtra(alias(p), p.Extra)
}

// LiveActivityEndParams is the body of POST /live-activities/{id}/end.
// DismissalDate (Unix time) says when iOS removes the ended activity.
type LiveActivityEndParams struct {
	ContentState   map[string]any     `json:"content_state,omitempty"`
	Alert          *LiveActivityAlert `json:"alert,omitempty"`
	StaleDate      *int64             `json:"stale_date,omitempty"`
	DismissalDate  *int64             `json:"dismissal_date,omitempty"`
	RelevanceScore *float64           `json:"relevance_score,omitempty"`
	Priority       int                `json:"priority,omitempty"`
	Extra          map[string]any     `json:"-"`
}

// MarshalJSON merges Extra.
func (p LiveActivityEndParams) MarshalJSON() ([]byte, error) {
	type alias LiveActivityEndParams
	return marshalWithExtra(alias(p), p.Extra)
}

// LiveActivityUpdate is one Live Activity push (start, update or end) and its
// delivery results.
type LiveActivityUpdate struct {
	ID             string         `json:"id"`
	ActivityID     string         `json:"activity_id"`
	ActivityType   *string        `json:"activity_type"`
	Event          string         `json:"event"`  // start, update or end
	Status         string         `json:"status"` // queued, sending, sent or failed
	Priority       int            `json:"priority"`
	RecipientCount int            `json:"recipient_count"`
	SentCount      int            `json:"sent_count"`
	FailedCount    int            `json:"failed_count"`
	Errors         map[string]int `json:"errors"`
	ErrorCode      *string        `json:"error_code"`
	CreatedAt      time.Time      `json:"created_at"`
	StartedAt      *time.Time     `json:"started_at"`
	FinishedAt     *time.Time     `json:"finished_at"`

	// Raw is the JSON object as received.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON keeps the raw JSON in Raw.
func (u *LiveActivityUpdate) UnmarshalJSON(b []byte) error {
	type alias LiveActivityUpdate
	var a alias
	raw, err := keepRaw(b, &a)
	if err != nil {
		return err
	}
	*u = LiveActivityUpdate(a)
	u.Raw = raw
	return nil
}

// LiveActivity is the state of a Live Activity with its recent pushes.
type LiveActivity struct {
	ActivityID   string               `json:"activity_id"`
	ActivityType *string              `json:"activity_type"`
	LastEvent    *string              `json:"last_event"`
	LastEventAt  *time.Time           `json:"last_event_at"`
	TokenCount   int                  `json:"token_count"`
	Updates      []LiveActivityUpdate `json:"updates"`

	// Raw is the JSON object as received.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON keeps the raw JSON in Raw.
func (l *LiveActivity) UnmarshalJSON(b []byte) error {
	type alias LiveActivity
	var a alias
	raw, err := keepRaw(b, &a)
	if err != nil {
		return err
	}
	*l = LiveActivity(a)
	l.Raw = raw
	return nil
}

// LiveActivitiesService handles iOS Live Activities. Start, Update and End
// generate an Idempotency-Key when none is given, so retries never push
// twice.
type LiveActivitiesService struct{ c *Client }

// Get returns a Live Activity with its recent pushes.
func (s *LiveActivitiesService) Get(ctx context.Context, activityID string, opts ...RequestOption) (*LiveActivity, error) {
	return callData[LiveActivity](ctx, s.c, http.MethodGet, "/live-activities/"+escapePath(activityID), nil, nil, newRequestConfig(opts))
}

// GetUpdate returns one push and its delivery results.
func (s *LiveActivitiesService) GetUpdate(ctx context.Context, updateID string, opts ...RequestOption) (*LiveActivityUpdate, error) {
	return callData[LiveActivityUpdate](ctx, s.c, http.MethodGet, "/live-activity-updates/"+escapePath(updateID), nil, nil, newRequestConfig(opts))
}

// Start starts an activity of activityType (the Swift name of your
// ActivityAttributes type) on every device of the audience that registered a
// push-to-start token for it.
func (s *LiveActivitiesService) Start(ctx context.Context, activityType string, params *LiveActivityStartParams, opts ...RequestOption) (*LiveActivityUpdate, error) {
	return callData[LiveActivityUpdate](ctx, s.c, http.MethodPost, "/live-activities/"+escapePath(activityType)+"/start", nil, nonNil(params), withIdempotencyKey(opts))
}

// Update pushes new content to a running activity.
func (s *LiveActivitiesService) Update(ctx context.Context, activityID string, params *LiveActivityUpdateParams, opts ...RequestOption) (*LiveActivityUpdate, error) {
	return callData[LiveActivityUpdate](ctx, s.c, http.MethodPost, "/live-activities/"+escapePath(activityID)+"/update", nil, nonNil(params), withIdempotencyKey(opts))
}

// End ends an activity; params may be nil.
func (s *LiveActivitiesService) End(ctx context.Context, activityID string, params *LiveActivityEndParams, opts ...RequestOption) (*LiveActivityUpdate, error) {
	return callData[LiveActivityUpdate](ctx, s.c, http.MethodPost, "/live-activities/"+escapePath(activityID)+"/end", nil, nonNil(params), withIdempotencyKey(opts))
}
