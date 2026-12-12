package pushee

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// RequestOption changes a single request.
type RequestOption func(*requestConfig)

type requestConfig struct {
	idempotencyKey string
	headers        http.Header
	response       *Response
}

// Response describes the HTTP answer of a call. Pass one with CaptureResponse
// to read the status code and headers.
type Response struct {
	StatusCode int
	Header     http.Header
}

// Replayed reports whether the answer is an idempotent replay
// (Idempotent-Replayed: true): the request was already processed earlier.
func (r *Response) Replayed() bool {
	return r != nil && strings.EqualFold(r.Header.Get("Idempotent-Replayed"), "true")
}

// WithIdempotencyKey sends Idempotency-Key. Notifications.Create generates a
// random key when none is given, so automatic retries never send twice. A POST
// carrying a key is retried on 5xx and network errors as well.
func WithIdempotencyKey(key string) RequestOption {
	return func(rc *requestConfig) { rc.idempotencyKey = key }
}

// WithHeader adds a header to the request.
func WithHeader(key, value string) RequestOption {
	return func(rc *requestConfig) {
		if rc.headers == nil {
			rc.headers = http.Header{}
		}
		rc.headers.Add(key, value)
	}
}

// CaptureResponse stores the status code and headers of the final HTTP answer
// in r (also when the call returns an *APIError).
func CaptureResponse(r *Response) RequestOption {
	return func(rc *requestConfig) { rc.response = r }
}

func newRequestConfig(opts []RequestOption) *requestConfig {
	rc := &requestConfig{}
	for _, o := range opts {
		if o != nil {
			o(rc)
		}
	}
	return rc
}

type rawResponse struct {
	status int
	header http.Header
	body   []byte
}

// call sends a request and decodes a JSON answer into out (when not nil).
func (c *Client) call(ctx context.Context, method, path string, query url.Values, body any, out any, rc *requestConfig) error {
	res, err := c.do(ctx, method, path, query, body, rc)
	if err != nil {
		return err
	}
	if out == nil || len(bytes.TrimSpace(res.body)) == 0 {
		return nil
	}
	if err := json.Unmarshal(res.body, out); err != nil {
		return fmt.Errorf("pushee: decoding %s %s response: %w", method, path, err)
	}
	return nil
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, body any, rc *requestConfig) (*rawResponse, error) {
	if c.apiKey == "" {
		return nil, ErrMissingAPIKey
	}
	if rc == nil {
		rc = &requestConfig{}
	}
	var payload []byte
	if body != nil {
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return nil, fmt.Errorf("pushee: encoding request body: %w", err)
		}
	}
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	safe := method != http.MethodPost || rc.idempotencyKey != ""

	for attempt := 0; ; attempt++ {
		res, err := c.attempt(ctx, method, u, payload, rc)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			var ce *ConnectionError
			if !errors.As(err, &ce) || !safe || attempt >= c.maxRetries {
				return nil, err
			}
			if serr := c.sleep(ctx, c.backoff(attempt)); serr != nil {
				return nil, serr
			}
			continue
		}
		if rc.response != nil {
			rc.response.StatusCode = res.status
			rc.response.Header = res.header
		}
		if res.status < 300 {
			return res, nil
		}
		apiErr := newAPIError(res)
		retryable := res.status == http.StatusTooManyRequests ||
			(safe && (res.status == 500 || res.status == 502 || res.status == 503 || res.status == 504))
		if !retryable || attempt >= c.maxRetries {
			return nil, apiErr
		}
		delay, ok := parseRetryAfter(res.header.Get("Retry-After"), time.Now())
		if ok {
			if delay > c.maxRetryDelay {
				return nil, apiErr
			}
		} else {
			delay = c.backoff(attempt)
		}
		if serr := c.sleep(ctx, delay); serr != nil {
			return nil, serr
		}
	}
}

