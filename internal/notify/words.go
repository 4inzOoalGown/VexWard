package notify

// The words of popups and notifications, in the person's language. The
// English is in the code (each tr key is the English, as a format); other
// languages have a catalog here (words_<lang>.go): every language the app
// speaks. A language without one would get the English.

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/vulnix0x4/a-better-antivirus/internal/alerts"
	"github.com/vulnix0x4/a-better-antivirus/internal/config"
	"github.com/vulnix0x4/a-better-antivirus/internal/i18n"
	"github.com/vulnix0x4/a-better-antivirus/internal/platform"
)

// Lang is the language this process's popups and notifications speak (one
// of i18n.Languages). Set once, by UseLanguage, before anything is shown.
var Lang = "en"

// catalogs: the languages popups have words for besides English.
var catalogs = map[string]map[string]string{"de": wordsDE, "es": wordsES, "fr": wordsFR, "pt-BR": wordsPT}

// missed is told of each key a catalog lacks (tests).
var missed func(lang, key string)

// UseLanguage picks the language for this process's popups: chosen (the
// desktop app's setting, as the service read it) when it's one ABA has,
// else the app's setting as this process can read it, else the system's.
func UseLanguage(chosen string) {
	switch {
	case i18n.Supported(chosen):
		Lang = chosen
	case i18n.Supported(ChosenLang()):
		Lang = ChosenLang()
	default:
		Lang = i18n.Match(i18n.System())
	}
}

// T is tr, for the notify command's own few words.
func T(key string, args ...any) string { return tr(key, args...) }

// tr is key (the English, as a format) in Lang, formatted with args.
func tr(key string, args ...any) string {
	f := key
	if c := catalogs[Lang]; c != nil {
		if w, ok := c[key]; ok {
			f = w
		} else if missed != nil {
			missed(Lang, key)
		}
	}
	if len(args) == 0 {
		return f
	}
	return fmt.Sprintf(f, args...)
}

// localized: popups are in a language other than English, laid out for it
// (Details: what happened, which program, what ABA did).
func localized() bool { return Lang != "en" && catalogs[Lang] != nil }

