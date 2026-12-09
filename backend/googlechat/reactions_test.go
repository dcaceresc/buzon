package googlechat

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestAddReactionUsesSelectedMessageAndUnicode(t *testing.T) {
	calls := 0
	service := &Service{scopes: []string{scopeReact}, client: &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != http.MethodPost || r.URL.Path != "/v1/spaces/space/messages/old.message/reactions" {
			t.Errorf("unexpected reaction request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["emoji"]["unicode"] != "👍" {
			t.Errorf("unexpected body %v / %v", body, err)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"name":"spaces/space/messages/old.message/reactions/one"}`))}, nil
	})}}
	if err := service.AddReaction(t.Context(), "spaces/space", "spaces/space/messages/old.message", "👍"); err != nil {
		t.Fatal(err)
	}
	if err := service.AddReaction(t.Context(), "spaces/space", "spaces/other/messages/one", "👍"); !errors.Is(err, ErrRejected) {
		t.Fatalf("wrong space accepted: %v", err)
	}
	service.scopes = []string{scopeMessages, scopeSend}
	if err := service.AddReaction(t.Context(), "spaces/space", "spaces/space/messages/old.message", "👍"); !errors.Is(err, ErrScope) {
		t.Fatalf("write used a grant missing the reaction scope: %v", err)
	}
	if calls != 1 {
		t.Fatalf("made %d requests, want one", calls)
	}
}
