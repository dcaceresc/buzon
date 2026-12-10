package notify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"
)

// SendInSession lets Herdr deliver the alert when available and calls local
// when Herdr is absent or confirms that delivery is unavailable.
func SendInSession(ctx context.Context, title, body string, local func() error) error {
	return sendInSession(ctx, title, body, SendHerdr, local)
}

func sendInSession(ctx context.Context, title, body string, herdr func(context.Context, string, string) (bool, error), local func() error) error {
	handled, err := herdr(ctx, title, body)
	if handled || ctx.Err() != nil {
		return err
	}
	return errors.Join(err, local())
}

// SendHerdr returns handled when local delivery would override Herdr's
// preferences or could duplicate an alert that Herdr already received.
func SendHerdr(ctx context.Context, title, body string) (handled bool, err error) {
	return sendHerdr(ctx, title, body, runHerdr)
}

func sendHerdr(ctx context.Context, title, body string, run func(context.Context, string, ...string) ([]byte, error)) (bool, error) {
	if os.Getenv("HERDR_ENV") != "1" || os.Getenv("HERDR_SOCKET_PATH") == "" {
		return false, nil
	}

	binary := os.Getenv("HERDR_BIN_PATH")
	if binary == "" {
		binary = "herdr"
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	output, err := run(ctx, binary, "notification", "show", title, "--body", body, "--sound", "done")
	if err != nil {
		if ctx.Err() != nil {
			return true, fmt.Errorf("Herdr notification: %w", ctx.Err())
		}
		if errors.Is(err, exec.ErrWaitDelay) {
			return true, fmt.Errorf("Herdr notification: %w", err)
		}
		return false, fmt.Errorf("Herdr notification command failed: %w", err)
	}

	var reply struct {
		Result struct {
			Type   string `json:"type"`
			Shown  bool   `json:"shown"`
			Reason string `json:"reason"`
		} `json:"result"`
	}
	if json.Unmarshal(output, &reply) != nil || reply.Result.Type != "notification_show" {
		return true, errors.New("invalid Herdr notification response")
	}
	if reply.Result.Shown {
		return true, nil
	}
	switch reply.Result.Reason {
	case "disabled", "busy", "rate_limited":
		return true, nil
	case "no_foreground_client":
		return false, nil
	default:
		return true, errors.New("unrecognized Herdr notification result")
	}
}

func runHerdr(ctx context.Context, binary string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.WaitDelay = 250 * time.Millisecond
	output, err := cmd.Output()
	if errors.Is(err, os.ErrNotExist) && binary != "herdr" {
		return runHerdr(ctx, "herdr", args...)
	}
	return output, err
}
