package pushee

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

func TestMediaUploadSendsBase64AndReturnsTheURL(t *testing.T) {
	m := newMock(t, jsonReply(201, `{"url":"https://cdn.pushee.io/m/abc.png"}`))
	c, _ := testClient(m)
	img := []byte("\x89PNG\r\n\x1a\nrest")
	media, err := c.Media.Upload(context.Background(), img)
	if err != nil {
		t.Fatal(err)
	}
	if media.URL != "https://cdn.pushee.io/m/abc.png" {
		t.Fatalf("url = %q", media.URL)
	}
	r := m.last()
	if r.Method != "POST" || r.Path != "/media" || r.Decoded["data"] != base64.StdEncoding.EncodeToString(img) {
		t.Fatalf("got %s %s %s", r.Method, r.Path, r.Body)
	}
	if _, err := c.Media.UploadReader(context.Background(), strings.NewReader("GIF89a")); err != nil || m.last().Decoded["data"] != base64.StdEncoding.EncodeToString([]byte("GIF89a")) {
		t.Fatalf("reader: %v %s", err, m.last().Body)
	}
}

func TestMediaUploadIsNotRetriedOn422(t *testing.T) {
	m := newMock(t, jsonReply(422, `{"message":"The file must be an image.","errors":{"file":["The file must be an image."]}}`))
	c, _ := testClient(m)
	_, err := c.Media.UploadData(context.Background(), "bm90IGFuIGltYWdl")
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("err = %v", err)
	}
	if n := len(m.all()); n != 1 {
		t.Fatalf("attempts = %d", n)
	}
}

func TestEmailAndLiveActivitySendsCarryAnIdempotencyKey(t *testing.T) {
	m := newMock(t, jsonReply(202, `{"data":{"id":"01e","kind":"transactional","status":"queued","subject":"Hi","from_email":"a@b.c","audience":"addresses","counts":{"recipients":0},"created_at":"2026-12-12T10:00:00+00:00"}}`))
	c, _ := testClient(m)
	ctx := context.Background()
	e, err := c.Emails.Create(ctx, &EmailParams{Subject: "Hi", HTML: "<p>Hi</p>", To: []string{"ada@example.com"}})
	if err != nil {
		t.Fatal(err)
	}
	if e.ID != "01e" || e.Audience != "addresses" || len(e.Raw) == 0 {
		t.Fatalf("email = %+v", e)
	}
	if m.last().Header.Get("Idempotency-Key") == "" {
		t.Error("Emails.Create sent no Idempotency-Key")
	}
	if _, err := c.Emails.Create(ctx, &EmailParams{Subject: "Hi"}, WithIdempotencyKey("k1")); err != nil || m.last().Header.Get("Idempotency-Key") != "k1" {
		t.Errorf("own key: %v %q", err, m.last().Header.Get("Idempotency-Key"))
	}

	_, err = c.LiveActivities.Start(ctx, "DeliveryAttributes", &LiveActivityStartParams{ActivityID: "order-1042", ContentState: map[string]any{"eta": 12}, ExternalIDs: []string{"user-42"}})
	if err != nil {
		t.Fatal(err)
	}
	r := m.last()
	if r.Path != "/live-activities/DeliveryAttributes/start" || r.Header.Get("Idempotency-Key") == "" {
		t.Fatalf("start: %s %q", r.Path, r.Header.Get("Idempotency-Key"))
	}
	if r.Body != `{"activity_id":"order-1042","content_state":{"eta":12},"external_ids":["user-42"]}` {
		t.Fatalf("body = %s", r.Body)
	}
	if _, err := c.LiveActivities.Update(ctx, "order-1042", &LiveActivityUpdateParams{ContentState: map[string]any{"eta": 5}}); err != nil || m.last().Header.Get("Idempotency-Key") == "" {
		t.Fatalf("update: %v", err)
	}
}

func TestWhatsAppSendRefusesAnIdempotencyKeyAndIsNotRetried(t *testing.T) {
	m := newMock(t, jsonReply(503, `{"message":"down"}`))
	c, sr := testClient(m)
	_, err := c.WhatsApp.Send(context.Background(), &WhatsAppMessageParams{To: "+4915112345678", Text: "Hi"})
	if err == nil {
		t.Fatal("expected an error")
	}
	if n := len(m.all()); n != 1 || len(sr.delays) != 0 {
		t.Fatalf("attempts = %d, delays = %v", n, sr.delays)
	}
	if m.last().Header.Get("Idempotency-Key") != "" {
		t.Error("a WhatsApp send must not carry an Idempotency-Key")
	}
	_, err = c.WhatsApp.Send(context.Background(), &WhatsAppMessageParams{To: "+4915112345678", Text: "Hi"}, WithIdempotencyKey("k1"))
	if !errors.Is(err, ErrWhatsAppIdempotencyKey) || len(m.all()) != 1 {
		t.Fatalf("err = %v, attempts = %d", err, len(m.all()))
	}
}

func TestInboxListQueryAndUnreadCount(t *testing.T) {
	m := newMock(t, jsonReply(200, `{"data":[{"id":"i1","notification":"n1","title":"Hi","body":null,"image_url":null,"data":{},"read":false,"read_at":null,"created_at":"2026-12-12T10:00:00+00:00","owner":"user","subscriber":null}],"next_cursor":null,"unread_count":3}`))
	c, _ := testClient(m)
	page, err := c.Inbox.List(context.Background(), &InboxListParams{ExternalID: "user-42", Unread: Bool(true), Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if page.UnreadCount != 3 || len(page.Data) != 1 || page.Data[0].ID != "i1" || page.HasMore() {
		t.Fatalf("page = %+v", page)
	}
	if q := m.last().Query; q != "external_id=user-42&limit=10&unread=1" {
		t.Fatalf("query = %s", q)
	}
	all, err := c.Inbox.ListAll(context.Background(), &InboxListParams{Subscriber: "s1"})
	if err != nil || len(all) != 1 {
		t.Fatalf("all = %v %v", all, err)
	}
}

func TestEnvelopedResourcesAreUnwrapped(t *testing.T) {
	m := newMock(t, jsonReply(200, `{"data":{"id":"p1","phone":"+4915112345678","country":"DE","external_id":null,"language":null,"timezone":null,"status":"subscribed","opted_in_at":null,"opt_in_source":"api","opted_out_at":null,"opt_out_source":null,"tags":{"plan":"pro"},"created_at":"2026-12-12T10:00:00+00:00"}}`))
	c, _ := testClient(m)
	s, err := c.SMS.Subscribers.Get(context.Background(), "p1")
	if err != nil {
		t.Fatal(err)
	}
	if s.ID != "p1" || s.Tags["plan"] != "pro" || *s.Country != "DE" || len(s.Raw) == 0 {
		t.Fatalf("subscriber = %+v", s)
	}
}

func TestJourneyEnrollDecodesResults(t *testing.T) {
	m := newMock(t, jsonReply(200, `{"data":[{"subscriber_id":"s1","enrolled":true,"enrollment_id":"en1"},{"subscriber_id":"s2","enrolled":false,"reason":"already_enrolled"}]}`))
	c, _ := testClient(m)
	res, err := c.Journeys.Enroll(context.Background(), "j1", JourneyTarget{ExternalID: "user-42"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 2 || !res[0].Enrolled || res[0].EnrollmentID != "en1" || res[1].Reason != "already_enrolled" {
		t.Fatalf("results = %+v", res)
	}
}
