package pushee

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type recorded struct {
	Method  string
	Path    string // escaped path without /api/v1
	Query   string
	Header  http.Header
	Body    string
	Decoded map[string]any
}

type mockServer struct {
	*httptest.Server
	mu       sync.Mutex
	requests []recorded
	handler  func(w http.ResponseWriter, r *http.Request, n int)
}

func newMock(t *testing.T, handler func(w http.ResponseWriter, r *http.Request, n int)) *mockServer {
	t.Helper()
	m := &mockServer{handler: handler}
	m.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		rec := recorded{
			Method: r.Method,
			Path:   strings.TrimPrefix(r.URL.EscapedPath(), "/api/v1"),
			Query:  r.URL.RawQuery,
			Header: r.Header.Clone(),
			Body:   string(b),
		}
		if len(b) > 0 {
			_ = json.Unmarshal(b, &rec.Decoded)
		}
		m.mu.Lock()
		m.requests = append(m.requests, rec)
		n := len(m.requests)
		m.mu.Unlock()
		m.handler(w, r, n)
	}))
	t.Cleanup(m.Close)
	return m
}

func (m *mockServer) all() []recorded {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]recorded(nil), m.requests...)
}

func (m *mockServer) last() recorded {
	all := m.all()
	return all[len(all)-1]
}

