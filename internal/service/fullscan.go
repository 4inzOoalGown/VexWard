package service

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/vulnix0x4/a-better-antivirus/internal/config"
	"github.com/vulnix0x4/a-better-antivirus/internal/fullscan"
	"github.com/vulnix0x4/a-better-antivirus/internal/notify"
	"github.com/vulnix0x4/a-better-antivirus/internal/platform"
)

// fullScanning: the monthly full scan is running (it takes hours; the main
// loop doesn't wait for it).
var fullScanning atomic.Bool

// fullScanCheck starts the monthly full scan when it's due (package
// fullscan). What it found goes to the phone at once; the weekly summary
// and `vexward full-scan` say how it went either way.
func (s *server) fullScanCheck(ctx context.Context) {
	s.mu.Lock()
	cfg := s.cfg
	s.mu.Unlock()
	if cfg == nil || cfg.FullScanOff || fullscan.Scanner() == "" || fullScanning.Load() {
		return
	}
	now := time.Now()
	st, err := config.LoadState()
	if err != nil {
		return
	}
	if st.FullScan.Tried.IsZero() {
		// The first time: on record, and the first scan a day from now.
		config.UpdateState(func(st *config.State) error { st.FullScan.Tried = now; return nil })
		return
	}
	if !fullscan.Due(now, st.FullScan) {
		return
	}
	// On record before it starts: a service stopped halfway tries again
	// later, not at once (see fullscan.Due).
	config.UpdateState(func(st *config.State) error {
		st.FullScan.Tried, st.FullScan.Started, st.FullScan.Outcome = now, now, fullscan.OutcomeRunning
		st.FullScan.Scanner, st.FullScan.Ended = fullscan.Scanner(), time.Time{}
		return nil
	})
	fullScanning.Store(true)
	home := cfg.User.Profile
	s.log.Printf("full scan: started (%s)", fullscan.Scanner())
	go s.safe("full scan", func() {
		defer fullScanning.Store(false)
		res := fullscan.Run(ctx, home)
		if ctx.Err() != nil {
			// The service is stopping: tried again in a few hours.
			s.log.Printf("full scan: stopped with the service")
			config.UpdateState(func(st *config.State) error {
				st.FullScan.Outcome, st.FullScan.Detail = fullscan.OutcomeFailed, "stopped with VexWard's service"
				return nil
			})
			return
		}
		config.UpdateState(func(st *config.State) error { st.FullScan = res; return nil })
		s.log.Printf("full scan: %s (%d found) %s", res.Outcome, res.Found, res.Detail)
		if res.Outcome == fullscan.OutcomeFound {
			title, body := notify.FullScanFoundIn(notify.PhoneLang(), res, platform.PC)
			s.sendPhone(notify.Message{Title: title, Body: body, Priority: 4}, "full scan found something", 3)
		}
	})
}
