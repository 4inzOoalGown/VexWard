package notify

// The autopsy's report in the person's language. The autopsy writes its
// answer in English, once, and the alert keeps those words (the terminal,
// the app and whoever helps read them). Here they're said again in Lang,
// from what the autopsy found (which stores it opened, what it sent, what
// VexWard did): the headline, the lines that explain it and the steps. What
// the structure can't say (why VexWard can't tell, a step for a store VexWard
// doesn't know) stays as the autopsy wrote it.

import (
	"fmt"
	"strings"
	"time"

	"github.com/4inzOoalGown/VexWard/internal/alerts"
	"github.com/4inzOoalGown/VexWard/internal/autopsy"
	"github.com/4inzOoalGown/VexWard/internal/baits"
	"github.com/4inzOoalGown/VexWard/internal/config"
	"github.com/4inzOoalGown/VexWard/internal/platform"
	"github.com/4inzOoalGown/VexWard/internal/report"
)

// AutopsyHeadline is the autopsy's answer in a sentence, in Lang.
func AutopsyHeadline(a *alerts.Alert) string {
	h, _, _ := autopsyWords(a)
	return h
}

// AutopsyHeadlines is the autopsy's headline in the language VexWard's popups
// speak (PhoneLang), by its code ("de", "pt-BR"…), for the app, which shows
// it when that's its language too. Empty in English, or when the autopsy
// can't be said again in that language.
func AutopsyHeadlines(a *alerts.Alert) map[string]string {
	return autopsyHeadlinesIn(a, PhoneLang())
}

func autopsyHeadlinesIn(a *alerts.Alert, langs ...string) map[string]string {
	out := map[string]string{}
	if a == nil || a.Autopsy == nil {
		return out
	}
	for _, lang := range langs {
		if catalogs[lang] == nil {
			continue
		}
		inLang(lang, func() {
			if h := AutopsyHeadline(a); h != "" && h != a.Autopsy.Headline {
				out[lang] = h
			}
		})
	}
	return out
}

// autopsyWords are the autopsy's headline, the lines that explain it and
// its steps (one for each of the autopsy's, in the same order) in Lang. In
// English, or when the autopsy doesn't say enough to put them in other
// words, they're the autopsy's own.
func autopsyWords(a *alerts.Alert) (headline string, summary, steps []string) {
	ap := a.Autopsy
	if ap == nil {
		return "", nil, nil
	}
	if !localized() {
		return ap.Headline, ap.Summary, ap.Steps
	}
	headline, summary = autopsyAnswer(a)
	for _, st := range ap.Steps {
		steps = append(steps, stepIn(ap, st))
	}
	return headline, summary, steps
}

