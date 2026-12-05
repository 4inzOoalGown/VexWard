package notify

import (
	"fmt"
	"strings"
	"time"

	"github.com/vulnix0x4/a-better-antivirus/internal/platform"
	"github.com/vulnix0x4/a-better-antivirus/internal/weekly"
)

// The phone messages the service (and `vexward phone test`) sends about itself, in lang (PhoneLang):
// ABA was switched off, is back, ended without stopping (see the service's
// stopwarn.go), and the weekly summary.

// TestMessage is `vexward phone test`'s message (the app's test too).
func TestMessage(lang string) (m Message) {
	inLang(lang, func() {
		m = Message{Title: tr("VexWard test alert"), Body: tr("If you can read this, phone alerts work."), Priority: 3}
	})
	return m
}

// SetUpMessage is the test sent as phone alerts are set up.
func SetUpMessage(lang string) (m Message) {
	inLang(lang, func() {
		m = Message{Title: tr("VexWard is set up"), Priority: 3,
			Body: tr("Phone alerts work: if something takes the bait on your %s, you'll hear about it here.", tr(platform.PC))}
	})
	return m
}

// StoppedMessage: the service was stopped at, not by ABA itself.
func StoppedMessage(lang string, at time.Time) (m Message) {
	inLang(lang, func() {
		m = Message{Title: titled(tr("VexWard was switched off")), Priority: 5,
			Body: tr("VexWard's protection on this %s was switched off at %s, and not by an update or by uninstalling VexWard.", tr(platform.PC), clock(at, at)) + "\n" +
				tr("If that wasn't you: malware often switches protection off first. Have a look at the %s soon; restarting it starts VexWard again.", tr(platform.PC))}
	})
	return m
}

// BackOnMessage: the service runs again (now) after a stop at from.
func BackOnMessage(lang string, from, now time.Time) (m Message) {
	inLang(lang, func() {
		m = Message{Title: titled(tr("VexWard is protecting again")), Priority: 3,
			Body: tr("VexWard was off for %s (since %s). It's protecting this %s again.", span(now.Sub(from)), clock(from, now), tr(platform.PC))}
	})
	return m
}

// EndedMessage: the service ended without stopping, after its last sign of
// life at last, and started again (now).
func EndedMessage(lang string, last, now time.Time) (m Message) {
	inLang(lang, func() {
		m = Message{Title: titled(tr("VexWard was ended unexpectedly")), Priority: 4,
			Body: tr("VexWard ended without being stopped (its last sign of life was at %s) and started again at %s.", clock(last, now), clock(now, now)) + "\n" +
				tr("That can be a fault in VexWard, or a program that ended it: malware often does that first. If it happens again, have a look at the %s.", tr(platform.PC))}
	})
	return m
}

// clock is t as the time of day, with the day before it if it isn't now's.
func clock(t, now time.Time) string {
	t, now = t.Local(), now.Local()
	if y, m, d := t.Date(); y == now.Year() && m == now.Month() && d == now.Day() {
		return t.Format("15:04")
	}
	day := map[string]string{"de": "02.01.", "es": "02/01", "fr": "02/01", "pt-BR": "02/01"}[Lang]
	if day == "" {
		day = "Jan 2,"
	}
	return t.Format(day + " 15:04")
}

// span is how long d is, in minutes (under two hours), hours or days.
func span(d time.Duration) string {
	switch {
	case d < 2*time.Hour:
		n := int(d.Round(time.Minute) / time.Minute)
		if n <= 1 {
			return tr("1 minute")
		}
		return tr("%d minutes", n)
	case d < 48*time.Hour:
		n := int(d.Round(time.Hour) / time.Hour)
		if n == 1 {
			return tr("1 hour")
		}
		return tr("%d hours", n)
	}
	return tr("%d days", int(d.Round(24*time.Hour)/(24*time.Hour)))
}

// WeeklyIn is the weekly summary in lang: weekly.Message's, in English.
func WeeklyIn(lang string, w weekly.Week, pc string) (title, body string) {
	inLang(lang, func() {
		if !localized() {
			title, body = weekly.Message(w, pc)
			return
		}
		title = tr("VexWard weekly summary")
		if w.Computer != "" {
			title += " (" + w.Computer + ")"
		}
		var parts []string
		switch {
		case w.Baits == 0:
			parts = append(parts, tr("no baits planted"))
		case w.Healthy < w.Baits:
			parts = append(parts, tr("%s of %s baits armed (%s)", num(w.Healthy), num(w.Baits), count(w.Baits-w.Healthy, tr("1 needs a look"), tr("%s need a look", num(w.Baits-w.Healthy)))))
		default:
			parts = append(parts, count(w.Baits, tr("1 bait armed"), tr("%s baits armed", num(w.Baits))))
		}
		parts = append(parts, count(w.Catches, tr("1 catch"), tr("%s catches", num(w.Catches))))
		if w.Quiet > 0 {
			parts = append(parts, count(w.Quiet, tr("1 harmless touch noted"), tr("%s harmless touches noted", num(w.Quiet))))
		}
		if w.ShieldOn {
			parts = append(parts, tr("NetShield blocked %s", count(w.Blocked, tr("1 unwanted site"), tr("%s unwanted sites", num(w.Blocked)))))
		}
		lead := tr("This week: %s.", strings.Join(parts, ", "))
		if w.Catches == 0 && w.Waiting == 0 && w.Healthy == w.Baits && w.Baits > 0 {
			lead = tr("All quiet this week: %s.", strings.Join(parts, ", "))
		}
		body = lead
		if w.Waiting > 0 {
			body += " " + count(w.Waiting, tr("1 alert waits for your answer on the %s.", tr(pc)), tr("%s alerts wait for your answer on the %s.", num(w.Waiting), tr(pc)))
		} else if w.Catches > 0 {
			body += " " + tr("The reports are in VexWard on the %s.", tr(pc))
		}
		switch w.SelfTest {
		case "ok":
			body += " " + tr("The weekly self-test was caught, as it should be.")
		case "missed":
			body += " " + tr("VexWard didn't react to its weekly self-test: run `vexward doctor` on the %s.", tr(pc))
		}
		switch w.Scan {
		case "clean":
			body += " " + tr("The monthly full scan found nothing.")
		case "found":
			body += " " + tr("The monthly full scan found %s.", count(w.ScanFound, tr("1 threat"), tr("%s threats", num(w.ScanFound))))
		case "failed":
			body += " " + tr("The monthly full scan didn't finish (it's tried again).")
		case "running":
			body += " " + tr("The monthly full scan is running.")
		}
	})
	return title, body
}

// count is one for n == 1, else many.
func count(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// num writes n with Lang's thousands separator (1,240; 1.240; 1 240).
func num(n int) string {
	s := fmt.Sprint(n)
	if n < 0 {
		return s
	}
	sep := map[string]string{"de": ".", "es": ".", "pt-BR": ".", "fr": " "}[Lang]
	if sep == "" {
		sep = ","
	}
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + sep + s[i:]
	}
	return s
}
