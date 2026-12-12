package pushee

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// SubscriberOperation is a background operation on many subscribers or users
// (tag, untag, delete, export) or a user merge. Poll
// SubscriberOperations.Get until Status is "completed" or "failed".
type SubscriberOperation struct {
	ID          string         `json:"id"`
	Type        string         `json:"type"`   // tag, untag, delete, export or merge_user
	Status      string         `json:"status"` // queued, processing, completed or failed
	Processed   int            `json:"processed"`
	Total       *int           `json:"total"`
	Affected    int            `json:"affected"`
	Reported    int            `json:"reported"`
	Failure     map[string]any `json:"failure"`
	DownloadURL *string        `json:"download_url"` // export: the CSV, until ExpiresAt
	ExpiresAt   *time.Time     `json:"expires_at"`
	CreatedAt   time.Time      `json:"created_at"`
	FinishedAt  *time.Time     `json:"finished_at"`

	// Raw is the JSON object as received.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON keeps the raw JSON in Raw.
func (o *SubscriberOperation) UnmarshalJSON(b []byte) error {
	type alias SubscriberOperation
	var a alias
	raw, err := keepRaw(b, &a)
	if err != nil {
		return err
	}
	*o = SubscriberOperation(a)
	o.Raw = raw
	return nil
}

// BulkSelection is what an operation covers: Mode "ids" with IDs, or "all"
// with the list's Filters (for example {"platform": "ios"}) minus Except.
type BulkSelection struct {
	Mode    string         `json:"mode"`
	IDs     []string       `json:"ids,omitempty"`
	Filters map[string]any `json:"filters,omitempty"`
	Except  []string       `json:"except,omitempty"`
}

// SubscriberOperationParams is the body of POST /subscriber-operations. Type
// is "tag" (with Key and Value), "untag" (with Key), "delete" or "export"; Of
// is "subscribers" (default) or "users". A delete of Mode "all" needs Confirm.
type SubscriberOperationParams struct {
	Type      string        `json:"type"`
	Of        string        `json:"of,omitempty"`
	Key       string        `json:"key,omitempty"`
	Value     string        `json:"value,omitempty"`
	Selection BulkSelection `json:"selection"`
	Confirm   string        `json:"confirm,omitempty"`

	// Extra holds additional fields; a nil value is sent as null.
	Extra map[string]any `json:"-"`
}

// MarshalJSON merges Extra.
func (p SubscriberOperationParams) MarshalJSON() ([]byte, error) {
	type alias SubscriberOperationParams
	return marshalWithExtra(alias(p), p.Extra)
}

// SubscriberOperationsService handles /subscriber-operations.
type SubscriberOperationsService struct{ c *Client }

// Start queues an operation and returns it.
func (s *SubscriberOperationsService) Start(ctx context.Context, params *SubscriberOperationParams, opts ...RequestOption) (*SubscriberOperation, error) {
	return callOne[SubscriberOperation](ctx, s.c, http.MethodPost, "/subscriber-operations", nil, nonNil(params), newRequestConfig(opts))
}

// Get returns the state of an operation.
func (s *SubscriberOperationsService) Get(ctx context.Context, id string, opts ...RequestOption) (*SubscriberOperation, error) {
	return callOne[SubscriberOperation](ctx, s.c, http.MethodGet, "/subscriber-operations/"+escapePath(id), nil, nil, newRequestConfig(opts))
}
