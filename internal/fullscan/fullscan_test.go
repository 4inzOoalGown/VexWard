package fullscan

import (
	"testing"
	"time"

	"github.com/vulnix0x4/a-better-antivirus/internal/config"
)

func TestDue(t *testing.T) {
	day := time.Date(2026, 12, 3, 14, 0, 0, 0, time.Local) // in the day
	night := time.Date(2026, 12, 3, 23, 0, 0, 0, time.Local)
	cases := []struct {
		name string
		now  time.Time
		st   config.FullScanState
		want bool
	}{
		{"nothing on record yet", day, config.FullScanState{}, false},
		{"first look an hour ago", day, config.FullScanState{Tried: day.Add(-time.Hour)}, false},
		{"first look two days ago", day, config.FullScanState{Tried: day.Add(-48 * time.Hour)}, true},
		{"not at night", night, config.FullScanState{Tried: night.Add(-48 * time.Hour)}, false},
		{"clean a week ago", day, config.FullScanState{Tried: day.AddDate(0, 0, -7), Started: day.AddDate(0, 0, -7), Outcome: OutcomeClean}, false},
		{"clean 31 days ago", day, config.FullScanState{Tried: day.AddDate(0, 0, -31), Started: day.AddDate(0, 0, -31), Outcome: OutcomeClean}, true},
		{"found 31 days ago", day, config.FullScanState{Tried: day.AddDate(0, 0, -31), Started: day.AddDate(0, 0, -31), Outcome: OutcomeFound}, true},
		{"running for an hour", day, config.FullScanState{Tried: day.Add(-time.Hour), Started: day.Add(-time.Hour), Outcome: OutcomeRunning}, false},
		{"running since yesterday: cut short", day, config.FullScanState{Tried: day.Add(-20 * time.Hour), Started: day.Add(-20 * time.Hour), Outcome: OutcomeRunning}, true},
		{"failed 2 hours ago", day, config.FullScanState{Tried: day.Add(-2 * time.Hour), Started: day.AddDate(0, 0, -40), Outcome: OutcomeFailed}, false},
		{"failed 7 hours ago", day, config.FullScanState{Tried: day.Add(-7 * time.Hour), Started: day.AddDate(0, 0, -40), Outcome: OutcomeFailed}, true},
		{"a clock that moved back", day, config.FullScanState{Tried: day.AddDate(1, 0, 0), Started: day.AddDate(1, 0, 0), Outcome: OutcomeClean}, true},
	}
	for _, c := range cases {
		if got := Due(c.now, c.st); got != c.want {
			t.Errorf("%s: Due = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestCountFound(t *testing.T) {
	out := "Scan starting...\nScan finished.\nScanning C:\\ found 2 threats.\n"
	if n := countFound(out); n != 2 {
		t.Fatalf("n = %d", n)
	}
	if lastLine("a\nb  \n\n") != "b" {
		t.Fatal("lastLine")
	}
}
