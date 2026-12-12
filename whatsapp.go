package pushee

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

// ErrWhatsAppIdempotencyKey is returned by WhatsApp.Send when
// WithIdempotencyKey is passed: the API keeps no idempotency record for
// WhatsApp sends.
var ErrWhatsAppIdempotencyKey = errors.New("pushee: WhatsApp.Send takes no idempotency key: the API has no idempotency for WhatsApp sends")

// WhatsAppTemplateParameters fills the variables of a template per component:
// Header and Body take a list ({{1}}, {{2}}, ...) or an object (named
// templates), Button an object keyed by the URL button's index.
type WhatsAppTemplateParameters struct {
	Header any            `json:"header,omitempty"`
	Body   any            `json:"body,omitempty"`
	Button map[string]any `json:"button,omitempty"`
}

// WhatsAppTemplateRef names an approved template of the connected account.
type WhatsAppTemplateRef struct {
	Name       string                      `json:"name"`
	Language   string                      `json:"language"`
	Parameters *WhatsAppTemplateParameters `json:"parameters,omitempty"`
}

// WhatsAppMessageParams is the body of POST /whatsapp/messages. Set exactly
// one recipient (To, SubscriberID or ExternalID) and either Template or Text
// (free-form text only while the customer service window is open).
type WhatsAppMessageParams struct {
	To                string               `json:"to,omitempty"`
	SubscriberID      string               `json:"subscriber_id,omitempty"`
	ExternalID        string               `json:"external_id,omitempty"`
	Template          *WhatsAppTemplateRef `json:"template,omitempty"`
	Text              string               `json:"text,omitempty"`
	RespectQuietHours *bool                `json:"respect_quiet_hours,omitempty"`
	Extra             map[string]any       `json:"-"`
}

// MarshalJSON merges Extra.
func (p WhatsAppMessageParams) MarshalJSON() ([]byte, error) {
	type alias WhatsAppMessageParams
	return marshalWithExtra(alias(p), p.Extra)
}

// WhatsAppMessageTemplate is the template a message used.
type WhatsAppMessageTemplate struct {
	Name     *string `json:"name"`
	Language *string `json:"language"`
}