// autopsyAnswer is decide's headline and summary (package autopsy), said
// again in Lang from what the autopsy found.
func autopsyAnswer(a *alerts.Alert) (string, []string) {
	ap := a.Autopsy
	pc := tr(platform.PC)
	groups := byStore(ap.Reads)
	var after, before []alerts.NetSend
	for _, s := range ap.Sends {
		if s.After {
			after = append(after, s)
		} else {
			before = append(before, s)
		}
	}
	var head string
	var sum []string
	switch {
	case ap.Answer == alerts.AnswerRead && len(groups) > 0:
		var names []string
		for _, g := range groups {
			names = append(names, storeName(g[0].Name))
		}
		switch ap.Sent {
		case alerts.SentNothing:
			head = tr("It opened %s, but it was frozen before it sent anything: nothing left this %s. End it; you don't need to change anything.", joinNames(names), pc)
		case alerts.SentSome:
			head = tr("It opened %s and then connected to %s, so assume it was sent. Act on it now.", joinNames(names), hostNames(after))
		default:
			head = tr("It opened %s. Act on it now.", joinNames(names))
		}
		for _, g := range groups {
			r := g[0]
			l := tr("%s: %s at %s", sentence(storeName(r.Name)), fileNames(g), atClock(r.At))
			if rel := relBait(r.At, ap.BaitAt); rel != "" {
				l += ", " + rel
			}
			sum = append(sum, l+" ("+howWords(r.How)+").")
		}
		if len(ap.Unsure) > 0 {
			sum = append(sum, tr("It may have taken more than this. VexWard's reason, in English: %s", ap.Unsure[0]))
		}
		sum = append(sum, sentWords(a, after, before)...)
	case ap.Answer == alerts.AnswerUnknown && (len(ap.Leads) > 0 || len(ap.Unsure) > 0):
		switch ap.Sent {
		case alerts.SentNothing:
			head = tr("VexWard can't tell whether it read anything real, but nothing it ran sent anything over the network before it was frozen: nothing left this %s. You don't need to change anything.", pc)
		case alerts.SentSome:
			head = tr("VexWard can't tell whether it read anything real, and it connected to %s while it ran.", hostNames(after))
		default:
			head = tr("VexWard can't tell whether it read anything real.")
		}
		first := ""
		if len(ap.Leads) > 0 {
			first = ap.Leads[0]
		} else {
			first = ap.Unsure[0]
		}
		sum = append(sum, tr("Why VexWard can't tell (in English): %s", first))
		if ap.Vendor != "" {
			head = tr("VexWard can't tell whether it read anything real, but it's %s's genuine program (its signature and all of its code check out) and nothing points to a theft. You likely don't need to change anything.", ap.Vendor)
			sum = append(sum, tr("Programs like this sometimes look through your files (to index, back up or scan them) and touch a bait that way."))
			sum = append(sum, tr("If you never installed anything from %s, treat it as a stealer: end it, and change the passwords VexWard couldn't watch.", ap.Vendor))
		} else if ap.Sent != alerts.SentNothing {
			sum = append(sum, tr("To be safe, treat what VexWard couldn't see as taken:"))
		}
		sum = append(sum, sentWords(a, after, before)...)
	case ap.Answer == alerts.AnswerNoSign && strings.HasPrefix(ap.Headline, "No sign it read anything real: "):
		head = tr("No sign it read anything real: VexWard found none of the usual places your passwords, cookies, wallets and keys are kept on this %s, so there was nothing of that kind to take.", pc)
		sum = append(sum, tr("VexWard only knows the places listed in its catalog; data kept anywhere else wasn't watched."))
		sum = append(sum, whileItRan(ap.Sends)...)
	case ap.Answer == alerts.AnswerNoSign:
		var watched []string
		var since time.Time
		for _, w := range ap.Watched {
			if !w.Watched {
				continue
			}
			if n := storeName(w.Name); !hasName(watched, n) {
				watched = append(watched, n)
			}
			if !w.Since.IsZero() && (since.IsZero() || w.Since.Before(since)) {
				since = w.Since
			}
		}
		if len(watched) == 0 {
			return ap.Headline, ap.Summary
		}
		if since.IsZero() {
			head = tr("No sign it read anything real. VexWard was watching %s the whole time it ran, and saw it open none of them.", joinNames(watched))
		} else {
			head = tr("No sign it read anything real. VexWard was watching %s (since %s) the whole time it ran, and saw it open none of them.", joinNames(watched), watchDay(since))
		}
		sum = append(sum, tr("That's what VexWard saw, not proof: a program can get at your data in ways VexWard doesn't see, and connections it had already closed aren't known."))
		sum = append(sum, whileItRan(ap.Sends)...)
	default:
		return ap.Headline, ap.Summary
	}
	return head, sum
}

