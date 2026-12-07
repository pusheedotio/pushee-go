# pushee-go

[![CI](https://github.com/pusheedotio/pushee-go/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/pusheedotio/pushee-go/actions/workflows/ci.yml)

The Go server SDK for the [Pushee](https://pushee.io) REST API (`/api/v1`). Standard library only, Go 1.21+.

Use it on your server with a REST key (`sk_...`). Never ship the REST key in an app or a web page.

## Install

```bash
go get github.com/pusheedotio/pushee-go
```

## Configure

```go
import pushee "github.com/pusheedotio/pushee-go"

client := pushee.NewClient("sk_your_rest_key")
```

| Option | Default | Meaning |
| --- | --- | --- |
| `WithTimeout(d)` | 30 s | Timeout of one attempt (0 disables it) |
| `WithMaxRetries(n)` | 2 | Retries after the first attempt (up to 3 attempts) |
| `WithMaxRetryDelay(d)` | 60 s | Longest `Retry-After` the client waits for |
| `WithHTTPClient(hc)` | `&http.Client{}` | Proxies, custom transports, tests |
| `WithUserAgent(s)` | | Appended to `User-Agent: pushee-go/1.0.0` |

An empty API key falls back to `$PUSHEE_API_KEY`. Every method takes a `context.Context` first and accepts per-request options (`WithIdempotencyKey`, `WithHeader`, `CaptureResponse`).

## Notifications

```go
ctx := context.Background()

n, err := client.Notifications.Create(ctx, &pushee.NotificationParams{
	Title:       "Order shipped",
	Body:        "Your order #1042 is on its way.",
	Data:        map[string]any{"order_id": "1042"},
	Actions:     []pushee.Action{{ID: "track", Title: "Track"}},
	ExternalIDs: []string{"user-42"},
	Schedule:    pushee.ScheduleAt(time.Now().Add(time.Hour)),
})

n, err = client.Notifications.Get(ctx, n.ID)
n, err = client.Notifications.Cancel(ctx, n.ID)
n, err = client.Notifications.PickWinner(ctx, abTestID, "B") // "" sends the current leader
page, err := client.Notifications.List(ctx, &pushee.NotificationListParams{Status: "sent", Limit: 50})
```

Targeting: set exactly one of `All`, `SubscriberIDs`, `ExternalIDs`, `SegmentID` or `Filters`. A/B tests use `Variants` and `ABTest`. Fields the struct does not know yet go in `Extra`; they are merged into the JSON body (a `nil` value is sent as `null`):

```go
&pushee.NotificationParams{Title: "Hi", All: true, Extra: map[string]any{"new_field": "x"}}
```

Responses keep the JSON they came from in `Raw`, so new response fields are readable before the struct has them.

## Templates and segments

```go
tpl, err := client.Templates.Create(ctx, &pushee.TemplateParams{Name: "Order shipped", Title: "Your order shipped"})
tpl, err = client.Templates.Update(ctx, tpl.ID, &pushee.TemplateParams{
	Body:  "Track it in the app.",
	Extra: map[string]any{"thread_id": nil}, // clears thread_id
})
list, err := client.Templates.List(ctx)
err = client.Templates.Delete(ctx, tpl.ID)

seg, err := client.Segments.Create(ctx, &pushee.SegmentParams{
	Name: "Pro users in Germany",
	Definition: &pushee.SegmentDefinition{Match: "all", Rules: []pushee.SegmentRule{
		{Field: "tag:plan", Op: "eq", Value: "pro"},
		{Field: "country", Op: "in", Value: []string{"DE"}},
	}},
})
seg, err = client.Segments.Get(ctx, seg.ID) // with EstimatedCount
```

## Subscribers and users

```go
sub, err := client.Subscribers.Get(ctx, "01j...")
sub, err = client.Subscribers.UpdateTags(ctx, sub.ID, map[string]any{"plan": "pro", "seats": 25, "beta": nil}) // nil removes
sub, err = client.Subscribers.SetExternalID(ctx, sub.ID, pushee.String("customer-7"))                       // nil clears
res, err := client.Subscribers.Lookup(ctx, &pushee.SubscriberLookupParams{ExternalIDs: []string{"user-42"}, VerifiedOnly: true})
err = client.Subscribers.Delete(ctx, sub.ID)

user, err := client.Users.Get(ctx, "user/42") // path-encoded as user%2F42
aliases, err := client.Users.UpdateAliases(ctx, "user-42", map[string]any{"crm_id": "C-1009"})
export, err := client.Users.Export(ctx, "user-42")
erasure, err := client.Users.Erase(ctx, "user-42")
erasure, err = client.Users.GetErasure(ctx, erasure.ID) // poll until Status == "completed"
```

## Events, webhooks, imports, ping

```go
_, err = client.Events.Record(ctx, []pushee.Event{
	{Name: "purchase", ExternalID: "user-42", Value: pushee.Float64(49.9), Properties: map[string]any{"sku": "PRO-12"}},
})

hook, err := client.Webhooks.Create(ctx, &pushee.WebhookCreateParams{URL: "https://hooks.example.com/pushee", Events: []string{"*"}})
// hook.Secret is shown once: store it.
hook, err = client.Webhooks.RotateSecret(ctx, hook.ID, pushee.Int(24))
test, err := client.Webhooks.Test(ctx, hook.ID)

imp, err := client.Imports.Create(ctx, &pushee.ImportParams{Platform: "ios", AppIdentifier: "com.acme.app", CSV: csvText})
imp, err = client.Imports.Get(ctx, imp.ID)
report, err := client.Imports.Errors(ctx, imp.ID) // CSV text

ping, err := client.Ping(ctx) // ping.Project
```

## SMS

```go
sms, err := client.SMS.Send(ctx, &pushee.SMSParams{
	Body: "Your code is 123456",
	To:   pushee.SMSTarget{PhoneNumbers: []string{"+4915112345678"}},
})
sms, err = client.SMS.Get(ctx, sms.ID)     // counts, status
sms, err = client.SMS.Cancel(ctx, sms.ID)
```

`SMS.Send` has no idempotency on the server: it refuses `WithIdempotencyKey` (`ErrSMSIdempotencyKey`) and is never retried after a `5xx` or a network error; check `SMS.Get` before sending again.

## Pagination

Notifications and subscribers are cursor lists. `List` returns one `*Page[T]` (`Data`, `NextCursor`, `HasMore()`); `Iter` walks every page; `ListAll` collects everything.

```go
it := client.Subscribers.Iter(ctx, &pushee.SubscriberListParams{Platform: "ios", TagKey: "plan", TagValue: "pro"})
for it.Next() {
	s := it.Current()
	fmt.Println(s.ID)
}
if err := it.Err(); err != nil {
	log.Fatal(err)
}
```

Templates, segments and webhooks are returned in one answer.

## Errors

API errors are `*pushee.APIError` (`StatusCode`, `Message`, `Code`, `RequiredScope`, `Errors`, `RetryAfter`, `Body`, `Header`). Each status matches a sentinel with `errors.Is`:

| Status | Sentinel |
| --- | --- |
| 401 | `ErrAuthentication` |
| 402 | `ErrQuotaExceeded` (`Code` is for example `push_limit_reached`) |
| 403 | `ErrPermissionDenied`; also `ErrMissingScope` when the key lacks a scope (`RequiredScope` names it) |
| 404 | `ErrNotFound` |
| 409 | `ErrConflict` |
| 422 | `ErrValidation` (`Errors` maps fields to messages) |
| 429 | `ErrRateLimited` |
| 5xx | `ErrServer` |

```go
var apiErr *pushee.APIError
if errors.As(err, &apiErr) && apiErr.StatusCode == 422 {
	fmt.Println(apiErr.Errors["targeting"])
}
if pushee.IsNotFound(err) { ... }
if pushee.IsMissingScope(err) && apiErr.RequiredScope == pushee.ScopeNotificationsWrite {
	// give the REST key the notifications:write scope in the dashboard
}
```

REST keys have scopes. A key without the scope an operation needs gets `403` with `required_scope`; the `Scope...` constants (`ScopeNotificationsWrite`, `ScopeSubscribersRead`, ...) list every scope.

Transport failures are `*pushee.ConnectionError` (`errors.Is(err, pushee.ErrTimeout)` for timeouts). The API key never appears in errors or in `fmt` output of the client.

## Retries and idempotency

- `429` is retried always, `500`, `502`, `503`, `504` and network errors only when the request is safe to repeat: `GET`, `PUT`, `PATCH`, `DELETE`, or a `POST` with an `Idempotency-Key`.
- The wait is `Retry-After` when sent, otherwise `min(0.5 s * 2^attempt, 8 s)` with +-25% jitter. A `Retry-After` above `WithMaxRetryDelay` returns the error at once (hourly limits such as imports).
- `Notifications.Create` sends a random `Idempotency-Key` when you pass none, so a retry never sends twice. Pass your own key to make retries across processes safe: `pushee.WithIdempotencyKey("order-1042-shipped")`. A replay answers `200` with `Idempotent-Replayed: true`:

```go
var resp pushee.Response
n, err := client.Notifications.Create(ctx, params, pushee.WithIdempotencyKey("order-1042"), pushee.CaptureResponse(&resp))
if resp.Replayed() { ... }
```

## Webhooks

Verify `Pushee-Signature` against the **raw** body, before any JSON parsing:

```go
http.HandleFunc("/pushee", func(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	ev, err := pushee.ConstructWebhookEvent(body, r.Header.Get("Pushee-Signature"), os.Getenv("PUSHEE_WEBHOOK_SECRET"))
	if err != nil {
		http.Error(w, "invalid signature", http.StatusBadRequest)
		return
	}
	// ev.ID, ev.Type, ev.Data (json.RawMessage). Skip ids you have seen.
	w.WriteHeader(http.StatusNoContent)
})
```

`VerifyWebhook(body, header, secret)` only checks (nil or a `*WebhookSignatureError`). Any `v1` may match (secret rotation), the timestamp must be within 5 minutes (`WebhookTolerance(d)` changes it). `SignWebhook(body, secret, time)` builds a header for your own tests.

## Identity hash

```go
hash := pushee.IdentityHash("user-42", os.Getenv("PUSHEE_IDENTITY_SECRET"))
```

Give it to the signed-in user's app, which sends it with the external id.

## Not covered yet

SMS subscribers, email, journeys and Live Activities have no typed methods in this version. Until they do, reach them over HTTP directly ([API reference](https://pushee.io/docs/rest-api)).

## Development

```bash
go vet ./...
go test ./...
```

## License

MIT
