package notify

import (
	"strings"
	"sync"

	"github.com/4inzOoalGown/VexWard/internal/alerts"
	"github.com/4inzOoalGown/VexWard/internal/config"
	"github.com/4inzOoalGown/VexWard/internal/i18n"
)

// PhoneLang is the language of phone alerts: the one picked in the desktop
// app where the service can read it (Windows), else the system's.
func PhoneLang() string {
	if l := ChosenLang(); l != "" {
		return l
	}
	return i18n.Match(i18n.System())
}

// langMu: FromAlertIn borrows Lang, which the service otherwise never
// uses (its popups are the notify command's, a process of their own).
var langMu sync.Mutex

// FromAlertIn is the phone message about a in lang: FromAlert's, in English
// or in a language with no catalog; otherwise what happened, which program
// and what VexWard did, in that language. Like FromAlert it names a bait's file,
// never its folder.
func FromAlertIn(lang string, a *alerts.Alert) (m Message) {
	inLang(lang, func() { m = fromAlertLocalized(a) })
	return m
}

// inLang runs fn with Lang set to lang (the service's phone messages: Lang
// is otherwise the notify command's, a process of its own).
func inLang(lang string, fn func()) {
	langMu.Lock()
	defer langMu.Unlock()
	old := Lang
	Lang = lang
	defer func() { Lang = old }()
	fn()
}

// titled is title with the computer's name after it, for whoever gets alerts
// from more than one.
func titled(title string) string {
	if host := machineName(); host != "" {
		return title + " (" + host + ")"
	}
	return title
}

func fromAlertLocalized(a *alerts.Alert) Message {
	if !localized() {
		return FromAlert(a)
	}

	// The app on the phone already says it's VexWard: "VexWard: " (French "VexWard : ")
	// would only take room on the lock screen.
	title := popupTitle(a)
	for _, name := range []string{"VexWard", "ABA"} {
		if rest, ok := strings.CutPrefix(title, name); ok {
			title = strings.TrimLeft(rest, ": \u00a0\u202f")
		}
	}
	m := Message{Title: titled(title), Priority: 3}
	var b strings.Builder
	b.WriteString(headline(a) + "\n")
	for _, h := range a.Baits {
		b.WriteString("• " + baitLine(h) + "\n")
	}
	for _, l := range a.Mine.Lines() {
		b.WriteString(l + "\n")
	}
	if p := a.Process; p != nil {
		b.WriteString(tr("Program: %s (process number %d)", alerts.Visible(a.ExeName()), p.PID) + "\n")
		if p.Image != "" {
			b.WriteString(tr("Path: %s", alerts.Visible(p.Image)) + "\n")
		}
		b.WriteString(tr("%s: %s", tr(vouchLabel), sigWords(a)) + "\n")
		if o := p.Origin; o != nil && o.Where() != "" {
			b.WriteString(tr("Downloaded from: %s", alerts.Visible(o.Where())) + "\n")
		}
		if h := p.Hosted; h != nil {
			b.WriteString(h.Short() + "\n")
		}
	}
	for _, r := range a.Actions {
		if r.OK {
			b.WriteString("✓ " + actionDone(r) + "\n")
		} else {
			b.WriteString("✗ " + tr("Couldn't %s: %s", actionVerb(r.Action), r.Detail) + "\n")
		}
	}
	if a.Learning {
		b.WriteString(tr("Learning mode: nothing was blocked. Review with `vexward learn`.") + "\n")
	}
	b.WriteString(tr("Alert %s", a.ID))
	m.Body = b.String()
	switch a.Tier {
	case config.TierCritical:
		m.Priority = 5
	case config.TierWarn:
		m.Priority = 4
	}
	if a.Test {
		m.Title = "[TEST] " + m.Title
		m.Priority = 3
	}
	return m
}
