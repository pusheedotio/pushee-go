package pushee

import (
	"context"
	"net/http"
	"testing"
)

func TestResourceRoutes(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name   string
		call   func(c *Client) error
		method string
		path   string
		body   string // "" means no body
	}{
		{"notifications.get", func(c *Client) error { _, err := c.Notifications.Get(ctx, "n1"); return err }, "GET", "/notifications/n1", ""},
		{"notifications.cancel", func(c *Client) error { _, err := c.Notifications.Cancel(ctx, "n1"); return err }, "POST", "/notifications/n1/cancel", ""},
		{"notifications.pickWinner", func(c *Client) error { _, err := c.Notifications.PickWinner(ctx, "n1", "B"); return err }, "POST", "/notifications/n1/ab-test/winner", `{"variant":"B"}`},
		{"notifications.pickWinner leader", func(c *Client) error { _, err := c.Notifications.PickWinner(ctx, "n1", ""); return err }, "POST", "/notifications/n1/ab-test/winner", `{}`},

		{"templates.list", func(c *Client) error { _, err := c.Templates.List(ctx); return err }, "GET", "/templates", ""},
		{"templates.create", func(c *Client) error {
			_, err := c.Templates.Create(ctx, &TemplateParams{Name: "T", Title: "Hi"})
			return err
		}, "POST", "/templates", `{"name":"T","title":"Hi"}`},
		{"templates.get", func(c *Client) error { _, err := c.Templates.Get(ctx, "t1"); return err }, "GET", "/templates/t1", ""},
		{"templates.update clears", func(c *Client) error {
			_, err := c.Templates.Update(ctx, "t1", &TemplateParams{Body: "B", Extra: map[string]any{"thread_id": nil}})
			return err
		}, "PATCH", "/templates/t1", `{"body":"B","thread_id":null}`},
		{"templates.delete", func(c *Client) error { return c.Templates.Delete(ctx, "t1") }, "DELETE", "/templates/t1", ""},

		{"segments.list", func(c *Client) error { _, err := c.Segments.List(ctx); return err }, "GET", "/segments", ""},
		{"segments.create", func(c *Client) error {
			_, err := c.Segments.Create(ctx, &SegmentParams{Name: "S", Definition: &SegmentDefinition{Match: "all", Rules: []SegmentRule{{Field: "tag:plan", Op: "eq", Value: "pro"}}}})
			return err
		}, "POST", "/segments", `{"name":"S","definition":{"match":"all","rules":[{"field":"tag:plan","op":"eq","value":"pro"}]}}`},
		{"segments.get", func(c *Client) error { _, err := c.Segments.Get(ctx, "s1"); return err }, "GET", "/segments/s1", ""},
		{"segments.update", func(c *Client) error { _, err := c.Segments.Update(ctx, "s1", &SegmentParams{Name: "S2"}); return err }, "PATCH", "/segments/s1", `{"name":"S2"}`},
		{"segments.delete", func(c *Client) error { return c.Segments.Delete(ctx, "s1") }, "DELETE", "/segments/s1", ""},

		{"subscribers.get", func(c *Client) error { _, err := c.Subscribers.Get(ctx, "sub1"); return err }, "GET", "/subscribers/sub1", ""},
		{"subscribers.delete", func(c *Client) error { return c.Subscribers.Delete(ctx, "sub1") }, "DELETE", "/subscribers/sub1", ""},
		{"subscribers.updateTags", func(c *Client) error {
			_, err := c.Subscribers.UpdateTags(ctx, "sub1", map[string]any{"plan": "pro", "seats": 25, "beta": nil})
			return err
		}, "PUT", "/subscribers/sub1/tags", `{"tags":{"beta":null,"plan":"pro","seats":25}}`},
		{"subscribers.setExternalId", func(c *Client) error {
			_, err := c.Subscribers.SetExternalID(ctx, "sub1", String("customer-7"))
			return err
		}, "PUT", "/subscribers/sub1/external-id", `{"external_id":"customer-7"}`},
		{"subscribers.setExternalId clear", func(c *Client) error { _, err := c.Subscribers.SetExternalID(ctx, "sub1", nil); return err }, "PUT", "/subscribers/sub1/external-id", `{"external_id":null}`},
		{"subscribers.lookup", func(c *Client) error {
			_, err := c.Subscribers.Lookup(ctx, &SubscriberLookupParams{ExternalIDs: []string{"user-42"}, VerifiedOnly: true})
			return err
		}, "POST", "/subscribers/lookup", `{"external_ids":["user-42"],"verified_only":true}`},

		{"users.get", func(c *Client) error { _, err := c.Users.Get(ctx, "user-42"); return err }, "GET", "/users/user-42", ""},
		{"users.updateAliases", func(c *Client) error {
			_, err := c.Users.UpdateAliases(ctx, "user/42", map[string]any{"crm_id": "C-1", "old": nil})
			return err
		}, "PUT", "/users/user%2F42/aliases", `{"aliases":{"crm_id":"C-1","old":null}}`},
		{"users.export", func(c *Client) error { _, err := c.Users.Export(ctx, "user-42"); return err }, "GET", "/users/user-42/export", ""},
		{"users.erase", func(c *Client) error { _, err := c.Users.Erase(ctx, "user-42"); return err }, "DELETE", "/users/user-42", ""},
		{"users.getErasure", func(c *Client) error { _, err := c.Users.GetErasure(ctx, "e1"); return err }, "GET", "/erasures/e1", ""},

		{"events.record", func(c *Client) error {
			_, err := c.Events.Record(ctx, []Event{
				{Name: "purchase", SubscriberID: "sub1", Properties: map[string]any{"sku": "PRO-12"}, Value: Float64(49.9)},
				{Name: "renewed", ExternalID: "user-42"},
			})
			return err
		}, "POST", "/events", `{"events":[{"name":"purchase","subscriber_id":"sub1","properties":{"sku":"PRO-12"},"value":49.9},{"name":"renewed","external_id":"user-42"}]}`},

		{"webhooks.list", func(c *Client) error { _, err := c.Webhooks.List(ctx); return err }, "GET", "/webhooks", ""},
		{"webhooks.create", func(c *Client) error {
			_, err := c.Webhooks.Create(ctx, &WebhookCreateParams{URL: "https://hooks.example.com/pushee", Events: []string{"*"}, Enabled: Bool(false)})
			return err
		}, "POST", "/webhooks", `{"url":"https://hooks.example.com/pushee","events":["*"],"enabled":false}`},
		{"webhooks.get", func(c *Client) error { _, err := c.Webhooks.Get(ctx, "w1"); return err }, "GET", "/webhooks/w1", ""},
		{"webhooks.update", func(c *Client) error {
			_, err := c.Webhooks.Update(ctx, "w1", &WebhookUpdateParams{Events: []string{"*", "delivery.failed"}, Extra: map[string]any{"description": nil}})
			return err
		}, "PATCH", "/webhooks/w1", `{"description":null,"events":["*","delivery.failed"]}`},
		{"webhooks.delete", func(c *Client) error { return c.Webhooks.Delete(ctx, "w1") }, "DELETE", "/webhooks/w1", ""},
		{"webhooks.rotateSecret", func(c *Client) error { _, err := c.Webhooks.RotateSecret(ctx, "w1", Int(0)); return err }, "POST", "/webhooks/w1/rotate-secret", `{"grace_period_hours":0}`},
		{"webhooks.rotateSecret default", func(c *Client) error { _, err := c.Webhooks.RotateSecret(ctx, "w1", nil); return err }, "POST", "/webhooks/w1/rotate-secret", `{}`},
		{"webhooks.test", func(c *Client) error { _, err := c.Webhooks.Test(ctx, "w1"); return err }, "POST", "/webhooks/w1/test", ""},

		{"imports.create", func(c *Client) error {
			_, err := c.Imports.Create(ctx, &ImportParams{Platform: "ios", AppIdentifier: "com.acme.app", CSV: "id,identifier\n"})
			return err
		}, "POST", "/imports", `{"platform":"ios","app_identifier":"com.acme.app","csv":"id,identifier\n"}`},
		{"imports.create profiles", func(c *Client) error {
			_, err := c.Imports.Create(ctx, &ImportParams{CSV: "external_id,onesignal_id\n"})
			return err
		}, "POST", "/imports", `{"csv":"external_id,onesignal_id\n"}`},
		{"imports.get", func(c *Client) error { _, err := c.Imports.Get(ctx, "i1"); return err }, "GET", "/imports/i1", ""},
		{"ping", func(c *Client) error { _, err := c.Ping(ctx); return err }, "GET", "/ping", ""},

		{"notifications.retryFailed", func(c *Client) error { _, err := c.Notifications.RetryFailed(ctx, "n1"); return err }, "POST", "/notifications/n1/retry-failed", ""},
		{"media.uploadData", func(c *Client) error { _, err := c.Media.UploadData(ctx, "data:image/png;base64,iVBO"); return err }, "POST", "/media", `{"data":"data:image/png;base64,iVBO"}`},

		{"recurrences.list", func(c *Client) error { _, err := c.Recurrences.List(ctx); return err }, "GET", "/recurrences", ""},
		{"recurrences.create", func(c *Client) error {
			_, err := c.Recurrences.Create(ctx, &RecurrenceParams{Name: "Daily", Title: "Hi", All: true, Schedule: &RecurrenceSchedule{Frequency: "weekly", Time: "09:00", Weekdays: []string{"mon"}, LocalTime: true}})
			return err
		}, "POST", "/recurrences", `{"name":"Daily","title":"Hi","all":true,"schedule":{"frequency":"weekly","time":"09:00","weekdays":["mon"],"local_time":true}}`},
		{"recurrences.get", func(c *Client) error { _, err := c.Recurrences.Get(ctx, "r1"); return err }, "GET", "/recurrences/r1", ""},
		{"recurrences.update", func(c *Client) error {
			_, err := c.Recurrences.Update(ctx, "r1", &RecurrenceParams{Name: "R2"})
			return err
		}, "PATCH", "/recurrences/r1", `{"name":"R2"}`},
		{"recurrences.delete", func(c *Client) error { return c.Recurrences.Delete(ctx, "r1") }, "DELETE", "/recurrences/r1", ""},
		{"recurrences.pause", func(c *Client) error { _, err := c.Recurrences.Pause(ctx, "r1"); return err }, "POST", "/recurrences/r1/pause", ""},
		{"recurrences.resume", func(c *Client) error { _, err := c.Recurrences.Resume(ctx, "r1"); return err }, "POST", "/recurrences/r1/resume", ""},

		{"inAppMessages.list", func(c *Client) error { _, err := c.InAppMessages.List(ctx, nil); return err }, "GET", "/in-app-messages", ""},
		{"inAppMessages.create", func(c *Client) error {
			_, err := c.InAppMessages.Create(ctx, &InAppMessageParams{
				Name:      "Welcome",
				Triggers:  []InAppTrigger{{Type: "session_start"}},
				Frequency: &InAppFrequency{Type: "once"},
				Content:   &InAppContent{Layout: "modal", Title: "Hi", Buttons: []InAppButton{{ID: "ok", Label: "OK", Action: InAppAction{Type: "dismiss"}}}},
			})
			return err
		}, "POST", "/in-app-messages", `{"name":"Welcome","triggers":[{"type":"session_start"}],"frequency":{"type":"once"},"content":{"layout":"modal","title":"Hi","buttons":[{"id":"ok","label":"OK","action":{"type":"dismiss"}}]}}`},
		{"inAppMessages.get", func(c *Client) error { _, err := c.InAppMessages.Get(ctx, "m1"); return err }, "GET", "/in-app-messages/m1", ""},
		{"inAppMessages.update", func(c *Client) error {
			_, err := c.InAppMessages.Update(ctx, "m1", &InAppMessageParams{Status: "paused"})
			return err
		}, "PATCH", "/in-app-messages/m1", `{"status":"paused"}`},
		{"inAppMessages.delete", func(c *Client) error { return c.InAppMessages.Delete(ctx, "m1") }, "DELETE", "/in-app-messages/m1", ""},

		{"inbox.get", func(c *Client) error { _, err := c.Inbox.Get(ctx, "i1"); return err }, "GET", "/inbox/i1", ""},
		{"inbox.update", func(c *Client) error {
			_, err := c.Inbox.Update(ctx, "i1", &InboxUpdateParams{Read: false})
			return err
		}, "PATCH", "/inbox/i1", `{"read":false}`},
		{"inbox.delete", func(c *Client) error { return c.Inbox.Delete(ctx, "i1") }, "DELETE", "/inbox/i1", ""},

		{"subscriberOperations.start", func(c *Client) error {
			_, err := c.SubscriberOperations.Start(ctx, &SubscriberOperationParams{Type: "tag", Key: "plan", Value: "pro", Selection: BulkSelection{Mode: "ids", IDs: []string{"s1"}}})
			return err
		}, "POST", "/subscriber-operations", `{"type":"tag","key":"plan","value":"pro","selection":{"mode":"ids","ids":["s1"]}}`},
		{"subscriberOperations.get", func(c *Client) error { _, err := c.SubscriberOperations.Get(ctx, "o1"); return err }, "GET", "/subscriber-operations/o1", ""},
		{"users.merge", func(c *Client) error { _, err := c.Users.Merge(ctx, "user/42", "user-43"); return err }, "POST", "/users/user%2F42/merge", `{"into":"user-43"}`},
		{"users.getConsent", func(c *Client) error { _, err := c.Users.GetConsent(ctx, "user/42", nil); return err }, "GET", "/users/user%2F42/consent", ""},

		{"whatsapp.send", func(c *Client) error {
			_, err := c.WhatsApp.Send(ctx, &WhatsAppMessageParams{ExternalID: "user-42", Template: &WhatsAppTemplateRef{Name: "order_shipped", Language: "en_US", Parameters: &WhatsAppTemplateParameters{Body: []string{"1042"}}}})
			return err
		}, "POST", "/whatsapp/messages", `{"external_id":"user-42","template":{"name":"order_shipped","language":"en_US","parameters":{"body":["1042"]}}}`},
		{"whatsapp.get", func(c *Client) error { _, err := c.WhatsApp.Get(ctx, "w1"); return err }, "GET", "/whatsapp/messages/w1", ""},
		{"whatsapp.listTemplates", func(c *Client) error { _, err := c.WhatsApp.ListTemplates(ctx, ""); return err }, "GET", "/whatsapp/templates", ""},
		{"whatsapp.subscribers.list", func(c *Client) error { _, err := c.WhatsApp.Subscribers.List(ctx, nil); return err }, "GET", "/whatsapp/subscribers", ""},
		{"whatsapp.subscribers.create", func(c *Client) error {
			_, err := c.WhatsApp.Subscribers.Create(ctx, &WhatsAppSubscriberParams{Phone: "+4915112345678", OptIn: true})
			return err
		}, "POST", "/whatsapp/subscribers", `{"phone":"+4915112345678","opt_in":true}`},
		{"whatsapp.subscribers.get", func(c *Client) error { _, err := c.WhatsApp.Subscribers.Get(ctx, "ws1"); return err }, "GET", "/whatsapp/subscribers/ws1", ""},
		{"whatsapp.subscribers.delete", func(c *Client) error { return c.WhatsApp.Subscribers.Delete(ctx, "ws1") }, "DELETE", "/whatsapp/subscribers/ws1", ""},
		{"whatsapp.subscribers.optOut", func(c *Client) error { _, err := c.WhatsApp.Subscribers.OptOut(ctx, "ws1"); return err }, "POST", "/whatsapp/subscribers/ws1/opt-out", ""},

		{"journeys.list", func(c *Client) error { _, err := c.Journeys.List(ctx, nil); return err }, "GET", "/journeys", ""},
		{"journeys.get", func(c *Client) error { _, err := c.Journeys.Get(ctx, "j1"); return err }, "GET", "/journeys/j1", ""},
		{"journeys.stats", func(c *Client) error { _, err := c.Journeys.Stats(ctx, "j1"); return err }, "GET", "/journeys/j1/stats", ""},
		{"journeys.enroll", func(c *Client) error {
			_, err := c.Journeys.Enroll(ctx, "j1", JourneyTarget{ExternalID: "user-42"})
			return err
		}, "POST", "/journeys/j1/enroll", `{"external_id":"user-42"}`},
		{"journeys.exit", func(c *Client) error {
			_, err := c.Journeys.Exit(ctx, "j1", JourneyTarget{SubscriberID: "s1"})
			return err
		}, "POST", "/journeys/j1/exit", `{"subscriber_id":"s1"}`},

		{"emails.list", func(c *Client) error { _, err := c.Emails.List(ctx, nil); return err }, "GET", "/emails", ""},
		{"emails.get", func(c *Client) error { _, err := c.Emails.Get(ctx, "e1"); return err }, "GET", "/emails/e1", ""},
		{"emails.cancel", func(c *Client) error { _, err := c.Emails.Cancel(ctx, "e1"); return err }, "POST", "/emails/e1/cancel", ""},
		{"emailContacts.list", func(c *Client) error { _, err := c.EmailContacts.List(ctx, nil); return err }, "GET", "/email-contacts", ""},
		{"emailContacts.create", func(c *Client) error {
			_, err := c.EmailContacts.Create(ctx, &EmailContactCreateParams{Email: "ada@example.com", ExternalID: "user-42", Subscribed: Bool(true)})
			return err
		}, "POST", "/email-contacts", `{"email":"ada@example.com","external_id":"user-42","subscribed":true}`},
		{"emailContacts.get", func(c *Client) error { _, err := c.EmailContacts.Get(ctx, "c1"); return err }, "GET", "/email-contacts/c1", ""},
		{"emailContacts.update", func(c *Client) error {
			_, err := c.EmailContacts.Update(ctx, "c1", &EmailContactUpdateParams{Name: String("Ada"), Extra: map[string]any{"language": nil}})
			return err
		}, "PATCH", "/email-contacts/c1", `{"language":null,"name":"Ada"}`},
		{"emailContacts.delete", func(c *Client) error { return c.EmailContacts.Delete(ctx, "c1") }, "DELETE", "/email-contacts/c1", ""},

		{"liveActivities.get", func(c *Client) error { _, err := c.LiveActivities.Get(ctx, "order-1042"); return err }, "GET", "/live-activities/order-1042", ""},
		{"liveActivities.getUpdate", func(c *Client) error { _, err := c.LiveActivities.GetUpdate(ctx, "u1"); return err }, "GET", "/live-activity-updates/u1", ""},
		{"liveActivities.end", func(c *Client) error { _, err := c.LiveActivities.End(ctx, "order-1042", nil); return err }, "POST", "/live-activities/order-1042/end", `{}`},

		{"attributes.list", func(c *Client) error { _, err := c.Attributes.List(ctx); return err }, "GET", "/attributes", ""},
		{"attributes.create", func(c *Client) error {
			_, err := c.Attributes.Create(ctx, &AttributeCreateParams{Key: "plan_seats", Type: "number"})
			return err
		}, "POST", "/attributes", `{"key":"plan_seats","type":"number"}`},
		{"attributes.get", func(c *Client) error { _, err := c.Attributes.Get(ctx, "a1"); return err }, "GET", "/attributes/a1", ""},
		{"attributes.update", func(c *Client) error {
			_, err := c.Attributes.Update(ctx, "a1", &AttributeUpdateParams{Description: String("Seats")})
			return err
		}, "PATCH", "/attributes/a1", `{"description":"Seats"}`},
		{"attributes.delete", func(c *Client) error { return c.Attributes.Delete(ctx, "a1") }, "DELETE", "/attributes/a1", ""},

		{"sms.subscribers.list", func(c *Client) error { _, err := c.SMS.Subscribers.List(ctx, nil); return err }, "GET", "/sms/subscribers", ""},
		{"sms.subscribers.create", func(c *Client) error {
			_, err := c.SMS.Subscribers.Create(ctx, &SMSSubscriberCreateParams{Phone: "+4915112345678", Purpose: "marketing"})
			return err
		}, "POST", "/sms/subscribers", `{"phone":"+4915112345678","purpose":"marketing"}`},
		{"sms.subscribers.get", func(c *Client) error { _, err := c.SMS.Subscribers.Get(ctx, "p1"); return err }, "GET", "/sms/subscribers/p1", ""},
		{"sms.subscribers.update", func(c *Client) error {
			_, err := c.SMS.Subscribers.Update(ctx, "p1", &SMSSubscriberUpdateParams{Status: "unsubscribed"})
			return err
		}, "PATCH", "/sms/subscribers/p1", `{"status":"unsubscribed"}`},
		{"sms.subscribers.delete", func(c *Client) error { return c.SMS.Subscribers.Delete(ctx, "p1") }, "DELETE", "/sms/subscribers/p1", ""},
		{"sms.subscribers.updateTags", func(c *Client) error {
			_, err := c.SMS.Subscribers.UpdateTags(ctx, "p1", map[string]any{"plan": "pro", "old": nil})
			return err
		}, "PUT", "/sms/subscribers/p1/tags", `{"tags":{"old":null,"plan":"pro"}}`},
		{"sms.subscribers.setExternalId clear", func(c *Client) error { _, err := c.SMS.Subscribers.SetExternalID(ctx, "p1", nil); return err }, "PUT", "/sms/subscribers/p1/external-id", `{"external_id":null}`},
		{"sms.messages", func(c *Client) error { _, err := c.SMS.Messages(ctx, "01s", nil); return err }, "GET", "/sms/01s/messages", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := newMock(t, func(w http.ResponseWriter, r *http.Request, n int) {
				if r.Method == http.MethodDelete && r.URL.Path != "/api/v1/users/user-42" {
					w.WriteHeader(http.StatusNoContent)
					return
				}
				jsonReply(200, `{}`)(w, r, n)
			})
			c, _ := testClient(m)
			if err := tc.call(c); err != nil {
				t.Fatal(err)
			}
			r := m.last()
			if r.Method != tc.method || r.Path != tc.path {
				t.Errorf("got %s %s, want %s %s", r.Method, r.Path, tc.method, tc.path)
			}
			if r.Body != tc.body {
				t.Errorf("body\n got %s\nwant %s", r.Body, tc.body)
			}
			hasCT := r.Header.Get("Content-Type") == "application/json"
			if hasCT != (tc.body != "") {
				t.Errorf("Content-Type = %q with body %q", r.Header.Get("Content-Type"), r.Body)
			}
		})
	}
}

