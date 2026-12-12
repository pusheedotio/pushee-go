package pushee

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
)

// ErrSMSIdempotencyKey is returned by SMS.Send when WithIdempotencyKey is
// passed: the API keeps no idempotency record for SMS sends.
var ErrSMSIdempotencyKey = errors.New("pushee: SMS.Send takes no idempotency key: the API has no idempotency for SMS sends")

// SMSTarget is the audience of an SMS send. Set exactly one field.
type SMSTarget struct {
	All           bool     `json:"all,omitempty"`
	SegmentID     string   `json:"segment_id,omitempty"`
	SubscriberIDs []string `json:"subscriber_ids,omitempty"`
	ExternalIDs   []string `json:"external_ids,omitempty"`
	PhoneNumbers  []string `json:"phone_numbers,omitempty"`
}

// SMSParams is the body of POST /sms.
type SMSParams struct {
	Body              string         `json:"body"`
	To                SMSTarget      `json:"to"`
	SendAt            string         `json:"send_at,omitempty"`
	RespectQuietHours *bool          `json:"respect_quiet_hours,omitempty"`
	Extra             map[string]any `json:"-"`
}

// MarshalJSON merges Extra.
func (p SMSParams) MarshalJSON() ([]byte, error) {
	type alias SMSParams
	return marshalWithExtra(alias(p), p.Extra)
}

// SMS is an SMS send. Fields the SDK does not model are kept in Raw.
type SMS struct {
	ID                string          `json:"id"`
	Kind              string          `json:"kind"`
	Route             string          `json:"route"`
	Status            string          `json:"status"`
	Body              string          `json:"body"`
	Encoding          string          `json:"encoding"`
	Parts             int             `json:"parts"`
	Recipients        int             `json:"recipients"`
	Skipped           int             `json:"skipped"`
	Counts            map[string]int  `json:"counts"`
	ErrorCode         *string         `json:"error_code"`
	SendAt            *string         `json:"send_at"`
	RespectQuietHours bool            `json:"respect_quiet_hours"`
	CreatedAt         string          `json:"created_at"`
	StartedAt         *string         `json:"started_at"`
	FinishedAt        *string         `json:"finished_at"`
	Raw               json.RawMessage `json:"-"`
}

// SMSService handles /sms. Subscribers handles /sms/subscribers.
type SMSService struct {
	c *Client

	Subscribers *SMSSubscribersService
}

type smsEnvelope struct {
	Data json.RawMessage `json:"data"`
}

func (s *SMSService) one(ctx context.Context, method, path string, body any, opts []RequestOption) (*SMS, error) {
	var env smsEnvelope
	if err := s.c.call(ctx, method, path, nil, body, &env, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	var out SMS
	if err := json.Unmarshal(env.Data, &out); err != nil {
		return nil, err
	}
	out.Raw = env.Data
	return &out, nil
}

// Send sends one SMS text to an audience. The API keeps no idempotency record
// for SMS sends, so Send refuses WithIdempotencyKey (ErrSMSIdempotencyKey) and
// is never retried after a 5xx or a network error (a retry could deliver
// twice); check Get before sending again. A 429 is still retried.
func (s *SMSService) Send(ctx context.Context, params *SMSParams, opts ...RequestOption) (*SMS, error) {
	if newRequestConfig(opts).idempotencyKey != "" {
		return nil, ErrSMSIdempotencyKey
	}
	return s.one(ctx, http.MethodPost, "/sms", params, opts)
}

// Get returns an SMS send with its counts.
func (s *SMSService) Get(ctx context.Context, id string, opts ...RequestOption) (*SMS, error) {
	return s.one(ctx, http.MethodGet, "/sms/"+escapePath(id), nil, opts)
}

// Cancel cancels the messages of a send that have not reached a gateway yet.
func (s *SMSService) Cancel(ctx context.Context, id string, opts ...RequestOption) (*SMS, error) {
	return s.one(ctx, http.MethodPost, "/sms/"+escapePath(id)+"/cancel", nil, opts)
}
