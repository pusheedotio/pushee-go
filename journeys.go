package pushee

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// Journey is an automated multi-step flow. Journeys are built in the
// dashboard; the API reads them and moves devices in and out.
type Journey struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description *string    `json:"description"`
	Status      string     `json:"status"`  // draft, active, paused or archived
	Trigger     *string    `json:"trigger"` // subscriber_created, segment_entered, tag_changed, external_id_set, custom_event or api
	Version     *int       `json:"version"`
	ActivatedAt *time.Time `json:"activated_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	// Definition is the live definition (trigger, entry, nodes, ...); only
	// Journeys.Get returns it.
	Definition json.RawMessage `json:"definition,omitempty"`

	// Raw is the JSON object as received.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON keeps the raw JSON in Raw.
func (j *Journey) UnmarshalJSON(b []byte) error {
	type alias Journey
	var a alias
	raw, err := keepRaw(b, &a)
	if err != nil {
		return err
	}
	*j = Journey(a)
	j.Raw = raw
	return nil
}

// AttributedRevenue is the revenue attributed in one currency.
type AttributedRevenue struct {
	Currency    string  `json:"currency"`
	Value       float64 `json:"value"`
	Conversions int     `json:"conversions"`
}

// JourneyEnrollmentStats counts the enrollments of a journey.
type JourneyEnrollmentStats struct {
	Total          int      `json:"total"`
	Active         int      `json:"active"`
	Completed      int      `json:"completed"`
	Exited         int      `json:"exited"`
	Converted      int      `json:"converted"`
	ConversionRate *float64 `json:"conversion_rate"`
}

// JourneyMessageStats counts the pushes a journey sent.
type JourneyMessageStats struct {
	Sent    int `json:"sent"`
	Failed  int `json:"failed"`
	Skipped int `json:"skipped"`
	Opened  int `json:"opened"`
	Clicked int `json:"clicked"`
}

// JourneyInAppStats counts the in-app messages a journey showed; Steps holds
// the counts per in-app step.
type JourneyInAppStats struct {
	Sent    int              `json:"sent"`
	Shown   int              `json:"shown"`
	Clicked int              `json:"clicked"`
	Steps   []map[string]any `json:"steps"`
}

// JourneyStats are the results of a journey.
type JourneyStats struct {
	ID          string                    `json:"id"`
	Enrollments JourneyEnrollmentStats    `json:"enrollments"`
	Messages    JourneyMessageStats       `json:"messages"`
	InApp       JourneyInAppStats         `json:"in_app"`
	Revenue     []AttributedRevenue       `json:"revenue"`
	Nodes       map[string]map[string]int `json:"nodes"` // counts per node id

	// Raw is the JSON object as received.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON keeps the raw JSON in Raw.
func (st *JourneyStats) UnmarshalJSON(b []byte) error {
	type alias JourneyStats
	var a alias
	raw, err := keepRaw(b, &a)
	if err != nil {
		return err
	}
	*st = JourneyStats(a)
	st.Raw = raw
	return nil
}

// JourneyTarget names the devices to enroll or exit: one device
// (SubscriberID) or every device of a user (ExternalID, at most 100). Set
// exactly one.
type JourneyTarget struct {
	SubscriberID string `json:"subscriber_id,omitempty"`
	ExternalID   string `json:"external_id,omitempty"`
}

// JourneyEnrollResult is the result for one device. When Enrolled is false,
// Reason says why (already_enrolled, not_reentrant, reentry_wait,
// subscriber_inactive or not_active).
type JourneyEnrollResult struct {
	SubscriberID string `json:"subscriber_id"`
	Enrolled     bool   `json:"enrolled"`
	EnrollmentID string `json:"enrollment_id,omitempty"`
	Reason       string `json:"reason,omitempty"`
}

// JourneyExitResult is the answer of POST /journeys/{id}/exit.
type JourneyExitResult struct {
	Exited int `json:"exited"`
}

// JourneyListParams filters GET /journeys.
type JourneyListParams struct {
	Limit  int    // 1 to 100
	Cursor string // next_cursor of the previous page
	Status string // draft, active, paused or archived
}

// JourneysService handles /journeys.
type JourneysService struct{ c *Client }

// List returns one page of journeys.
func (s *JourneysService) List(ctx context.Context, params *JourneyListParams, opts ...RequestOption) (*Page[Journey], error) {
	p := nonNil(params)
	q := newQuery().int("limit", p.Limit).str("cursor", p.Cursor).str("status", p.Status)
	return callOne[Page[Journey]](ctx, s.c, http.MethodGet, "/journeys", q.v, nil, newRequestConfig(opts))
}

// Iter walks every journey matching params, page by page.
func (s *JourneysService) Iter(ctx context.Context, params *JourneyListParams, opts ...RequestOption) *Iter[Journey] {
	p := *nonNil(params)
	return newIter(ctx, p.Cursor, func(ctx context.Context, cursor string) (*Page[Journey], error) {
		p.Cursor = cursor
		return s.List(ctx, &p, opts...)
	})
}

// ListAll fetches every journey matching params.
func (s *JourneysService) ListAll(ctx context.Context, params *JourneyListParams, opts ...RequestOption) ([]Journey, error) {
	return collect(s.Iter(ctx, params, opts...))
}

// Get returns one journey with its live Definition.
func (s *JourneysService) Get(ctx context.Context, id string, opts ...RequestOption) (*Journey, error) {
	return callOne[Journey](ctx, s.c, http.MethodGet, "/journeys/"+escapePath(id), nil, nil, newRequestConfig(opts))
}

// Stats returns the results of a journey.
func (s *JourneysService) Stats(ctx context.Context, id string, opts ...RequestOption) (*JourneyStats, error) {
	return callOne[JourneyStats](ctx, s.c, http.MethodGet, "/journeys/"+escapePath(id)+"/stats", nil, nil, newRequestConfig(opts))
}

// Enroll enrolls a device, or every device of a user, in an active journey.
func (s *JourneysService) Enroll(ctx context.Context, id string, target JourneyTarget, opts ...RequestOption) ([]JourneyEnrollResult, error) {
	out, err := callOne[struct {
		Data []JourneyEnrollResult `json:"data"`
	}](ctx, s.c, http.MethodPost, "/journeys/"+escapePath(id)+"/enroll", nil, target, newRequestConfig(opts))
	if err != nil {
		return nil, err
	}
	return out.Data, nil
}

// Exit ends the active enrollments of a device, or of every device of a user.
func (s *JourneysService) Exit(ctx context.Context, id string, target JourneyTarget, opts ...RequestOption) (*JourneyExitResult, error) {
	return callOne[JourneyExitResult](ctx, s.c, http.MethodPost, "/journeys/"+escapePath(id)+"/exit", nil, target, newRequestConfig(opts))
}
