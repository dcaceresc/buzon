package daemonclient

import (
	"context"
	"encoding/json"
	"time"

	"github.com/dcaceresc/buzon/backend/googlechat"
	"github.com/dcaceresc/buzon/daemonrpc"
)

// WatchGoogleChat streams messages and reaction changes over a dedicated connection, leaving
// mail RPCs and subscriptions untouched. The caller can fall back to direct mode
// if the daemon is stopped, cannot read the credential store, or is older.
func WatchGoogleChat(ctx context.Context, args daemonrpc.WatchGoogleChatParams, emit func([]googlechat.Message) bool) {
	client, err := dial(true)
	if err != nil {
		return
	}
	defer client.Close()
	watchGoogleChatOnClient(ctx, client, args, emit)
}

func watchGoogleChatOnClient(ctx context.Context, client *Client, args daemonrpc.WatchGoogleChatParams, emit func([]googlechat.Message) bool) {
	stop := context.AfterFunc(ctx, func() { _ = client.Close() })
	defer stop()
	if err := client.CallTimeout(daemonrpc.MethodWatchGoogleChatReactions, args, nil, 5*time.Second); err != nil {
		return
	}

	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-client.Events():
			if !ok {
				return
			}
			if event.Type != daemonrpc.EventGoogleChatMessages {
				continue
			}
			var batch daemonrpc.GoogleChatMessages
			if json.Unmarshal(event.Data, &batch) != nil || !emit(batch.Messages) {
				return
			}
		}
	}
}
