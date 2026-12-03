package notify

import (
	"strings"
	"sync"

	"github.com/vulnix0x4/a-better-antivirus/internal/alerts"
	"github.com/vulnix0x4/a-better-antivirus/internal/config"
	"github.com/vulnix0x4/a-better-antivirus/internal/i18n"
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
// and what ABA did, in that language. Like FromAlert it names a bait's file,
// never its folder.
func FromAlertIn(lang string, a *alerts.Alert) Message {
	langMu.Lock()
	defer langMu.Unlock()
	old := Lang
	Lang = lang
	defer func() { Lang = old }()
	if !localized() {
		return FromAlert(a)
	}

	// The app on the phone already says it's ABA: "ABA: " (French "ABA : ")
	// would only take room on the lock screen.
	title := popupTitle(a)
	if rest, ok := strings.CutPrefix(title, "ABA"); ok {
		title = strings.TrimLeft(rest, ": \u00a0\u202f")
	}
	m := Message{Title: title, Priority: 3}
	if host := machineName(); host != "" {
		m.Title += " (" + host + ")"
	}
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
		b.WriteString(tr("Learning mode: nothing was blocked. Review with `aba learn`.") + "\n")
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
