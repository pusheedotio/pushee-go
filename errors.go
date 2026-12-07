package pushee

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
)

// Sentinel errors. Use errors.Is(err, pushee.ErrNotFound) to check the kind of
// an *APIError, and errors.As to read its details.
var (
	ErrMissingAPIKey    = errors.New("pushee: no API key (pass one to NewClient or set PUSHEE_API_KEY)")
	ErrAuthentication   = errors.New("pushee: authentication failed")     // 401
	ErrQuotaExceeded    = errors.New("pushee: quota exceeded")            // 402
	ErrPermissionDenied = errors.New("pushee: permission denied")         // 403
	ErrMissingScope     = errors.New("pushee: API key lacks a scope")     // 403 with required_scope
	ErrNotFound         = errors.New("pushee: not found")                 // 404
	ErrConflict         = errors.New("pushee: conflict")                  // 409
	ErrValidation       = errors.New("pushee: validation failed")         // 422
	ErrRateLimited      = errors.New("pushee: rate limited")              // 429
	ErrServer           = errors.New("pushee: server error")              // >= 500
	ErrTimeout          = errors.New("pushee: request timed out")         // *ConnectionError with a timeout
	ErrWebhookSignature = errors.New("pushee: invalid webhook signature") // *WebhookSignatureError
)

// APIError is an HTTP error answer of the API (status >= 400).
type APIError struct {
	// StatusCode is the HTTP status.
	StatusCode int
	// Message is the body's "message", or "HTTP <status>" when the body is not JSON.
	Message string
	// Code is the body's "code" (for example "push_limit_reached" on 402), or "".
	Code string
	// RequiredScope is the body's "required_scope" on a 403: the scope the REST
	// key lacks (for example ScopeNotificationsWrite), or "".
	RequiredScope string
	// Errors maps a field to its messages (422 validation errors).
	Errors map[string][]string
	// RetryAfter is the Retry-After header (0 when absent).
	RetryAfter time.Duration
	// Body is the raw response body.
	Body []byte
	// Header holds the response headers.
	Header http.Header
}

func (e *APIError) Error() string {
	s := fmt.Sprintf("pushee: %s (HTTP %d", e.Message, e.StatusCode)
	if e.Code != "" {
		s += ", code " + e.Code
	}
	if e.RequiredScope != "" {
		s += ", requires scope " + e.RequiredScope
	}
	s += ")"
	if len(e.Errors) > 0 {
		keys := make([]string, 0, len(e.Errors))
		for k := range e.Errors {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		s += ": " + strings.Join(keys, ", ")
	}
	return s
}

// Is matches the sentinel error of the status (ErrNotFound for 404, ...). A
// 403 with a RequiredScope matches both ErrPermissionDenied and ErrMissingScope.
func (e *APIError) Is(target error) bool {
	if target == ErrMissingScope {
		return e.StatusCode == 403 && e.RequiredScope != ""
	}
	k := e.kind()
	return k != nil && target == k
}

func (e *APIError) kind() error {
	switch {
	case e.StatusCode == 401:
		return ErrAuthentication
	case e.StatusCode == 402:
		return ErrQuotaExceeded
	case e.StatusCode == 403:
		return ErrPermissionDenied
	case e.StatusCode == 404:
		return ErrNotFound
	case e.StatusCode == 409:
		return ErrConflict
	case e.StatusCode == 422:
		return ErrValidation
	case e.StatusCode == 429:
		return ErrRateLimited
	case e.StatusCode >= 500:
		return ErrServer
	}
	return nil
}

func newAPIError(res *rawResponse) *APIError {
	e := &APIError{
		StatusCode: res.status,
		Message:    fmt.Sprintf("HTTP %d", res.status),
		Body:       res.body,
		Header:     res.header,
	}
	var body struct {
		Message *string             `json:"message"`
		Code    *string             `json:"code"`
		Scope   *string             `json:"required_scope"`
		Errors  map[string][]string `json:"errors"`
	}
	if json.Unmarshal(res.body, &body) == nil {
		if body.Message != nil && *body.Message != "" {
			e.Message = *body.Message
		}
		if body.Code != nil {
			e.Code = *body.Code
		}
		if body.Scope != nil {
			e.RequiredScope = *body.Scope
		}
		e.Errors = body.Errors
	}
	if d, ok := parseRetryAfter(res.header.Get("Retry-After"), time.Now()); ok {
		e.RetryAfter = d
	}
	return e
}

// ConnectionError is a transport failure: no HTTP answer was received
// (network error, timeout). It wraps the cause.
type ConnectionError struct {
	Err     error
	timeout bool
}

func (e *ConnectionError) Error() string {
	if e.timeout {
		return "pushee: request timed out: " + e.Err.Error()
	}
	return "pushee: connection error: " + e.Err.Error()
}

// Unwrap returns the cause.
func (e *ConnectionError) Unwrap() error { return e.Err }

// Timeout reports whether the attempt timed out.
func (e *ConnectionError) Timeout() bool { return e.timeout }

// Is matches ErrTimeout for timeouts.
func (e *ConnectionError) Is(target error) bool { return e.timeout && target == ErrTimeout }

// WebhookSignatureError is returned when a webhook request fails verification.
type WebhookSignatureError struct {
	Reason string
}

func (e *WebhookSignatureError) Error() string {
	return "pushee: invalid webhook signature: " + e.Reason
}

// Is matches ErrWebhookSignature.
func (e *WebhookSignatureError) Is(target error) bool { return target == ErrWebhookSignature }

// IsNotFound reports whether err is a 404 *APIError.
func IsNotFound(err error) bool { return errors.Is(err, ErrNotFound) }

// IsValidation reports whether err is a 422 *APIError.
func IsValidation(err error) bool { return errors.Is(err, ErrValidation) }

// IsRateLimited reports whether err is a 429 *APIError.
func IsRateLimited(err error) bool { return errors.Is(err, ErrRateLimited) }

// IsMissingScope reports whether err is a 403 *APIError because the REST key
// lacks a scope (see APIError.RequiredScope).
func IsMissingScope(err error) bool { return errors.Is(err, ErrMissingScope) }

// IsConflict reports whether err is a 409 *APIError.
func IsConflict(err error) bool { return errors.Is(err, ErrConflict) }

// IsQuotaExceeded reports whether err is a 402 *APIError.
func IsQuotaExceeded(err error) bool { return errors.Is(err, ErrQuotaExceeded) }
