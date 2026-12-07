package pushee

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// Segment is a saved segment.
type Segment struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Definition SegmentDefinition `json:"definition"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  *time.Time        `json:"updated_at,omitempty"`
	// EstimatedCount is set by Get only: the devices it reaches right now.
	EstimatedCount *int `json:"estimated_count,omitempty"`

	// Raw is the JSON object as received.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON keeps the raw JSON in Raw.
func (sg *Segment) UnmarshalJSON(b []byte) error {
	type alias Segment
	var a alias
	if err := json.Unmarshal(b, &a); err != nil {
		return err
	}
	*sg = Segment(a)
	sg.Raw = append(json.RawMessage(nil), b...)
	return nil
}

// SegmentList is the answer of GET /segments (at most 500 segments).
type SegmentList struct {
	Data []Segment `json:"data"`
	// Truncated is true when the project has more segments than returned.
	Truncated bool `json:"truncated"`
}

// SegmentParams is the body of POST /segments and PATCH /segments/{id}.
type SegmentParams struct {
	Name       string             `json:"name,omitempty"`
	Definition *SegmentDefinition `json:"definition,omitempty"`
	Extra      map[string]any     `json:"-"`
}

// MarshalJSON merges Extra.
func (p SegmentParams) MarshalJSON() ([]byte, error) {
	type alias SegmentParams
	return marshalWithExtra(alias(p), p.Extra)
}

// SegmentsService handles /segments.
type SegmentsService struct{ c *Client }

// List returns the saved segments, by name.
func (s *SegmentsService) List(ctx context.Context, opts ...RequestOption) (*SegmentList, error) {
	var out SegmentList
	if err := s.c.call(ctx, http.MethodGet, "/segments", nil, nil, &out, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create saves a segment.
func (s *SegmentsService) Create(ctx context.Context, params *SegmentParams, opts ...RequestOption) (*Segment, error) {
	return s.one(ctx, http.MethodPost, "/segments", nonNil(params), opts)
}

// Get returns one segment with its estimated count.
func (s *SegmentsService) Get(ctx context.Context, id string, opts ...RequestOption) (*Segment, error) {
	return s.one(ctx, http.MethodGet, "/segments/"+escapePath(id), nil, opts)
}

// Update changes the name, the definition or both (PATCH).
func (s *SegmentsService) Update(ctx context.Context, id string, params *SegmentParams, opts ...RequestOption) (*Segment, error) {
	return s.one(ctx, http.MethodPatch, "/segments/"+escapePath(id), nonNil(params), opts)
}

// Delete deletes a segment.
func (s *SegmentsService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	return s.c.call(ctx, http.MethodDelete, "/segments/"+escapePath(id), nil, nil, nil, newRequestConfig(opts))
}

func (s *SegmentsService) one(ctx context.Context, method, path string, body any, opts []RequestOption) (*Segment, error) {
	var out Segment
	if err := s.c.call(ctx, method, path, nil, body, &out, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	return &out, nil
}

// nonNil returns p, or a pointer to a zero T when p is nil.
func nonNil[T any](p *T) *T {
	if p == nil {
		return new(T)
	}
	return p
}
