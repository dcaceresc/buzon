package googlechat

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
	"golang.org/x/oauth2"
)

func TestChatAuthorizationStoredSeparately(t *testing.T) {
	keyring.MockInit()
	path := filepath.Join(t.TempDir(), "client.json")
	if err := os.WriteFile(path, []byte(`{"installed":{"client_id":"chat-client","client_secret":"desktop-secret"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BUZON_GOOGLE_CHAT_CLIENT", path)
	ctx := context.Background()
	service, err := Open(ctx)
	if err != nil || service.Connected() {
		t.Fatalf("new client unexpectedly connected or failed: %v", err)
	}
	if err := keyring.Set(keyringService, "chat-client", "chat-token"); err != nil {
		t.Fatal(err)
	}
	service, err = Open(ctx)
	if err != nil || !service.Connected() {
		t.Fatalf("could not re-open Chat: %v", err)
	}
	if !service.NeedsAuthorization() || service.CanSend() {
		t.Fatal("a legacy grant must be renewed before sending")
	}
	token := (&oauth2.Token{RefreshToken: "new-chat-token"}).WithExtra(map[string]any{
		"scope": strings.Join(service.config.Scopes, " "),
	})
	if err := service.storeAuthorization(ctx, token); err != nil {
		t.Fatal(err)
	}
	service, err = Open(ctx)
	if err != nil || service.NeedsAuthorization() || !service.CanSend() {
		t.Fatalf("saved permissions did not restore: %v", err)
	}
	if err := service.Disconnect(); err != nil {
		t.Fatal(err)
	}
	service, err = Open(ctx)
	if err != nil || service.Connected() {
		t.Fatalf("client still connected or failed after disconnect: %v", err)
	}
}

func TestChatOAuthCallback(t *testing.T) {
	for _, tc := range []struct {
		name, query string
		status      int
		result      bool
	}{
		{"accepts correct state", "state=correct&code=fake", 200, true},
		{"rejects wrong state", "state=wrong&code=fake", 400, false},
		{"rejects missing code", "state=correct", 400, false},
		{"returns denial", "state=correct&error=access_denied", 200, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := make(chan callbackResult, 1)
			w := httptest.NewRecorder()
			callback("correct", "Done", result).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/callback?"+tc.query, nil))
			if w.Code != tc.status || (len(result) != 0) != tc.result {
				t.Fatalf("callback status %d, %d results", w.Code, len(result))
			}
			if tc.result {
				got := <-result
				if strings.Contains(tc.query, "error") && !errors.Is(got.err, ErrAccess) ||
					strings.Contains(tc.query, "code") && got.code != "fake" {
					t.Fatal("unexpected callback result")
				}
			}
		})
	}
}

type fakeTransport func(*http.Request) (*http.Response, error)

func (f fakeTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestReadMessages(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		wantErr error
	}{
		{"reads one page", http.StatusOK, nil},
		{"access denied", http.StatusForbidden, ErrAccess},
		{"quota", http.StatusTooManyRequests, ErrQuota},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := Service{client: &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
				if r.Method != http.MethodGet || r.URL.Host != "chat.googleapis.com" || r.URL.Path != "/v1/spaces/example/messages" ||
					r.URL.Query().Get("pageToken") != "page+token" || r.URL.Query().Get("orderBy") != "createTime desc" {
					t.Fatal("unexpected Chat request")
				}
				return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(
					`{"messages":[{"text":"hello","createTime":"2026-12-08T18:00:00Z"}],"nextPageToken":"next"}`))}, nil
			})}}
			page, err := service.Messages(context.Background(), "spaces/example", "page+token")
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got %v, want %v", err, tc.wantErr)
			}
			if err == nil && (page.Next != "next" || len(page.Items) != 1 || page.Items[0].Text != "hello") {
				t.Fatalf("unexpected result: %+v", page)
			}
		})
	}
}

func TestProjectOAuthClientPath(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("BUZON_GOOGLE_CHAT_CLIENT", "")
	if err := os.WriteFile("go.mod", []byte("module github.com/dcaceresc/buzon\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir("auth", 0700); err != nil {
		t.Fatal(err)
	}
	projectPath := filepath.Join("auth", "google-chat-client.json")
	if err := os.WriteFile(projectPath, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := ClientPath(); got != projectPath {
		t.Fatalf("checkout credential resolves to %q, want %q", got, projectPath)
	}
	t.Setenv("BUZON_GOOGLE_CHAT_CLIENT", "override.json")
	if got := ClientPath(); got != "override.json" {
		t.Fatalf("explicit override resolves to %q", got)
	}
}

func TestDirectMessageIdentifiesOtherParticipant(t *testing.T) {
	for _, tc := range []struct {
		name          string
		profileStatus int
		wantPeer      string
	}{
		{"resolves the other member", 200, "client@example.com"},
		{"preserves spaces with the old read-only grant", 403, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := Service{client: &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
				status := http.StatusOK
				var body string
				switch r.URL.Host + r.URL.Path {
				case "chat.googleapis.com/v1/spaces":
					body = `{"spaces":[{"name":"spaces/direct","spaceType":"DIRECT_MESSAGE"}]}`
				case "openidconnect.googleapis.com/v1/userinfo":
					body, status = `{"sub":"123"}`, tc.profileStatus
				case "chat.googleapis.com/v1/spaces/direct/members":
					body = `{"memberships":[{"member":{"name":"users/123","email":"self@example.com"}},{"member":{"name":"users/456","displayName":"Client Name","email":"client@example.com"}}]}`
				default:
					t.Errorf("unexpected request: %s", r.URL.Path)
					status = 404
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
			})}}
			page, err := service.Spaces(context.Background(), "")
			if err != nil || len(page.Items) != 1 || page.Items[0].Peer.Email != tc.wantPeer {
				t.Fatalf("spaces = %+v, err = %v", page, err)
			}
		})
	}
}

func TestSendChatMessageUsesStableRequestID(t *testing.T) {
	calls := 0
	service := Service{client: &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != http.MethodPost || r.URL.Host != "chat.googleapis.com" || r.URL.Path != "/v1/spaces/example/messages" ||
			r.URL.Query().Get("requestId") != "same-request" || r.Header.Get("Content-Type") != "application/json" {
			t.Fatal("unexpected send request")
		}
		data, err := io.ReadAll(r.Body)
		if err != nil || string(data) != `{"text":"Hola"}` {
			t.Fatalf("unexpected send body %s: %v", data, err)
		}
		if calls == 1 {
			return &http.Response{StatusCode: 503, Body: io.NopCloser(strings.NewReader(""))}, nil
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"text":"Hola"}`))}, nil
	})}}
	ctx := context.Background()
	if _, err := service.SendMessage(ctx, "spaces/example", "Hola", "same-request"); !errors.Is(err, ErrNetwork) {
		t.Fatalf("first send = %v", err)
	}
	if message, err := service.SendMessage(ctx, "spaces/example", "Hola", "same-request"); err != nil || message.Text != "Hola" {
		t.Fatalf("retry = %+v, %v", message, err)
	}
	if _, err := service.SendMessage(ctx, "spaces/example", strings.Repeat("é", 20000), "too-long"); !errors.Is(err, ErrMessageSize) || calls != 2 {
		t.Fatalf("oversized send = %v, total requests = %d", err, calls)
	}
}

