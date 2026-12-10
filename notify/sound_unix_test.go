//go:build !windows

package notify

import (
	"context"
	"errors"
	"slices"
	"testing"
)

func TestPlayerFallback(t *testing.T) {
	for _, test := range []struct {
		name     string
		firstErr error
		want     []string
	}{
		{name: "first succeeds", want: []string{"pw-play"}},
		{name: "first fails", firstErr: errors.New("unavailable"), want: []string{"pw-play", "paplay"}},
		{name: "playback uncertain", firstErr: context.DeadlineExceeded, want: []string{"pw-play"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var called []string
			err := playWith("alert.wav", func(player, path string) error {
				if path != "alert.wav" {
					t.Fatalf("unexpected sound file %q", path)
				}
				called = append(called, player)
				if player == "pw-play" {
					return test.firstErr
				}
				return nil
			}, "pw-play", "paplay")
			if !slices.Equal(called, test.want) || (err != nil) != errors.Is(test.firstErr, context.DeadlineExceeded) {
				t.Fatalf("got players %v and err=%v", called, err)
			}
		})
	}
}
