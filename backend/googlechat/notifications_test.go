package googlechat

import (
	"context"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestNotificationPollerChecksAllAccountsAndPages(t *testing.T) {
	started := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	poller := NewNotificationPoller(started)
	poller.discover = func() (*Service, []Account, error) {
		return &Service{}, []Account{{ID: "one"}, {ID: "two"}}, nil
	}
	var opened []string
	poller.open = func(_ context.Context, _, id string) (*Service, error) {
		opened = append(opened, id)
		service := &Service{account: Account{Subject: id}}
		service.client = &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
			var body string
			switch r.URL.Path {
			case "/v1/spaces":
				if r.URL.Query().Get("pageToken") == "next-space" {
					body = `{"spaces":[{"name":"spaces/group","lastActiveTime":"2026-12-08T12:00:03Z"}]}`
				} else {
					body = `{"spaces":[{"name":"spaces/direct"},{"name":"spaces/inactive","lastActiveTime":"2026-12-08T11:59:59Z"}],"nextPageToken":"next-space"}`
				}
			case "/v1/spaces/direct/messages":
				if r.URL.Query().Get("fields") != "messages(name,createTime,sender(name)),nextPageToken" ||
					!strings.Contains(r.URL.Query().Get("filter"), "2026-12-08T12:00:00Z") {
					t.Errorf("unexpected message query: %s", r.URL.RawQuery)
				}
				if r.URL.Query().Get("pageToken") == "next-message" {
					body = `{"messages":[{"name":"shared","createTime":"2026-12-08T12:00:01Z","sender":{"name":"users/peer"}},{"name":"own","createTime":"2026-12-08T12:00:02Z","sender":{"name":"users/` + id + `"}}]}`
				} else {
					body = `{"messages":[{"name":"shared","createTime":"2026-12-08T12:00:01Z","sender":{"name":"users/peer"}},{"name":"old","createTime":"2026-12-08T12:00:00Z","sender":{"name":"users/peer"}}],"nextPageToken":"next-message"}`
				}
			case "/v1/spaces/group/messages":
				body = `{"messages":[{"name":"group","createTime":"2026-12-08T12:00:03Z","sender":{"name":"users/peer"}}]}`
			default:
				t.Errorf("unexpected request: %s", r.URL)
				body = "{}"
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
		})}
		return service, nil
	}

	items := poller.PollMessages(t.Context())
	if len(items) != 4 || items[0] != (Notification{AccountID: "one", Space: "spaces/direct", Message: "shared", Created: started.Add(time.Second)}) ||
		items[3].AccountID != "two" || items[3].Space != "spaces/group" {
		t.Fatalf("unexpected notifications: %+v", items)
	}
	if count := poller.Poll(t.Context()); count != 0 {
		t.Errorf("repeated message count = %d", count)
	}
	if !slices.Equal(opened, []string{"one", "two"}) {
		t.Errorf("opened accounts %v", opened)
	}
}

func TestNotificationPollerKeepsCursorAfterFailedMessagePage(t *testing.T) {
	started := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	poller := NewNotificationPoller(started)
	poller.discover = func() (*Service, []Account, error) {
		return &Service{}, []Account{{ID: "one"}}, nil
	}
	fail := true
	poller.open = func(_ context.Context, _, _ string) (*Service, error) {
		return &Service{account: Account{Subject: "self"}, client: &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
			status, body := http.StatusOK, `{}`
			switch {
			case r.URL.Path == "/v1/spaces":
				body = `{"spaces":[{"name":"spaces/one"}]}`
			case r.URL.Query().Get("pageToken") == "":
				body = `{"messages":[{"name":"first","createTime":"2026-12-08T12:00:01Z","sender":{"name":"users/peer"}}],"nextPageToken":"next"}`
			case fail:
				status = http.StatusServiceUnavailable
			default:
				body = `{"messages":[{"name":"second","createTime":"2026-12-08T12:00:02Z","sender":{"name":"users/peer"}}]}`
			}
			return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
		})}}, nil
	}
	if count := poller.Poll(t.Context()); count != 0 {
		t.Fatalf("incomplete pass returned %d messages", count)
	}
	space := poller.accounts["one"].spaces["spaces/one"]
	if !space.cursor.Equal(started) || !space.retry.after.After(time.Now()) {
		t.Fatalf("cursor = %v, retry = %v", space.cursor, space.retry.after)
	}
	space.retry.after = time.Time{}
	fail = false
	if count := poller.Poll(t.Context()); count != 2 {
		t.Fatalf("retry returned %d messages, want 2", count)
	}
}

func TestNotificationRetryHonorsRetryAfter(t *testing.T) {
	var retry notificationRetry
	before := time.Now()
	retry.failed(&ResponseError{Kind: ErrQuota, RetryAfter: 10 * time.Minute})
	if retry.after.Before(before.Add(10 * time.Minute)) {
		t.Fatalf("retry scheduled too early: %v", retry.after)
	}
}
