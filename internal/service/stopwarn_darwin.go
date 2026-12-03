package service

import (
	"time"

	"golang.org/x/sys/unix"
)

// systemStopping: launchd stops the service the same way for a shutdown
// as for anything else, so macOS can't say (the record says "unsure", and
// the next start decides from when the Mac started).
func (s *server) systemStopping() (stopping, known bool) { return false, false }

// bootTime is when macOS started (zero if it can't say).
func bootTime() time.Time {
	tv, err := unix.SysctlTimeval("kern.boottime")
	if err != nil {
		return time.Time{}
	}
	return time.Unix(tv.Sec, int64(tv.Usec)*1000)
}
