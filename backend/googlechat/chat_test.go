package googlechat

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/dcaceresc/buzon/internal/testhome"
	"github.com/zalando/go-keyring"
	"golang.org/x/oauth2"
)

func TestChatAuthorizationStoredSeparately(t *testing.T) {
	testhome.Use(t, t.TempDir())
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
	target, err := url.Parse(service.config.AuthCodeURL("state"))
	if err != nil {
		t.Fatal(err)
	}
	requested := strings.Fields(target.Query().Get("scope"))
	for _, scope := range []string{"openid", scopeEmail, scopeManageSpaces, scopeManageMessages, scopeManageMembers, scopeDeleteSpace, scopeReadState, scopeSections, scopeAvailability} {
		if !slices.Contains(requested, scope) {
			t.Errorf("initial consent is missing %s", scope)
		}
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
	if err := service.storeAuthorization(ctx, token, Account{Subject: "123456", Email: "legacy@example.test"}); err != nil {
		t.Fatal(err)
	}
	service, err = Open(ctx)
	if err != nil || service.NeedsAuthorization() || !service.CanSend() || !service.CanReact() {
		t.Fatalf("saved permissions did not restore: %v", err)
	}
	withoutReactions := []string{"openid", scopeEmail, scopeSpaces, scopeMessages, scopeMembers, scopeSend}
	token = (&oauth2.Token{RefreshToken: "partial-token"}).WithExtra(map[string]any{
		"scope": strings.Join(withoutReactions, " "),
	})
	if err := service.storeAuthorization(ctx, token, service.Account()); err != nil {
		t.Fatal(err)
	}
	service, err = Open(ctx)
	if err != nil || !service.Connected() || !service.NeedsAuthorization() || !service.CanSend() || service.CanReact() {
		t.Fatalf("a saved grant missing only reactions should keep its other permissions and request renewal: %v", err)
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

func TestChatAccountGrantsAndActiveAccountStaySeparate(t *testing.T) {
	testhome.Use(t, t.TempDir())
	keyring.MockInit()
	path := filepath.Join(t.TempDir(), "client.json")
	if err := os.WriteFile(path, []byte(`{"installed":{"client_id":"multiple-chat","client_secret":"fixture"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BUZON_GOOGLE_CHAT_CLIENT", path)
	ctx := t.Context()
	base, err := Open(ctx)
	if err != nil {
		t.Fatal(err)
	}

	create := func(subject, email, refresh string) *Service {
		t.Helper()
		service := base.NewAccount()
		token := (&oauth2.Token{RefreshToken: refresh}).WithExtra(map[string]any{"scope": strings.Join(service.config.Scopes, " ")})
		if err := service.storeAuthorization(ctx, token, Account{Subject: subject, Email: email}); err != nil {
			t.Fatal(err)
		}
		return service
	}
	first := create("101", "first@example.test", "refresh-first")
	second := create("202", "second@example.test", "refresh-second")
	accounts, err := base.Accounts()
	if err != nil || len(accounts) != 2 || first.Account().ID == second.Account().ID {
		t.Fatalf("expected separate Chat accounts: %+v, %v", accounts, err)
	}
	active, err := Open(ctx)
	if err != nil || active.Account() != second.Account() {
		t.Fatalf("last authorized account was not restored: %v", err)
	}
	if err := first.RememberAccount(); err != nil {
		t.Fatal(err)
	}
	active, err = Open(ctx)
	if err != nil || active.Account() != first.Account() {
		t.Fatalf("selected account was not restored: %v", err)
	}
	// The background watch reopens the requested account, even while
	// another account is the default.
	watched, err := OpenAccount(ctx, path, second.Account().ID)
	if err != nil || watched.Account() != second.Account() || watched.CurrentUser(ctx) != "users/202" {
		t.Fatalf("could not reopen the watched account: %v", err)
	}
	for _, tc := range []struct {
		service *Service
		refresh string
	}{
		{first, "refresh-first"}, {second, "refresh-second"},
	} {
		grant, err := base.readGrant(tc.service.Account().ID)
		if err != nil || grant.RefreshToken != tc.refresh {
			t.Fatalf("wrong credentials for %s", tc.service.Account().Email)
		}
	}
	wrongToken := (&oauth2.Token{RefreshToken: "wrong"}).WithExtra(map[string]any{"scope": strings.Join(first.config.Scopes, " ")})
	if err := first.storeAuthorization(ctx, wrongToken, Account{Subject: "202"}); !errors.Is(err, ErrAccountMismatch) {
		t.Fatalf("renewal did not reject a different Google identity: %v", err)
	}
	if err := first.Disconnect(); err != nil {
		t.Fatal(err)
	}
	active, err = Open(ctx)
	if err != nil || active.Account() != second.Account() {
		t.Fatalf("disconnecting one account should leave the other connected: %v", err)
	}
}

func TestChatMailAuthorizationMatchesTheSelectedAddress(t *testing.T) {
	if !matchesChatEmail("first@example.test", "First@example.test") ||
		!matchesChatEmail("", "different@example.test") {
		t.Fatal("the selected address should match without regard to case, while standalone sign-in can use any address")
	}
	if matchesChatEmail("first@example.test", "second@example.test") ||
		matchesChatEmail("first@example.test", "") {
		t.Fatal("a different or missing Google address cannot authorize the selected mail tab")
	}
}
