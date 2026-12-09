package pushee

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// Import is a OneSignal device import.
type Import struct {
	ID             string     `json:"id"`
	Status         string     `json:"status"` // queued, processing, completed or failed
	Platform       *string    `json:"platform"`
	AppIdentifier  *string    `json:"app_identifier"`
	FileName       string     `json:"file_name"`
	TotalRows      int        `json:"total_rows"`
	ProcessedRows  int        `json:"processed_rows"`
	Imported       int        `json:"imported"`
	Existing       int        `json:"existing"`
	Reported       int        `json:"reported"`
	OptedOut       int        `json:"opted_out"`
	LimitReached   bool       `json:"limit_reached"`
	Failure        *string    `json:"failure"`
	FailureMessage *string    `json:"failure_message"`
	CreatedAt      time.Time  `json:"created_at"`
	StartedAt      *time.Time `json:"started_at"`
	FinishedAt     *time.Time `json:"finished_at"`

	// Raw is the JSON object as received.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON keeps the raw JSON in Raw.
func (im *Import) UnmarshalJSON(b []byte) error {
	type alias Import
	var a alias
	if err := json.Unmarshal(b, &a); err != nil {
		return err
	}
	*im = Import(a)
	im.Raw = append(json.RawMessage(nil), b...)
	return nil
}

// ImportParams is the JSON body of POST /imports (the CSV as a string).
type ImportParams struct {
	Platform      string         `json:"platform,omitempty"` // ios or android; empty for a profiles (dashboard) export
	AppIdentifier string         `json:"app_identifier,omitempty"`
	CSV           string         `json:"csv"`
	FileName      string         `json:"file_name,omitempty"`
	Extra         map[string]any `json:"-"`
}

// MarshalJSON merges Extra.
func (p ImportParams) MarshalJSON() ([]byte, error) {
	type alias ImportParams
	return marshalWithExtra(alias(p), p.Extra)
}

// ImportsService handles /imports.
type ImportsService struct{ c *Client }

// Create queues an import. Poll Get until Status is "completed" or "failed".
func (s *ImportsService) Create(ctx context.Context, params *ImportParams, opts ...RequestOption) (*Import, error) {
	var out Import
	if err := s.c.call(ctx, http.MethodPost, "/imports", nil, nonNil(params), &out, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns one import.
func (s *ImportsService) Get(ctx context.Context, id string, opts ...RequestOption) (*Import, error) {
	var out Import
	if err := s.c.call(ctx, http.MethodGet, "/imports/"+escapePath(id), nil, nil, &out, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	return &out, nil
}

// Errors returns the import's error report as CSV text.
func (s *ImportsService) Errors(ctx context.Context, id string, opts ...RequestOption) (string, error) {
	res, err := s.c.do(ctx, http.MethodGet, "/imports/"+escapePath(id)+"/errors", nil, nil, newRequestConfig(opts))
	if err != nil {
		return "", err
	}
	return string(res.body), nil
}
