package notify

import (
	"context"
	"errors"
	"os/exec"
	"runtime"
	"time"
)

// Send delivers a local mail alert, with a desktop notification where supported.
func Send(title, body string) error {
	return errors.Join(sendDesktop(title, body), PlaySound())
}

func sendDesktop(title, body string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	switch runtime.GOOS {
	case "darwin":
		const script = `on run argv
display notification (item 2 of argv) with title (item 1 of argv)
end run`
		return exec.CommandContext(ctx, "osascript", "-e", script, title, body).Run()
	case "linux":
		return exec.CommandContext(ctx, "notify-send", "--hint=boolean:suppress-sound:true", "--", title, body).Run()
	default:
		return nil
	}
}
