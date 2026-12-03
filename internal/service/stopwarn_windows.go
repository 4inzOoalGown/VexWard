package service

import (
	"time"

	"golang.org/x/sys/windows"
)

var procGetTickCount64 = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetTickCount64")

// systemStopping: Windows tells the service whether it stops for a shutdown
// (the handler records it).
func (s *server) systemStopping() (stopping, known bool) { return s.systemShutdown.Load(), true }

// bootTime is when Windows started (zero if it can't say).
func bootTime() time.Time {
	if procGetTickCount64.Find() != nil {
		return time.Time{}
	}
	ms, _, _ := procGetTickCount64.Call()
	return time.Now().Add(-time.Duration(ms) * time.Millisecond)
}
