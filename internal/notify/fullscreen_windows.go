package notify

import (
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/vulnix0x4/a-better-antivirus/internal/config"
)

var (
	shell32                          = windows.NewLazySystemDLL("shell32.dll")
	procSHQueryUserNotificationState = shell32.NewProc("SHQueryUserNotificationState")
	procMessageBeep                  = windows.NewLazySystemDLL("user32.dll").NewProc("MessageBeep")
)

// What SHQueryUserNotificationState says about the screen: something in
// full screen (a game, a video, a browser's full screen), a game running
// in Direct3D's exclusive full screen, or a presentation.
const (
	qunsBusy             = 2
	qunsD3DFullScreen    = 3
	qunsPresentationMode = 4
)

// fullScreen reports whether a game or a film fills the screen now: the
// same test Windows makes before it holds back its own notifications.
func fullScreen() bool {
	if procSHQueryUserNotificationState.Find() != nil {
		return false
	}
	var state uint32
	if r, _, _ := procSHQueryUserNotificationState.Call(uintptr(unsafe.Pointer(&state))); r != 0 {
		return false
	}
	return state == qunsBusy || state == qunsD3DFullScreen || state == qunsPresentationMode
}

// fullScreenPoll is how often the wait looks again.
var fullScreenPoll = 2 * time.Second

// WaitForFullScreen is game mode: while a game or a film fills the screen,
// it beeps once (Windows holds the notification's own sound back in full
// screen) and waits until the full screen ends, so the popup doesn't throw
// anyone out of it. It returns at once otherwise.
func WaitForFullScreen() {
	if !fullScreen() {
		return
	}
	switch alertSound {
	case config.SoundOff:
	case config.SoundChime:
		procMessageBeep.Call(0x00000040) // MB_ICONASTERISK: the system's notification sound
	default:
		procMessageBeep.Call(0x00000010) // MB_ICONHAND: the system's critical stop
	}
	for fullScreen() {
		time.Sleep(fullScreenPoll)
	}
	time.Sleep(time.Second) // the desktop comes back first
}
