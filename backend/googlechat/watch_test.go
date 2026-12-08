package googlechat

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestPollGoogleChatPagesAndDeduplicates(t *testing.T) {
	since := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	second := since.Add(time.Second)
	third := second.Add(time.Second)
	var filters []string
	service := Service{client: &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
		query := r.URL.Query()
		filters = append(filters, query.Get("filter"))
		var body string
		switch len(filters) {
		case 1:
			body = `{"messages":[{"name":"one","createTime":"2026-12-08T12:00:01Z"}],"nextPageToken":"page-2"}`
		case 2:
			if query.Get("pageToken") != "page-2" || query.Get("orderBy") != "createTime asc" {
				t.Errorf("unexpected page query %s", r.URL.RawQuery)
			}
			body = `{"messages":[{"name":"two","createTime":"2026-12-08T12:00:02Z"}]}`
		default:
			body = `{"messages":[{"name":"two","createTime":"2026-12-08T12:00:02Z"},{"name":"three","createTime":"2026-12-08T12:00:02Z"}]}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
	var received []string
	emit := func(messages []Message) bool {
		for _, message := range messages {
			received = append(received, message.Name)
		}
		return true
	}
	seen := make(map[string]time.Time)
	got, err := service.poll(context.Background(), "spaces/example", since, since.Add(-watchOverlap), seen, emit)
	if err != nil || !got.Equal(third) || len(filters) != 2 || filters[0] != filters[1] {
		t.Fatalf("poll got cursor %v and %d requests: %v", got, len(filters), err)
	}
	got, err = service.poll(context.Background(), "spaces/example", got, got.Add(-watchOverlap), seen, emit)
	if err != nil || !got.Equal(third) || strings.Join(received, ",") != "one,two,three" {
		t.Fatalf("second poll cursor %v, messages %v: %v", got, received, err)
	}
}

func TestGoogleChatHonorsRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	for input, want := range map[string]time.Duration{
		"17": 17 * time.Second,
		now.Add(2 * time.Minute).Format(http.TimeFormat): 2 * time.Minute,
		"invalid": 0,
	} {
		if got := retryAfter(input, now); got != want {
			t.Errorf("Retry-After %q = %s, want %s", input, got, want)
		}
	}
}

func TestWatchGoogleChatPollsAnOpenConversationEverySecond(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	requests := make(chan time.Time, 4)
	service := Service{client: &http.Client{Transport: fakeTransport(func(*http.Request) (*http.Response, error) {
		requests <- time.Now()
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("{}"))}, nil
	})}}
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		service.Watch(ctx, "spaces/example", time.Now(), func([]Message) bool { return true })
	}()
	waitRequest := func() time.Time {
		t.Helper()
		select {
		case at := <-requests:
			return at
		case <-ctx.Done():
			t.Fatal("watch did not poll before the deadline")
			return time.Time{}
		}
	}
	first, second := waitRequest(), waitRequest()
	cancel()
	<-finished
	if elapsed := second.Sub(first); elapsed < time.Second || elapsed >= 4*time.Second {
		t.Errorf("second poll arrived after %s, want about one second", elapsed)
	}
}
