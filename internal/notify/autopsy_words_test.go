package notify

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/vulnix0x4/a-better-antivirus/internal/alerts"
	"github.com/vulnix0x4/a-better-antivirus/internal/config"
	"github.com/vulnix0x4/a-better-antivirus/internal/report"
)

// stolen is an autopsy as package autopsy writes it: it opened the Discord
// token store and Chrome's passwords, then sent to discord.com.
func stolen() *alerts.Alert {
	at := time.Date(2026, 11, 26, 18, 4, 31, 0, time.Local)
	a := &alerts.Alert{ID: "20261126-180431-2962", Time: at, Kind: alerts.KindRead, Tier: config.TierCritical,
		Title:   "Possible stealer: Umbral.exe opened your bait",
		Process: &alerts.Process{PID: 10608, Image: in("Downloads", "Umbral.exe")},
		Autopsy: &alerts.Autopsy{Answer: alerts.AnswerRead, Sent: alerts.SentSome, BaitAt: at,
			Headline: "It opened your Discord token store and your Chrome and then connected to discord.com, so assume it was sent. Act on it now.",
			Summary: []string{"Your Discord token store: 000005.ldb at 18:04:31, 58 ms before it opened the bait (the flight recorder saw it open it).",
				"After it opened your data, it sent about 814 bytes to discord.com (162.159.135.232:443) at 18:04:31."},
			Steps: []string{"Your Discord token store: change your Discord password (that ends the stolen login) and check for messages sent in your name.",
				"Your Chrome: from another device, sign out of every site you're logged in to in it (\"sign out of all devices\"), then change the passwords saved in it, email first. Stolen cookies stay valid until you sign out.",
				"Something VexWard has no words for."},
			Reads: []alerts.StoreRead{
				{Store: "discord", Name: "your Discord token store", Kind: "session", Path: in("AppData", "discord", "000005.ldb"), At: at.Add(-58 * time.Millisecond), PID: 10608, How: "the flight recorder saw it open it"},
				{Store: "chrome", Name: "your Chrome", Kind: "browser", Path: in("AppData", "Chrome", "Default", "Login Data"), At: at.Add(time.Second), PID: 10611, How: "the flight recorder saw a program it started open it (started by pid 10608)"},
			},
			Sends: []alerts.NetSend{{PID: 10608, To: "162.159.135.232:443", Name: "discord.com", First: at, Bytes: 814, BytesAfter: 814, After: true}},
		}}
	a.AddAction(config.ActionFreeze, nil, "1 process(es) frozen")
	return a
}

// autopsyCases are an autopsy of each kind: what it read and sent, read
// but stopped in time, can't tell, no sign (with and without real stores).
func autopsyCases() []*alerts.Alert {
	read := stolen()
	kept := stolen()
	kept.Autopsy.Sent, kept.Autopsy.Steps = alerts.SentNothing, nil
	kept.Autopsy.Summary = append(kept.Autopsy.Summary, "It's frozen and cut off from the network now, so nothing more can leave. End it.")
	unsure := stolen()
	unsure.Autopsy.Answer, unsure.Autopsy.Sent, unsure.Autopsy.Reads = alerts.AnswerUnknown, alerts.SentUnknown, nil
	unsure.Autopsy.Unsure = []string{"VexWard doesn't know when the program started (it had exited), so it can't tell how far back to look."}
	unsure.Autopsy.SentWhy = []string{"It wasn't frozen, so it could still send things after VexWard looked."}
	unsure.Autopsy.Watched = []alerts.StoreWatch{{Store: "discord", Name: "your Discord token store", Kind: "session", Watched: true},
		{Store: "chrome", Name: "your Chrome", Kind: "browser", Why: "the flight recorder wasn't running"}}
	none := stolen()
	none.Autopsy.Answer, none.Autopsy.Reads, none.Autopsy.Steps = alerts.AnswerNoSign, nil, nil
	none.Autopsy.Headline = "No sign it read anything real: VexWard found none of the usual places…"
	watched := stolen()
	watched.Autopsy.Answer, watched.Autopsy.Reads, watched.Autopsy.Steps, watched.Autopsy.Headline = alerts.AnswerNoSign, nil, nil, "No sign it read anything real. VexWard was watching …"
	watched.Autopsy.Watched = []alerts.StoreWatch{{Name: "your SSH keys", Watched: true, Since: time.Now().Add(-48 * time.Hour)}, {Name: "your Exodus wallet", Watched: true}}
	return []*alerts.Alert{read, kept, unsure, none, watched}
}

// englishLeft are words of the autopsy's English that mustn't be left in
// what it says in another language.
var englishLeft = []string{"It opened", "connected to", "Act on it", "change your", "flight recorder", "Your ", "your ",
	"sent about", "After it", " at 18", "Do this now", "From another device", "Full report", "Start menu", "run sudo", "No sign"}