// sentWords is what the network record says, for a program that read (or
// may have read) your data: netWords' lines, in Lang.
func sentWords(a *alerts.Alert, after, before []alerts.NetSend) []string {
	ap := a.Autopsy
	// read: the network record went from the moment it first opened your
	// data (only when that moment is known for certain), not from its start.
	read := ap.Answer == alerts.AnswerRead && len(ap.Unsure) == 0 && len(ap.Leads) == 0
	for _, r := range ap.Reads {
		read = read && strings.HasPrefix(r.How, "the flight recorder") && !r.At.IsZero()
	}
	var out []string
	if len(before) > 0 && read {
		var ls []string
		for _, s := range before {
			ls = append(ls, sendLine(s, false))
		}
		out = append(out, tr("Before it opened anything of yours: %s. That was before it had your data.", strings.Join(ls, "; ")))
	}
	switch ap.Sent {
	case alerts.SentSome:
		ls := sendLines(after, true)
		if read {
			out = append(out, tr("After it opened your data: %s.", strings.Join(ls, "; ")))
		} else {
			out = append(out, tr("While it ran: %s.", strings.Join(ls, "; ")))
		}
		for _, s := range after {
			if s.LAN {
				out = append(out, tr("An address on your local network still counts: it left this %s, and a router or a proxy there passes things on to the internet.", tr(platform.PC)))
				break
			}
		}
	case alerts.SentNothing:
		if read {
			out = append(out, tr("From the moment it opened your data until it was frozen, neither it nor anything it started sent anything over the network: VexWard's network record was running the whole time and missed nothing."))
		} else {
			out = append(out, tr("From the moment it started until it was frozen, neither it nor anything it started sent anything over the network: VexWard's network record was running the whole time and missed nothing."))
		}
		end := tr("End it (vexward kill %s) and delete anything it left behind; there's nothing else to do.", a.ID)
		cut := a.Did(config.ActionBlockProgram)
		for _, l := range ap.Summary {
			cut = cut || strings.HasPrefix(l, "It's frozen and cut off from the network now")
		}
		if cut {
			out = append(out, tr("It's frozen and cut off from the network now, so nothing more can leave.")+" "+end)
		} else {
			out = append(out, tr("It's frozen now, so it can't send anything more.")+" "+end)
		}
		out = append(out, tr("(VexWard sees what this program and the programs it started send; not data it may have handed to another program.)"))
	case alerts.SentUnknown:
		if len(ap.SentWhy) > 0 {
			out = append(out, tr("VexWard can't tell whether anything left this %s. The reason, in English: %s", tr(platform.PC), ap.SentWhy[0]))
		}
	}
	return out
}

// whileItRan is where a program that read nothing real connected: as
// information, not as a theft (netNeutral).
func whileItRan(sends []alerts.NetSend) []string {
	if len(sends) == 0 {
		return nil
	}
	return []string{tr("While it ran: %s.", strings.Join(sendLines(sends, false), "; "))}
}

// sendLines are the first four sends, and how many more there were.
func sendLines(sends []alerts.NetSend, after bool) []string {
	var ls []string
	for i, s := range sends {
		if i == 4 {
			ls = append(ls, tr("and %d more", len(sends)-i))
			break
		}
		ls = append(ls, sendLine(s, after))
	}
	return ls
}

// sendLine says what one send was (the autopsy's sendLine, in Lang).
func sendLine(s alerts.NetSend, after bool) string {
	who := tr("it")
	if s.Via != "" {
		img := s.Image
		if img == "" {
			img = fmt.Sprintf("pid %d", s.PID)
		}
		who = tr("a program it started (%s)", img)
	}
	where := sendHost(s)
	if s.Name != "" && s.To != "" {
		where += " (" + s.To + ")"
	} else if s.To != "" {
		where = s.To
	}
	if s.LAN {
		where = tr("%s on your local network", where)
	}
	bytes, at := s.Bytes, s.First
	if after {
		bytes = s.BytesAfter
	}
	if after && !s.Since.IsZero() {
		if bytes > 0 {
			return tr("%s went on sending to %s past that moment (about %s on that connection in all, since %s)", who, where, amountWords(bytes), atClock(s.Since))
		}
		return tr("%s went on sending to %s past that moment (connected since %s)", who, where, atClock(s.Since))
	}
	if bytes > 0 {
		return tr("%s sent about %s to %s at %s", who, amountWords(bytes), where, atClock(at))
	}
	return tr("%s connected to %s at %s", who, where, atClock(at))
}

// sendHost names where a send went.
func sendHost(s alerts.NetSend) string {
	switch {
	case s.Name != "":
		return s.Name
	case s.To == "":
		return tr("other addresses")
	}
	if i := strings.LastIndex(s.To, ":"); i > 0 {
		return strings.Trim(s.To[:i], "[]")
	}
	return s.To
}

