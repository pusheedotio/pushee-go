package pushee

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestMissingScopeError(t *testing.T) {
	m := newMock(t, jsonReply(403, `{"message":"This API key lacks the notifications:write scope.","required_scope":"notifications:write"}`))
	c, _ := testClient(m)
	_, err := c.Notifications.Create(context.Background(), &NotificationParams{Title: "Hi", All: true})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v", err)
	}
	if apiErr.RequiredScope != ScopeNotificationsWrite {
		t.Errorf("RequiredScope = %q", apiErr.RequiredScope)
	}
	if !errors.Is(err, ErrMissingScope) || !IsMissingScope(err) {
		t.Error("ErrMissingScope not matched")
	}
	if !errors.Is(err, ErrPermissionDenied) {
		t.Error("ErrPermissionDenied not matched")
	}
	if !strings.Contains(err.Error(), "notifications:write") {
		t.Errorf("Error() = %q", err.Error())
	}
	if len(m.all()) != 1 {
		t.Errorf("attempts = %d, a 403 must not be retried", len(m.all()))
	}
}

func TestPlain403IsNotMissingScope(t *testing.T) {
	cases := []*APIError{
		{StatusCode: 403},
		{StatusCode: 401, RequiredScope: "x"},
	}
	for _, e := range cases {
		if errors.Is(e, ErrMissingScope) || IsMissingScope(e) {
			t.Errorf("%+v matched ErrMissingScope", e)
		}
	}
	if !errors.Is(cases[0], ErrPermissionDenied) {
		t.Error("plain 403 should match ErrPermissionDenied")
	}
	if IsMissingScope(errors.New("other")) {
		t.Error("non-API error matched")
	}
}

// Every scope of the server's ApiScope enum has a constant here. Runs inside the monorepo only (the
// mirror repository has no server source next to it).
func TestScopeConstantsMatchServer(t *testing.T) {
	server, err := os.ReadFile(filepath.Join("..", "..", "..", "app", "Authorization", "ApiScope.php"))
	if err != nil {
		t.Skip("server source not available")
	}
	src, err := os.ReadFile("scopes.go")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, m := range regexp.MustCompile(`case \w+ = '([^']+)';`).FindAllStringSubmatch(string(server), -1) {
		want[m[1]] = true
	}
	have := map[string]bool{}
	for _, m := range regexp.MustCompile(`Scope\w+\s*=\s*"([^"]+)"`).FindAllStringSubmatch(string(src), -1) {
		have[m[1]] = true
	}
	if len(want) == 0 {
		t.Fatal("no scopes parsed from ApiScope.php")
	}
	for s := range want {
		if !have[s] {
			t.Errorf("scope %q has no constant", s)
		}
	}
	for s := range have {
		if !want[s] {
			t.Errorf("constant for unknown scope %q", s)
		}
	}
}