// The autopsy in German: its popup, its notification and the phone message
// say what it opened, where it sent it and what to do, in German, with no
// English left but the names of programs and files.
func TestAutopsyInGerman(t *testing.T) {
	defer func(l string) { Lang = l }(Lang)
	var miss []string
	missed = func(_, key string) { miss = append(miss, key) }
	defer func() { missed = nil }()
	Lang = "de"

	a := stolen()
	head := AutopsyHeadline(a)
	if head != "Es hat Folgendes geöffnet: Ihr Discord-Token-Speicher und Ihr Chrome. Danach hat es sich mit discord.com verbunden, "+
		"gehen Sie also davon aus, dass es verschickt wurde. Handeln Sie jetzt." {
		t.Errorf("headline %q", head)
	}
	text := autopsyText(a)
	for _, want := range []string{
		"Ihr Discord-Token-Speicher: 000005.ldb um ", "der Flugschreiber hat gesehen, wie es sie geöffnet hat",
		"Ihr Chrome: Login Data um ", "ein von ihm gestartetes Programm sie geöffnet hat (gestartet von Prozess 10608))",
		"Nachdem es Ihre Daten geöffnet hatte: es hat etwa 814 Bytes an discord.com (162.159.135.232:443) gesendet",
		"Jetzt, von einem anderen Gerät aus (Ihrem Handy):",
		"1. Ihr Discord-Token-Speicher: Ändern Sie Ihr Discord-Passwort",
		"2. Ihr Chrome: Melden Sie sich von einem anderen Gerät aus auf jeder Website ab",
		"3. Something VexWard has no words for.", // a step it can't put in other words: as written
		"Der vollständige Bericht zeigt alles",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("popup text lacks %q:\n%s", want, text)
		}
	}
	m := FromAutopsyIn("de", a)
	if !strings.HasPrefix(m.Title, "Was Umbral.exe schon geöffnet hatte (") || m.Priority != 5 ||
		!strings.HasPrefix(m.Body, head+"\n1. Ihr Discord-Token-Speicher: Ändern Sie") || !strings.Contains(m.Body, "Vollständiger Bericht, am ") {
		t.Errorf("phone %q:\n%s", m.Title, m.Body)
	}
	Lang = "de" // (FromAutopsyIn put back what it found)
	for _, s := range []string{head, strings.ReplaceAll(text, "Something VexWard has no words for.", ""), m.Title, m.Body} {
		for _, w := range englishLeft {
			if strings.Contains(s, w) {
				t.Errorf("English %q left in:\n%s", w, s)
			}
		}
	}
	if !strings.HasPrefix(FromAutopsyIn("de", autopsyCases()[1]).Title, "Umbral.exe wurde gestoppt, bevor es etwas verschickt hat") {
		t.Error("nothing sent: the phone title")
	}

	// The full report page: its headings and its answer in German, its
	// details marked as English.
	Lang = "de"
	a.Ticks = []string{alerts.StepKey(a.Autopsy.Steps[0])}
	page := string(report.PageIn(a, ReportWords()))
	for _, want := range []string{`<html lang="de">`, "VexWard-Bericht: Umbral.exe", "VexWard: Umbral.exe wurde eingefroren", head[:40],
		"Jetzt erledigen, von einem anderen Gerät aus", "1. (erledigt) Ihr Discord-Token-Speicher", "Was es über das Netzwerk gesendet hat",
		"Die Einzelheiten unten sind auf Englisch", `<ul class="lines" lang="en">`, "Diese Seite ist nirgends auf diesem Computer gespeichert", "Warnung " + a.ID} {
		if !strings.Contains(page, want) {
			t.Errorf("the German page lacks %q", want)
		}
	}
	for _, w := range []string{"Do this now", "Shown ", "This page isn't saved", "What it sent over the network", "(done)", a.Autopsy.Headline} {
		if strings.Contains(page, w) {
			t.Errorf("English %q left on the German page", w)
		}
	}
	if len(miss) > 0 {
		t.Errorf("the German catalog lacks:\n%s", strings.Join(miss, "\n"))
	}
}

// In English the autopsy says what it wrote, word for word, and the page
// is the one `vexward report` always showed.
func TestAutopsyInEnglishUnchanged(t *testing.T) {
	defer func(l string) { Lang = l }(Lang)
	Lang = "en"
	a := stolen()
	if AutopsyHeadline(a) != a.Autopsy.Headline {
		t.Error("headline")
	}
	if h, s, st := autopsyWords(a); h != a.Autopsy.Headline || !reflect.DeepEqual(s, a.Autopsy.Summary) || !reflect.DeepEqual(st, a.Autopsy.Steps) {
		t.Error("summary or steps")
	}
	if FromAutopsyIn("en", a) != FromAutopsy(a) {
		t.Error("phone message")
	}
	if !reflect.DeepEqual(ReportWords(), report.English()) {
		t.Error("the page's words")
	}
}

// Each kind of autopsy has its headline in every language (not the
// English it was written in).
func TestAutopsyHeadlineInEveryLanguage(t *testing.T) {
	defer func(l string) { Lang = l }(Lang)
	for lang := range catalogs {
		Lang = lang
		for i, a := range autopsyCases() {
			if h := AutopsyHeadline(a); h == a.Autopsy.Headline || h == "" {
				t.Errorf("%s: case %d: headline %q", lang, i, h)
			}
		}
	}
}

// The app gets the headline in each language ABA speaks.
func TestAutopsyHeadlines(t *testing.T) {
	a := &alerts.Alert{Autopsy: &alerts.Autopsy{Answer: alerts.AnswerUnknown, Sent: alerts.SentNothing, Unsure: []string{"it ran before VexWard was watching"},
		Headline: "VexWard can't tell whether it read anything real, but nothing it ran sent anything over the network before it was frozen: nothing left this PC. You don't need to change anything."}}
	got := autopsyHeadlinesIn(a, "de", "es", "fr", "pt-BR", "en")
	for _, l := range []string{"de", "es", "fr", "pt-BR"} {
		if got[l] == "" || got[l] == a.Autopsy.Headline {
			t.Errorf("%s: %q", l, got[l])
		}
	}
	if Lang != "en" {
		t.Errorf("Lang left at %q", Lang)
	}
	if len(got) != 4 || len(autopsyHeadlinesIn(&alerts.Alert{}, "de")) != 0 {
		t.Error("headlines without an autopsy")
	}
}
