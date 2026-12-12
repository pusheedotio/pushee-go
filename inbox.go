package pushee

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// InboxMessage is a message in the notification inbox of a user or a device.
type InboxMessage struct {
	ID           string            `json:"id"`
	Notification string            `json:"notification"`
	Title        string            `json:"title"`
	Body         *string           `json:"body"`
	ImageURL     *string           `json:"image_url"`
	Data         map[string]string `json:"data"`
	Read         bool              `json:"read"`
	ReadAt       *time.Time        `json:"read_at"`
	CreatedAt    time.Time         `json:"created_at"`
	Owner        string            `json:"owner"` // user or device
	Subscriber   *string           `json:"subscriber"`

	// Raw is the JSON object as received.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON keeps the raw JSON in Raw.
func (m *InboxMessage) UnmarshalJSON(b []byte) error {
	type alias InboxMessage
	var a alias
	raw, err := keepRaw(b, &a)
	if err != nil {
		return err
	}
	*m = InboxMessage(a)
	m.Raw = raw
	return nil
}

// InboxPage is one page of inbox messages with the unread count of the inbox.
type InboxPage struct {
	Page[InboxMessage]
	UnreadCount int `json:"unread_count"`
}

// InboxListParams filters GET /inbox: the inbox of one device (Subscriber)
// or of one user (ExternalID).
type InboxListParams struct {
	Subscriber string
	ExternalID string
	Limit      int    // 1 to 100
	Cursor     string // next_cursor of the previous page
	Unread     *bool  // true: only unread, false: only read
}

// InboxUpdateParams is the body of PATCH /inbox/{id}.
type InboxUpdateParams struct {
	Read bool `json:"read"`
}

// InboxService handles /inbox.
type InboxService struct{ c *Client }

// List returns one page of an inbox, newest first.
func (s *InboxService) List(ctx context.Context, params *InboxListParams, opts ...RequestOption) (*InboxPage, error) {
	p := nonNil(params)
	q := newQuery().str("subscriber", p.Subscriber).str("external_id", p.ExternalID).
		int("limit", p.Limit).str("cursor", p.Cursor)
	if p.Unread != nil {
		if *p.Unread {
			q.v.Set("unread", "1")
		} else {
			q.v.Set("unread", "0")
		}
	}
	return callOne[InboxPage](ctx, s.c, http.MethodGet, "/inbox", q.v, nil, newRequestConfig(opts))
}

// Iter walks every inbox message matching params, page by page.
func (s *InboxService) Iter(ctx context.Context, params *InboxListParams, opts ...RequestOption) *Iter[InboxMessage] {
	p := *nonNil(params)
	return newIter(ctx, p.Cursor, func(ctx context.Context, cursor string) (*Page[InboxMessage], error) {
		p.Cursor = cursor
		page, err := s.List(ctx, &p, opts...)
		if err != nil {
			return nil, err
		}
		return &page.Page, nil
	})
}

// ListAll fetches every inbox message matching params.
func (s *InboxService) ListAll(ctx context.Context, params *InboxListParams, opts ...RequestOption) ([]InboxMessage, error) {
	return collect(s.Iter(ctx, params, opts...))
}

// Get returns one inbox message.
func (s *InboxService) Get(ctx context.Context, id string, opts ...RequestOption) (*InboxMessage, error) {
	return callOne[InboxMessage](ctx, s.c, http.MethodGet, "/inbox/"+escapePath(id), nil, nil, newRequestConfig(opts))
}

// Update marks an inbox message read or unread (PATCH).
func (s *InboxService) Update(ctx context.Context, id string, params *InboxUpdateParams, opts ...RequestOption) (*InboxMessage, error) {
	return callOne[InboxMessage](ctx, s.c, http.MethodPatch, "/inbox/"+escapePath(id), nil, nonNil(params), newRequestConfig(opts))
}

// Delete removes a message from the inbox.
func (s *InboxService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	return s.c.call(ctx, http.MethodDelete, "/inbox/"+escapePath(id), nil, nil, nil, newRequestConfig(opts))
}