// hostNames names where sends went: "discord.com and ip-api.com".
func hostNames(sends []alerts.NetSend) string {
	var names []string
	for _, s := range sends {
		if h := sendHost(s); !hasName(names, h) {
			names = append(names, h)
		}
	}
	if len(names) > 3 {
		return tr("%s, %s, %s and %d more", names[0], names[1], names[2], len(names)-3)
	}
	return joinNames(names)
}

// joinNames lists names: "a, b and c".
func joinNames(names []string) string {
	switch len(names) {
	case 0:
		return tr("nothing")
	case 1:
		return names[0]
	}
	if len(names) > 6 {
		return tr("%s and %d more places your secrets are kept", strings.Join(names[:5], ", "), len(names)-5)
	}
	return tr("%s and %s", strings.Join(names[:len(names)-1], ", "), names[len(names)-1])
}

// amountWords is a number of bytes in words.
func amountWords(n int64) string {
	switch {
	case n < 1024:
		return tr("%d bytes", n)
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	}
	return fmt.Sprintf("%d KB", n>>10)
}

// howWords is how VexWard knows it opened a store's file, in Lang.
func howWords(how string) string {
	switch {
	case how == "the flight recorder saw it open it":
		return tr("the flight recorder saw it open it")
	case how == "it has it open right now":
		return tr("it has it open right now")
	case strings.HasPrefix(how, "the flight recorder saw a program it started open it (") && strings.HasSuffix(how, ")"):
		via := strings.TrimSuffix(strings.TrimPrefix(how, "the flight recorder saw a program it started open it ("), ")")
		if pid, ok := strings.CutPrefix(via, "started by pid "); ok {
			via = tr("started by process %s", pid)
		}
		return tr("the flight recorder saw a program it started open it (%s)", via)
	case strings.HasPrefix(how, "a copy of it, byte for byte, is in the archive ") && strings.HasSuffix(how, " it has open"):
		p := strings.TrimSuffix(strings.TrimPrefix(how, "a copy of it, byte for byte, is in the archive "), " it has open")
		return tr("a copy of it, byte for byte, is in the archive %s, which it has open", p)
	}
	return how
}

// relBait says when at was, relative to the first bait being opened.
func relBait(at, bait time.Time) string {
	if at.IsZero() || bait.IsZero() {
		return ""
	}
	if d := bait.Sub(at); d >= 0 {
		return tr("%s before it opened the bait", durWords(d))
	}
	return tr("%s after it opened the bait", durWords(at.Sub(bait)))
}

func durWords(d time.Duration) string {
	switch {
	case d < time.Second:
		return fmt.Sprintf("%d ms", d.Milliseconds())
	case d < time.Minute:
		return fmt.Sprintf("%.1f s", d.Seconds())
	case d < time.Hour:
		return fmt.Sprintf("%d min", int(d.Minutes()))
	}
	return fmt.Sprintf("%.1f h", d.Hours())
}

func atClock(t time.Time) string { return t.Local().Format("15:04:05") }

// watchDay is when a store was first watched: the time today, else the date too.
func watchDay(t time.Time) string {
	if time.Since(t) < 20*time.Hour {
		return t.Local().Format("15:04")
	}
	return t.Local().Format(tr("Jan 2 15:04"))
}

// byStore groups reads by store, in the order of each store's first read.
func byStore(reads []alerts.StoreRead) [][]alerts.StoreRead {
	idx := map[string]int{}
	var out [][]alerts.StoreRead
	for _, r := range reads {
		k := r.Store
		if k == "" {
			k = r.Name
		}
		i, ok := idx[k]
		if !ok {
			i = len(out)
			idx[k] = i
			out = append(out, nil)
		}
		out[i] = append(out[i], r)
	}
	return out
}

// fileNames names the files of one store that were read.
func fileNames(g []alerts.StoreRead) string {
	var names []string
	for _, r := range g {
		if n := alerts.Visible(procBase(r.Path)); !hasName(names, n) {
			names = append(names, n)
		}
	}
	return strings.Join(names, ", ")
}