func TestDecodeSubscriberAndUser(t *testing.T) {
	m := newMock(t, jsonReply(200, `{"external_id":"user-42","identity_verified":false,"aliases":{"crm_id":"C-1"},"subscriber_count":1,"subscribers":[{"id":"s1","platform":"android","app_identifier":"com.acme.app","external_id":"user-42","identity_verified":false,"language":"de-DE","country":"DE","timezone":"Europe/Berlin","status":"active","notifications_enabled":true,"sdk_version":"1.2.3","app_version":null,"os_version":null,"device_model":null,"last_seen_at":"2026-11-02T09:00:00+00:00","created_at":"2026-11-02T09:30:00+00:00","tags":{"plan":"pro"}}]}`))
	c, _ := testClient(m)
	u, err := c.Users.Get(context.Background(), "user-42")
	if err != nil {
		t.Fatal(err)
	}
	if u.SubscriberCount != 1 || u.Aliases["crm_id"] != "C-1" || len(u.Subscribers) != 1 {
		t.Fatalf("user = %+v", u)
	}
	s := u.Subscribers[0]
	if s.ID != "s1" || *s.ExternalID != "user-42" || s.Tags["plan"] != "pro" || s.AppVersion != nil || s.LastSeenAt == nil || len(s.Raw) == 0 {
		t.Errorf("subscriber = %+v", s)
	}
}
