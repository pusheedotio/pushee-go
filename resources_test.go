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
