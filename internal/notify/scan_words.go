package notify

import (
	"strings"

	"github.com/vulnix0x4/a-better-antivirus/internal/alerts"
	"github.com/vulnix0x4/a-better-antivirus/internal/config"
)

// FullScanFoundIn is the phone message, in lang, when the monthly full scan
// (package fullscan) found something. It names what the scanner found (a
// threat's name, a file's), never a folder.
func FullScanFoundIn(lang string, st config.FullScanState, pc string) (title, body string) {
	inLang(lang, func() {
		title = titled(tr("The monthly scan found something"))
		var b strings.Builder
		b.WriteString(tr("%s's full scan of this %s found %s.", st.Scanner, tr(pc), count(st.Found, tr("1 threat"), tr("%s threats", num(st.Found)))))
		for i, it := range st.Items {
			if i == 5 {
				break
			}
			b.WriteString("\n• " + it)
		}
		b.WriteString("\n")
		if st.Scanner == "ClamAV" {
			b.WriteString(tr("ClamAV only reports: the files are where they were. `sudo vexward full-scan` on the %s lists them.", tr(pc)))
		} else {
			b.WriteString(tr("Microsoft Defender has dealt with it as it's set up to: Windows Security › Protection history on the %s says what it did.", tr(pc)))
		}
		body = b.String()
	})
	return title, body
}

// CatchScanFoundIn is the phone message, in lang, when the scanner found
// something in a program ABA caught, or in the folder it came from.
func CatchScanFoundIn(lang, exe string, sc *alerts.Scan, pc string) (title, body string) {
	inLang(lang, func() {
		title = titled(tr("%s confirms: %s is malware", sc.Scanner, exe))
		var b strings.Builder
		b.WriteString(tr("Right after VexWard caught %s, %s scanned it and its folder, and found %s.", exe, sc.Scanner, count(sc.Found, tr("1 threat"), tr("%s threats", num(sc.Found)))))
		for i, it := range sc.Threats {
			if i == 5 {
				break
			}
			b.WriteString("\n• " + it)
		}
		b.WriteString("\n")
		if sc.Scanner == "ClamAV" {
			b.WriteString(tr("ClamAV only reports: the files are where they were. `sudo vexward full-scan` on the %s lists them.", tr(pc)))
		} else {
			b.WriteString(tr("Microsoft Defender has dealt with it as it's set up to: Windows Security › Protection history on the %s says what it did.", tr(pc)))
		}
		body = b.String()
	})
	return title, body
}

// SelfTestMissedIn is the phone message, in lang, when ABA didn't react to
// its own weekly self-test.
func SelfTestMissedIn(lang, pc string) (title, body string) {
	inLang(lang, func() {
		title = titled(tr("VexWard missed its weekly self-test"))
		body = tr("A harmless fake stealer read one of VexWard's baits on this %s, and VexWard didn't react. Run `vexward doctor` there to find out why.", tr(pc))
	})
	return title, body
}
