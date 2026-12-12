package pushee

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// EmailCounts are the delivery counts of an email.
type EmailCounts struct {
	Recipients   int `json:"recipients"`
	Sent         int `json:"sent"`
	Delivered    int `json:"delivered"`
	Bounced      int `json:"bounced"`
	Complained   int `json:"complained"`
	Failed       int `json:"failed"`
	Suppressed   int `json:"suppressed"`
	Opened       int `json:"opened"`
	Clicked      int `json:"clicked"`
	Unsubscribed int `json:"unsubscribed"`
}

// Email is an email send and its progress.
type Email struct {
	ID          string      `json:"id"`
	Kind        string      `json:"kind"`   // campaign or transactional
	Status      string      `json:"status"` // queued, scheduled, sending, sent, failed or cancelled
	Name        *string     `json:"name"`
	Subject     string      `json:"subject"`
	FromEmail   string      `json:"from_email"`
	FromName    *string     `json:"from_name"`
	ReplyTo     *string     `json:"reply_to"`
	ProviderID  *string     `json:"provider_id"`
	Audience    string      `json:"audience"` // addresses, contacts, external_ids, segment or all
	Counts      EmailCounts `json:"counts"`
	ErrorCode   *string     `json:"error_code"`
	ScheduledAt *time.Time  `json:"scheduled_at"`
	CreatedAt   time.Time   `json:"created_at"`
	StartedAt   *time.Time  `json:"started_at"`
	FinishedAt  *time.Time  `json:"finished_at"`
	CancelledAt *time.Time  `json:"cancelled_at"`

	// Raw is the JSON object as received.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON keeps the raw JSON in Raw.
func (e *Email) UnmarshalJSON(b []byte) error {
	type alias Email
	var a alias
	raw, err := keepRaw(b, &a)
	if err != nil {
		return err
	}
	*e = Email(a)
	e.Raw = raw
	return nil
}

// EmailParams is the body of POST /emails. Set exactly one audience (To,
// ContactIDs, ExternalIDs, SegmentID or AllContacts) and exactly one content
// (HTML, Blocks or TemplateID). Kind defaults to "transactional" for To,
// otherwise to "campaign".
type EmailParams struct {
	Kind       string           `json:"kind,omitempty"`
	Name       string           `json:"name,omitempty"`
	Subject    string           `json:"subject"`
	Preheader  string           `json:"preheader,omitempty"`
	HTML       string           `json:"html,omitempty"`
	Text       string           `json:"text,omitempty"`
	Blocks     []map[string]any `json:"blocks,omitempty"`
	TemplateID string           `json:"template_id,omitempty"`
	FromEmail  string           `json:"from_email,omitempty"`
	FromName   string           `json:"from_name,omitempty"`
	ReplyTo    string           `json:"reply_to,omitempty"`
	ProviderID string           `json:"provider_id,omitempty"`

	To          []string `json:"to,omitempty"`
	ContactIDs  []string `json:"contact_ids,omitempty"`
	ExternalIDs []string `json:"external_ids,omitempty"`
	SegmentID   string   `json:"segment_id,omitempty"`
	AllContacts bool     `json:"all_contacts,omitempty"`

	// Data fills merge tags.
	Data   map[string]any `json:"data,omitempty"`
	SendAt *time.Time     `json:"send_at,omitempty"`

	// Extra holds additional fields; a nil value is sent as null.
	Extra map[string]any `json:"-"`
}

// MarshalJSON merges Extra.
func (p EmailParams) MarshalJSON() ([]byte, error) {
	type alias EmailParams
	return marshalWithExtra(alias(p), p.Extra)
}

// EmailListParams filters GET /emails.
type EmailListParams struct {
	Limit  int    // 1 to 100
	Cursor string // next_cursor of the previous page
	Status string // queued, scheduled, sending, sent, failed or cancelled
	Kind   string // campaign or transactional
}

// EmailsService handles /emails.
type EmailsService struct{ c *Client }

// Create queues an email (or schedules it with SendAt). Without
// WithIdempotencyKey a random key is generated, so automatic retries never
// send twice. Pass CaptureResponse to see whether the answer was a replay.
func (s *EmailsService) Create(ctx context.Context, params *EmailParams, opts ...RequestOption) (*Email, error) {
	return callData[Email](ctx, s.c, http.MethodPost, "/emails", nil, nonNil(params), withIdempotencyKey(opts))
}

// List returns one page of emails, newest first.
func (s *EmailsService) List(ctx context.Context, params *EmailListParams, opts ...RequestOption) (*Page[Email], error) {
	p := nonNil(params)
	q := newQuery().int("limit", p.Limit).str("cursor", p.Cursor).str("status", p.Status).str("kind", p.Kind)
	return callOne[Page[Email]](ctx, s.c, http.MethodGet, "/emails", q.v, nil, newRequestConfig(opts))
}

// Iter walks every email matching params, page by page.
func (s *EmailsService) Iter(ctx context.Context, params *EmailListParams, opts ...RequestOption) *Iter[Email] {
	p := *nonNil(params)
	return newIter(ctx, p.Cursor, func(ctx context.Context, cursor string) (*Page[Email], error) {
		p.Cursor = cursor
		return s.List(ctx, &p, opts...)
	})
}

// ListAll fetches every email matching params.
func (s *EmailsService) ListAll(ctx context.Context, params *EmailListParams, opts ...RequestOption) ([]Email, error) {
	return collect(s.Iter(ctx, params, opts...))
}

// Get returns one email with its counts.
func (s *EmailsService) Get(ctx context.Context, id string, opts ...RequestOption) (*Email, error) {
	return callData[Email](ctx, s.c, http.MethodGet, "/emails/"+escapePath(id), nil, nil, newRequestConfig(opts))
}

// Cancel cancels an email that has not finished sending.
func (s *EmailsService) Cancel(ctx context.Context, id string, opts ...RequestOption) (*Email, error) {
	return callData[Email](ctx, s.c, http.MethodPost, "/emails/"+escapePath(id)+"/cancel", nil, nil, newRequestConfig(opts))
}

// EmailContact is an email address of the project.
type EmailContact struct {
	ID             string             `json:"id"`
	Email          string             `json:"email"`
	Name           *string            `json:"name"`
	ExternalID     *string            `json:"external_id"`
	Language       *string            `json:"language"`
	Status         string             `json:"status"` // pending, subscribed, unsubscribed, bounced or complained
	Fields         map[string]*string `json:"fields"`
	ConsentAt      *time.Time         `json:"consent_at"`
	ConsentSource  *string            `json:"consent_source"`
	ConfirmedAt    *time.Time         `json:"confirmed_at"`
	UnsubscribedAt *time.Time         `json:"unsubscribed_at"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`

	// Raw is the JSON object as received.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON keeps the raw JSON in Raw.
func (e *EmailContact) UnmarshalJSON(b []byte) error {
	type alias EmailContact
	var a alias
	raw, err := keepRaw(b, &a)
	if err != nil {
		return err
	}
	*e = EmailContact(a)
	e.Raw = raw
	return nil
}

// EmailContactCreateParams is the body of POST /email-contacts. An existing
// address is updated.
type EmailContactCreateParams struct {
	Email         string             `json:"email"`
	Name          string             `json:"name,omitempty"`
	ExternalID    string             `json:"external_id,omitempty"`
	Language      string             `json:"language,omitempty"`
	Fields        map[string]*string `json:"fields,omitempty"`
	Subscribed    *bool              `json:"subscribed,omitempty"`
	ConsentAt     *time.Time         `json:"consent_at,omitempty"`
	ConsentSource string             `json:"consent_source,omitempty"`
	Purpose       string             `json:"purpose,omitempty"`
	Confirmed     *bool              `json:"confirmed,omitempty"`
	Extra         map[string]any     `json:"-"`
}

// MarshalJSON merges Extra.
func (p EmailContactCreateParams) MarshalJSON() ([]byte, error) {
	type alias EmailContactCreateParams
	return marshalWithExtra(alias(p), p.Extra)
}

// EmailContactUpdateParams is the body of PATCH /email-contacts/{id}; fields
// left nil stay as they are. To clear a field send
// Extra: map[string]any{"name": nil}.
type EmailContactUpdateParams struct {
	Name          *string            `json:"name,omitempty"`
	ExternalID    *string            `json:"external_id,omitempty"`
	Language      *string            `json:"language,omitempty"`
	Fields        map[string]*string `json:"fields,omitempty"`
	Subscribed    *bool              `json:"subscribed,omitempty"`
	ConsentAt     *time.Time         `json:"consent_at,omitempty"`
	ConsentSource *string            `json:"consent_source,omitempty"`
	Purpose       *string            `json:"purpose,omitempty"`
	Extra         map[string]any     `json:"-"`
}

// MarshalJSON merges Extra.
func (p EmailContactUpdateParams) MarshalJSON() ([]byte, error) {
	type alias EmailContactUpdateParams
	return marshalWithExtra(alias(p), p.Extra)
}

// EmailContactListParams filters GET /email-contacts.
type EmailContactListParams struct {
	Limit      int    // 1 to 100
	Cursor     string // next_cursor of the previous page
	Email      string
	ExternalID string
	Status     string // pending, subscribed, unsubscribed, bounced or complained
}

// EmailContactsService handles /email-contacts.
type EmailContactsService struct{ c *Client }

// List returns one page of email contacts.
func (s *EmailContactsService) List(ctx context.Context, params *EmailContactListParams, opts ...RequestOption) (*Page[EmailContact], error) {
	p := nonNil(params)
	q := newQuery().int("limit", p.Limit).str("cursor", p.Cursor).str("email", p.Email).
		str("external_id", p.ExternalID).str("status", p.Status)
	return callOne[Page[EmailContact]](ctx, s.c, http.MethodGet, "/email-contacts", q.v, nil, newRequestConfig(opts))
}

// Iter walks every email contact matching params, page by page.
func (s *EmailContactsService) Iter(ctx context.Context, params *EmailContactListParams, opts ...RequestOption) *Iter[EmailContact] {
	p := *nonNil(params)
	return newIter(ctx, p.Cursor, func(ctx context.Context, cursor string) (*Page[EmailContact], error) {
		p.Cursor = cursor
		return s.List(ctx, &p, opts...)
	})
}

// ListAll fetches every email contact matching params.
func (s *EmailContactsService) ListAll(ctx context.Context, params *EmailContactListParams, opts ...RequestOption) ([]EmailContact, error) {
	return collect(s.Iter(ctx, params, opts...))
}

// Create adds an email contact, or updates it when the address exists.
func (s *EmailContactsService) Create(ctx context.Context, params *EmailContactCreateParams, opts ...RequestOption) (*EmailContact, error) {
	return callData[EmailContact](ctx, s.c, http.MethodPost, "/email-contacts", nil, nonNil(params), newRequestConfig(opts))
}

// Get returns one email contact.
func (s *EmailContactsService) Get(ctx context.Context, id string, opts ...RequestOption) (*EmailContact, error) {
	return callData[EmailContact](ctx, s.c, http.MethodGet, "/email-contacts/"+escapePath(id), nil, nil, newRequestConfig(opts))
}

// Update changes an email contact (PATCH).
func (s *EmailContactsService) Update(ctx context.Context, id string, params *EmailContactUpdateParams, opts ...RequestOption) (*EmailContact, error) {
	return callData[EmailContact](ctx, s.c, http.MethodPatch, "/email-contacts/"+escapePath(id), nil, nonNil(params), newRequestConfig(opts))
}

// Delete deletes an email contact.
func (s *EmailContactsService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	return s.c.call(ctx, http.MethodDelete, "/email-contacts/"+escapePath(id), nil, nil, nil, newRequestConfig(opts))
}
