package notify

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
)

var playSoundW = windows.NewLazySystemDLL("winmm.dll").NewProc("PlaySoundW")

func playSoundFile(path string) error {
	if err := playSoundW.Find(); err != nil {
		return err
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	const sndFilename = 0x00020000
	const sndNoDefault = 0x0002
	// Synchronous playback keeps the temporary file available until it finishes.
	played, _, _ := playSoundW.Call(uintptr(unsafe.Pointer(name)), 0, sndFilename|sndNoDefault)
	if played == 0 {
		return errors.New("PlaySoundW could not play the notification sound")
	}
	return nil
}
