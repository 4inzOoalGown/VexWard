package notify

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/vulnix0x4/a-better-antivirus/internal/alerts"
	"github.com/vulnix0x4/a-better-antivirus/internal/classify"
	"github.com/vulnix0x4/a-better-antivirus/internal/config"
	"github.com/vulnix0x4/a-better-antivirus/internal/origin"
	"github.com/vulnix0x4/a-better-antivirus/internal/procinfo"
	"github.com/vulnix0x4/a-better-antivirus/internal/provenance"
	"github.com/vulnix0x4/a-better-antivirus/internal/weekly"
)

// otherKeys are the words tr is given from a variable or a constant, not a
// string written in the call: every system's, since a catalog serves all.
var otherKeys = []string{
	"PC", "Mac", "machine",
	"Signature", "Package",
	`Windows' own "Do you want to allow this app to make changes" question`,
	`macOS's own password window, naming VexWard`,
	"your desktop's own administrator password window",
	"the Start menu", "Applications, Launchpad or Spotlight", "your applications",
	showReportLabel, AppArrivedTitle,
	// report.Where, on each system.
	"Start menu > VexWard", "Start menu > VexWard reports", "in Terminal, run sudo vexward reports", "in a terminal, run sudo vexward reports",
}

// literalKeys are the strings written in tr( and T( calls in the notify
// package and the notify command, with their literal pieces joined.
func literalKeys(t *testing.T) []string {
	t.Helper()
	files, _ := filepath.Glob("*.go")
	files = append(files, filepath.Join("..", "cli", "commands.go"))
	fset := token.NewFileSet()
	seen := map[string]bool{}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			name := ""
			switch fn := call.Fun.(type) {
			case *ast.Ident:
				name = fn.Name
			case *ast.SelectorExpr:
				if x, ok := fn.X.(*ast.Ident); ok && x.Name == "notify" {
					name = fn.Sel.Name
				}
			}
			if (name != "tr" || filepath.Base(f) == "commands.go") && name != "T" {
				return true
			}
			if s, ok := constString(call.Args[0]); ok {
				seen[s] = true
			}
			return true
		})
	}
	var keys []string
	for k := range seen {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func constString(e ast.Expr) (string, bool) {
	switch e := e.(type) {
	case *ast.BasicLit:
		if e.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(e.Value)
		return s, err == nil
	case *ast.BinaryExpr:
		if e.Op != token.ADD {
			return "", false
		}
		a, ok1 := constString(e.X)
		b, ok2 := constString(e.Y)
		return a + b, ok1 && ok2
	case *ast.ParenExpr:
		return constString(e.X)
	}
	return "", false
}

var verb = regexp.MustCompile(`%[-+# 0-9.]*[a-zA-Z%]`)

// Every catalog has words for every key, with the same values in the same
// order, and nothing it doesn't need.
func TestCatalogsHaveEveryKey(t *testing.T) {
	keys := append(literalKeys(t), otherKeys...)
	if len(keys) < 80 {
		t.Fatalf("found only %d keys: is the parsing broken?", len(keys))
	}
	if os.Getenv("ABA_DUMP_KEYS") != "" {
		for _, k := range keys {
			t.Logf("%q", k)
		}
	}
	for lang, cat := range catalogs {
		for _, k := range keys {
			w, ok := cat[k]
			if !ok {
				t.Errorf("%s: no words for %q", lang, k)
				continue
			}
			if a, b := verb.FindAllString(k, -1), verb.FindAllString(w, -1); !slices.Equal(a, b) {
				t.Errorf("%s: %q has %v, its words %q have %v", lang, k, a, w, b)
			}
			for _, prefix := range []string{"Yes = ", "No = ", "Cancel = "} {
				if strings.Contains(k, "\n"+prefix) || strings.HasPrefix(k, prefix) {
					if want := cat[strings.TrimSuffix(prefix, " = ")] + " = "; !strings.Contains(w, want) {
						t.Errorf("%s: %q: its answers must start %q (the buttons say that)", lang, w, want)
					}
				}
			}
		}
		for k := range cat {
			if !slices.Contains(keys, k) {
				t.Errorf("%s: %q isn't used any more", lang, k)
			}
		}
	}
}

// in is a path under the sample's home folder, as this system writes it.
func in(parts ...string) string {
	home := "/home/you"
	if runtime.GOOS == "windows" {
		home = `C:\Users\you`
	}
	return filepath.Join(append([]string{home}, parts...)...)
}

func sampleAlert() *alerts.Alert {
	a := &alerts.Alert{
		ID: "A1", Kind: alerts.KindRead, Tier: config.TierCritical,
		Title:   "Possible stealer: FreeRobux.exe read your bait",
		Summary: "unsigned program running from a user-writable folder: typical of stealers",
		Baits:   []alerts.BaitHit{{Name: "password list on the Desktop", Path: in("Desktop", "passwords.txt"), Access: "read"}},
		Process: &alerts.Process{PID: 4812, Image: in("Downloads", "FreeRobux.exe"),
			Origin:  &origin.Origin{File: in("Downloads", "FreeRobux.exe"), URL: "https://free-robux.example/download/FreeRobux.exe"},
			Parents: []procinfo.Parent{{PID: 1200, Image: `C:\Windows\explorer.exe`}}},
	}
	a.AddAction(config.ActionFreeze, nil, "1 process(es) frozen")
	a.AddAction(config.ActionBlockProgram, nil, "")
	return a
}

// With German picked, the popup says what happened, which program and what
// ABA did in German, and every word it needs is in the catalog.
func TestPopupInGerman(t *testing.T) {
	defer func(l string) { Lang = l }(Lang)
	var miss []string
	missed = func(lang, key string) { miss = append(miss, key) }
	defer func() { missed = nil }()
	Lang = "de"

	a := sampleAlert()
	d := Details(a)
	for _, want := range []string{
		"Wahrscheinlicher Datendieb: FreeRobux.exe hat einen Köder von VexWard geöffnet.",
		"Was ist passiert:", "Es hat den Köder passwords.txt gelesen", in("Desktop", "passwords.txt"),
		"Welches Programm:", "FreeRobux.exe (Prozessnummer 4812)", in("Downloads", "FreeRobux.exe"),
		"Heruntergeladen von: https://free-robux.example/download/FreeRobux.exe", "Gestartet von: explorer.exe",
		"Was VexWard getan hat:", "✓ Eingefroren: Es kann nichts mehr tun", "✓ Internet gesperrt",
	} {
		if !strings.Contains(d, want) {
			t.Errorf("details lack %q:\n%s", want, d)
		}
	}
	if title := popupTitle(a); title != "VexWard: FreeRobux.exe wurde eingefroren" {
		t.Errorf("title %q", title)
	}
	title, body := ToastText(ToastAlert(a), true)
	if title != "VexWard: FreeRobux.exe wurde eingefroren" || !strings.HasPrefix(body, "Wahrscheinlicher Datendieb: FreeRobux.exe") || strings.Contains(body, in()) {
		t.Errorf("toast %q / %q", title, body)
	}
	if t.Failed() || os.Getenv("ABA_SHOW_POPUP") != "" {
		t.Logf("%s\n%s", popupTitle(a), d)
	}

	if len(miss) > 0 {
		t.Errorf("the German catalog lacks:\n%s", strings.Join(miss, "\n"))
	}
}

// everyPopup shows every kind of popup and notification in Lang, and
// returns what the popups said.
func everyPopup() []string {
	var shown []string
	messageBoxFn := func(title, text string, flags uint32) int32 { shown = append(shown, title+"\n"+text); return 0 }
	defer swapMessageBox(messageBoxFn)()
	kinds := []func(a *alerts.Alert){
		func(a *alerts.Alert) { a.Test = true },
		func(a *alerts.Alert) {},
		func(a *alerts.Alert) { a.Kind = alerts.KindMiner },
		func(a *alerts.Alert) { a.Kind = alerts.KindPassword },
		func(a *alerts.Alert) { a.Kind = alerts.KindDefender },
		func(a *alerts.Alert) { a.Actions = nil; a.AddAction(config.ActionIsolate, nil, "") },
		func(a *alerts.Alert) { a.Actions = nil; a.Kind = alerts.KindDefender },
		func(a *alerts.Alert) { a.Actions = nil; a.Tier = config.TierWarn },
		func(a *alerts.Alert) { a.Actions = nil; a.Kind = alerts.KindPassword },
		func(a *alerts.Alert) { a.Actions = nil; a.Process = nil; a.Kind = alerts.KindAuditDisabled },
		func(a *alerts.Alert) {
			a.Verdict.Swept = []string{"chrome", "discord"}
			a.AddAction(config.ActionIsolate, nil, "")
		},
		func(a *alerts.Alert) { a.Verdict.Host, a.Verdict.OnScreen = true, true },
		func(a *alerts.Alert) {
			a.Verdict = classify.Verdict{Host: true, KeepRunning: true}
			a.Actions = nil
			a.AddAction(config.ActionFreeze, nil, config.InjectorFrozen+"helper.exe (pid 9)")
			a.AddAction(config.ActionBlockProgram, nil, "")
		},
		func(a *alerts.Alert) { a.Verdict.Host = true },
		func(a *alerts.Alert) {
			a.Verdict = classify.Verdict{Host: true, KeepRunning: true}
			a.Actions = nil
			a.AddAction(config.ActionBlockProgram, nil, "")
		},
		func(a *alerts.Alert) { a.Verdict = classify.Verdict{Host: true, KeepRunning: true}; a.Actions = nil },
		func(a *alerts.Alert) { a.Verdict.Host = true; a.Actions = nil; a.Process.Exited = true },
		func(a *alerts.Alert) {
			a.Kind = alerts.KindWrite
			a.Verdict.Reasons = []string{"it went to overwrite files of yours in 2 different folders within 2 minutes (Documents, Pictures): …"}
		},
		func(a *alerts.Alert) {
			a.Kind = alerts.KindDelete
			a.Process.Signature = provenance.Result{Valid: true, Signer: "X"}
		},
	}
	for _, k := range kinds {
		a := sampleAlert()
		k(a)
		ShowPopup(a, "")
		for _, d := range []*alerts.Alert{ToastAlert(a), a} {
			title, body := ToastText(d, d != a)
			shown = append(shown, title+"\n"+body)
		}
	}
	a := sampleAlert()
	a.Autopsy = &alerts.Autopsy{Headline: "x", Summary: []string{"y"}, Steps: []string{"z"}}
	ph := FromAlertIn(Lang, sampleAlert())
	shown = append(shown, ph.Title+"\n"+ph.Body)
	// The service's phone messages about itself.
	for _, m := range []Message{TestMessage(Lang), SetUpMessage(Lang)} {
		shown = append(shown, m.Title+"\n"+m.Body)
	}
	now := time.Date(2026, 12, 3, 15, 4, 0, 0, time.Local)
	for _, m := range []Message{StoppedMessage(Lang, now), BackOnMessage(Lang, now.Add(-90*time.Minute), now),
		BackOnMessage(Lang, now.Add(-time.Minute), now), BackOnMessage(Lang, now.Add(-50*time.Hour), now),
		EndedMessage(Lang, now.Add(-3*time.Minute), now)} {
		shown = append(shown, m.Title+"\n"+m.Body)
	}
	for _, w := range []weekly.Week{{Baits: 20, Healthy: 20, ShieldOn: true, Blocked: 1240, Computer: "DESKTOP-1"},
		{Baits: 20, Healthy: 18, Catches: 1, Quiet: 3, Waiting: 1}, {Baits: 1, Healthy: 1, Catches: 2, Quiet: 1, Waiting: 2},
		{Baits: 2, Healthy: 1, ShieldOn: true, Blocked: 1}, {},
		{Baits: 3, Healthy: 3, SelfTest: "ok", Scan: "clean"}, {Baits: 3, Healthy: 3, SelfTest: "missed", Scan: "found", ScanFound: 1},
		{Baits: 3, Healthy: 3, Scan: "found", ScanFound: 4}, {Baits: 3, Healthy: 3, Scan: "failed"}, {Baits: 3, Healthy: 3, Scan: "running"}} {
		title, body := WeeklyIn(Lang, w, "PC")
		shown = append(shown, title+"\n"+body)
	}
	for _, st := range []config.FullScanState{{Scanner: "Microsoft Defender", Found: 1, Items: []string{"Trojan:Win32/Wacatac"}},
		{Scanner: "ClamAV", Found: 3, Items: []string{"Win.Trojan.Agent (x.exe)"}}} {
		title, body := FullScanFoundIn(Lang, st, "PC")
		shown = append(shown, title+"\n"+body)
	}
	{
		title, body := SelfTestMissedIn(Lang, "PC")
		shown = append(shown, title+"\n"+body)
	}
	title, body := AutopsyToast(ToastAlert(a))
	shown = append(shown, title+"\n"+body, AutopsyTitle(a)+"\n"+autopsyText(a), appArrivedBody("windows"), isolatedNote())
	// The autopsy's popup, its phone message and its full report page.
	for _, a := range autopsyCases() {
		m := FromAutopsyIn(Lang, a)
		shown = append(shown, AutopsyTitle(a)+"\n"+AutopsyHeadline(a)+"\n"+autopsyText(a), m.Title+"\n"+m.Body)
	}
	ReportWords()
	for _, r := range []config.Action{config.ActionFreeze, config.ActionKill, config.ActionBlockProgram, config.ActionIsolate} {
		actionVerb(r)
	}
	return shown
}

// Every language's popups have all their words, and no English answers
// are left in them.
func TestEveryLanguageHasEveryPopup(t *testing.T) {
	defer func(l string) { Lang = l }(Lang)
	defer func() { missed = nil }()
	for lang := range catalogs {
		var miss []string
		missed = func(_, key string) { miss = append(miss, key) }
		Lang = lang
		for _, s := range everyPopup() {
			if os.Getenv("ABA_SHOW_POPUP") == lang {
				t.Logf("----\n%s", s)
			}
			if strings.Contains(s, "\nYes = ") || strings.Contains(s, "Kill it?") || strings.Contains(s, "What VexWard did:") {
				t.Errorf("%s: English left in a popup:\n%s", lang, s)
			}
			// (The verdict's reason stays English: it's said so.)
			fr := strings.ReplaceAll(strings.ReplaceAll(s, sentence(sampleAlert().Summary), ""), "://", "")
			if lang == "fr" && regexp.MustCompile(`[^\s\x{a0}\x{202f}][:;?!](\s|$)`).MatchString(fr) {
				t.Errorf("fr: a no-break space goes before : ; ? !\n%s", s)
			}
		}
		if len(miss) > 0 {
			t.Errorf("the %s catalog lacks:\n%s", lang, strings.Join(miss, "\n"))
		}
	}
}

// A phone alert in German: what happened, which program, what ABA did, and
// a bait's file but never its folder (it says where ABA hides them).
func TestPhoneInGerman(t *testing.T) {
	a := sampleAlert()
	m := FromAlertIn("de", a)
	for _, want := range []string{"Wahrscheinlicher Datendieb: FreeRobux.exe hat einen Köder von VexWard geöffnet.",
		"• Es hat den Köder passwords.txt gelesen", "Programm: FreeRobux.exe (Prozessnummer 4812)", "✓ Eingefroren", "Warnung A1"} {
		if !strings.Contains(m.Body, want) {
			t.Errorf("phone alert lacks %q:\n%s", want, m.Body)
		}
	}
	if strings.Contains(m.Body, in("Desktop")) || !strings.HasPrefix(m.Title, "FreeRobux.exe wurde eingefroren") || m.Priority != 5 {
		t.Errorf("phone alert %q:\n%s", m.Title, m.Body)
	}
	if Lang != "en" {
		t.Errorf("Lang left at %q", Lang)
	}
	if fr := FromAlertIn("fr", a); !strings.HasPrefix(fr.Title, "FreeRobux.exe") {
		t.Errorf("French phone title %q", fr.Title)
	}
	if en := FromAlertIn("en", a); en.Body != FromAlert(a).Body {
		t.Error("in English, the phone alert is FromAlert's")
	}
}

// The weekly summary in German, and in English as it always was.
func TestWeeklyInGerman(t *testing.T) {
	w := weekly.Week{Baits: 20, Healthy: 18, Catches: 1, Quiet: 3, Waiting: 1, ShieldOn: true, Blocked: 1240, Computer: "DESKTOP-1"}
	title, body := WeeklyIn("de", w, "PC")
	if title != "VexWard-Wochenübersicht (DESKTOP-1)" || body != "Diese Woche: 18 von 20 Ködern scharf (2 brauchen Aufmerksamkeit), 1 Fang, "+
		"3 harmlose Zugriffe notiert, NetShield hat 1.240 unerwünschte Seiten gesperrt. 1 Warnung wartet am PC auf Ihre Antwort." {
		t.Errorf("%q\n%q", title, body)
	}
	if _, body := WeeklyIn("de", weekly.Week{Baits: 1, Healthy: 1}, "Mac"); body != "Ruhige Woche: 1 Köder scharf, 0 Fänge." {
		t.Error(body)
	}
	et, eb := weekly.Message(w, "PC")
	if gt, gb := WeeklyIn("en", w, "PC"); gt != et || gb != eb {
		t.Errorf("English: %q %q", gt, gb)
	}
}

// ABA switched off, back, ended: in German, with how long and since when.
func TestOffMessagesInGerman(t *testing.T) {
	now := time.Date(2026, 12, 3, 15, 4, 0, 0, time.Local)
	m := StoppedMessage("de", now)
	if !strings.HasPrefix(m.Title, "VexWard wurde ausgeschaltet") || m.Priority != 5 || !strings.Contains(m.Body, "wurde um 15:04 ausgeschaltet") {
		t.Errorf("%q\n%s", m.Title, m.Body)
	}
	if m := BackOnMessage("de", now.Add(-150*time.Minute), now); !strings.Contains(m.Body, "VexWard war 3 Stunden lang aus (seit 12:34).") {
		t.Error(m.Body)
	}
	if m := BackOnMessage("de", now.Add(-26*time.Hour), now); !strings.Contains(m.Body, "(seit 02.12. 13:04)") {
		t.Error(m.Body)
	}
	if m := EndedMessage("en", now.Add(-4*time.Minute), now); !strings.Contains(m.Body, "last sign of life was at 15:00) and started again at 15:04.") || m.Priority != 4 {
		t.Error(m.Body)
	}
	if span(30*time.Second) != "1 minute" || span(49*time.Hour) != "2 days" {
		t.Error(span(30 * time.Second))
	}
}

// In English nothing changes: the same words as before there were
// catalogs.
func TestPopupInEnglishUnchanged(t *testing.T) {
	defer func(l string) { Lang = l }(Lang)
	Lang = "en"
	a := sampleAlert()
	if popupTitle(a) != "VexWard: "+a.Title {
		t.Errorf("title %q", popupTitle(a))
	}
	d := Details(a)
	if !strings.HasPrefix(d, "Unsigned program running from a user-writable folder") || !strings.Contains(d, "Program: FreeRobux.exe (pid 4812)") {
		t.Errorf("details:\n%s", d)
	}
	if title, body := ToastText(a, false); title != "VexWard: "+a.Title || body != a.Summary {
		t.Errorf("toast %q / %q", title, body)
	}
	if title, _ := ToastText(&alerts.Alert{Title: "VexWard: x"}, true); title != "VexWard: x" {
		t.Errorf("toast title prefixed twice: %q", title)
	}
	// A language with no catalog: English.
	Lang = "xx"
	if localized() || tr("Yes") != "Yes" {
		t.Error("a language with no catalog: English")
	}
}

func swapMessageBox(f func(title, text string, flags uint32) int32) func() {
	old := showBox
	showBox = f
	return func() { showBox = old }
}
