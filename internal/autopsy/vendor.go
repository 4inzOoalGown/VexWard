package autopsy

import (
	"path/filepath"
	"runtime"

	"github.com/4inzOoalGown/VexWard/internal/alerts"
	"github.com/4inzOoalGown/VexWard/internal/classify"
	"github.com/4inzOoalGown/VexWard/internal/config"
	"github.com/4inzOoalGown/VexWard/internal/paths"
)

// SignerFor is Case.Signer for alert a: the publisher of the caught program
// when its own signature is valid and nothing makes the signature worth less.
// Not for a critical verdict, a trick, a sweep, a browser something runs
// inside, a program that runs code it's given (a script host, the operating
// system's own tools) or a test. Windows only.
func SignerFor(a *alerts.Alert) string {
	// Nur Windows: dort kennt VexWard die Skript-Hosts
	if runtime.GOOS != "windows" || a == nil || a.Test || a.Process == nil {
		return ""
	}
	v, p := a.Verdict, a.Process
	if v.Tier == config.TierCritical || v.Evasion || v.Host || v.KeepRunning || len(v.Swept) > 0 {
		return ""
	}
	if p.Hosted != nil || p.TooBig || classify.ScriptHost(filepath.Base(p.Image)) {
		return ""
	}
	if !p.Signature.Valid || p.Signature.Signer == "" || classify.OSVendor(p.Signature.Signer) {
		return ""
	}
	return p.Signature.Signer
}

// vendorOf is c.Signer when every file its processes run code from (beyond
// the operating system's) is validly signed: a signed program can be made to
// load someone else's library from the folder it runs in. "" otherwise.
func vendorOf(c Case, h Hooks, code []string, a *alerts.Autopsy) string {
	if c.Signer == "" || h.Verify == nil || len(code) == 0 {
		return ""
	}
	files := code
	if c.Image != "" {
		seen := false
		for _, f := range code {
			seen = seen || paths.Same(f, c.Image)
		}
		if !seen {
			files = append([]string{c.Image}, code...)
		}
	}
	for _, f := range files {
		if !h.Verify(f).Valid {
			a.Notes = append(a.Notes, "It runs code that isn't validly signed ("+f+"), so VexWard doesn't vouch for it as "+c.Signer+"'s genuine program.")
			return ""
		}
	}
	return c.Signer
}
