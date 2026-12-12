// Package pushee is the Go server SDK for the Pushee REST API (/api/v1).
//
// Create a client with a REST key (sk_...):
//
//	client := pushee.NewClient("sk_...")
//	n, err := client.Notifications.Create(ctx, &pushee.NotificationParams{
//		Title: "Hello",
//		All:   true,
//	})
//
// Keep the REST key on your server. The package also verifies webhook
// signatures (VerifyWebhook, ConstructWebhookEvent) and computes identity
// hashes (IdentityHash).
package pushee

import (
	"context"
	"math/rand"
	"net/http"
	"os"
	"time"
)

// Version is the SDK version, sent in the User-Agent header.
const Version = "1.3.0"

// apiURL is the Pushee REST API every request goes to.
const apiURL = "https://pushee.io/api/v1"

// Defaults used by NewClient.
const (
	DefaultTimeout       = 30 * time.Second
	DefaultMaxRetries    = 2
	DefaultMaxRetryDelay = 60 * time.Second
)

// Client talks to the Pushee REST API. It is safe for concurrent use.
type Client struct {
	Notifications *NotificationsService
	Templates     *TemplatesService
	Segments      *SegmentsService
	Subscribers   *SubscribersService
	Users         *UsersService
	Events        *EventsService
	Webhooks      *WebhooksService
	Imports       *ImportsService
	SMS           *SMSService

	Media                *MediaService
	Recurrences          *RecurrencesService
	InAppMessages        *InAppMessagesService
	Inbox                *InboxService
	SubscriberOperations *SubscriberOperationsService
	WhatsApp             *WhatsAppService
	Journeys             *JourneysService
	Emails               *EmailsService
	EmailContacts        *EmailContactsService
	LiveActivities       *LiveActivitiesService
	Attributes           *AttributesService

	apiKey        string
	baseURL       string // apiURL; replaced in tests
	httpClient    *http.Client
	timeout       time.Duration
	maxRetries    int
	maxRetryDelay time.Duration
	userAgent     string

	// sleep waits between retries. Replaced in tests.
	sleep func(ctx context.Context, d time.Duration) error
	// jitter returns a number in [0, 1). Replaced in tests.
	jitter func() float64
}

// Option configures a Client.
type Option func(*Client)

// WithHTTPClient sets the *http.Client used for requests (proxies, custom
// transports, tests). Its own Timeout still applies; WithTimeout is applied per
// attempt on top of it.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// WithTimeout sets the timeout of one attempt (default 30 s). 0 disables it.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.timeout = d }
}

// WithMaxRetries sets how often a failed request is retried (default 2, so up
// to 3 attempts). 0 disables retries.
func WithMaxRetries(n int) Option {
	return func(c *Client) {
		if n >= 0 {
			c.maxRetries = n
		}
	}
}

// WithMaxRetryDelay sets the longest Retry-After the client waits for (default
// 60 s). A longer Retry-After returns the error at once instead of waiting.
func WithMaxRetryDelay(d time.Duration) Option {
	return func(c *Client) { c.maxRetryDelay = d }
}

// WithUserAgent appends a product token to the User-Agent header.
func WithUserAgent(ua string) Option {
	return func(c *Client) {
		if ua != "" {
			c.userAgent = "pushee-go/" + Version + " " + ua
		}
	}
}

// NewClient returns a client for the REST key apiKey. An empty apiKey falls
// back to the environment variable PUSHEE_API_KEY. Requests fail with
// ErrMissingAPIKey when there is no key.
func NewClient(apiKey string, opts ...Option) *Client {
	if apiKey == "" {
		apiKey = os.Getenv("PUSHEE_API_KEY")
	}
	c := &Client{
		apiKey:        apiKey,
		baseURL:       apiURL,
		httpClient:    &http.Client{},
		timeout:       DefaultTimeout,
		maxRetries:    DefaultMaxRetries,
		maxRetryDelay: DefaultMaxRetryDelay,
		userAgent:     "pushee-go/" + Version,
		sleep:         sleepContext,
		jitter:        rand.Float64,
	}
	for _, o := range opts {
		o(c)
	}
	c.Notifications = &NotificationsService{c}
	c.Templates = &TemplatesService{c}
	c.Segments = &SegmentsService{c}
	c.Subscribers = &SubscribersService{c}
	c.Users = &UsersService{c}
	c.Events = &EventsService{c}
	c.Webhooks = &WebhooksService{c}
	c.Imports = &ImportsService{c}
	c.SMS = &SMSService{c: c, Subscribers: &SMSSubscribersService{c}}
	c.Media = &MediaService{c}
	c.Recurrences = &RecurrencesService{c}
	c.InAppMessages = &InAppMessagesService{c}
	c.Inbox = &InboxService{c}
	c.SubscriberOperations = &SubscriberOperationsService{c}
	c.WhatsApp = &WhatsAppService{c: c, Subscribers: &WhatsAppSubscribersService{c}}
	c.Journeys = &JourneysService{c}
	c.Emails = &EmailsService{c}
	c.EmailContacts = &EmailContactsService{c}
	c.LiveActivities = &LiveActivitiesService{c}
	c.Attributes = &AttributesService{c}
	return c
}

// String never shows the API key.
func (c *Client) String() string { return "pushee.Client{}" }

// GoString never shows the API key.
func (c *Client) GoString() string { return c.String() }

// PingResult is the answer of GET /ping.
type PingResult struct {
	Project string `json:"project"`
}

// Ping checks the REST key and returns the id of its project.
func (c *Client) Ping(ctx context.Context, opts ...RequestOption) (*PingResult, error) {
	var out PingResult
	if err := c.call(ctx, http.MethodGet, "/ping", nil, nil, &out, newRequestConfig(opts)); err != nil {
		return nil, err
	}
	return &out, nil
}

func sleepContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// Ptr returns a pointer to v, for optional fields.
func Ptr[T any](v T) *T { return &v }

// String returns a pointer to s.
func String(s string) *string { return &s }

// Int returns a pointer to i.
func Int(i int) *int { return &i }

// Bool returns a pointer to b.
func Bool(b bool) *bool { return &b }

// Float64 returns a pointer to f.
func Float64(f float64) *float64 { return &f }
