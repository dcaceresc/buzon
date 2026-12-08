package daemonrpc

import (
	"time"

	"github.com/dcaceresc/buzon/backend/googlechat"
)

const (
	MethodWatchGoogleChat   = "WatchGoogleChat"
	EventGoogleChatMessages = "GoogleChatMessages"
)

type WatchGoogleChatParams struct {
	ClientPath string    `json:"client_path"`
	Space      string    `json:"space"`
	Since      time.Time `json:"since"`
}

type GoogleChatMessages struct {
	Messages []googlechat.Message `json:"messages"`
}
