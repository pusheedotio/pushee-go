package pushee

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// Webhook is a webhook endpoint.
type Webhook struct {
	ID                      string     `json:"id"`
	URL                     string     `json:"url"`
	Description             *string    `json:"description"`
	Enabled                 bool       `json:"enabled"`
	Events                  []string   `json:"events"`
	DisabledReason          *string    `json:"disabled_reason"`
	DisabledAt              *time.Time `json:"disabled_at"`
	ConsecutiveFailures     int        `json:"consecutive_failures"`
	LastAttemptAt           *time.Time `json:"last_attempt_at"`
	LastSuccessAt           *time.Time `json:"last_success_at"`
	LastStatusCode          *int       `json:"last_status_code"`
	PreviousSecretExpiresAt *time.Time `json:"previous_secret_expires_at"`
	CreatedAt               time.Time  `json:"created_at"`
	UpdatedAt               time.Time  `json:"updated_at"`
	// Secret (whsec_...) is set only in the answers of Create and RotateSecret.
	Secret string `json:"secret,omitempty"`

	// Raw is the JSON object as received.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON keeps the raw JSON in Raw.
func (w *Webhook) UnmarshalJSON(b []byte) error {
	type alias Webhook
	var a alias
	if err := json.Unmarshal(b, &a); err != nil {
		return err
	}
	*w = Webhook(a)
	w.Raw = append(json.RawMessage(nil), b...)
	return nil
}

// WebhookCreateParams is the body of POST /webhooks.
type WebhookCreateParams struct {
	URL         string         `json:"url"`
	Events      []string       `json:"events"`
	Description string         `json:"description,omitempty"`
	Enabled     *bool          `json:"enabled,omitempty"`
	Extra       map[string]any `json:"-"`
}

// MarshalJSON merges Extra.
func (p WebhookCreateParams) MarshalJSON() ([]byte, error) {
	type alias WebhookCreateParams
	return marshalWithExtra(alias(p), p.Extra)
}

// WebhookUpdateParams is the body of PATCH /webhooks/{id}; fields left nil
// stay as they are. To clear the description send
// Extra: map[string]any{"description": nil}.
type WebhookUpdateParams struct {
	URL         *string        `json:"url,omitempty"`
	Events      []string       `json:"events,omitempty"`
	Description *string        `json:"description,omitempty"`
	Enabled     *bool          `json:"enabled,omitempty"`
	Extra       map[string]any `json:"-"`
}

// MarshalJSON merges Extra.
func (p WebhookUpdateParams) MarshalJSON() ([]byte, error) {
	type alias WebhookUpdateParams
	return marshalWithExtra(alias(p), p.Extra)
}

// WebhookTestResult is the answer of POST /webhooks/{id}/test.
type WebhookTestResult struct {
	EventID    string `json:"event_id"`
	DeliveryID string `json:"delivery_id"`
}

// WebhooksService handles /webhooks.
type WebhooksService struct{ c *Client }

// List returns the project's endpoints, oldest first, without secrets.
func (s *WebhooksService) List(ctx context.Context, opts ...RequestOption) ([]Webhook, error) {
	var out struct {
		Data []Webhook `json:"data"`
	}
	if err := s.c.call(ctx, http.MethodGet, "/webhooks", nil, nil, &out, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// Create creates an endpoint. The answer carries its Secret, once.
func (s *WebhooksService) Create(ctx context.Context, params *WebhookCreateParams, opts ...RequestOption) (*Webhook, error) {
	return s.one(ctx, http.MethodPost, "/webhooks", nonNil(params), opts)
}

// Get returns one endpoint.
func (s *WebhooksService) Get(ctx context.Context, id string, opts ...RequestOption) (*Webhook, error) {
	return s.one(ctx, http.MethodGet, "/webhooks/"+escapePath(id), nil, opts)
}

// Update changes an endpoint (PATCH).
func (s *WebhooksService) Update(ctx context.Context, id string, params *WebhookUpdateParams, opts ...RequestOption) (*Webhook, error) {
	return s.one(ctx, http.MethodPatch, "/webhooks/"+escapePath(id), nonNil(params), opts)
}

// Delete deletes an endpoint and its delivery log.
func (s *WebhooksService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	return s.c.call(ctx, http.MethodDelete, "/webhooks/"+escapePath(id), nil, nil, nil, newRequestConfig(opts))
}

// RotateSecret gives the endpoint a new secret (in the answer, once). With a
// non-nil gracePeriodHours (0 to 72, server default 24) the previous secret
// keeps signing until then.
func (s *WebhooksService) RotateSecret(ctx context.Context, id string, gracePeriodHours *int, opts ...RequestOption) (*Webhook, error) {
	body := struct {
		GracePeriodHours *int `json:"grace_period_hours,omitempty"`
	}{gracePeriodHours}
	return s.one(ctx, http.MethodPost, "/webhooks/"+escapePath(id)+"/rotate-secret", body, opts)
}

// Test queues a webhook.test event for this endpoint.
func (s *WebhooksService) Test(ctx context.Context, id string, opts ...RequestOption) (*WebhookTestResult, error) {
	var out WebhookTestResult
	if err := s.c.call(ctx, http.MethodPost, "/webhooks/"+escapePath(id)+"/test", nil, nil, &out, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *WebhooksService) one(ctx context.Context, method, path string, body any, opts []RequestOption) (*Webhook, error) {
	var out Webhook
	if err := s.c.call(ctx, method, path, nil, body, &out, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	return &out, nil
}
