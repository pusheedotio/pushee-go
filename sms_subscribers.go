package pushee

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// SMSSubscriber is a phone number that can receive SMS.
type SMSSubscriber struct {
	ID           string            `json:"id"`
	Phone        string            `json:"phone"`
	Country      *string           `json:"country"`
	ExternalID   *string           `json:"external_id"`
	Language     *string           `json:"language"`
	Timezone     *string           `json:"timezone"`
	Status       string            `json:"status"` // subscribed or unsubscribed
	OptedInAt    *time.Time        `json:"opted_in_at"`
	OptInSource  *string           `json:"opt_in_source"`
	OptedOutAt   *time.Time        `json:"opted_out_at"`
	OptOutSource *string           `json:"opt_out_source"`
	Tags         map[string]string `json:"tags"`
	CreatedAt    time.Time         `json:"created_at"`

	// Raw is the JSON object as received.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON keeps the raw JSON in Raw.
func (s *SMSSubscriber) UnmarshalJSON(b []byte) error {
	type alias SMSSubscriber
	var a alias
	raw, err := keepRaw(b, &a)
	if err != nil {
		return err
	}
	*s = SMSSubscriber(a)
	s.Raw = raw
	return nil
}

// SMSSubscriberCreateParams is the body of POST /sms/subscribers. An existing
// number is updated. Tags map keys to values; nil removes a tag.
type SMSSubscriberCreateParams struct {
	Phone      string         `json:"phone"`
	OptedInAt  *time.Time     `json:"opted_in_at,omitempty"`
	Purpose    string         `json:"purpose,omitempty"`
	ExternalID string         `json:"external_id,omitempty"`
	Language   string         `json:"language,omitempty"`
	Timezone   string         `json:"timezone,omitempty"`
	Tags       map[string]any `json:"tags,omitempty"`
	Extra      map[string]any `json:"-"`
}

// MarshalJSON merges Extra.
func (p SMSSubscriberCreateParams) MarshalJSON() ([]byte, error) {
	type alias SMSSubscriberCreateParams
	return marshalWithExtra(alias(p), p.Extra)
}

// SMSSubscriberUpdateParams is the body of PATCH /sms/subscribers/{id};
// fields left nil stay as they are. To clear a field send
// Extra: map[string]any{"external_id": nil}.
type SMSSubscriberUpdateParams struct {
	ExternalID *string        `json:"external_id,omitempty"`
	Language   *string        `json:"language,omitempty"`
	Timezone   *string        `json:"timezone,omitempty"`
	Tags       map[string]any `json:"tags,omitempty"`
	Status     string         `json:"status,omitempty"` // subscribed or unsubscribed
	Purpose    *string        `json:"purpose,omitempty"`
	Extra      map[string]any `json:"-"`
}

// MarshalJSON merges Extra.
func (p SMSSubscriberUpdateParams) MarshalJSON() ([]byte, error) {
	type alias SMSSubscriberUpdateParams
	return marshalWithExtra(alias(p), p.Extra)
}

// SMSSubscriberListParams filters GET /sms/subscribers.
type SMSSubscriberListParams struct {
	Phone      string
	ExternalID string
	Status     string // subscribed or unsubscribed
	Cursor     string // next_cursor of the previous page
}

// SMSSubscribersService handles /sms/subscribers.
type SMSSubscribersService struct{ c *Client }

// List returns one page of SMS subscribers.
func (s *SMSSubscribersService) List(ctx context.Context, params *SMSSubscriberListParams, opts ...RequestOption) (*Page[SMSSubscriber], error) {
	p := nonNil(params)
	q := newQuery().str("phone", p.Phone).str("external_id", p.ExternalID).str("status", p.Status).str("cursor", p.Cursor)
	return callOne[Page[SMSSubscriber]](ctx, s.c, http.MethodGet, "/sms/subscribers", q.v, nil, newRequestConfig(opts))
}

// Iter walks every SMS subscriber matching params, page by page.
func (s *SMSSubscribersService) Iter(ctx context.Context, params *SMSSubscriberListParams, opts ...RequestOption) *Iter[SMSSubscriber] {
	p := *nonNil(params)
	return newIter(ctx, p.Cursor, func(ctx context.Context, cursor string) (*Page[SMSSubscriber], error) {
		p.Cursor = cursor
		return s.List(ctx, &p, opts...)
	})
}

// ListAll fetches every SMS subscriber matching params.
func (s *SMSSubscribersService) ListAll(ctx context.Context, params *SMSSubscriberListParams, opts ...RequestOption) ([]SMSSubscriber, error) {
	return collect(s.Iter(ctx, params, opts...))
}

// Create adds a number, or updates it when it exists.
func (s *SMSSubscribersService) Create(ctx context.Context, params *SMSSubscriberCreateParams, opts ...RequestOption) (*SMSSubscriber, error) {
	return callData[SMSSubscriber](ctx, s.c, http.MethodPost, "/sms/subscribers", nil, nonNil(params), newRequestConfig(opts))
}

// Get returns one SMS subscriber.
func (s *SMSSubscribersService) Get(ctx context.Context, id string, opts ...RequestOption) (*SMSSubscriber, error) {
	return callData[SMSSubscriber](ctx, s.c, http.MethodGet, "/sms/subscribers/"+escapePath(id), nil, nil, newRequestConfig(opts))
}

// Update changes an SMS subscriber (PATCH).
func (s *SMSSubscribersService) Update(ctx context.Context, id string, params *SMSSubscriberUpdateParams, opts ...RequestOption) (*SMSSubscriber, error) {
	return callData[SMSSubscriber](ctx, s.c, http.MethodPatch, "/sms/subscribers/"+escapePath(id), nil, nonNil(params), newRequestConfig(opts))
}

// Delete deletes an SMS subscriber.
func (s *SMSSubscribersService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	return s.c.call(ctx, http.MethodDelete, "/sms/subscribers/"+escapePath(id), nil, nil, nil, newRequestConfig(opts))
}

// UpdateTags sets, changes and removes (nil) tags of an SMS subscriber.
func (s *SMSSubscribersService) UpdateTags(ctx context.Context, id string, tags map[string]any, opts ...RequestOption) (*SMSSubscriber, error) {
	body := struct {
		Tags map[string]any `json:"tags"`
	}{tags}
	return callData[SMSSubscriber](ctx, s.c, http.MethodPut, "/sms/subscribers/"+escapePath(id)+"/tags", nil, body, newRequestConfig(opts))
}

// SetExternalID sets the external id of an SMS subscriber; nil clears it.
func (s *SMSSubscribersService) SetExternalID(ctx context.Context, id string, externalID *string, opts ...RequestOption) (*SMSSubscriber, error) {
	body := struct {
		ExternalID *string `json:"external_id"`
	}{externalID}
	return callData[SMSSubscriber](ctx, s.c, http.MethodPut, "/sms/subscribers/"+escapePath(id)+"/external-id", nil, body, newRequestConfig(opts))
}

// SMSMessage is the message of one recipient of an SMS send.
type SMSMessage struct {
	ID           string     `json:"id"`
	To           string     `json:"to"`
	SubscriberID *string    `json:"subscriber_id"`
	Status       string     `json:"status"` // queued, claimed, sent, delivered, failed or cancelled
	Attempts     int        `json:"attempts"`
	GatewayID    *string    `json:"gateway_id"`
	SimSlot      *int       `json:"sim_slot"`
	ErrorCode    *string    `json:"error_code"`
	SentAt       *time.Time `json:"sent_at"`
	DeliveredAt  *time.Time `json:"delivered_at"`
	FailedAt     *time.Time `json:"failed_at"`
}

// SMSMessageListParams filters GET /sms/{id}/messages.
type SMSMessageListParams struct {
	Status string // queued, claimed, sent, delivered, failed or cancelled
	Cursor string // next_cursor of the previous page
}

// Messages returns one page of the per-recipient messages of an SMS send.
func (s *SMSService) Messages(ctx context.Context, id string, params *SMSMessageListParams, opts ...RequestOption) (*Page[SMSMessage], error) {
	p := nonNil(params)
	q := newQuery().str("status", p.Status).str("cursor", p.Cursor)
	return callOne[Page[SMSMessage]](ctx, s.c, http.MethodGet, "/sms/"+escapePath(id)+"/messages", q.v, nil, newRequestConfig(opts))
}

// IterMessages walks every message of an SMS send, page by page.
func (s *SMSService) IterMessages(ctx context.Context, id string, params *SMSMessageListParams, opts ...RequestOption) *Iter[SMSMessage] {
	p := *nonNil(params)
	return newIter(ctx, p.Cursor, func(ctx context.Context, cursor string) (*Page[SMSMessage], error) {
		p.Cursor = cursor
		return s.Messages(ctx, id, &p, opts...)
	})
}
