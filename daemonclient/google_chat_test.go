package daemonclient

import (
	"encoding/json"
	"testing"

	"github.com/dcaceresc/buzon/backend/googlechat"
	"github.com/dcaceresc/buzon/daemonrpc"
)

func TestGoogleChatWatchNegotiatesReactions(t *testing.T) {
	for _, test := range []struct {
		name string
		old  bool
	}{{name: "legacy daemon", old: true}, {name: "daemon with reactions"}} {
		t.Run(test.name, func(t *testing.T) {
			client, server := newTestClient(t)
			t.Cleanup(func() { _ = client.Close() })
			t.Cleanup(func() { _ = server.Close() })
			done := make(chan error, 1)
			go func() {
				request, err := server.ReceiveMessage()
				if err != nil {
					done <- err
					return
				}
				if method := request.Request.Method; method != daemonrpc.MethodWatchGoogleChatReactions {
					t.Errorf("watch requested %q without negotiating reaction support", method)
				}
				if test.old {
					done <- server.SendError(request.Request.ID, daemonrpc.ErrCodeNotFound, "method not found")
					return
				}
				if err := server.SendResponse(request.Request.ID, true); err != nil {
					done <- err
					return
				}
				done <- server.SendEvent(daemonrpc.EventGoogleChatMessages, json.RawMessage(
					`{"messages":[{"name":"spaces/one/messages/latest","emojiReactionSummaries":[{"emoji":{"unicode":"👍"},"reactionCount":2}]}]}`))
			}()
			count := 0
			watchGoogleChatOnClient(t.Context(), client, daemonrpc.WatchGoogleChatParams{}, func(messages []googlechat.Message) bool {
				if len(messages) != 1 || len(messages[0].Reactions) != 1 {
					t.Errorf("unexpected reaction event: %+v", messages)
					return false
				}
				count = messages[0].Reactions[0].ReactionCount
				return false
			})
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			want := 2
			if test.old {
				want = 0
			}
			if count != want {
				t.Fatalf("reaction count = %d, want %d", count, want)
			}
		})
	}
}
