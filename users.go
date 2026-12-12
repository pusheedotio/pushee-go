package pushee

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// User is everything the project holds under one external id.
type User struct {
	ExternalID       string            `json:"external_id"`
	IdentityVerified bool              `json:"identity_verified"`
	Aliases          map[string]string `json:"aliases"`
	SubscriberCount  int               `json:"subscriber_count"`
	// Subscribers holds the newest 100 devices.
	Subscribers []Subscriber `json:"subscribers"`
}

// UserAliases is the answer of PUT /users/{external_id}/aliases.
type UserAliases struct {
	ExternalID string            `json:"external_id"`
	Aliases    map[string]string `json:"aliases"`
}

// ExportDelivery is a delivery record in a user export.
type ExportDelivery struct {
	NotificationID string     `json:"notification_id"`
	SubscriberID   *string    `json:"subscriber_id"`
	Title          *string    `json:"title"`
	Status         string     `json:"status"`
	ErrorCode      *string    `json:"error_code"`
	SentAt         *time.Time `json:"sent_at"`
	ReceivedAt     *time.Time `json:"received_at"`
	OpenedAt       *time.Time `json:"opened_at"`
	ClickedAt      *time.Time `json:"clicked_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

// ExportEvent is a custom event in a user export.
type ExportEvent struct {
	Name           string         `json:"name"`
	SubscriberID   *string        `json:"subscriber_id"`
	Properties     map[string]any `json:"properties"`
	Value          *float64       `json:"value"`
	NotificationID *string        `json:"notification_id"`
	CreatedAt      time.Time      `json:"created_at"`
}

// UserExport is the data subject access export of a user.
type UserExport struct {
	ExternalID     string            `json:"external_id"`
	ExportedAt     time.Time         `json:"exported_at"`
	Aliases        map[string]string `json:"aliases"`
	Subscribers    []Subscriber      `json:"subscribers"`
	Deliveries     []ExportDelivery  `json:"deliveries"`
	Events         []ExportEvent     `json:"events"`
	SMSSubscribers []map[string]any  `json:"sms_subscribers"`
	EmailContacts  []map[string]any  `json:"email_contacts"`
	Truncated      bool              `json:"truncated"`

	// Raw is the whole export as received.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON keeps the raw JSON in Raw.
func (e *UserExport) UnmarshalJSON(b []byte) error {
	type alias UserExport
	var a alias
	if err := json.Unmarshal(b, &a); err != nil {
		return err
	}
	*e = UserExport(a)
	e.Raw = append(json.RawMessage(nil), b...)
	return nil
}

// Erasure is a background user erasure. Poll Users.GetErasure until Status is
// "completed" (or "failed").
type Erasure struct {
	ID         string     `json:"id"`
	Status     string     `json:"status"` // queued, processing, completed or failed
	Deleted    int        `json:"deleted"`
	CreatedAt  time.Time  `json:"created_at"`
	FinishedAt *time.Time `json:"finished_at"`
}

// UsersService handles /users and /erasures. External ids are percent-encoded
// in the path (user/42 becomes user%2F42).
type UsersService struct{ c *Client }

// Get returns a user with its newest devices and aliases.
func (s *UsersService) Get(ctx context.Context, externalID string, opts ...RequestOption) (*User, error) {
	var out User
	if err := s.c.call(ctx, http.MethodGet, "/users/"+escapePath(externalID), nil, nil, &out, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateAliases sets, changes and removes (nil) aliases of a user.
func (s *UsersService) UpdateAliases(ctx context.Context, externalID string, aliases map[string]any, opts ...RequestOption) (*UserAliases, error) {
	body := struct {
		Aliases map[string]any `json:"aliases"`
	}{aliases}
	var out UserAliases
	if err := s.c.call(ctx, http.MethodPut, "/users/"+escapePath(externalID)+"/aliases", nil, body, &out, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	return &out, nil
}

// Export returns everything the project holds about the user (GDPR access).
func (s *UsersService) Export(ctx context.Context, externalID string, opts ...RequestOption) (*UserExport, error) {
	var out UserExport
	if err := s.c.call(ctx, http.MethodGet, "/users/"+escapePath(externalID)+"/export", nil, nil, &out, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	return &out, nil
}

// Erase starts the erasure of the user (GDPR erasure) and returns it.
func (s *UsersService) Erase(ctx context.Context, externalID string, opts ...RequestOption) (*Erasure, error) {
	var out Erasure
	if err := s.c.call(ctx, http.MethodDelete, "/users/"+escapePath(externalID), nil, nil, &out, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetErasure returns the state of an erasure.
func (s *UsersService) GetErasure(ctx context.Context, id string, opts ...RequestOption) (*Erasure, error) {
	var out Erasure
	if err := s.c.call(ctx, http.MethodGet, "/erasures/"+escapePath(id), nil, nil, &out, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	return &out, nil
}

// ConsentSubject is what a consent event is about.
type ConsentSubject struct {
	Type string `json:"type"` // subscriber, email_contact or sms_subscriber
	ID   string `json:"id"`
}

// ConsentEvent is one grant or revocation of consent.
type ConsentEvent struct {
	ID         string         `json:"id"`
	Channel    string         `json:"channel"` // push, email or sms
	Subject    ConsentSubject `json:"subject"`
	ExternalID *string        `json:"external_id"`
	Purpose    string         `json:"purpose"`
	Action     string         `json:"action"` // granted or revoked
	Source     string         `json:"source"`
	Metadata   map[string]any `json:"metadata"`
	OccurredAt time.Time      `json:"occurred_at"`
	RecordedAt *time.Time     `json:"recorded_at"`
}

// UserConsent is the consent history of a user, newest first.
type UserConsent struct {
	ExternalID string         `json:"external_id"`
	Data       []ConsentEvent `json:"data"`
	HasMore    bool           `json:"has_more"`
}

// UserConsentParams filters GET /users/{external_id}/consent.
type UserConsentParams struct {
	Purpose string
	Channel string // push, email or sms
	Limit   int
}

// GetConsent returns the consent history of a user.
func (s *UsersService) GetConsent(ctx context.Context, externalID string, params *UserConsentParams, opts ...RequestOption) (*UserConsent, error) {
	p := nonNil(params)
	q := newQuery().str("purpose", p.Purpose).str("channel", p.Channel).int("limit", p.Limit)
	return callOne[UserConsent](ctx, s.c, http.MethodGet, "/users/"+escapePath(externalID)+"/consent", q.v, nil, newRequestConfig(opts))
}

// Merge merges the user externalID into the user into, in the background:
// devices, events, inbox, aliases, email contacts and SMS numbers move, and
// externalID no longer exists afterwards (into need not exist yet). Poll
// SubscriberOperations.Get with the returned id.
func (s *UsersService) Merge(ctx context.Context, externalID, into string, opts ...RequestOption) (*SubscriberOperation, error) {
	body := struct {
		Into string `json:"into"`
	}{into}
	return callOne[SubscriberOperation](ctx, s.c, http.MethodPost, "/users/"+escapePath(externalID)+"/merge", nil, body, newRequestConfig(opts))
}