// ChosenLang is the language picked in the desktop app's settings, where
// this process can read them (prefsPath); "" if it can't, or the app
// follows the system.
func ChosenLang() string {
	p := prefsPath()
	if p == "" {
		return ""
	}
	fi, err := os.Lstat(p)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > 4096 {
		return ""
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	var prefs struct {
		Lang string `json:"lang"`
	}
	if json.Unmarshal(b, &prefs) != nil || !i18n.Supported(prefs.Lang) {
		return ""
	}
	return prefs.Lang
}

// ToastText is the notification about a in the person's language: what
// happened, in a line. appOpens: the desktop app shows the rest (the alert
// then carries no program details: see ToastAlert).
func ToastText(a *alerts.Alert, appOpens bool) (title, body string) {
	if !localized() {
		title = strings.TrimPrefix(a.Title, "ABA: ")
		if !strings.HasPrefix(title, "VexWard: ") {
			title = "VexWard: " + title
		}
		return title, a.Summary
	}
	known := a.Process != nil
	frozen := a.Did(config.ActionFreeze) && !a.Did(config.ActionKill)
	switch {
	case a.Test:
		title = tr("VexWard: the safe test")
	case a.Did(config.ActionKill) && known:
		title = tr("VexWard: %s was killed", a.ExeName())
	case a.Did(config.ActionKill):
		title = tr("VexWard killed a program")
	case frozen && known:
		title = tr("VexWard: %s was frozen", a.ExeName())
	case frozen:
		title = tr("VexWard froze a program")
	case a.Did(config.ActionIsolate) || a.Did(config.ActionDisableAdapters):
		title = tr("VexWard took the %s offline", tr(platform.PC))
	case a.Tier == config.TierInfo:
		title = tr("VexWard noted something")
	default:
		title = tr("VexWard: something suspicious happened")
	}
	body = headline(a)
	if appOpens {
		body += " " + tr("The VexWard app shows which program it was and what it did.")
	}
	return title, body
}

// AutopsyToast is the notification that the autopsy's report is open in
// the desktop app (a carries no more than ToastAlert's, and Autopsy.Sent
// when nothing was sent).
func AutopsyToast(a *alerts.Alert) (title, body string) {
	if !localized() {
		return a.Title, a.Summary
	}
	if a.Autopsy != nil && a.Autopsy.Sent == alerts.SentNothing {
		title = tr("VexWard: %s was stopped before it sent anything", a.ExeName())
	} else {
		title = tr("VexWard: what %s had already opened", a.ExeName())
	}
	return title, tr("The full report is open in VexWard.")
}

// popupTitle is the popup's title.
func popupTitle(a *alerts.Alert) string {
	if !localized() {
		return "VexWard: " + a.Title
	}
	exe := a.ExeName()
	switch {
	case a.Test:
		return tr("VexWard: the safe test")
	case a.Process == nil:
		return tr("VexWard: a warning")
	case a.Did(config.ActionKill):
		return tr("VexWard: %s was killed", exe)
	case a.Did(config.ActionFreeze):
		return tr("VexWard: %s was frozen", exe)
	}
	return tr("VexWard: %s was caught", exe)
}

// wreck: the alert is about files of yours rewritten or deleted in several
// folders (the engine's ransomware rule), not one bait.
func wreck(a *alerts.Alert) bool {
	return len(a.Verdict.Reasons) > 0 && strings.Contains(a.Verdict.Reasons[0], " different folders within ")
}

// headline is what happened, in one sentence, from what the alert knows
// (not its English summary).
func headline(a *alerts.Alert) string {
	exe := tr("A program")
	if a.Process != nil {
		exe = a.ExeName()
	}
	crit := a.Tier == config.TierCritical
	switch {
	case a.Test:
		return tr("The safe test: a fake stealer opened one of VexWard's baits, the way a real one would.")
	case len(a.Verdict.Swept) > 1:
		return tr("Likely stealer: %s went through the data of %d different apps.", exe, len(a.Verdict.Swept))
	}
	switch a.Kind {
	case alerts.KindRead:
		if crit {
			return tr("Likely stealer: %s opened one of VexWard's baits.", exe)
		}
		return tr("%s opened one of VexWard's baits.", exe)
	case alerts.KindWrite:
		switch {
		case wreck(a):
			return tr("Possible ransomware: %s went to overwrite your files in several folders.", exe)
		case crit:
			return tr("Possible ransomware: %s went to overwrite one of VexWard's baits.", exe)
		}
		return tr("%s changed one of VexWard's baits.", exe)
	case alerts.KindDelete:
		switch {
		case wreck(a):
			return tr("Possible wiper or ransomware: %s deleted your files in several folders.", exe)
		case crit:
			return tr("Possible wiper or ransomware: %s deleted one of VexWard's baits.", exe)
		}
		return tr("%s deleted one of VexWard's baits.", exe)
	case alerts.KindClipper:
		return tr("%s swapped the wallet address you copied for another one.", exe)
	case alerts.KindMiner:
		return tr("%s tried to mine cryptocurrency in secret.", exe)
	case alerts.KindPassword:
		return tr("%s asked for your password in a window of its own.", exe)
	case alerts.KindDefender:
		return tr("%s changed Defender's or the browser's protection.", exe)
	case alerts.KindTamper:
		return tr("Something tried to switch part of VexWard off.")
	case alerts.KindBaitMissing:
		return tr("One of VexWard's baits is gone.")
	case alerts.KindAuditRemoved:
		return tr("Something took the watch off one of VexWard's baits.")
	case alerts.KindAuditDisabled:
		return tr("File auditing was switched off on this %s.", tr(platform.PC))
	case alerts.KindDecoyRetired:
		return tr("You installed the real app, so VexWard took its decoy away.")
	}
	return sentence(a.Summary)
}

// detailsLocalized is Details for a language other than English: what
// happened, which program, what ABA did, each under its own heading.
func detailsLocalized(a *alerts.Alert) string {
	var b strings.Builder
	b.WriteString(headline(a) + "\n")
	switch a.Tier {
	case config.TierCritical:
		b.WriteString(tr("Rating: dangerous") + "\n")
	case config.TierWarn:
		b.WriteString(tr("Rating: suspicious") + "\n")
	}

	b.WriteString("\n" + tr("What happened:") + "\n")
	for _, h := range a.Baits {
		b.WriteString(baitLine(h) + "\n")
		if h.Path != "" {
			b.WriteString(alerts.Visible(h.Path) + "\n")
		}
	}
	for _, l := range a.Mine.Lines() {
		b.WriteString(l + "\n")
	}
	if a.Summary != "" && !a.Test {
		b.WriteString(tr("Why VexWard stepped in: %s", sentence(a.Summary)) + "\n")
	}

	if p := a.Process; p != nil {
		b.WriteString("\n" + tr("Which program:") + "\n")
		b.WriteString(tr("%s (process number %d)", alerts.Visible(a.ExeName()), p.PID) + "\n")
		if p.Image != "" {
			b.WriteString(alerts.Visible(p.Image) + "\n")
		}
		b.WriteString(tr("%s: %s", tr(vouchLabel), sigWords(a)) + "\n")
		if o := p.Origin; o != nil && o.Where() != "" {
			b.WriteString(tr("Downloaded from: %s", alerts.Visible(o.Where())) + "\n")
		}
		if h := p.Hosted; h != nil {
			b.WriteString(h.Line(nil) + "\n")
		}
		switch {
		case len(p.Parents) > 1:
			b.WriteString(tr("Started by: %s", alerts.StartChain(p, a.ExeName())) + "\n")
		case len(p.Parents) == 1 && !p.Parents[0].Exited:
			b.WriteString(tr("Started by: %s", alerts.Visible(procBase(p.Parents[0].Image))) + "\n")
		}
		for _, l := range alerts.SecurityLines(p) {
			b.WriteString(l + "\n")
		}
	}

	b.WriteString("\n" + tr("What VexWard did:") + "\n")
	if len(a.Actions) == 0 {
		switch {
		case a.Test:
			b.WriteString(tr("Nothing needed doing: it was only a test.") + "\n")
		case a.Tier == config.TierInfo:
			b.WriteString(tr("Nothing: it looked legitimate, so VexWard only noted it.") + "\n")
		default:
			b.WriteString(tr("Nothing was stopped: your protection level only warns.") + "\n")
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
		b.WriteString("\n" + tr("Learning mode: nothing was blocked. Review with `vexward learn`.") + "\n")
	}
	return b.String()
}

// baitLine says what the program did to a bait.
func baitLine(h alerts.BaitHit) string {
	switch h.Access {
	case "delete":
		return tr("It deleted VexWard's bait %s", baitFile(h))
	case "write", "change":
		return tr("It changed VexWard's bait %s", baitFile(h))
	case "swap":
		return tr("It swapped the wallet address on the clipboard")
	case "mine":
		return tr("It tried to mine at %s", h.Name)
	case "password":
		return tr("It went for %s", h.Name)
	}
	return tr("It read VexWard's bait %s", baitFile(h))
}

// baitFile names a bait by its file (the same in every language), or by its
// English name where it has no file.
func baitFile(h alerts.BaitHit) string {
	if h.Path != "" {
		return alerts.Visible(procBase(h.Path))
	}
	return h.Name
}

// sigWords is who vouches for the program (provenance's describe, in Lang).
func sigWords(a *alerts.Alert) string {
	r := a.Process.Signature
	var s string
	if runtime.GOOS == "linux" {
		switch {
		case r.Valid:
			s = tr("part of the %s package", r.Signer)
		case r.Error != "":
			s = r.Error
		default:
			s = tr("no package owns it")
		}
	} else {
		switch {
		case r.Valid:
			s = tr("signed by %s", r.Signer)
		case r.Signed && runtime.GOOS == "windows":
			s = tr("INVALID signature (%s)", r.Error)
		case r.Unknown:
			s = tr("not checked (%s)", strings.TrimPrefix(r.Error, "not checked: "))
		case strings.HasPrefix(r.Error, "not checked: "):
			s = tr("taken as unsigned: VexWard couldn't check it (%s)", strings.TrimPrefix(r.Error, "not checked: "))
		case r.Error != "":
			s = tr("no valid signature: %s", r.Error)
		default:
			s = tr("not signed")
		}
	}
	if a.Kind == alerts.KindMiner && r.Valid {
		s += tr(". The file itself is genuine: the miner is hiding inside it")
	}
	return s
}

// actionDone says what ABA did (config.Action's Done, in Lang; the rarer
// details stay as the engine wrote them).
func actionDone(r alerts.ActionResult) string {
	switch r.Action {
	case config.ActionFreeze:
		if strings.HasPrefix(r.Detail, config.InjectorFrozen) {
			return tr("Froze the program that put its code in")
		}
		return tr("Froze it: it can't do anything any more")
	case config.ActionKill:
		return tr("Killed it")
	case config.ActionBlockProgram:
		if strings.HasPrefix(r.Detail, config.StarterBlocked) {
			return tr("Cut the internet of what started it")
		}
		return tr("Cut its internet")
	case config.ActionIsolate, config.ActionDisableAdapters:
		return tr("Took the %s offline (VexWard's own alerts still get out)", tr(platform.PC))
	case config.ActionLeftRunning:
		return tr("Left it running: it's the browser you're using")
	case config.ActionPutBack:
		return tr("Put back what it changed")
	}
	return config.Action(r.Action).Done(r.Detail)
}

// actionVerb is what ABA tried, for a line saying it couldn't.
func actionVerb(a config.Action) string {
	switch a {
	case config.ActionFreeze:
		return tr("freeze it")
	case config.ActionKill:
		return tr("kill it")
	case config.ActionBlockProgram:
		return tr("cut its internet")
	case config.ActionIsolate, config.ActionDisableAdapters:
		return tr("take the %s offline", tr(platform.PC))
	}
	return a.Verb()
}