func (c *Client) attempt(ctx context.Context, method, u string, payload []byte, rc *requestConfig) (*rawResponse, error) {
	actx, cancel := ctx, context.CancelFunc(func() {})
	if c.timeout > 0 {
		actx, cancel = context.WithTimeout(ctx, c.timeout)
	}
	defer cancel()

	var bodyReader io.Reader
	if payload != nil {
		bodyReader = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(actx, method, u, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("pushee: building request: %w", err)
	}
	for k, vs := range rc.headers {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if rc.idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", rc.idempotencyKey)
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, &ConnectionError{Err: err, timeout: isTimeout(err, ctx, actx)}
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, &ConnectionError{Err: err, timeout: isTimeout(err, ctx, actx)}
	}
	return &rawResponse{status: res.StatusCode, header: res.Header, body: b}, nil
}

func isTimeout(err error, parent, attempt context.Context) bool {
	if parent.Err() == nil && errors.Is(attempt.Err(), context.DeadlineExceeded) {
		return true
	}
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}

// backoff is min(0.5 s * 2^attempt, 8 s) with +-25% jitter.
func (c *Client) backoff(attempt int) time.Duration {
	base := math.Min(0.5*math.Pow(2, float64(attempt)), 8)
	factor := 0.75 + 0.5*c.jitter()
	return time.Duration(base * factor * float64(time.Second))
}

// parseRetryAfter reads delta seconds or an HTTP date.
func parseRetryAfter(v string, now time.Time) (time.Duration, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0, false
	}
	if secs, err := strconv.ParseFloat(v, 64); err == nil {
		if secs < 0 {
			secs = 0
		}
		return time.Duration(secs * float64(time.Second)), true
	}
	if t, err := http.ParseTime(v); err == nil {
		d := t.Sub(now)
		if d < 0 {
			d = 0
		}
		return d, true
	}
	return 0, false
}

// escapePath percent-encodes a path segment like PHP's rawurlencode: every
// byte except A-Z a-z 0-9 - _ . ~ is encoded, "/" included.
func escapePath(s string) string {
	const hexChars = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ('A' <= ch && ch <= 'Z') || ('a' <= ch && ch <= 'z') || ('0' <= ch && ch <= '9') ||
			ch == '-' || ch == '_' || ch == '.' || ch == '~' {
			b.WriteByte(ch)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hexChars[ch>>4])
		b.WriteByte(hexChars[ch&15])
	}
	return b.String()
}

func newIdempotencyKey() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand does not fail on supported platforms; fall back to time.
		return fmt.Sprintf("pushee-go-%d", time.Now().UnixNano())
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	h := hex.EncodeToString(b[:])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

// query helpers

type queryBuilder struct{ v url.Values }

func newQuery() *queryBuilder { return &queryBuilder{v: url.Values{}} }

func (q *queryBuilder) str(k, v string) *queryBuilder {
	if v != "" {
		q.v.Set(k, v)
	}
	return q
}

func (q *queryBuilder) int(k string, v int) *queryBuilder {
	if v != 0 {
		q.v.Set(k, strconv.Itoa(v))
	}
	return q
}

func (q *queryBuilder) boolPtr(k string, v *bool) *queryBuilder {
	if v != nil {
		q.v.Set(k, strconv.FormatBool(*v))
	}
	return q
}

// marshalWithExtra marshals v (a type without its own MarshalJSON) and merges
// extra on top. A nil value in extra is sent as JSON null.
func marshalWithExtra(v any, extra map[string]any) ([]byte, error) {
	b, err := json.Marshal(v)
	if err != nil || len(extra) == 0 {
		return b, err
	}
	m := map[string]json.RawMessage{}
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	for k, x := range extra {
		xb, err := json.Marshal(x)
		if err != nil {
			return nil, err
		}
		m[k] = xb
	}
	return json.Marshal(m)
}

// callOne decodes a JSON object answer into a new T.
func callOne[T any](ctx context.Context, c *Client, method, path string, query url.Values, body any, rc *requestConfig) (*T, error) {
	var out T
	if err := c.call(ctx, method, path, query, body, &out, rc); err != nil {
		return nil, err
	}
	return &out, nil
}

// callData decodes the "data" member of a {"data": {...}} answer into a new T.
func callData[T any](ctx context.Context, c *Client, method, path string, query url.Values, body any, rc *requestConfig) (*T, error) {
	var env struct {
		Data T `json:"data"`
	}
	if err := c.call(ctx, method, path, query, body, &env, rc); err != nil {
		return nil, err
	}
	return &env.Data, nil
}

// withIdempotencyKey returns the request config of opts with a random
// Idempotency-Key when none was given.
func withIdempotencyKey(opts []RequestOption) *requestConfig {
	rc := newRequestConfig(opts)
	if rc.idempotencyKey == "" {
		rc.idempotencyKey = newIdempotencyKey()
	}
	return rc
}

// keepRaw unmarshals b into a (the alias type of a response struct) and
// returns a copy of b for its Raw field.
func keepRaw(b []byte, a any) (json.RawMessage, error) {
	if err := json.Unmarshal(b, a); err != nil {
		return nil, err
	}
	return append(json.RawMessage(nil), b...), nil
}