func TestSendErrorsIdentifyGoogleConfigurationAndPermissionFailures(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
		kind   error
		code   string
	}{
		{"consent missing", 403, `{"error":{"status":"PERMISSION_DENIED","details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"ACCESS_TOKEN_SCOPE_INSUFFICIENT"}]}}`, ErrScope, "ACCESS_TOKEN_SCOPE_INSUFFICIENT"},
		{"Chat app missing", 404, `{"error":{"status":"NOT_FOUND","message":"Google Chat app not found. private detail"}}`, ErrAppConfig, "NOT_FOUND"},
		{"API disabled", 403, `{"error":{"details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"SERVICE_DISABLED"}]}}`, ErrAppConfig, "SERVICE_DISABLED"},
		{"unknown resource", 404, `{"error":{"status":"NOT_FOUND","message":"private detail"}}`, ErrRejected, "NOT_FOUND"},
		{"provider unavailable", 503, `{"error":{"status":"UNAVAILABLE"}}`, ErrNetwork, "UNAVAILABLE"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := parseResponseError(tc.status, strings.NewReader(tc.body))
			var response *ResponseError
			if !errors.Is(err, tc.kind) || !errors.As(err, &response) || response.Code != tc.code {
				t.Fatalf("error classified as %v", err)
			}
			if strings.Contains(err.Error(), "private detail") {
				t.Fatal("diagnostic exposed provider message content")
			}
		})
	}
}