// WhatsAppMessage is one WhatsApp message.
type WhatsAppMessage struct {
	ID           string                   `json:"id"`
	CampaignID   *string                  `json:"campaign_id"`
	SubscriberID *string                  `json:"subscriber_id"`
	To           string                   `json:"to"`
	Type         string                   `json:"type"` // template or text
	Kind         string                   `json:"kind"` // campaign, transactional or reply
	Template     *WhatsAppMessageTemplate `json:"template"`
	Preview      string                   `json:"preview"`
	Status       string                   `json:"status"` // queued, claimed, sent, delivered, read, failed or cancelled
	WAMID        *string                  `json:"wamid"`
	Attempts     int                      `json:"attempts"`
	ErrorCode    *string                  `json:"error_code"`
	ErrorMessage *string                  `json:"error_message"`
	CreatedAt    *time.Time               `json:"created_at"`
	SentAt       *time.Time               `json:"sent_at"`
	DeliveredAt  *time.Time               `json:"delivered_at"`
	ReadAt       *time.Time               `json:"read_at"`
	FailedAt     *time.Time               `json:"failed_at"`

	// Raw is the JSON object as received.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON keeps the raw JSON in Raw.
func (m *WhatsAppMessage) UnmarshalJSON(b []byte) error {
	type alias WhatsAppMessage
	var a alias
	raw, err := keepRaw(b, &a)
	if err != nil {
		return err
	}
	*m = WhatsAppMessage(a)
	m.Raw = raw
	return nil
}

// WhatsAppTemplateParameter is one variable of a template.
type WhatsAppTemplateParameter struct {
	Component string `json:"component"` // header, body or button
	Key       string `json:"key"`
}

// WhatsAppTemplate is a message template of the connected account, as last
// synced.
type WhatsAppTemplate struct {
	ID                string                      `json:"id"`
	Name              string                      `json:"name"`
	Language          string                      `json:"language"`
	Category          *string                     `json:"category"`
	Status            string                      `json:"status"` // APPROVED, PENDING, REJECTED, ...
	ParameterFormat   *string                     `json:"parameter_format"`
	Parameters        []WhatsAppTemplateParameter `json:"parameters"`
	Header            *string                     `json:"header"`
	Body              *string                     `json:"body"`
	Footer            *string                     `json:"footer"`
	Sendable          bool                        `json:"sendable"`
	UnsupportedReason *string                     `json:"unsupported_reason"`
	SyncedAt          time.Time                   `json:"synced_at"`
}

// WhatsAppTemplateList is the answer of GET /whatsapp/templates.
type WhatsAppTemplateList struct {
	Data     []WhatsAppTemplate `json:"data"`
	SyncedAt *time.Time         `json:"synced_at"`
}

// WhatsAppService handles /whatsapp. Subscribers handles
// /whatsapp/subscribers.
type WhatsAppService struct {
	c *Client

	Subscribers *WhatsAppSubscribersService
}

// Send sends one WhatsApp message. Like SMS.Send it refuses
// WithIdempotencyKey (ErrWhatsAppIdempotencyKey) and is never retried after a
// 5xx or a network error; check Get before sending again. A 429 is retried.
func (s *WhatsAppService) Send(ctx context.Context, params *WhatsAppMessageParams, opts ...RequestOption) (*WhatsAppMessage, error) {
	rc := newRequestConfig(opts)
	if rc.idempotencyKey != "" {
		return nil, ErrWhatsAppIdempotencyKey
	}
	return callData[WhatsAppMessage](ctx, s.c, http.MethodPost, "/whatsapp/messages", nil, nonNil(params), rc)
}

// Get returns one message with its delivery status.
func (s *WhatsAppService) Get(ctx context.Context, id string, opts ...RequestOption) (*WhatsAppMessage, error) {
	return callData[WhatsAppMessage](ctx, s.c, http.MethodGet, "/whatsapp/messages/"+escapePath(id), nil, nil, newRequestConfig(opts))
}

// ListTemplates returns the templates of the connected account; status
// ("APPROVED", ...) filters them when not empty.
func (s *WhatsAppService) ListTemplates(ctx context.Context, status string, opts ...RequestOption) (*WhatsAppTemplateList, error) {
	q := newQuery().str("status", status)
	return callOne[WhatsAppTemplateList](ctx, s.c, http.MethodGet, "/whatsapp/templates", q.v, nil, newRequestConfig(opts))
}

// WhatsAppSubscriber is a phone number that opted in to WhatsApp messages.
type WhatsAppSubscriber struct {
	ID              string            `json:"id"`
	Phone           string            `json:"phone"`
	Country         *string           `json:"country"`
	ExternalID      *string           `json:"external_id"`
	Language        *string           `json:"language"`
	Timezone        *string           `json:"timezone"`
	ProfileName     *string           `json:"profile_name"`
	Status          string            `json:"status"` // subscribed or unsubscribed
	OptedInAt       *time.Time        `json:"opted_in_at"`
	OptInSource     *string           `json:"opt_in_source"`
	OptedOutAt      *time.Time        `json:"opted_out_at"`
	OptOutSource    *string           `json:"opt_out_source"`
	LastInboundAt   *time.Time        `json:"last_inbound_at"`
	WindowOpenUntil *time.Time        `json:"window_open_until"`
	Tags            map[string]string `json:"tags"`
	CreatedAt       *time.Time        `json:"created_at"`

	// Raw is the JSON object as received.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON keeps the raw JSON in Raw.
func (w *WhatsAppSubscriber) UnmarshalJSON(b []byte) error {
	type alias WhatsAppSubscriber
	var a alias
	raw, err := keepRaw(b, &a)
	if err != nil {
		return err
	}
	*w = WhatsAppSubscriber(a)
	w.Raw = raw
	return nil
}

// WhatsAppSubscriberParams is the body of POST /whatsapp/subscribers. OptIn
// must be true: it records that the number agreed to receive messages.
type WhatsAppSubscriberParams struct {
	Phone      string         `json:"phone"`
	OptIn      bool           `json:"opt_in"`
	OptedInAt  *time.Time     `json:"opted_in_at,omitempty"`
	ExternalID string         `json:"external_id,omitempty"`
	Language   string         `json:"language,omitempty"`
	Timezone   string         `json:"timezone,omitempty"`
	Tags       map[string]any `json:"tags,omitempty"`
	Extra      map[string]any `json:"-"`
}

// MarshalJSON merges Extra.
func (p WhatsAppSubscriberParams) MarshalJSON() ([]byte, error) {
	type alias WhatsAppSubscriberParams
	return marshalWithExtra(alias(p), p.Extra)
}

// WhatsAppSubscriberListParams filters GET /whatsapp/subscribers.
type WhatsAppSubscriberListParams struct {
	Phone      string
	ExternalID string
	Status     string // subscribed or unsubscribed
	Cursor     string // next_cursor of the previous page
}

// WhatsAppSubscribersService handles /whatsapp/subscribers.
type WhatsAppSubscribersService struct{ c *Client }

// List returns one page of WhatsApp subscribers.
func (s *WhatsAppSubscribersService) List(ctx context.Context, params *WhatsAppSubscriberListParams, opts ...RequestOption) (*Page[WhatsAppSubscriber], error) {
	p := nonNil(params)
	q := newQuery().str("phone", p.Phone).str("external_id", p.ExternalID).str("status", p.Status).str("cursor", p.Cursor)
	return callOne[Page[WhatsAppSubscriber]](ctx, s.c, http.MethodGet, "/whatsapp/subscribers", q.v, nil, newRequestConfig(opts))
}

// Iter walks every WhatsApp subscriber matching params, page by page.
func (s *WhatsAppSubscribersService) Iter(ctx context.Context, params *WhatsAppSubscriberListParams, opts ...RequestOption) *Iter[WhatsAppSubscriber] {
	p := *nonNil(params)
	return newIter(ctx, p.Cursor, func(ctx context.Context, cursor string) (*Page[WhatsAppSubscriber], error) {
		p.Cursor = cursor
		return s.List(ctx, &p, opts...)
	})
}

// ListAll fetches every WhatsApp subscriber matching params.
func (s *WhatsAppSubscribersService) ListAll(ctx context.Context, params *WhatsAppSubscriberListParams, opts ...RequestOption) ([]WhatsAppSubscriber, error) {
	return collect(s.Iter(ctx, params, opts...))
}

// Create adds a number, or updates it when it exists.
func (s *WhatsAppSubscribersService) Create(ctx context.Context, params *WhatsAppSubscriberParams, opts ...RequestOption) (*WhatsAppSubscriber, error) {
	return callData[WhatsAppSubscriber](ctx, s.c, http.MethodPost, "/whatsapp/subscribers", nil, nonNil(params), newRequestConfig(opts))
}

// Get returns one WhatsApp subscriber.
func (s *WhatsAppSubscribersService) Get(ctx context.Context, id string, opts ...RequestOption) (*WhatsAppSubscriber, error) {
	return callData[WhatsAppSubscriber](ctx, s.c, http.MethodGet, "/whatsapp/subscribers/"+escapePath(id), nil, nil, newRequestConfig(opts))
}

// Delete deletes a WhatsApp subscriber.
func (s *WhatsAppSubscribersService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	return s.c.call(ctx, http.MethodDelete, "/whatsapp/subscribers/"+escapePath(id), nil, nil, nil, newRequestConfig(opts))
}

// OptOut unsubscribes a number; it gets no more messages.
func (s *WhatsAppSubscribersService) OptOut(ctx context.Context, id string, opts ...RequestOption) (*WhatsAppSubscriber, error) {
	return callData[WhatsAppSubscriber](ctx, s.c, http.MethodPost, "/whatsapp/subscribers/"+escapePath(id)+"/opt-out", nil, nil, newRequestConfig(opts))
}
