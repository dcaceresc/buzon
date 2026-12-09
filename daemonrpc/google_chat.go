package daemonrpc

import (
	"time"

	"github.com/dcaceresc/buzon/backend/googlechat"
)

const (
	MethodWatchGoogleChat = "WatchGoogleChat"
	// Older daemons omit attachment data from messages.
	MethodWatchGoogleChatMedia   = "WatchGoogleChatMedia"
	MethodWatchGoogleChatAccount = "WatchGoogleChatAccount"
	// Older daemons omit reactions and only emit messages once.
	MethodWatchGoogleChatReactions = "WatchGoogleChatReactions"
	EventGoogleChatMessages        = "GoogleChatMessages"
)

type WatchGoogleChatParams struct {
	ClientPath string    `json:"client_path"`
	AccountID  string    `json:"account_id,omitempty"`
	Space      string    `json:"space"`
	Since      time.Time `json:"since"`
}

type GoogleChatMessages struct {
	Messages []googlechat.Message `json:"messages"`
}
