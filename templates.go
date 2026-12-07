package pushee

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// Template is a saved notification.
type Template struct {
	ID                   string                      `json:"id"`
	Name                 string                      `json:"name"`
	Title                string                      `json:"title"`
	Body                 *string                     `json:"body"`
	ImageURL             *string                     `json:"image_url"`
	Data                 map[string]any              `json:"data"`
	Actions              []Action                    `json:"actions"`
	CollapseID           *string                     `json:"collapse_id"`
	ThreadID             *string                     `json:"thread_id"`
	IOSInterruptionLevel *string                     `json:"ios_interruption_level"`
	AndroidChannelID     *string                     `json:"android_channel_id"`
	Localized            map[string]LocalizedContent `json:"localized"`
	CreatedAt            time.Time                   `json:"created_at"`
	UpdatedAt            time.Time                   `json:"updated_at"`

	// Raw is the JSON object as received.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON keeps the raw JSON in Raw.
func (t *Template) UnmarshalJSON(b []byte) error {
	type alias Template
	var a alias
	if err := json.Unmarshal(b, &a); err != nil {
		return err
	}
	*t = Template(a)
	t.Raw = append(json.RawMessage(nil), b...)
	return nil
}

// TemplateParams is the body of POST /templates and PATCH /templates/{id}.
// On update only the fields set are sent; to clear an optional field send it
// as null through Extra, for example Extra: map[string]any{"thread_id": nil}.
type TemplateParams struct {
	Name                 string                      `json:"name,omitempty"`
	Title                string                      `json:"title,omitempty"`
	Body                 string                      `json:"body,omitempty"`
	ImageURL             string                      `json:"image_url,omitempty"`
	Data                 map[string]any              `json:"data,omitempty"`
	Actions              []Action                    `json:"actions,omitempty"`
	CollapseID           string                      `json:"collapse_id,omitempty"`
	ThreadID             string                      `json:"thread_id,omitempty"`
	IOSInterruptionLevel string                      `json:"ios_interruption_level,omitempty"`
	AndroidChannelID     string                      `json:"android_channel_id,omitempty"`
	Localized            map[string]LocalizedContent `json:"localized,omitempty"`

	// Extra holds additional fields; a nil value is sent as null (clears the field).
	Extra map[string]any `json:"-"`
}

// MarshalJSON merges Extra.
func (p TemplateParams) MarshalJSON() ([]byte, error) {
	type alias TemplateParams
	return marshalWithExtra(alias(p), p.Extra)
}

// TemplatesService handles /templates.
type TemplatesService struct{ c *Client }

// List returns every template of the project, by name.
func (s *TemplatesService) List(ctx context.Context, opts ...RequestOption) ([]Template, error) {
	var out struct {
		Data []Template `json:"data"`
	}
	if err := s.c.call(ctx, http.MethodGet, "/templates", nil, nil, &out, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// Create creates a template.
func (s *TemplatesService) Create(ctx context.Context, params *TemplateParams, opts ...RequestOption) (*Template, error) {
	return s.write(ctx, http.MethodPost, "/templates", params, opts)
}

// Get returns one template.
func (s *TemplatesService) Get(ctx context.Context, id string, opts ...RequestOption) (*Template, error) {
	return s.write(ctx, http.MethodGet, "/templates/"+escapePath(id), nil, opts)
}

// Update changes the fields params sets (PATCH).
func (s *TemplatesService) Update(ctx context.Context, id string, params *TemplateParams, opts ...RequestOption) (*Template, error) {
	return s.write(ctx, http.MethodPatch, "/templates/"+escapePath(id), params, opts)
}

// Delete deletes a template.
func (s *TemplatesService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	return s.c.call(ctx, http.MethodDelete, "/templates/"+escapePath(id), nil, nil, nil, newRequestConfig(opts))
}

func (s *TemplatesService) write(ctx context.Context, method, path string, params *TemplateParams, opts []RequestOption) (*Template, error) {
	var body any
	if params != nil {
		body = params
	} else if method != http.MethodGet {
		body = TemplateParams{}
	}
	var out Template
	if err := s.c.call(ctx, method, path, nil, body, &out, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	return &out, nil
}
