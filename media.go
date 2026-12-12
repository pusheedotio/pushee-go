package pushee

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
)

// MaxMediaSize is the largest image POST /media accepts (5 MiB).
const MaxMediaSize = 5 << 20

// Media is an uploaded image.
type Media struct {
	// URL is the public https URL of the image; use it as image_url.
	URL string `json:"url"`
}

// MediaService handles /media.
type MediaService struct{ c *Client }

// Upload uploads an image (JPEG, PNG, GIF or WebP, at most 5 MiB; the type is
// read from the bytes) and returns its public URL, for example for
// NotificationParams.ImageURL.
func (s *MediaService) Upload(ctx context.Context, image []byte, opts ...RequestOption) (*Media, error) {
	return s.UploadData(ctx, base64.StdEncoding.EncodeToString(image), opts...)
}

// UploadReader reads the image from r and uploads it like Upload. It reads
// at most MaxMediaSize+1 bytes; a larger image is refused before sending.
func (s *MediaService) UploadReader(ctx context.Context, r io.Reader, opts ...RequestOption) (*Media, error) {
	b, err := io.ReadAll(io.LimitReader(r, MaxMediaSize+1))
	if err != nil {
		return nil, fmt.Errorf("pushee: reading image: %w", err)
	}
	if len(b) > MaxMediaSize {
		return nil, fmt.Errorf("pushee: image is larger than %d bytes", MaxMediaSize)
	}
	return s.Upload(ctx, b, opts...)
}

// UploadData uploads an image that is already base64 encoded, plain or as a
// data: URL ("data:image/png;base64,...").
func (s *MediaService) UploadData(ctx context.Context, data string, opts ...RequestOption) (*Media, error) {
	body := struct {
		Data string `json:"data"`
	}{data}
	return callOne[Media](ctx, s.c, http.MethodPost, "/media", nil, body, newRequestConfig(opts))
}
