package notify

import (
	"context"
	"errors"
	"os/exec"
	"slices"
	"testing"
	"time"
)

func TestNotificationRoutes(t *testing.T) {
	tests := []struct {
		name      string
		inHerdr   bool
		socket    string
		reply     string
		runErr    error
		cancel    bool
		wantLocal int
		wantError bool
	}{
		{name: "outside Herdr", socket: "inherited socket", wantLocal: 1},
		{name: "missing socket", inHerdr: true, wantLocal: 1},
		{name: "shown", inHerdr: true, reply: `"shown":true,"reason":"shown"`},
		{name: "disabled", inHerdr: true, reply: `"shown":false,"reason":"disabled"`},
		{name: "busy", inHerdr: true, reply: `"shown":false,"reason":"busy"`},
		{name: "rate limited", inHerdr: true, reply: `"shown":false,"reason":"rate_limited"`},
		{name: "detached", inHerdr: true, reply: `"shown":false,"reason":"no_foreground_client"`, wantLocal: 1},
		{name: "missing CLI", inHerdr: true, runErr: exec.ErrNotFound, wantLocal: 1, wantError: true},
		{name: "incompatible CLI", inHerdr: true, runErr: errors.New("exit status 2"), wantLocal: 1, wantError: true},
		{name: "timed out", inHerdr: true, cancel: true, runErr: context.DeadlineExceeded, wantError: true},
		{name: "lost response", inHerdr: true, wantError: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			socket := test.socket
			t.Setenv("HERDR_ENV", "")
			t.Setenv("HERDR_BIN_PATH", "herdr-custom")
			if test.inHerdr {
				t.Setenv("HERDR_ENV", "1")
				if test.name != "missing socket" {
					socket = "current-session"
				}
			}
			t.Setenv("HERDR_SOCKET_PATH", socket)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			var requests, localCalls int
			herdr := func(ctx context.Context, title, body string) (bool, error) {
				return sendHerdr(ctx, title, body, func(ctx context.Context, binary string, args ...string) ([]byte, error) {
					requests++
					want := []string{"notification", "show", "Buzón", "--body", "--literal body", "--sound", "done"}
					if binary != "herdr-custom" || !slices.Equal(args, want) {
						t.Fatalf("got %s %q, want herdr-custom %q", binary, args, want)
					}
					if deadline, ok := ctx.Deadline(); !ok || time.Until(deadline) > 2*time.Second {
						t.Fatal("Herdr command lacks a two-second deadline")
					}
					if test.cancel {
						cancel()
					}
					if test.reply == "" {
						return nil, test.runErr
					}
					return []byte(`{"result":{"type":"notification_show",` + test.reply + `}}`), nil
				})
			}
			err := sendInSession(ctx, "Buzón", "--literal body", herdr, func() error {
				localCalls++
				return nil
			})
			wantRequests := 0
			if test.inHerdr && socket != "" {
				wantRequests = 1
			}
			if requests != wantRequests || localCalls != test.wantLocal || (err != nil) != test.wantError {
				t.Fatalf("got %d Herdr requests, %d local calls, err=%v", requests, localCalls, err)
			}
		})
	}
}
