package service

import (
	"context"
	"time"

	"github.com/4inzOoalGown/VexWard/internal/config"
	"github.com/4inzOoalGown/VexWard/internal/notify"
	"github.com/4inzOoalGown/VexWard/internal/svcctl"
)

// The phone warning when VexWard is switched off: malware often switches
// protection off before it does anything else, and a stopped service sends
// no alerts. (The "VexWard isn't running" check, package watchdog, says so on
// the computer; it can't reach the phone, whose settings only the service
// can read.)
//
//   - Stopped some other way than VexWard's own (an update, a reinstall, an
//     uninstall, a repair: see svcctl.PlannedStop), while the computer isn't
//     shutting down: the phone hears it at once. When VexWard runs again, that
//     it's back, and how long it was off.
//   - Ended without stopping (killed, or a crash) while the computer kept
//     running: the phone hears it when VexWard has started again.
//
// Only where phone alerts are set up; never for a shutdown or a restart of
// the computer.

// offKind is what the phone hears as the service starts.
type offKind int

const (
	offNone   offKind = iota
	offBack           // VexWard runs again after a stop the phone was warned about (or might have been)
	offKilled         // VexWard ended without stopping, and started again
)

// offAtStart decides what the phone hears as the service starts: from the
// last run's record (prev), the service's last check-in (beat), when the
// computer started (boot: zero if unknown) and whether VexWard announced a stop
// itself (planned).
func offAtStart(prev config.RunRecord, beat, boot time.Time, planned bool) (offKind, time.Time) {
	if prev.Started.IsZero() || planned {
		return offNone, time.Time{} // the first run that keeps a record, or VexWard's own stop
	}
	switch prev.End {
	case config.EndStopped:
		return offBack, prev.Ended
	case config.EndUnsure:
		if boot.IsZero() || boot.After(prev.Ended) {
			return offNone, time.Time{} // it was (or may have been) the computer shutting down
		}
		return offBack, prev.Ended
	case "":
		last := prev.Started
		if beat.After(last) {
			last = beat
		}
		if boot.IsZero() || boot.After(last) {
			return offNone, time.Time{} // the computer went down with it (a power cut, a system crash)
		}
		return offKilled, last
	}
	return offNone, time.Time{} // a shutdown, or VexWard's own stop
}

// startRun keeps the record of this run, and tells the phone about the end
// of the last one if it should hear about it. Called first thing, before
// the heartbeat is renewed.
func (s *server) startRun() {
	now := time.Now()
	planned := svcctl.PlannedStop(now)
	var prev config.RunRecord
	var beat time.Time
	config.UpdateState(func(st *config.State) error {
		prev, beat = st.Run, st.Heartbeat
		st.Run = config.RunRecord{Started: now}
		return nil
	})
	svcctl.ClearPlannedStop()
	kind, from := offAtStart(prev, beat, bootTime(), planned)
	if kind == offNone {
		return
	}
	s.log.Printf("VexWard was off since %s (%s): telling the phone", from.Format(time.RFC3339), map[offKind]string{offBack: "stopped", offKilled: "ended without stopping"}[kind])
	lang := notify.PhoneLang()
	var msg notify.Message
	if kind == offBack {
		msg = notify.BackOnMessage(lang, from, now)
	} else {
		msg = notify.EndedMessage(lang, from, now)
	}
	go s.sendPhone(msg, "VexWard was off", 3)
}

// endRun records how this run ends (the service is stopping), and warns the
// phone if nobody it should trust stopped it. It waits for the warning (a
// few seconds at most): what stops the service doesn't wait for long.
func (s *server) endRun() {
	now := time.Now()
	end := config.EndStopped
	switch stopping, known := s.systemStopping(); {
	case svcctl.PlannedStop(now):
		end = config.EndPlanned
	case stopping:
		end = config.EndShutdown
	case !known:
		end = config.EndUnsure
	}
	config.UpdateState(func(st *config.State) error {
		st.Run.Ended, st.Run.End = now, end
		return nil
	})
	s.log.Printf("the service stops (%s)", end)
	if end == config.EndStopped {
		s.sendPhoneWithin(notify.StoppedMessage(notify.PhoneLang(), now), "VexWard was stopped", 8*time.Second)
	}
}

// sendPhone sends msg to the phone alerts set up (if they are), trying
// tries times; what is named in the log.
func (s *server) sendPhone(msg notify.Message, what string, tries int) {
	s.mu.Lock()
	sec, dial := s.secrets, s.dial
	s.mu.Unlock()
	if sec == nil || !sec.AnyPhone() {
		return
	}
	snd := notify.NewSenders(sec, dial)
	var err error
	for i := 0; i < tries; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		err = snd.Send(ctx, msg)
		cancel()
		if err == nil {
			s.log.Printf("phone told: %s", what)
			return
		}
		time.Sleep(time.Duration(2<<i) * time.Second)
	}
	s.log.Printf("phone not told (%s): %v", what, err)
}

// sendPhoneWithin is sendPhone, once, for at most d.
func (s *server) sendPhoneWithin(msg notify.Message, what string, d time.Duration) {
	s.mu.Lock()
	sec, dial := s.secrets, s.dial
	s.mu.Unlock()
	if sec == nil || !sec.AnyPhone() {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), d)
	defer cancel()
	if err := notify.NewSenders(sec, dial).Send(ctx, msg); err != nil {
		s.log.Printf("phone not told (%s): %v", what, err)
		return
	}
	s.log.Printf("phone told: %s", what)
}
