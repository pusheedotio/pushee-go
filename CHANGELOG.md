# Changelog

## 1.2.1

- `ImportCreateParams.Platform` and `AppIdentifier` are sent only when set (`omitempty`), so a OneSignal CSV import no longer sends empty strings the API rejects.

## 1.2.0

- `Subscriber.OneSignalID`; `Subscriber.Status` can be `waiting` (a push subscription imported from the OneSignal dashboard export, not sendable until a device of the app takes it over; `AppIdentifier` is empty then).
- `ScopeAIWrite` (`ai:write`: the AI writer, segment builder and result insights).

## 1.1.0

- `client.SMS`: `Send`, `Get` and `Cancel` for `/sms`. `Send` refuses `WithIdempotencyKey` (`ErrSMSIdempotencyKey`) and is never retried after a 5xx or a network error: the API keeps no idempotency record for SMS sends, so a retry could deliver twice.
- `ScopeInboxRead` and `ScopeInboxWrite`.

## 1.0.0

First release.

- `pushee.NewClient(apiKey, ...Option)` with `WithHTTPClient`, `WithTimeout`, `WithMaxRetries`, `WithMaxRetryDelay`, `WithUserAgent`; `PUSHEE_API_KEY` as fallback.
- Resources: notifications (create, list, iterate, get, cancel, pick A/B winner), templates, segments, subscribers (list, iterate, get, delete, tags, external id, lookup), users (get, aliases, export, erase, erasures), events, webhooks (CRUD, rotate secret, test), imports (create, get, error report as CSV), ping.
- Automatic retries on 429 and, for requests that are safe to repeat, on 5xx and network errors; `Retry-After` honoured.
- Automatic `Idempotency-Key` on `Notifications.Create`.
- Typed errors: `*APIError` (with `RequiredScope` for scoped REST keys) and sentinels (`ErrNotFound`, `ErrValidation`, `ErrMissingScope`, ...), `Scope...` constants, `*ConnectionError`, `*WebhookSignatureError`.
- Webhook verification (`VerifyWebhook`, `ConstructWebhookEvent`, `SignWebhook`) and `IdentityHash`.
