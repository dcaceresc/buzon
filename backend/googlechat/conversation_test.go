package googlechat

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestChatConversationOperations(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	space := "spaces/test"
	message := space + "/messages/a.b"
	thread := space + "/threads/t"
	calls := 0
	service := &Service{
		account: Account{Subject: "123", Email: "self@example.org"},
		scopes:  []string{scopeManageSpaces, scopeManageMessages, scopeReadState},
		client: &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
			calls++
			var body map[string]any
			if r.Method != "GET" && r.Method != "DELETE" {
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Fatal(err)
				}
			}
			response, status := "{}", http.StatusOK
			switch r.Method + " " + r.URL.Path {
			case "POST /v1/spaces:setup":
				if body["requestId"] != "create-id" || !strings.Contains(body["memberships"].([]any)[0].(map[string]any)["member"].(map[string]any)["name"].(string), "alice@example.org") {
					t.Fatalf("invalid setup: %+v", body)
				}
				requestedSpace := body["space"].(map[string]any)
				if requestedSpace["spaceType"] == "GROUP_CHAT" {
					members := body["memberships"].([]any)
					if _, named := requestedSpace["displayName"]; named || len(members) != 2 {
						t.Fatalf("invalid group payload: %+v", body)
					}
					if got := members[1].(map[string]any)["member"].(map[string]any)["name"]; got != "users/bob@example.org" {
						t.Fatalf("other members should be preserved: %+v", members)
					}
				}
				response = `{"name":"spaces/test"}`
			case "POST /v1/spaces/test/messages":
				if body["thread"].(map[string]any)["name"] != thread || body["quotedMessageMetadata"].(map[string]any)["name"] != message ||
					r.URL.Query().Get("messageReplyOption") != "REPLY_MESSAGE_OR_FAIL" || r.URL.Query().Get("requestId") != "retry-id" {
					t.Fatalf("invalid reply: %+v %s", body, r.URL)
				}
				response = `{"name":"spaces/test/messages/new"}`
			case "GET /v1/spaces/test/messages/a.b/reactions":
				if got := r.URL.Query().Get("filter"); got != "user.name = \"users/123\"" {
					t.Fatalf("wrong filter: %q", got)
				}
				response = `{"reactions":[{"name":"spaces/test/messages/a.b/reactions/not-mine","user":{"name":"users/456"},"emoji":{"unicode":"👍"}},{"name":"spaces/test/messages/a.b/reactions/opaque.id:123=","user":{"name":"users/123"},"emoji":{"unicode":"👍️"}}]}`
			case "DELETE /v1/spaces/test/messages/a.b/reactions/opaque.id:123=":
				response, status = "", http.StatusNoContent
			case "PATCH /v1/users/me/spaces/test/threads/t/threadReadState":
				if body["lastReadTime"] != now.Format(time.RFC3339) || r.URL.Query().Get("updateMask") != "lastReadTime" {
					t.Fatalf("invalid read state: %+v %s", body, r.URL)
				}
			default:
				t.Fatalf("unexpected request %s %s", r.Method, r.URL)
			}
			return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(response)), Header: make(http.Header)}, nil
		})},
	}
	if got, err := service.SetupConversation(ctx, "DIRECT_MESSAGE", "", []string{"alice@example.org"}, "create-id"); err != nil || got.Name != space {
		t.Fatalf("setup = %+v, %v", got, err)
	}
	if _, err := service.SetupConversation(ctx, "GROUP_CHAT", "", []string{"SELF@example.org", "alice@example.org", "ALICE@example.org", " ", "bob@example.org"}, "create-id"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SetupConversation(ctx, "GROUP_CHAT", "", []string{"self@example.org", "alice@example.org"}, "create-id"); !errors.Is(err, ErrGroupParticipants) {
		t.Fatalf("invalid group: %v", err)
	}
	destination := MessageDestination{Thread: thread, Quote: &Quote{Name: message, LastUpdateTime: now}}
	if got, err := service.SendTo(ctx, space, "reply", "retry-id", destination); err != nil || got.Name == "" {
		t.Fatalf("send = %+v, %v", got, err)
	}
	if err := service.RemoveOwnReaction(ctx, space, message, ReactionEmoji{Unicode: "👍"}); err != nil {
		t.Fatal(err)
	}
	if err := service.SetReadState(ctx, space, thread, now); err != nil {
		t.Fatal(err)
	}
	if err := service.DeleteSpace(ctx, space); !errors.Is(err, ErrScope) {
		t.Fatalf("delete without scope: %v", err)
	}
	if err := service.SetReadState(ctx, space, "spaces/other/threads/t", now); !errors.Is(err, ErrRejected) {
		t.Fatalf("cross-space read update: %v", err)
	}
	if calls != 6 {
		t.Fatalf("unexpected number of requests: %d", calls)
	}
}

func TestChatPreviewScopesAreOptIn(t *testing.T) {
	path := t.TempDir() + "/client.json"
	if err := os.WriteFile(path, []byte(`{"installed":{"client_id":"chat","client_secret":"fixture"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"", "1"} {
		t.Setenv("BUZON_GOOGLE_CHAT_PREVIEW", value)
		s, err := openClient(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, scope := range []string{scopeCustomEmoji, scopeSpaceSettings} {
			if slices.Contains(s.config.Scopes, scope) != (value == "1") {
				t.Errorf("scope %s with preview %q", scope, value)
			}
		}
	}
}
