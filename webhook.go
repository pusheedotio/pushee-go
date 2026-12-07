package pushee

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// DefaultWebhookTolerance is the largest accepted distance between the
// signature timestamp and the current time.
const DefaultWebhookTolerance = 300 * time.Second

// WebhookSignatureHeader is the header that carries the signature.
const WebhookSignatureHeader = "Pushee-Signature"

// WebhookEvent is the body of a webhook request.
type WebhookEvent struct {
	ID        string          `json:"id"`
	Type      string          `json:"type"`
	CreatedAt time.Time       `json:"created_at"`
	ProjectID string          `json:"project_id"`
	Data      json.RawMessage `json:"data"`
}

// WebhookOption changes webhook verification.
type WebhookOption func(*webhookOptions)

type webhookOptions struct {
	tolerance time.Duration
	now       time.Time
}

// WebhookTolerance sets the accepted clock distance (default 300 s). Values
// <= 0 are ignored.
func WebhookTolerance(d time.Duration) WebhookOption {
	return func(o *webhookOptions) {
		if d > 0 {
			o.tolerance = d
		}
	}
}

// WebhookNow sets the current time used for the timestamp check (tests).
func WebhookNow(t time.Time) WebhookOption {
	return func(o *webhookOptions) { o.now = t }
}

// VerifyWebhook checks the Pushee-Signature header of a webhook request
// against the raw body and the endpoint's secret (whsec_..., as shown). It
// returns nil when any v1 signature matches and the timestamp is within the
// tolerance, otherwise a *WebhookSignatureError (errors.Is ErrWebhookSignature).
//
// Pass the raw request body, before any JSON parsing.
func VerifyWebhook(payload []byte, header, secret string, opts ...WebhookOption) error {
	o := webhookOptions{tolerance: DefaultWebhookTolerance}
	for _, opt := range opts {
		opt(&o)
	}
	if o.now.IsZero() {
		o.now = time.Now()
	}
	if secret == "" {
		return &WebhookSignatureError{Reason: "no secret"}
	}

	var ts string
	var sigs []string
	for _, part := range strings.Split(header, ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}
		switch strings.TrimSpace(k) {
		case "t":
			ts = strings.TrimSpace(v)
		case "v1":
			sigs = append(sigs, strings.TrimSpace(v))
		}
	}
	if ts == "" || !allDigits(ts) {
		return &WebhookSignatureError{Reason: "missing or invalid timestamp"}
	}
	t, err := strconv.ParseInt(ts, 10, 64)
	if err != nil {
		return &WebhookSignatureError{Reason: "missing or invalid timestamp"}
	}
	diff := o.now.Unix() - t
	if diff < 0 {
		diff = -diff
	}
	if diff > int64(o.tolerance/time.Second) {
		return &WebhookSignatureError{Reason: "timestamp outside the tolerance"}
	}
	if len(sigs) == 0 {
		return &WebhookSignatureError{Reason: "no v1 signature"}
	}
	expected := []byte(computeSignature(secret, ts, payload))
	for _, sig := range sigs {
		if hmac.Equal(expected, []byte(sig)) {
			return nil
		}
	}
	return &WebhookSignatureError{Reason: "no matching signature"}
}

// ConstructWebhookEvent verifies the request like VerifyWebhook and parses the
// event. Invalid JSON is a *WebhookSignatureError as well.
func ConstructWebhookEvent(payload []byte, header, secret string, opts ...WebhookOption) (*WebhookEvent, error) {
	if err := VerifyWebhook(payload, header, secret, opts...); err != nil {
		return nil, err
	}
	var ev WebhookEvent
	if err := json.Unmarshal(payload, &ev); err != nil {
		return nil, &WebhookSignatureError{Reason: "invalid JSON: " + err.Error()}
	}
	return &ev, nil
}

// SignWebhook returns a Pushee-Signature header value for payload, for tests
// of your webhook handler.
func SignWebhook(payload []byte, secret string, t time.Time) string {
	ts := strconv.FormatInt(t.Unix(), 10)
	return "t=" + ts + ",v1=" + computeSignature(secret, ts, payload)
}

// IdentityHash returns the identity_hash for an external id: lowercase hex
// HMAC-SHA256 of externalID keyed with the project's identity secret. Give it
// to the signed-in user's app, which sends it with the external id.
func IdentityHash(externalID, identitySecret string) string {
	m := hmac.New(sha256.New, []byte(identitySecret))
	m.Write([]byte(externalID))
	return hex.EncodeToString(m.Sum(nil))
}

func computeSignature(secret, ts string, payload []byte) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(ts))
	m.Write([]byte("."))
	m.Write(payload)
	return hex.EncodeToString(m.Sum(nil))
}

func allDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return s != ""
}
