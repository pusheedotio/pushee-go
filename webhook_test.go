package pushee

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
	"time"
)

const (
	vectorSecret = "whsec_KEEP_THIS_ON_YOUR_SERVER_0123456789abcdef"
	vectorBody   = `{"id":"01jg0000000000000000000000","type":"webhook.test","created_at":"2026-01-01T00:00:00.000Z","project_id":"01jf0000000000000000000000","data":{"webhook_id":"01jh0000000000000000000000","message":"This is a test event from Pushee."}}`
	vectorHeader = "t=1767225600,v1=d00ff153b34e21cbbf326fbeeced36a0c80ef97403314a7c3294daef5eebf7e1"
)

var vectorNow = time.Unix(1767225600, 0)

func TestWebhookVector(t *testing.T) {
	cases := []struct {
		name   string
		body   string
		header string
		secret string
		now    time.Time
		ok     bool
	}{
		{"valid", vectorBody, vectorHeader, vectorSecret, vectorNow, true},
		{"valid at edge of tolerance", vectorBody, vectorHeader, vectorSecret, vectorNow.Add(300 * time.Second), true},
		{"tampered body", vectorBody[:len(vectorBody)-2] + "x}", vectorHeader, vectorSecret, vectorNow, false},
		{"wrong secret", vectorBody, vectorHeader, vectorSecret + "x", vectorNow, false},
		{"stale", vectorBody, vectorHeader, vectorSecret, vectorNow.Add(301 * time.Second), false},
		{"future", vectorBody, vectorHeader, vectorSecret, vectorNow.Add(-301 * time.Second), false},
		{"missing t", vectorBody, "v1=d00ff153b34e21cbbf326fbeeced36a0c80ef97403314a7c3294daef5eebf7e1", vectorSecret, vectorNow, false},
		{"non-digit t", vectorBody, "t=17672256x0,v1=d00ff153b34e21cbbf326fbeeced36a0c80ef97403314a7c3294daef5eebf7e1", vectorSecret, vectorNow, false},
		{"no v1", vectorBody, "t=1767225600", vectorSecret, vectorNow, false},
		{"old secret first, one matches", vectorBody, "t=1767225600,v1=" + hexOf(64, '0') + ",v1=d00ff153b34e21cbbf326fbeeced36a0c80ef97403314a7c3294daef5eebf7e1", vectorSecret, vectorNow, true},
		{"unknown keys ignored", vectorBody, "t=1767225600,v0=abc,v1=d00ff153b34e21cbbf326fbeeced36a0c80ef97403314a7c3294daef5eebf7e1,foo", vectorSecret, vectorNow, true},
		{"empty header", vectorBody, "", vectorSecret, vectorNow, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := VerifyWebhook([]byte(tc.body), tc.header, tc.secret, WebhookNow(tc.now))
			if tc.ok && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !tc.ok {
				var se *WebhookSignatureError
				if !errors.As(err, &se) || !errors.Is(err, ErrWebhookSignature) {
					t.Fatalf("err = %v", err)
				}
			}
		})
	}
}

func TestConstructWebhookEvent(t *testing.T) {
	ev, err := ConstructWebhookEvent([]byte(vectorBody), vectorHeader, vectorSecret, WebhookNow(vectorNow))
	if err != nil {
		t.Fatal(err)
	}
	if ev.ID != "01jg0000000000000000000000" || ev.Type != "webhook.test" || ev.ProjectID != "01jf0000000000000000000000" {
		t.Errorf("event = %+v", ev)
	}
	if !ev.CreatedAt.Equal(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("created_at = %v", ev.CreatedAt)
	}

	bad := []byte("not json")
	h := SignWebhook(bad, vectorSecret, vectorNow)
	if _, err := ConstructWebhookEvent(bad, h, vectorSecret, WebhookNow(vectorNow)); !errors.Is(err, ErrWebhookSignature) {
		t.Errorf("invalid JSON err = %v", err)
	}
	if _, err := ConstructWebhookEvent([]byte(vectorBody), vectorHeader, vectorSecret); err == nil {
		t.Error("stale vector accepted with the real clock")
	}
}

func TestSignWebhookMatchesVector(t *testing.T) {
	if got := SignWebhook([]byte(vectorBody), vectorSecret, vectorNow); got != vectorHeader {
		t.Errorf("SignWebhook = %q", got)
	}
	if err := VerifyWebhook([]byte(vectorBody), SignWebhook([]byte(vectorBody), vectorSecret, time.Now()), vectorSecret); err != nil {
		t.Errorf("fresh signature rejected: %v", err)
	}
	if err := VerifyWebhook([]byte(vectorBody), vectorHeader, vectorSecret, WebhookNow(vectorNow.Add(time.Hour)), WebhookTolerance(2*time.Hour)); err != nil {
		t.Errorf("custom tolerance: %v", err)
	}
}

func TestIdentityHash(t *testing.T) {
	m := hmac.New(sha256.New, []byte("secret"))
	m.Write([]byte("user-42"))
	want := hex.EncodeToString(m.Sum(nil))
	if got := IdentityHash("user-42", "secret"); got != want {
		t.Errorf("IdentityHash = %s, want %s", got, want)
	}
}

func hexOf(n int, c byte) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = c
	}
	return string(b)
}
