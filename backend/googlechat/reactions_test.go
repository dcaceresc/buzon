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

func TestReactionUsersReadsPagesAndResolvesMemberNames(t *testing.T) {
	const message = "spaces/space/messages/old.message"
	var reactionCalls, memberCalls int
	service := &Service{scopes: []string{scopeMessages, scopeMembers}, client: &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
		var payload string
		switch r.URL.Path {
		case "/v1/" + message + "/reactions":
			reactionCalls++
			if r.Method != http.MethodGet || r.URL.Query().Get("filter") != `emoji.unicode = "👍"` {
				t.Fatalf("unexpected reaction request: %s %s", r.Method, r.URL)
			}
			switch r.URL.Query().Get("pageToken") {
			case "":
				payload = `{"reactions":[{"user":{"name":"users/one"},"emoji":{"unicode":"👍"}},{"user":{"name":"users/other"},"emoji":{"unicode":"👀"}}],"nextPageToken":"next"}`
			case "next":
				payload = `{"reactions":[{"user":{"name":"users/one"},"emoji":{"unicode":"👍"}},{"user":{"name":"users/two","displayName":"Ana"},"emoji":{"unicode":"👍"}}]}`
			default:
				t.Fatalf("unexpected page: %s", r.URL)
			}
		case "/v1/spaces/space/members":
			memberCalls++
			payload = `{"memberships":[{"member":{"name":"users/one","displayName":"Luis"}}]}`
		default:
			t.Fatalf("unexpected request: %s", r.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(payload))}, nil
	})}}
	users, err := service.ReactionUsers(t.Context(), "spaces/space", message, ReactionEmoji{Unicode: "👍"})
	if err != nil || len(users) != 2 || users[0].DisplayName != "Luis" || users[1].DisplayName != "Ana" {
		t.Fatalf("got users %+v, error %v", users, err)
	}
	if reactionCalls != 2 || memberCalls != 1 {
		t.Fatalf("got %d reaction requests and %d membership requests", reactionCalls, memberCalls)
	}
}