func jsonReply(status int, body string) func(w http.ResponseWriter, r *http.Request, n int) {
	return func(w http.ResponseWriter, r *http.Request, n int) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

type sleepRecorder struct {
	mu     sync.Mutex
	delays []time.Duration
}

func (s *sleepRecorder) sleep(ctx context.Context, d time.Duration) error {
	s.mu.Lock()
	s.delays = append(s.delays, d)
	s.mu.Unlock()
	return ctx.Err()
}

func testClient(m *mockServer, opts ...Option) (*Client, *sleepRecorder) {
	c := NewClient("sk_test_secret", append([]Option{withBaseURL(m.URL)}, opts...)...)
	sr := &sleepRecorder{}
	c.sleep = sr.sleep
	c.jitter = func() float64 { return 0.5 }
	return c, sr
}

const notificationJSON = `{"id":"01n","status":"queued","schedule":{"mode":"now","at":null,"time":null,"date":null},"recipient_count":null,"sent_count":0,"failed_count":0,"received_count":0,"opened_count":0,"clicked_count":0,"error_code":null,"created_at":"2026-11-02T09:30:00+00:00","started_at":null,"finished_at":null,"cancelled_at":null,"targeting":{"type":"all"},"title":"Hi","body":null,"future_field":1}`

func TestHeadersAndUserAgent(t *testing.T) {
	m := newMock(t, jsonReply(200, `{"project":"01p"}`))
	c, _ := testClient(m)
	res, err := c.Ping(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if res.Project != "01p" {
		t.Fatalf("project = %q", res.Project)
	}
	r := m.last()
	if r.Method != "GET" || r.Path != "/ping" {
		t.Fatalf("got %s %s", r.Method, r.Path)
	}
	if got := r.Header.Get("Authorization"); got != "Bearer sk_test_secret" {
		t.Errorf("Authorization = %q", got)
	}
	if got := r.Header.Get("Accept"); got != "application/json" {
		t.Errorf("Accept = %q", got)
	}
	if got := r.Header.Get("User-Agent"); got != "pushee-go/"+Version {
		t.Errorf("User-Agent = %q", got)
	}
	if got := r.Header.Get("Content-Type"); got != "" {
		t.Errorf("Content-Type on GET = %q", got)
	}
	if strings.Contains(c.String(), "sk_test") || strings.Contains(c.GoString(), "sk_test") {
		t.Error("String leaks the API key")
	}
}

// withBaseURL points a client at a test server.
func withBaseURL(u string) Option {
	return func(c *Client) { c.baseURL = u + "/api/v1" }
}

func TestDefaultBaseURL(t *testing.T) {
	if got := NewClient("sk").baseURL; got != "https://pushee.io/api/v1" {
		t.Errorf("default = %q", got)
	}
}

func TestMissingAPIKey(t *testing.T) {
	t.Setenv("PUSHEE_API_KEY", "")
	_, err := NewClient("").Ping(context.Background())
	if !errors.Is(err, ErrMissingAPIKey) {
		t.Fatalf("err = %v", err)
	}
	t.Setenv("PUSHEE_API_KEY", "sk_env")
	m := newMock(t, jsonReply(200, `{"project":"p"}`))
	c := NewClient("", withBaseURL(m.URL))
	if _, err := c.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := m.last().Header.Get("Authorization"); got != "Bearer sk_env" {
		t.Errorf("Authorization = %q", got)
	}
}

func TestPathEncoding(t *testing.T) {
	cases := map[string]string{
		"user/42":   "user%2F42",
		"a b+c":     "a%20b%2Bc",
		"x:y@z":     "x%3Ay%40z",
		"ok-_.~09A": "ok-_.~09A",
		"ü":         "%C3%BC",
	}
	for in, want := range cases {
		if got := escapePath(in); got != want {
			t.Errorf("escapePath(%q) = %q, want %q", in, got, want)
		}
	}
	m := newMock(t, jsonReply(200, `{"external_id":"user/42","identity_verified":false,"aliases":{},"subscriber_count":0,"subscribers":[]}`))
	c, _ := testClient(m)
	u, err := c.Users.Get(context.Background(), "user/42")
	if err != nil {
		t.Fatal(err)
	}
	if u.ExternalID != "user/42" {
		t.Errorf("external id = %q", u.ExternalID)
	}
	if p := m.last().Path; p != "/users/user%2F42" {
		t.Errorf("path = %q", p)
	}
}

func TestQueryBuilding(t *testing.T) {
	m := newMock(t, jsonReply(200, `{"data":[],"next_cursor":null}`))
	c, _ := testClient(m)
	_, err := c.Subscribers.List(context.Background(), &SubscriberListParams{
		Limit: 10, IdentityVerified: Bool(false), Platform: "ios", TagKey: "plan", TagValue: "a:b",
	})
	if err != nil {
		t.Fatal(err)
	}
	if q := m.last().Query; q != "identity_verified=false&limit=10&platform=ios&tag_key=plan&tag_value=a%3Ab" {
		t.Errorf("query = %q", q)
	}
	if _, err := c.Notifications.List(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if q := m.last().Query; q != "" {
		t.Errorf("empty params query = %q", q)
	}
}

func TestNotificationCreateBody(t *testing.T) {
	m := newMock(t, jsonReply(202, notificationJSON))
	c, _ := testClient(m)
	var resp Response
	n, err := c.Notifications.Create(context.Background(), &NotificationParams{
		Title:             "Hi",
		Data:              map[string]any{"order_id": "1042"},
		Actions:           []Action{{ID: "track", Title: "Track"}},
		ExternalIDs:       []string{"user-42"},
		Schedule:          ScheduleLocal("09:30", ""),
		ThrottlePerMinute: Int(0),
		Variants:          []NotificationVariant{{}, {Title: "B", Weight: 50}},
		ABTest:            &ABTestParams{Mode: "split"},
		Extra:             map[string]any{"future_flag": true, "body": nil},
	}, CaptureResponse(&resp))
	if err != nil {
		t.Fatal(err)
	}
	if n.ID != "01n" || n.Status != "queued" || n.Targeting.Type != "all" || n.RecipientCount != nil || n.Body != nil {
		t.Errorf("decoded %+v", n)
	}
	if !strings.Contains(string(n.Raw), "future_field") {
		t.Error("Raw misses unknown fields")
	}
	if resp.StatusCode != 202 || resp.Replayed() {
		t.Errorf("response = %+v", resp)
	}
	r := m.last()
	if r.Method != "POST" || r.Path != "/notifications" {
		t.Fatalf("got %s %s", r.Method, r.Path)
	}
	if r.Header.Get("Content-Type") != "application/json" {
		t.Error("missing Content-Type")
	}
	if r.Header.Get("Idempotency-Key") == "" {
		t.Error("no auto idempotency key")
	}
	want := `{"ab_test":{"mode":"split"},"actions":[{"id":"track","title":"Track"}],"body":null,"data":{"order_id":"1042"},"external_ids":["user-42"],"future_flag":true,"schedule":{"mode":"local","time":"09:30"},"throttle_per_minute":0,"title":"Hi","variants":[{},{"title":"B","weight":50}]}`
	if r.Body != want {
		t.Errorf("body\n got %s\nwant %s", r.Body, want)
	}
}

func TestNotificationReplayAndExplicitKey(t *testing.T) {
	m := newMock(t, func(w http.ResponseWriter, r *http.Request, n int) {
		w.Header().Set("Idempotent-Replayed", "true")
		jsonReply(200, notificationJSON)(w, r, n)
	})
	c, _ := testClient(m)
	var resp Response
	if _, err := c.Notifications.Create(context.Background(), &NotificationParams{Title: "Hi", All: true},
		WithIdempotencyKey("order-1042"), CaptureResponse(&resp)); err != nil {
		t.Fatal(err)
	}
	if got := m.last().Header.Get("Idempotency-Key"); got != "order-1042" {
		t.Errorf("key = %q", got)
	}
	if !resp.Replayed() {
		t.Error("Replayed() = false")
	}
}

func TestErrorMapping(t *testing.T) {
	cases := []struct {
		status   int
		body     string
		sentinel error
		message  string
		code     string
	}{
		{401, `{"message":"Unauthenticated."}`, ErrAuthentication, "Unauthenticated.", ""},
		{402, `{"message":"Monthly push limit reached.","code":"push_limit_reached"}`, ErrQuotaExceeded, "Monthly push limit reached.", "push_limit_reached"},
		{403, `{"message":"Forbidden."}`, ErrPermissionDenied, "Forbidden.", ""},
		{404, `{"message":"Not found."}`, ErrNotFound, "Not found.", ""},
		{409, `{"message":"Already decided.","code":"already_decided"}`, ErrConflict, "Already decided.", "already_decided"},
		{422, `{"message":"Bad.","errors":{"targeting":["Bad."]}}`, ErrValidation, "Bad.", ""},
		{413, `<html>too large</html>`, nil, "HTTP 413", ""},
	}
	for _, tc := range cases {
		m := newMock(t, jsonReply(tc.status, tc.body))
		c, _ := testClient(m)
		_, err := c.Notifications.Get(context.Background(), "01n")
		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("%d: not an *APIError: %v", tc.status, err)
		}
		if apiErr.StatusCode != tc.status || apiErr.Message != tc.message || apiErr.Code != tc.code {
			t.Errorf("%d: got %+v", tc.status, apiErr)
		}
		if tc.sentinel != nil && !errors.Is(err, tc.sentinel) {
			t.Errorf("%d: errors.Is(%v) = false", tc.status, tc.sentinel)
		}
		if tc.status == 422 && len(apiErr.Errors["targeting"]) != 1 {
			t.Errorf("422 errors = %v", apiErr.Errors)
		}
		if strings.Contains(err.Error(), "sk_test") {
			t.Error("error leaks the API key")
		}
	}
	if !IsNotFound(&APIError{StatusCode: 404}) || IsNotFound(errors.New("x")) {
		t.Error("IsNotFound")
	}
}

func TestRetryOn429HonoursRetryAfter(t *testing.T) {
	m := newMock(t, func(w http.ResponseWriter, r *http.Request, n int) {
		if n == 1 {
			w.Header().Set("Retry-After", "3")
			jsonReply(429, `{"message":"Too Many Attempts."}`)(w, r, n)
			return
		}
		jsonReply(202, notificationJSON)(w, r, n)
	})
	c, sr := testClient(m)
	if _, err := c.Notifications.Create(context.Background(), &NotificationParams{Title: "Hi", All: true}); err != nil {
		t.Fatal(err)
	}
	reqs := m.all()
	if len(reqs) != 2 {
		t.Fatalf("attempts = %d", len(reqs))
	}
	if len(sr.delays) != 1 || sr.delays[0] != 3*time.Second {
		t.Errorf("delays = %v", sr.delays)
	}
	k1, k2 := reqs[0].Header.Get("Idempotency-Key"), reqs[1].Header.Get("Idempotency-Key")
	if k1 == "" || k1 != k2 {
		t.Errorf("keys differ: %q %q", k1, k2)
	}
}

func TestRetryAfterAboveMaxIsImmediate(t *testing.T) {
	m := newMock(t, func(w http.ResponseWriter, r *http.Request, n int) {
		w.Header().Set("Retry-After", "3600")
		jsonReply(429, `{"message":"Too Many Attempts."}`)(w, r, n)
	})
	c, sr := testClient(m)
	_, err := c.Imports.Create(context.Background(), &ImportParams{Platform: "ios", AppIdentifier: "a", CSV: "x"})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || !IsRateLimited(err) {
		t.Fatalf("err = %v", err)
	}
	if apiErr.RetryAfter != time.Hour {
		t.Errorf("RetryAfter = %v", apiErr.RetryAfter)
	}
	if len(m.all()) != 1 || len(sr.delays) != 0 {
		t.Errorf("attempts = %d, sleeps = %v", len(m.all()), sr.delays)
	}
}

func TestRetryOn503(t *testing.T) {
	flaky := func(w http.ResponseWriter, r *http.Request, n int) {
		if n < 3 {
			jsonReply(503, `{"message":"Unavailable"}`)(w, r, n)
			return
		}
		jsonReply(200, notificationJSON)(w, r, n)
	}
	t.Run("GET retries with backoff", func(t *testing.T) {
		m := newMock(t, flaky)
		c, sr := testClient(m)
		if _, err := c.Notifications.Get(context.Background(), "01n"); err != nil {
			t.Fatal(err)
		}
		if len(m.all()) != 3 {
			t.Errorf("attempts = %d", len(m.all()))
		}
		if want := []time.Duration{500 * time.Millisecond, time.Second}; len(sr.delays) != 2 || sr.delays[0] != want[0] || sr.delays[1] != want[1] {
			t.Errorf("delays = %v, want %v", sr.delays, want)
		}
	})
	t.Run("POST without key does not retry", func(t *testing.T) {
		m := newMock(t, flaky)
		c, _ := testClient(m)
		_, err := c.Notifications.Cancel(context.Background(), "01n")
		if !errors.Is(err, ErrServer) {
			t.Fatalf("err = %v", err)
		}
		if len(m.all()) != 1 {
			t.Errorf("attempts = %d", len(m.all()))
		}
	})
	t.Run("notifications.create retries with the same key", func(t *testing.T) {
		m := newMock(t, flaky)
		c, _ := testClient(m)
		if _, err := c.Notifications.Create(context.Background(), &NotificationParams{Title: "Hi", All: true}); err != nil {
			t.Fatal(err)
		}
		reqs := m.all()
		if len(reqs) != 3 {
			t.Fatalf("attempts = %d", len(reqs))
		}
		key := reqs[0].Header.Get("Idempotency-Key")
		for _, r := range reqs {
			if r.Header.Get("Idempotency-Key") != key || key == "" {
				t.Errorf("key changed: %q vs %q", r.Header.Get("Idempotency-Key"), key)
			}
		}
	})
	t.Run("gives up after max retries", func(t *testing.T) {
		m := newMock(t, jsonReply(503, `{"message":"down"}`))
		c, _ := testClient(m, WithMaxRetries(1))
		_, err := c.Subscribers.Get(context.Background(), "s")
		if !errors.Is(err, ErrServer) || len(m.all()) != 2 {
			t.Errorf("err = %v, attempts = %d", err, len(m.all()))
		}
	})
}

func TestTimeoutIsConnectionError(t *testing.T) {
	m := newMock(t, func(w http.ResponseWriter, r *http.Request, n int) {
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	})
	c, _ := testClient(m, WithTimeout(20*time.Millisecond), WithMaxRetries(1))
	_, err := c.Notifications.Get(context.Background(), "01n")
	var ce *ConnectionError
	if !errors.As(err, &ce) || !ce.Timeout() || !errors.Is(err, ErrTimeout) {
		t.Fatalf("err = %v", err)
	}
	if len(m.all()) != 2 {
		t.Errorf("attempts = %d (GET should retry once)", len(m.all()))
	}
}

func TestPaginationWalksPages(t *testing.T) {
	m := newMock(t, func(w http.ResponseWriter, r *http.Request, n int) {
		switch r.URL.Query().Get("cursor") {
		case "":
			jsonReply(200, `{"data":[`+strings.Replace(notificationJSON, `"01n"`, `"a"`, 1)+`,`+strings.Replace(notificationJSON, `"01n"`, `"b"`, 1)+`],"next_cursor":"b"}`)(w, r, n)
		case "b":
			jsonReply(200, `{"data":[],"next_cursor":"b2"}`)(w, r, n)
		case "b2":
			jsonReply(200, `{"data":[`+strings.Replace(notificationJSON, `"01n"`, `"c"`, 1)+`],"next_cursor":null}`)(w, r, n)
		default:
			jsonReply(404, `{"message":"Not found."}`)(w, r, n)
		}
	})
	c, _ := testClient(m)
	all, err := c.Notifications.ListAll(context.Background(), &NotificationListParams{Limit: 2, Status: "sent"})
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, n := range all {
		ids = append(ids, n.ID)
	}
	if strings.Join(ids, ",") != "a,b,c" {
		t.Errorf("ids = %v", ids)
	}
	reqs := m.all()
	if len(reqs) != 3 {
		t.Fatalf("pages = %d", len(reqs))
	}
	if reqs[1].Query != "cursor=b&limit=2&status=sent" {
		t.Errorf("second page query = %q", reqs[1].Query)
	}

	page, err := c.Notifications.List(context.Background(), nil)
	if err != nil || !page.HasMore() || *page.NextCursor != "b" {
		t.Errorf("page = %+v, err = %v", page, err)
	}
}

func TestIterStopsOnError(t *testing.T) {
	m := newMock(t, jsonReply(401, `{"message":"Unauthenticated."}`))
	c, _ := testClient(m)
	it := c.Subscribers.Iter(context.Background(), nil)
	if it.Next() {
		t.Fatal("Next() = true")
	}
	if !errors.Is(it.Err(), ErrAuthentication) {
		t.Errorf("Err = %v", it.Err())
	}
}

func TestImportErrorsReturnsCSV(t *testing.T) {
	csv := "row,onesignal_id,reason,message\n4,9b2f-0003,missing_token,\"The row has no push token (identifier).\"\n"
	m := newMock(t, func(w http.ResponseWriter, r *http.Request, n int) {
		w.Header().Set("Content-Type", "text/csv; charset=UTF-8")
		_, _ = io.WriteString(w, csv)
	})
	c, _ := testClient(m)
	got, err := c.Imports.Errors(context.Background(), "01imp")
	if err != nil {
		t.Fatal(err)
	}
	if got != csv {
		t.Errorf("csv = %q", got)
	}
	if p := m.last().Path; p != "/imports/01imp/errors" {
		t.Errorf("path = %q", p)
	}
}

func TestContextCancelStopsRetries(t *testing.T) {
	m := newMock(t, jsonReply(503, `{"message":"down"}`))
	c := NewClient("sk", withBaseURL(m.URL))
	ctx, cancel := context.WithCancel(context.Background())
	c.sleep = func(context.Context, time.Duration) error { cancel(); return context.Canceled }
	_, err := c.Notifications.Get(ctx, "01n")
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v", err)
	}
}

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if d, ok := parseRetryAfter("5", now); !ok || d != 5*time.Second {
		t.Errorf("seconds: %v %v", d, ok)
	}
	if d, ok := parseRetryAfter(now.Add(10*time.Second).Format(http.TimeFormat), now); !ok || d != 10*time.Second {
		t.Errorf("date: %v %v", d, ok)
	}
	if _, ok := parseRetryAfter("soon", now); ok {
		t.Error("garbage parsed")
	}
}

func TestIdempotencyKeyIsUUIDv4(t *testing.T) {
	k := newIdempotencyKey()
	if len(k) != 36 || k[14] != '4' || !strings.ContainsRune("89ab", rune(k[19])) {
		t.Errorf("key = %q", k)
	}
	if k == newIdempotencyKey() {
		t.Error("keys repeat")
	}
}
