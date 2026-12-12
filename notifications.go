package pushee

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// Action is a notification action button.
type Action struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// LocalizedContent is one language variant of title and body.
type LocalizedContent struct {
	Title string `json:"title,omitempty"`
	Body  string `json:"body,omitempty"`
}

// Schedule says when a notification is sent: Mode "now", "at" (with At, an
// ISO 8601 instant with offset) or "local" (with Time "HH:MM" and optional Date
// "YYYY-MM-DD"). In responses the unused fields are empty.
type Schedule struct {
	Mode string `json:"mode"`
	At   string `json:"at,omitempty"`
	Time string `json:"time,omitempty"`
	Date string `json:"date,omitempty"`
}

// ScheduleAt sends once at t.
func ScheduleAt(t time.Time) *Schedule {
	return &Schedule{Mode: "at", At: t.UTC().Format(time.RFC3339)}
}

// ScheduleLocal sends at hhmm ("09:30") in each subscriber's timezone; date
// ("YYYY-MM-DD") is optional.
func ScheduleLocal(hhmm, date string) *Schedule {
	return &Schedule{Mode: "local", Time: hhmm, Date: date}
}

// SegmentRule is one rule of a segment definition or of filters.
type SegmentRule struct {
	Field string `json:"field"`
	Op    string `json:"op"`
	Value any    `json:"value,omitempty"`
}

// SegmentDefinition is {"match": "all"|"any", "rules": [...]}.
type SegmentDefinition struct {
	Match string        `json:"match,omitempty"`
	Rules []SegmentRule `json:"rules"`
}

// NotificationVariant is one version of an A/B test. Fields left out are the
// notification's. An empty variant ({}) is the notification as it is.
type NotificationVariant struct {
	Title     string                      `json:"title,omitempty"`
	Body      string                      `json:"body,omitempty"`
	ImageURL  string                      `json:"image_url,omitempty"`
	Data      map[string]any              `json:"data,omitempty"`
	Actions   []Action                    `json:"actions,omitempty"`
	Localized map[string]LocalizedContent `json:"localized,omitempty"`
	Weight    int                         `json:"weight,omitempty"`
	// Extra holds fields this struct does not know; they are merged into the JSON.
	Extra map[string]any `json:"-"`
}

// MarshalJSON merges Extra.
func (v NotificationVariant) MarshalJSON() ([]byte, error) {
	type alias NotificationVariant
	return marshalWithExtra(alias(v), v.Extra)
}

// ABTestParams configures an A/B test: Mode "split" or "winner"; Metric
// "opened" or "clicked"; TestPercent and WaitMinutes for "winner".
type ABTestParams struct {
	Mode        string `json:"mode"`
	Metric      string `json:"metric,omitempty"`
	TestPercent int    `json:"test_percent,omitempty"`
	WaitMinutes int    `json:"wait_minutes,omitempty"`
}

// NotificationParams is the body of POST /notifications. Send exactly one
// targeting field: All, SubscriberIDs, ExternalIDs, SegmentID or Filters.
type NotificationParams struct {
	Title                string                      `json:"title,omitempty"`
	Body                 string                      `json:"body,omitempty"`
	Localized            map[string]LocalizedContent `json:"localized,omitempty"`
	TemplateID           string                      `json:"template_id,omitempty"`
	ImageURL             string                      `json:"image_url,omitempty"`
	Data                 map[string]any              `json:"data,omitempty"`
	Actions              []Action                    `json:"actions,omitempty"`
	CollapseID           string                      `json:"collapse_id,omitempty"`
	ThreadID             string                      `json:"thread_id,omitempty"`
	IOSInterruptionLevel string                      `json:"ios_interruption_level,omitempty"`
	AndroidChannelID     string                      `json:"android_channel_id,omitempty"`

	All           bool               `json:"all,omitempty"`
	SubscriberIDs []string           `json:"subscriber_ids,omitempty"`
	ExternalIDs   []string           `json:"external_ids,omitempty"`
	SegmentID     string             `json:"segment_id,omitempty"`
	Filters       *SegmentDefinition `json:"filters,omitempty"`

	Schedule           *Schedule `json:"schedule,omitempty"`
	ThrottlePerMinute  *int      `json:"throttle_per_minute,omitempty"`
	IgnoreFrequencyCap bool      `json:"ignore_frequency_cap,omitempty"`

	Variants []NotificationVariant `json:"variants,omitempty"`
	ABTest   *ABTestParams         `json:"ab_test,omitempty"`

	// Extra holds fields this struct does not know (forward compatibility).
	// They are merged into the JSON body and win over the typed fields; a nil
	// value is sent as null.
	Extra map[string]any `json:"-"`
}

