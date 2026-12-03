package service

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// systemStopping asks systemd whether the system is shutting down (or
// restarting): it says "stopping" then.
func (s *server) systemStopping() (stopping, known bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, _ := exec.CommandContext(ctx, "systemctl", "is-system-running").Output() // (non-zero exit unless "running")
	switch strings.TrimSpace(string(out)) {
	case "stopping":
		return true, true
	case "":
		return false, false
	}
	return false, true
}

// bootTime is when Linux started (/proc/stat's btime; zero if it can't say).
func bootTime() time.Time {
	b, err := os.ReadFile("/proc/stat")
	if err != nil {
		return time.Time{}
	}
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(l, "btime "); ok {
			if n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
				return time.Unix(n, 0)
			}
		}
	}
	return time.Time{}
}
