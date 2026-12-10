package daemon

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"

	"github.com/dcaceresc/buzon/backend/googlechat"
	"github.com/dcaceresc/buzon/daemonrpc"
)

func (d *Daemon) handleWatchGoogleChat(ctx context.Context, conn *daemonrpc.Conn, params json.RawMessage) (any, error) {
	args, err := decodeParams[daemonrpc.WatchGoogleChatParams](params)
	if err != nil {
		return nil, parseError(err)
	}
	if !filepath.IsAbs(args.ClientPath) || args.Space == "" || args.Since.IsZero() {
		return nil, &daemonrpc.Error{Code: daemonrpc.ErrCodeInvalidParams, Message: "invalid Google Chat watch"}
	}

	watchCtx, cancel := context.WithCancel(ctx)
	var service *googlechat.Service
	if args.AccountID == "" {
		service, err = googlechat.OpenPath(watchCtx, args.ClientPath)
	} else {
		service, err = googlechat.OpenAccount(watchCtx, args.ClientPath, args.AccountID)
	}
	if err != nil || !service.Connected() {
		cancel()
		return nil, googlechat.ErrAccess
	}

	d.subMu.Lock()
	if d.chatWatches[conn] != nil || !slices.Contains(d.server.Clients(), conn) {
		d.subMu.Unlock()
		cancel()
		return nil, &daemonrpc.Error{Code: daemonrpc.ErrCodeInvalidReq, Message: "Google Chat watch unavailable"}
	}
	d.chatWatches[conn] = cancel
	d.subMu.Unlock()

	// This watch owns a dedicated connection. Closing it releases client and
	// server resources, even after a network or authorization failure.
	go func() {
		defer cancel()
		defer conn.Close()
		service.Watch(watchCtx, args.Space, args.Since, func(messages []googlechat.Message) bool {
			return conn.SendEvent(daemonrpc.EventGoogleChatMessages, daemonrpc.GoogleChatMessages{Messages: messages}) == nil
		})
	}()
	return true, nil
}