func hasName(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// storeName is a real store's name ("your Chrome", package baits) in Lang.
// The catalog's names are English: a name not among them is said as it is.
func storeName(name string) string {
	switch name {
	case "your SSH keys":
		return tr("your SSH keys")
	case "your spare SSH key (~/.ssh)":
		return tr("your spare SSH key (~/.ssh)")
	case "your AWS keys":
		return tr("your AWS keys")
	case "your AWS credentials (~/.aws)", "your AWS credentials backup (~/.aws)":
		return tr("your AWS credentials (~/.aws)")
	case "your Windows Credential Manager":
		return tr("your Windows Credential Manager")
	case "your login keychain":
		return tr("your login keychain")
	case "your desktop's password store (GNOME Keyring or KWallet)":
		return tr("your desktop's password store (GNOME Keyring or KWallet)")
	case "your Telegram Desktop session":
		return tr("your Telegram Desktop session")
	case "your Discord token store":
		return tr("your Discord token store")
	case "your FileZilla saved servers":
		return tr("your FileZilla saved servers")
	case "your saved git passwords (~/.git-credentials)":
		return tr("your saved git passwords (~/.git-credentials)")
	case "your Google Cloud login (~/.config/gcloud)":
		return tr("your Google Cloud login (~/.config/gcloud)")
	case "your MetaMask wallet (inside a fake browser)":
		return tr("your MetaMask wallet")
	}
	rest, ok := strings.CutPrefix(name, "your ")
	if !ok {
		return name
	}
	if w, ok := strings.CutSuffix(rest, " wallet"); ok {
		return tr("your %s wallet", w) // Exodus, Electrum
	}
	if w, ok := strings.CutSuffix(rest, " Wallet"); ok {
		return tr("your %s wallet", w) // Atomic
	}
	// A browser: "your Chrome", "your Brave browser profile".
	rest = strings.TrimSuffix(strings.TrimSuffix(rest, " browser profile"), " profile")
	return tr("your %s", rest)
}

// stepIn is one of the autopsy's steps in Lang: decide's advice for the
// store it's about (it starts with the store's name), or the step as the
// autopsy wrote it when it's about none VexWard can name.
func stepIn(ap *alerts.Autopsy, step string) string {
	for _, r := range ap.Reads {
		if strings.HasPrefix(step, sentence(r.Name)+": ") {
			return advice(r.Store, r.Kind, r.Name)
		}
	}
	for _, w := range ap.Watched {
		if strings.HasPrefix(step, sentence(w.Name)+": ") {
			return advice(w.Store, w.Kind, w.Name)
		}
	}
	return step
}

// advice is what to do about a store that was (or may have been) read
// (the autopsy's advice, in Lang).
func advice(id, kind, name string) string {
	n := sentence(storeName(name))
	switch id {
	case "telegram":
		return tr("%s: on your phone, open Telegram > Settings > Devices and terminate all other sessions.", n)
	case "discord":
		return tr("%s: change your Discord password (that ends the stolen login) and check for messages sent in your name.", n)
	case "ssh":
		return tr("%s: remove them from every server and from GitHub, GitLab and the like, and make new ones.", n)
	case "aws", "aws-keys":
		return tr("%s: deactivate them in the AWS console and make new ones.", n)
	case "git-credentials":
		return tr("%s: revoke the tokens saved in it (GitHub > Settings > Developer settings, and the like).", n)
	case "keychain":
		return tr("%s: change your Mac login password, then the passwords saved in the keychain, email first.", n)
	case "keyring":
		return tr("%s: change your login password, then the passwords saved in it, email first.", n)
	case "credman", "credman-local":
		return tr("%s: change the passwords saved in it (Control Panel > Credential Manager).", n)
	case "filezilla":
		return tr("%s: change the passwords of the servers saved in it.", n)
	}
	switch kind {
	case baits.StoreBrowser:
		return tr("%s: from another device, sign out of every site you're logged in to in it (\"sign out of all devices\"), then change the passwords saved in it, email first. Stolen cookies stay valid until you sign out.", n)
	case baits.StoreWallet:
		return tr("%s: move the funds to a new wallet made on a clean device, now. Treat its recovery phrase as known to the thief.", n)
	case baits.StoreSession:
		return tr("%s: sign out of all devices in it and change its password.", n)
	}
	return tr("%s: change the passwords saved in it.", n)
}

// reportsWhere is how to get back to the reports (report.Where), in Lang.
func reportsWhere() string { return tr(report.Where()) }

// FromAutopsyIn is the phone message about a's autopsy in lang: FromAutopsy's
// in English or a language with no catalog.
func FromAutopsyIn(lang string, a *alerts.Alert) (m Message) {
	inLang(lang, func() {
		if !localized() {
			m = FromAutopsy(a)
			return
		}
		// (The app on the phone already says it's VexWard: see fromAlertLocalized.)
		title := AutopsyTitle(a)
		if rest, ok := strings.CutPrefix(title, "VexWard"); ok {
			title = sentence(strings.TrimLeft(rest, ": \u00a0\u202f"))
		}
		m = Message{Title: titled(title), Priority: 5}
		if a.Autopsy != nil && a.Autopsy.Sent == alerts.SentNothing {
			m.Priority = 3
		}
		var b strings.Builder
		headline, _, steps := autopsyWords(a)
		if headline != "" {
			b.WriteString(headline + "\n")
		}
		for i, st := range steps {
			fmt.Fprintf(&b, "%d. %s\n", i+1, st)
		}
		b.WriteString(tr("Full report, on the %s: %s", tr(platform.PC), reportsWhere()))
		m.Body = b.String()
	})
	return m
}

// ReportWords are the full report page's words in Lang (report.Words):
// its headings and notes, and the report's answer and steps. What its
// sections list stays as the autopsy wrote it, in English, and the page
// says so.
func ReportWords() report.Words {
	if !localized() {
		return report.English()
	}
	return report.Words{
		Lang:         Lang,
		Date:         tr("Mon Jan 2 2006, 15:04"),
		DateSeconds:  tr("Mon Jan 2 2006, 15:04:05"),
		ReportTitle:  tr("VexWard report: %s"),
		ReportsTitle: tr("VexWard reports"),
		Reports:      tr("Reports"),
		ReportsIntro: tr("Every program VexWard caught and looked into, newest first. Pick one to see its full report."),
		NoReports:    tr("No reports yet. VexWard writes one each time it catches a program and looks into what it did."),
		AllReports:   tr("← All reports"),
		Shown:        tr("Shown %s"),
		Alert:        tr("alert %s"),
		Footer: tr("This page isn't saved anywhere on this computer. VexWard keeps its reports where only administrators can read them, " +
			"because they name VexWard's bait files: a stealer that could read them would know which files to leave alone. To see a report again: %s."),
		FooterPrint: tr("To keep one, print it (Ctrl+P, or ⌘P on a Mac). A copy saved on this computer could be read by any program running as you."),
		Where:       reportsWhere(),
		StepsNow:    tr("Do this now, from another device"),
		StepsSafe:   tr("To be safe"),
		Done:        tr("(done) "),
		Titles: map[string]string{
			autopsy.SecUnsure:    tr("Why VexWard can't be sure"),
			autopsy.SecLeads:     tr("Leads"),
			autopsy.SecSent:      tr("What it sent over the network"),
			autopsy.SecReads:     tr("Real data it opened"),
			autopsy.SecWatched:   tr("What VexWard was watching while it ran"),
			autopsy.SecOpen:      tr("Files it has open"),
			autopsy.SecStaged:    tr("Files that appeared while it ran"),
			autopsy.SecLeft:      tr("What it left behind"),
			autopsy.SecAddresses: tr("Where it was sending"),
			autopsy.SecProgram:   tr("The program"),
			autopsy.SecDid:       tr("What VexWard did"),
			autopsy.SecEvidence:  tr("Evidence"),
			autopsy.SecNotes:     tr("Notes"),
		},
		InEnglish: tr("The details below are in English, the way VexWard writes them down for whoever helps you."),
		Answer: func(a *alerts.Alert) (title, headline string, summary, steps []string) {
			headline, summary, steps = autopsyWords(a)
			return popupTitle(a), headline, summary, steps
		},
	}
}
