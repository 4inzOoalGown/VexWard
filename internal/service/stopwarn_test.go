package service

import (
	"testing"
	"time"

	"github.com/vulnix0x4/a-better-antivirus/internal/config"
)

// What the phone hears as the service starts, after each way the last run
// ended.
func TestOffAtStart(t *testing.T) {
	t0 := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	booted := t0.Add(-24 * time.Hour) // the computer kept running
	run := func(end string, ended time.Time) config.RunRecord {
		return config.RunRecord{Started: t0.Add(-time.Hour), Ended: ended, End: end}
	}
	cases := []struct {
		name    string
		prev    config.RunRecord
		beat    time.Time
		boot    time.Time
		planned bool
		want    offKind
		from    time.Time
	}{
		{"first run that keeps a record", config.RunRecord{}, t0, booted, false, offNone, time.Time{}},
		{"shut down", run(config.EndShutdown, t0), t0, t0.Add(time.Hour), false, offNone, time.Time{}},
		{"VexWard's own stop", run(config.EndPlanned, t0), t0, booted, false, offNone, time.Time{}},
		{"stopped: it's back", run(config.EndStopped, t0), t0, booted, false, offBack, t0},
		{"stopped, then an update started it", run(config.EndStopped, t0), t0, booted, true, offNone, time.Time{}},
		{"macOS: stopped, the Mac kept running", run(config.EndUnsure, t0), t0, booted, false, offBack, t0},
		{"macOS: the Mac restarted", run(config.EndUnsure, t0), t0, t0.Add(time.Minute), false, offNone, time.Time{}},
		{"macOS: no boot time", run(config.EndUnsure, t0), t0, time.Time{}, false, offNone, time.Time{}},
		{"killed", run("", time.Time{}), t0, booted, false, offKilled, t0},
		{"killed before its first check-in", run("", time.Time{}), t0.Add(-2 * time.Hour), booted, false, offKilled, t0.Add(-time.Hour)},
		{"killed by an update that waited too long", run("", time.Time{}), t0, booted, true, offNone, time.Time{}},
		{"the computer went down with it", run("", time.Time{}), t0, t0.Add(10 * time.Minute), false, offNone, time.Time{}},
		{"no boot time", run("", time.Time{}), t0, time.Time{}, false, offNone, time.Time{}},
	}
	for _, c := range cases {
		got, from := offAtStart(c.prev, c.beat, c.boot, c.planned)
		if got != c.want || !from.Equal(c.from) {
			t.Errorf("%s: %v since %v, want %v since %v", c.name, got, from, c.want, c.from)
		}
	}
	if bootTime().IsZero() || bootTime().After(time.Now()) {
		t.Errorf("boot time %v", bootTime())
	}
}
