package notify

import (
	_ "embed"
	"os"
)

//go:embed notification.wav
var notificationWAV []byte

// PlaySound plays the bundled Buzón notification sound on the local desktop.
func PlaySound() error {
	file, err := os.CreateTemp("", "buzon-notification-*.wav")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())

	_, writeErr := file.Write(notificationWAV)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return playSoundFile(file.Name())
}
