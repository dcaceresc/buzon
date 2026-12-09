package googlechat

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestChatSearchUsesAccountWideEndpointAndKeepsScopeOnNextPage(t *testing.T) {
	service := &Service{client: &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
		var body struct{ Filter, PageToken string }
		if r.Method != http.MethodPost || r.URL.Path != "/v1/spaces/-/messages:search" ||
			json.NewDecoder(r.Body).Decode(&body) != nil || body.PageToken != "next" ||
			body.Filter != `"todo \"hoy\"" AND space.name = "spaces/equipo"` {
			t.Errorf("unexpected request: %s %s %+v", r.Method, r.URL.Path, body)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(
			`{"results":[{"message":{"name":"spaces/equipo/messages/2","text":"todo hoy"}},{"message":{"name":"invalid"}}],"nextPageToken":"third"}`))}, nil
	})}}
	got, err := service.SearchMessages(t.Context(), `todo "hoy"`, "spaces/equipo", "next")
	if err != nil || len(got.Items) != 1 || got.Items[0].Name != "spaces/equipo/messages/2" || got.Next != "third" {
		t.Fatalf("results = %+v, %v", got, err)
	}
}

func TestChatMessageContextAroundOlderTarget(t *testing.T) {
	for _, missing := range []bool{false, true} {
		name := "spaces/equipo/messages/target"
		service := &Service{client: &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
			status := http.StatusOK
			var body string
			switch {
			case r.URL.Path == "/v1/"+name:
				if missing {
					status, body = http.StatusNotFound, `{"error":{"status":"NOT_FOUND"}}`
				} else {
					body = `{"name":"spaces/equipo/messages/target","createTime":"2026-12-01T12:00:00Z"}`
				}
			case r.URL.Query().Get("filter") == "":
				body = `{"messages":[{"name":"spaces/equipo/messages/latest","createTime":"2026-12-08T12:00:00Z"}],"nextPageToken":"older"}`
			case strings.HasPrefix(r.URL.Query().Get("filter"), "createTime < "):
				body = `{"messages":[{"name":"spaces/equipo/messages/previous","createTime":"2026-11-30T12:00:00Z"}]}`
			case strings.HasPrefix(r.URL.Query().Get("filter"), "createTime > "):
				body = `{"messages":[{"name":"spaces/equipo/messages/next","createTime":"2026-12-02T12:00:00Z"}]}`
			default:
				t.Fatalf("unexpected request: %s", r.URL)
			}
			return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
		})}}
		got, historical, absent, err := service.MessageContext(t.Context(), "spaces/equipo", name)
		if err != nil || historical == missing || absent != missing {
			t.Fatalf("missing %v: %+v, historical %v, absent %v, %v", missing, got, historical, absent, err)
		}
		if missing && (len(got.Items) != 1 || got.Next != "older") ||
			!missing && (len(got.Items) != 3 || got.Items[2].Name != name || got.Next != "") {
			t.Fatalf("unexpected context: %+v", got)
		}
	}
}
