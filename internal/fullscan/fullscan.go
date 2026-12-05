// Package fullscan is the monthly full scan of the computer. ABA doesn't
// scan files itself (it catches programs at its baits): this asks the
// scanner the system has to look at everything once a month, Microsoft
// Defender on Windows and ClamAV on Linux where it's installed, and keeps
// what it found (config.State.FullScan) for the weekly summary, the phone
// and `vexward full-scan`. macOS has no scanner a program can start this way
// (XProtect checks files as they're opened).
package fullscan

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/vulnix0x4/a-better-antivirus/internal/config"
)

// How a scan ended (config.FullScanState.Outcome).
const (
	OutcomeRunning = "running"
	OutcomeClean   = "clean"
	OutcomeFound   = "found"
	OutcomeFailed  = "failed"
)

const (
	// Every is how often: once a month.
	Every = 30 * 24 * time.Hour
	// MaxRun is the longest a scan may take (a full disk on a slow PC
	// takes hours); one still "running" after that was cut short.
	MaxRun = 12 * time.Hour
	// retryAfter: a scan that failed (or never ended) is tried again then.
	retryAfter = 6 * time.Hour
	// firstAfter: the first scan waits a day after ABA first sees it's
	// due, not the minute it's installed.
	firstAfter = 24 * time.Hour
	// Scans start in the day (9:00 to 22:00), when the computer is on and
	// someone is likely to see what was found.
	dayStart, dayEnd = 9, 22
	maxItems         = 20
)

// Scanner is the scanner that does the full scan here ("" with none).
func Scanner() string { return scanner() }

// Due reports whether the monthly scan should start now, given the last.
// With nothing on record it isn't: the service writes down when it first
// looked (Tried), and the first scan comes a day after.
func Due(now time.Time, st config.FullScanState) bool {
	if h := now.Local().Hour(); h < dayStart || h >= dayEnd {
		return false
	}
	future := func(t time.Time) bool { return t.After(now.Add(24 * time.Hour)) } // a clock that moved
	if st.Outcome == OutcomeRunning && now.Sub(st.Started) < MaxRun && !future(st.Started) {
		return false
	}
	if st.Tried.IsZero() {
		return false
	}
	if st.Started.IsZero() || future(st.Started) {
		return now.Sub(st.Tried) >= firstAfter || future(st.Tried)
	}
	if st.Outcome == OutcomeFailed || st.Outcome == OutcomeRunning {
		return now.Sub(st.Tried) >= retryAfter || future(st.Tried)
	}
	return now.Sub(st.Started) >= Every
}

// Run does the full scan, for up to MaxRun, and returns what it found.
// home is the protected person's home folder (Linux: what's scanned with
// the places anyone may write to; Windows scans everything).
func Run(ctx context.Context, home string) config.FullScanState {
	ctx, cancel := context.WithTimeout(ctx, MaxRun)
	defer cancel()
	st := config.FullScanState{Tried: time.Now(), Started: time.Now(), Scanner: scanner()}
	found, items, err := run(ctx, home)
	st.Ended = time.Now()
	switch {
	case err != nil:
		st.Outcome, st.Detail = OutcomeFailed, err.Error()
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			st.Detail = "it took longer than " + strconv.Itoa(int(MaxRun.Hours())) + " hours and was stopped"
		}
	case found > 0:
		st.Outcome, st.Found = OutcomeFound, found
	default:
		st.Outcome = OutcomeClean
	}
	if len(items) > maxItems {
		items = items[:maxItems]
	}
	st.Items = items
	return st
}

// ScanPaths has the scanner look at just these files and folders (a caught
// program's), for up to MaxPathsRun. It deals with what it finds as it does
// in a full scan.
func ScanPaths(ctx context.Context, paths []string) (found int, items []string, err error) {
	ctx, cancel := context.WithTimeout(ctx, MaxPathsRun)
	defer cancel()
	found, items, err = scanPaths(ctx, paths)
	if err != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		err = errors.New("it took longer than " + strconv.Itoa(int(MaxPathsRun.Minutes())) + " minutes and was stopped")
	}
	if len(items) > maxItems {
		items = items[:maxItems]
	}
	return found, items, err
}

// MaxPathsRun is the longest a scan of a caught program's folder may take.
const MaxPathsRun = 30 * time.Minute

// ErrNoScanner: there's nothing here to do a full scan with.
var ErrNoScanner = errors.New("there's no scanner here to do a full scan with")

var foundRe = regexp.MustCompile(`(?i)found (\d+) threats?`)

// countFound is the number a scanner's "found N threats" line says.
func countFound(out string) int {
	if m := foundRe.FindStringSubmatch(out); m != nil {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	return 0
}

// lastLine is the last line of out with something on it (a scanner's
// error), at most 200 characters.
func lastLine(out string) string {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	l := strings.TrimSpace(lines[len(lines)-1])
	if len(l) > 200 {
		l = l[:200]
	}
	return l
}

// addItem adds s to items once.
func addItem(items []string, s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return items
	}
	for _, x := range items {
		if x == s {
			return items
		}
	}
	return append(items, s)
}
