//go:build !windows

package notify

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"time"
)

func playSoundFile(path string) error {
	switch runtime.GOOS {
	case "darwin":
		return playWith(path, runPlayer, "afplay")
	case "linux":
		return playWith(path, runPlayer, "pw-play", "paplay")
	default:
		return nil
	}
}

func playWith(path string, run func(string, string) error, players ...string) error {
	var playbackErr error
	for _, player := range players {
		err := run(player, path)
		if err == nil {
			return nil
		}
		playbackErr = errors.Join(playbackErr, fmt.Errorf("%s: %w", player, err))
		if errors.Is(err, context.DeadlineExceeded) {
			break
		}
	}
	return playbackErr
}

func runPlayer(player, path string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := exec.CommandContext(ctx, player, path).Run()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}
