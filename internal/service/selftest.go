package service

import (
	"context"
	"os/exec"
	"sync/atomic"
	"time"

	"github.com/vulnix0x4/a-better-antivirus/internal/config"
	"github.com/vulnix0x4/a-better-antivirus/internal/notify"
	"github.com/vulnix0x4/a-better-antivirus/internal/platform"
)

// selfTesting: the weekly self-test is running.
var selfTesting atomic.Bool

const selfTestEvery = 7 * 24 * time.Hour

// selfTestDue: a week since the last try, in the day (9:00 to 22:00, when
// the computer is likely on), and not on the first day ABA sees it.
func selfTestDue(now time.Time, st config.SelfTestState) bool {
	if h := now.Local().Hour(); h < 9 || h >= 22 || st.Tried.IsZero() {
		return false
	}
	if st.Tried.After(now.Add(24 * time.Hour)) { // a clock that moved back
		return true
	}
	if st.Time.IsZero() {
		return now.Sub(st.Tried) >= 24*time.Hour
	}
	return now.Sub(st.Tried) >= selfTestEvery
}

// selfTestCheck runs the weekly self-test when it's due: `vexward test
// --self-test`, the safe test with nobody told. Its result is in the
// weekly summary; one where ABA didn't react goes to the phone at once.
func (s *server) selfTestCheck(ctx context.Context) {
	s.mu.Lock()
	cfg := s.cfg
	s.mu.Unlock()
	if cfg == nil || cfg.SelfTestOff || selfTesting.Load() || fullScanning.Load() {
		return
	}
	now := time.Now()
	st, err := config.LoadState()
	if err != nil {
		return
	}
	if st.SelfTest.Tried.IsZero() {
		config.UpdateState(func(st *config.State) error { st.SelfTest.Tried = now; return nil })
		return
	}
	if !selfTestDue(now, st.SelfTest) || len(st.Frozen) > 0 {
		return // (not while something is frozen: the person is busy with it)
	}
	config.UpdateState(func(st *config.State) error { st.SelfTest.Tried = now; return nil })
	selfTesting.Store(true)
	go s.safe("self-test", func() {
		defer selfTesting.Store(false)
		tctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(tctx, s.cliExe, "test", "--self-test", "--json", "--yes")
		hideConsole(cmd)
		out, runErr := cmd.Output()
		if ctx.Err() != nil {
			return
		}
		st, err := config.LoadState()
		if err != nil {
			return
		}
		res := st.SelfTest
		if res.Time.Before(now) {
			// It didn't get as far as writing down how it went.
			res = config.SelfTestState{Tried: now, Time: time.Now(), Detail: "the self-test didn't run"}
			if runErr != nil {
				res.Detail += ": " + runErr.Error()
			}
			config.UpdateState(func(st *config.State) error { st.SelfTest = res; return nil })
		}
		s.log.Printf("self-test: ok=%v %dms %s", res.OK, res.LatencyMS, res.Detail)
		_ = out
		if res.Missed {
			title, body := notify.SelfTestMissedIn(notify.PhoneLang(), platform.PC)
			s.sendPhone(notify.Message{Title: title, Body: body, Priority: 4}, "the self-test was missed", 3)
		}
	})
}