// MarshalJSON merges Extra.
func (p NotificationParams) MarshalJSON() ([]byte, error) {
	type alias NotificationParams
	return marshalWithExtra(alias(p), p.Extra)
}

// Targeting describes the audience of a notification.
type Targeting struct {
	Type  string  `json:"type"`
	Name  *string `json:"name,omitempty"`
	Count *int    `json:"count,omitempty"`
}

// ABTestVariantResult holds the results of one A/B test variant.
type ABTestVariantResult struct {
	Key           string    `json:"key"`
	Weight        int       `json:"weight"`
	Title         *string   `json:"title"`
	Body          *string   `json:"body"`
	SentCount     int       `json:"sent_count"`
	FailedCount   int       `json:"failed_count"`
	ReceivedCount int       `json:"received_count"`
	OpenedCount   int       `json:"opened_count"`
	ClickedCount  int       `json:"clicked_count"`
	OpenRate      *float64  `json:"open_rate"`
	ClickRate     *float64  `json:"click_rate"`
	OpenRateCI    []float64 `json:"open_rate_ci"`
	ClickRateCI   []float64 `json:"click_rate_ci"`
	PValue        *float64  `json:"p_value"`
}

// ABTestResult is the "ab_test" object of a notification.
type ABTestResult struct {
	Mode                    string                `json:"mode"`
	Metric                  string                `json:"metric"`
	TestPercent             *int                  `json:"test_percent"`
	WaitMinutes             *int                  `json:"wait_minutes"`
	State                   string                `json:"state"`
	DecideAt                *time.Time            `json:"decide_at"`
	Leader                  *string               `json:"leader"`
	ClearWinner             bool                  `json:"clear_winner"`
	Winner                  *string               `json:"winner"`
	DecidedBy               *string               `json:"decided_by"`
	DecidedAt               *time.Time            `json:"decided_at"`
	RemainderNotificationID *string               `json:"remainder_notification_id"`
	Variants                []ABTestVariantResult `json:"variants"`
}

