package pushee

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// Attribute is a typed customer attribute: a tag key with a declared type
// (string, number, boolean or date).
type Attribute struct {
	ID          string    `json:"id"`
	Key         string    `json:"key"`
	Type        string    `json:"type"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	// NonconformingCount is the number of subscribers whose value does not
	// fit Type. Set by Create, Get and Update, not by List.
	NonconformingCount int `json:"nonconforming_count"`

	// Raw is the JSON object as received.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON keeps the raw JSON in Raw.
func (at *Attribute) UnmarshalJSON(b []byte) error {
	type alias Attribute
	var a alias
	raw, err := keepRaw(b, &a)
	if err != nil {
		return err
	}
	*at = Attribute(a)
	at.Raw = raw
	return nil
}

// AttributeCreateParams is the body of POST /attributes.
type AttributeCreateParams struct {
	Key         string         `json:"key"`
	Type        string         `json:"type"` // string, number, boolean or date
	Description string         `json:"description,omitempty"`
	Extra       map[string]any `json:"-"`
}

// MarshalJSON merges Extra.
func (p AttributeCreateParams) MarshalJSON() ([]byte, error) {
	type alias AttributeCreateParams
	return marshalWithExtra(alias(p), p.Extra)
}

// AttributeUpdateParams is the body of PATCH /attributes/{id}; fields left
// nil stay as they are. To clear the description send
// Extra: map[string]any{"description": nil}.
type AttributeUpdateParams struct {
	Type        *string        `json:"type,omitempty"`
	Description *string        `json:"description,omitempty"`
	Extra       map[string]any `json:"-"`
}

// MarshalJSON merges Extra.
func (p AttributeUpdateParams) MarshalJSON() ([]byte, error) {
	type alias AttributeUpdateParams
	return marshalWithExtra(alias(p), p.Extra)
}

// AttributesService handles /attributes.
type AttributesService struct{ c *Client }

// List returns every attribute of the project.
func (s *AttributesService) List(ctx context.Context, opts ...RequestOption) ([]Attribute, error) {
	out, err := callOne[struct {
		Data []Attribute `json:"data"`
	}](ctx, s.c, http.MethodGet, "/attributes", nil, nil, newRequestConfig(opts))
	if err != nil {
		return nil, err
	}
	return out.Data, nil
}

// Create declares an attribute.
func (s *AttributesService) Create(ctx context.Context, params *AttributeCreateParams, opts ...RequestOption) (*Attribute, error) {
	return callOne[Attribute](ctx, s.c, http.MethodPost, "/attributes", nil, nonNil(params), newRequestConfig(opts))
}

// Get returns one attribute.
func (s *AttributesService) Get(ctx context.Context, id string, opts ...RequestOption) (*Attribute, error) {
	return callOne[Attribute](ctx, s.c, http.MethodGet, "/attributes/"+escapePath(id), nil, nil, newRequestConfig(opts))
}

// Update changes an attribute (PATCH).
func (s *AttributesService) Update(ctx context.Context, id string, params *AttributeUpdateParams, opts ...RequestOption) (*Attribute, error) {
	return callOne[Attribute](ctx, s.c, http.MethodPatch, "/attributes/"+escapePath(id), nil, nonNil(params), newRequestConfig(opts))
}

// Delete deletes an attribute declaration; the tag values stay.
func (s *AttributesService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	return s.c.call(ctx, http.MethodDelete, "/attributes/"+escapePath(id), nil, nil, nil, newRequestConfig(opts))
}
