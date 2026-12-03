package notify

// Notifications, questions and administrator prompts on macOS, through
// AppleScript (osascript), which every Mac has. These run in the person's own
// session, as them: the service starts the popup there (package session).

import (
	"os/exec"
	"strings"

	"github.com/vulnix0x4/a-better-antivirus/internal/config"
)

// osascript runs an AppleScript that takes its text as arguments (never
// pasted into the script, so nothing in an alert can change what it does).
func osascript(lines []string, args ...string) (string, error) {
	var a []string
	for _, l := range lines {
		a = append(a, "-e", l)
	}
	out, err := exec.Command("/usr/bin/osascript", append(a, args...)...).Output()
	return strings.TrimSpace(string(out)), err
}

// Toast shows a notification (best effort, non-blocking).
func Toast(title, body string) {
	script := "display notification (item 2 of argv) with title (item 1 of argv)"
	switch alertSound {
	case config.SoundAlarm:
		script += ` sound name "Sosumi"`
	case config.SoundChime:
		script += ` sound name "Glass"`
	}
	_, err := osascript([]string{"on run argv", script, "end run"}, title, body)
	if err != nil {
		lastToastErr = err.Error()
	}
}

// messageBox puts a question on the screen, on top of everything, and waits
// for the answer. flags say which buttons and icon (mbYesNo, mbIconError…);
// the answer is idYes, idNo, or anything else for "closed without choosing".
func messageBox(title, text string, flags uint32) int32 {
	// The buttons' words go in as arguments (they're in the person's
	// language): item 3 on is the buttons, the last one the default.
	names := []string{"OK"}
	switch flags & 0xf {
	case mbYesNo:
		names = []string{tr("No"), tr("Yes")}
	case mbYesNoCancel:
		names = []string{tr("Cancel"), tr("No"), tr("Yes")}
	}
	icon := "note"
	switch flags & 0xf0 {
	case mbIconError:
		icon = "stop"
	case mbIconWarning:
		icon = "caution"
	}
	out, err := osascript([]string{
		"on run argv",
		"activate",
		"set bs to items 3 thru -1 of argv",
		"display dialog (item 2 of argv) with title (item 1 of argv) buttons bs default button (item -1 of argv) with icon " + icon,
		"return button returned of result",
		"end run",
	}, append([]string{title, text}, names...)...)
	switch {
	case err != nil:
		return 0 // Cancel, or the dialog couldn't be shown
	case len(names) > 1 && out == names[len(names)-1]:
		return idYes
	case len(names) > 1 && out == names[len(names)-2]:
		return idNo
	case len(names) == 1 && out == "OK":
		return 1
	}
	return 0
}

// RunElevated starts aba with args with administrator rights, after macOS
// has asked the person at the screen for an administrator's password (the
// password is the proof a human, not malware, asked for it).
func RunElevated(exe string, args ...string) error {
	_, err := osascript([]string{
		"on run argv",
		`set cmd to ""`,
		"repeat with a in items 2 thru -1 of argv",
		`set cmd to cmd & quoted form of a & " "`,
		"end repeat",
		`do shell script cmd with prompt (item 1 of argv) with administrator privileges`,
		"end run",
	}, append([]string{tr("A Better Antivirus needs an administrator's password to do this."), exe}, args...)...)
	return err
}

var lastToastErr string

// vouchLabel names what vouches for a program, in an alert's details.
const vouchLabel = "Signature"

// elevatePrompt names the window RunElevated brings up, for a popup that has
// to tell it apart from a fake one (the password trap's).
const elevatePrompt = `macOS's own password window, naming A Better Antivirus`

// askReport shows the autopsy popup: headline, text, and two buttons, "Show
// full report" (the answer is true) and "Close".
func askReport(title, headline, text string, icon uint32) bool {
	ic := "stop"
	if icon == mbIconWarning {
		ic = "caution"
	}
	out, err := osascript([]string{
		"on run argv",
		"activate",
		`display dialog (item 2 of argv) with title (item 1 of argv) buttons {item 3 of argv, item 4 of argv} default button (item 4 of argv) cancel button (item 3 of argv) with icon ` + ic,
		"return button returned of result",
		"end run",
	}, title, headline+"\n\n"+text, tr("Close"), tr(showReportLabel))
	return err == nil && out == tr(showReportLabel)
}

// Note shows a notification that's only news (here: the same as Toast).
func Note(title, body string) { Toast(title, body) }