// Notification is a notification and its progress.
type Notification struct {
	ID                 string        `json:"id"`
	Status             string        `json:"status"`
	Schedule           Schedule      `json:"schedule"`
	RecipientCount     *int          `json:"recipient_count"`
	SentCount          int           `json:"sent_count"`
	FailedCount        int           `json:"failed_count"`
	ReceivedCount      int           `json:"received_count"`
	OpenedCount        int           `json:"opened_count"`
	ClickedCount       int           `json:"clicked_count"`
	ErrorCode          *string       `json:"error_code"`
	CreatedAt          time.Time     `json:"created_at"`
	StartedAt          *time.Time    `json:"started_at"`
	FinishedAt         *time.Time    `json:"finished_at"`
	CancelledAt        *time.Time    `json:"cancelled_at"`
	Targeting          Targeting     `json:"targeting"`
	Title              string        `json:"title"`
	Body               *string       `json:"body"`
	ABTest             *ABTestResult `json:"ab_test,omitempty"`
	ABRemainderOf      *string       `json:"ab_remainder_of,omitempty"`
	ThrottlePerMinute  *int          `json:"throttle_per_minute,omitempty"`
	IgnoreFrequencyCap bool          `json:"ignore_frequency_cap,omitempty"`

	// Raw is the JSON object as received, including fields this struct does not know.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON keeps the raw JSON in Raw.
func (n *Notification) UnmarshalJSON(b []byte) error {
	type alias Notification
	var a alias
	if err := json.Unmarshal(b, &a); err != nil {
		return err
	}
	*n = Notification(a)
	n.Raw = append(json.RawMessage(nil), b...)
	return nil
}

// NotificationListParams filters GET /notifications.
type NotificationListParams struct {
	Limit  int    // 1 to 100, default 25
	Cursor string // next_cursor of the previous page
	Status string // queued, scheduled, sending, sent, failed or cancelled
}

// NotificationsService handles /notifications.
type NotificationsService struct{ c *Client }

// Create queues a notification. Without WithIdempotencyKey a random key is
// generated, so automatic retries never send twice. Pass CaptureResponse to
// see whether the answer was a replay.
func (s *NotificationsService) Create(ctx context.Context, params *NotificationParams, opts ...RequestOption) (*Notification, error) {
	rc := newRequestConfig(opts)
	if rc.idempotencyKey == "" {
		rc.idempotencyKey = newIdempotencyKey()
	}
	if params == nil {
		params = &NotificationParams{}
	}
	var out Notification
	if err := s.c.call(ctx, http.MethodPost, "/notifications", nil, params, &out, rc); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns one page of notifications, newest first.
func (s *NotificationsService) List(ctx context.Context, params *NotificationListParams, opts ...RequestOption) (*Page[Notification], error) {
	if params == nil {
		params = &NotificationListParams{}
	}
	q := newQuery().int("limit", params.Limit).str("cursor", params.Cursor).str("status", params.Status)
	var out Page[Notification]
	if err := s.c.call(ctx, http.MethodGet, "/notifications", q.v, nil, &out, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	return &out, nil
}

// Iter walks every notification matching params, page by page.
func (s *NotificationsService) Iter(ctx context.Context, params *NotificationListParams, opts ...RequestOption) *Iter[Notification] {
	p := NotificationListParams{}
	if params != nil {
		p = *params
	}
	return newIter(ctx, p.Cursor, func(ctx context.Context, cursor string) (*Page[Notification], error) {
		p.Cursor = cursor
		return s.List(ctx, &p, opts...)
	})
}

// ListAll fetches every notification matching params.
func (s *NotificationsService) ListAll(ctx context.Context, params *NotificationListParams, opts ...RequestOption) ([]Notification, error) {
	return collect(s.Iter(ctx, params, opts...))
}

// Get returns one notification.
func (s *NotificationsService) Get(ctx context.Context, id string, opts ...RequestOption) (*Notification, error) {
	var out Notification
	if err := s.c.call(ctx, http.MethodGet, "/notifications/"+escapePath(id), nil, nil, &out, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	return &out, nil
}

// Cancel cancels a notification that has not finished (409 otherwise).
func (s *NotificationsService) Cancel(ctx context.Context, id string, opts ...RequestOption) (*Notification, error) {
	var out Notification
	if err := s.c.call(ctx, http.MethodPost, "/notifications/"+escapePath(id)+"/cancel", nil, nil, &out, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	return &out, nil
}

// PickWinner picks the winner of a "winner" A/B test now and sends it to the
// rest of the audience. An empty variant sends the current leader.
func (s *NotificationsService) PickWinner(ctx context.Context, id, variant string, opts ...RequestOption) (*Notification, error) {
	body := map[string]any{}
	if variant != "" {
		body["variant"] = variant
	}
	var out Notification
	if err := s.c.call(ctx, http.MethodPost, "/notifications/"+escapePath(id)+"/ab-test/winner", nil, body, &out, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	return &out, nil
}

// RetryFailedResult is the answer of POST /notifications/{id}/retry-failed.
type RetryFailedResult struct {
	// Retried is the number of failed deliveries queued again.
	Retried int `json:"retried"`
	// NotRetryable is the number of failed deliveries that cannot be retried
	// (for example an invalid token).
	NotRetryable int          `json:"not_retryable"`
	Notification Notification `json:"notification"`
}

// RetryFailed sends the failed deliveries of a finished notification again.
func (s *NotificationsService) RetryFailed(ctx context.Context, id string, opts ...RequestOption) (*RetryFailedResult, error) {
	return callOne[RetryFailedResult](ctx, s.c, http.MethodPost, "/notifications/"+escapePath(id)+"/retry-failed", nil, nil, newRequestConfig(opts))
}
