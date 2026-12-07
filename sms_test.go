package pushee

import (
	"context"
	"errors"
	"testing"
)

const smsJSON = `{"data":{"id":"01s","kind":"transactional","route":"gateway","status":"queued","body":"Your code is 123456","encoding":"gsm7","parts":1,"audience":{"type":"phone_numbers","count":1},"send_at":null,"respect_quiet_hours":false,"recipients":0,"skipped":0,"counts":{"queued":0},"error_code":null,"created_at":"2026-12-06T10:00:00+00:00","started_at":null,"finished_at":null}}`

func TestSMSSendUnwrapsAndSendsTheDocumentedBody(t *testing.T) {
	m := newMock(t, jsonReply(202, smsJSON))
	c, _ := testClient(m)
	sms, err := c.SMS.Send(context.Background(), &SMSParams{Body: "Your code is 123456", To: SMSTarget{PhoneNumbers: []string{"+4915112345678"}}})
	if err != nil {
		t.Fatal(err)
	}
	if sms.ID != "01s" || sms.Encoding != "gsm7" || sms.Parts != 1 || len(sms.Raw) == 0 {
		t.Fatalf("sms = %+v", sms)
	}
	r := m.last()
	if r.Method != "POST" || r.Path != "/sms" {
		t.Fatalf("got %s %s", r.Method, r.Path)
	}
	want := `{"body":"Your code is 123456","to":{"phone_numbers":["+4915112345678"]}}`
	if r.Body != want {
		t.Fatalf("body = %s", r.Body)
	}
	if r.Header.Get("Idempotency-Key") != "" {
		t.Error("an SMS send must not carry an Idempotency-Key")
	}
}

// The API keeps no idempotency record for SMS: a retried send could deliver twice.
func TestSMSSendIsNeverRetriedAndRefusesAnIdempotencyKey(t *testing.T) {
	m := newMock(t, jsonReply(503, `{"message":"down"}`))
	c, sr := testClient(m)
	_, err := c.SMS.Send(context.Background(), &SMSParams{Body: "Hi", To: SMSTarget{All: true}})
	if err == nil {
		t.Fatal("expected an error")
	}
	if n := len(m.all()); n != 1 {
		t.Fatalf("attempts = %d", n)
	}
	if len(sr.delays) != 0 {
		t.Fatalf("slept %v", sr.delays)
	}
	_, err = c.SMS.Send(context.Background(), &SMSParams{Body: "Hi", To: SMSTarget{All: true}}, WithIdempotencyKey("k1"))
	if !errors.Is(err, ErrSMSIdempotencyKey) {
		t.Fatalf("err = %v", err)
	}
	if n := len(m.all()); n != 1 {
		t.Fatalf("a refused send reached the server: %d", n)
	}
}

func TestSMSGetAndCancel(t *testing.T) {
	m := newMock(t, jsonReply(200, smsJSON))
	c, _ := testClient(m)
	if _, err := c.SMS.Get(context.Background(), "01s"); err != nil || m.last().Path != "/sms/01s" || m.last().Method != "GET" {
		t.Fatalf("get: %v %+v", err, m.last())
	}
	if _, err := c.SMS.Cancel(context.Background(), "01s"); err != nil || m.last().Path != "/sms/01s/cancel" || m.last().Method != "POST" {
		t.Fatalf("cancel: %v %+v", err, m.last())
	}
}
