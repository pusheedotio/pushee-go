package pushee

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// Subscriber is one registered device.
type Subscriber struct {
	ID                   string            `json:"id"`
	Platform             string            `json:"platform"`
	AppIdentifier        string            `json:"app_identifier"` // empty while Status is "waiting"
	ExternalID           *string           `json:"external_id"`
	IdentityVerified     bool              `json:"identity_verified"`
	Language             *string           `json:"language"`
	Country              *string           `json:"country"`
	Timezone             *string           `json:"timezone"`
	Status               string            `json:"status"` // active, inactive or waiting (imported from OneSignal without a token, never sent to until a device takes it over)
	NotificationsEnabled bool              `json:"notifications_enabled"`
	SDKVersion           *string           `json:"sdk_version"`
	AppVersion           *string           `json:"app_version"`
	OSVersion            *string           `json:"os_version"`
	DeviceModel          *string           `json:"device_model"`
	OneSignalID          *string           `json:"onesignal_id"` // OneSignal subscription id of an imported subscriber
	LastSeenAt           *time.Time        `json:"last_seen_at"`
	CreatedAt            time.Time         `json:"created_at"`
	Tags                 map[string]string `json:"tags"`

	// Raw is the JSON object as received.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON keeps the raw JSON in Raw.
func (sb *Subscriber) UnmarshalJSON(b []byte) error {
	type alias Subscriber
	var a alias
	if err := json.Unmarshal(b, &a); err != nil {
		return err
	}
	*sb = Subscriber(a)
	sb.Raw = append(json.RawMessage(nil), b...)
	return nil
}

// SubscriberListParams filters GET /subscribers. Empty fields are not sent.
type SubscriberListParams struct {
	Limit            int
	Cursor           string
	ExternalID       string
	IdentityVerified *bool
	Status           string // active, inactive or waiting
	Platform         string // ios, android or web
	TagKey           string // together with TagValue
	TagValue         string
	Tag              string // "key:value" shorthand
}

// SubscriberLookupParams is the body of POST /subscribers/lookup.
type SubscriberLookupParams struct {
	ExternalIDs []string `json:"external_ids"`
	// VerifiedOnly returns only devices whose external id is verified.
	VerifiedOnly bool `json:"verified_only,omitempty"`
}

// LookupSubscriber is a device in a lookup answer.
type LookupSubscriber struct {
	ID               string `json:"id"`
	IdentityVerified bool   `json:"identity_verified"`
}

// LookupEntry lists the devices of one external id.
type LookupEntry struct {
	ExternalID  string             `json:"external_id"`
	Subscribers []LookupSubscriber `json:"subscribers"`
}

// LookupResult is the answer of POST /subscribers/lookup.
type LookupResult struct {
	Data    []LookupEntry `json:"data"`
	Missing []string      `json:"missing"`
}

// SubscribersService handles /subscribers.
type SubscribersService struct{ c *Client }

// List returns one page of subscribers, newest first.
func (s *SubscribersService) List(ctx context.Context, params *SubscriberListParams, opts ...RequestOption) (*Page[Subscriber], error) {
	p := nonNil(params)
	q := newQuery().
		int("limit", p.Limit).
		str("cursor", p.Cursor).
		str("external_id", p.ExternalID).
		boolPtr("identity_verified", p.IdentityVerified).
		str("status", p.Status).
		str("platform", p.Platform).
		str("tag_key", p.TagKey).
		str("tag_value", p.TagValue).
		str("tag", p.Tag)
	var out Page[Subscriber]
	if err := s.c.call(ctx, http.MethodGet, "/subscribers", q.v, nil, &out, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	return &out, nil
}

// Iter walks every subscriber matching params, page by page.
func (s *SubscribersService) Iter(ctx context.Context, params *SubscriberListParams, opts ...RequestOption) *Iter[Subscriber] {
	p := *nonNil(params)
	return newIter(ctx, p.Cursor, func(ctx context.Context, cursor string) (*Page[Subscriber], error) {
		p.Cursor = cursor
		return s.List(ctx, &p, opts...)
	})
}

// ListAll fetches every subscriber matching params.
func (s *SubscribersService) ListAll(ctx context.Context, params *SubscriberListParams, opts ...RequestOption) ([]Subscriber, error) {
	return collect(s.Iter(ctx, params, opts...))
}

// Get returns one subscriber.
func (s *SubscribersService) Get(ctx context.Context, id string, opts ...RequestOption) (*Subscriber, error) {
	return s.one(ctx, http.MethodGet, "/subscribers/"+escapePath(id), nil, opts)
}

// Delete deletes the device for good.
func (s *SubscribersService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	return s.c.call(ctx, http.MethodDelete, "/subscribers/"+escapePath(id), nil, nil, nil, newRequestConfig(opts))
}

// UpdateTags sets and removes tags. A value is a string, number or boolean;
// nil removes the tag:
//
//	client.Subscribers.UpdateTags(ctx, id, map[string]any{"plan": "pro", "beta": nil})
func (s *SubscribersService) UpdateTags(ctx context.Context, id string, tags map[string]any, opts ...RequestOption) (*Subscriber, error) {
	body := struct {
		Tags map[string]any `json:"tags"`
	}{tags}
	return s.one(ctx, http.MethodPut, "/subscribers/"+escapePath(id)+"/tags", body, opts)
}

// SetExternalID sets the device's external id; nil clears it. The key is
// always sent.
func (s *SubscribersService) SetExternalID(ctx context.Context, id string, externalID *string, opts ...RequestOption) (*Subscriber, error) {
	body := struct {
		ExternalID *string `json:"external_id"`
	}{externalID}
	return s.one(ctx, http.MethodPut, "/subscribers/"+escapePath(id)+"/external-id", body, opts)
}

// Lookup finds the devices behind external ids. Pass VerifiedOnly for
// sensitive pushes: subscriber ids bypass identity verification.
func (s *SubscribersService) Lookup(ctx context.Context, params *SubscriberLookupParams, opts ...RequestOption) (*LookupResult, error) {
	var out LookupResult
	if err := s.c.call(ctx, http.MethodPost, "/subscribers/lookup", nil, nonNil(params), &out, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *SubscribersService) one(ctx context.Context, method, path string, body any, opts []RequestOption) (*Subscriber, error) {
	var out Subscriber
	if err := s.c.call(ctx, method, path, nil, body, &out, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	return &out, nil
}
