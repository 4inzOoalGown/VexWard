package svcctl

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/vulnix0x4/a-better-antivirus/internal/paths"
)

// A stop ABA makes itself (an update, a reinstall, an uninstall, a repair)
// is announced in a file of the data folder, where only administrators can
// write, before the service is stopped: the service warns the phone about
// any other stop (see package service), and stays quiet about these.

// plannedFor is how long an announced stop counts.
const plannedFor = 10 * time.Minute

// PlannedStopFile is where the announcement is.
func PlannedStopFile() string { return filepath.Join(paths.DataDir(), "planned-stop") }

// markPlanned announces a stop.
func markPlanned() {
	os.WriteFile(PlannedStopFile(), []byte(time.Now().UTC().Format(time.RFC3339)), 0o600)
}

// PlannedStop reports whether a stop was announced lately (at now).
func PlannedStop(now time.Time) bool {
	b, err := os.ReadFile(PlannedStopFile())
	if err != nil {
		return false
	}
	at, err := time.Parse(time.RFC3339, strings.TrimSpace(string(b)))
	return err == nil && !at.After(now.Add(time.Minute)) && now.Sub(at) < plannedFor
}

// ClearPlannedStop takes the announcement away (the service, once it has
// started again).
func ClearPlannedStop() { os.Remove(PlannedStopFile()) }
