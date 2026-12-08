package autopsy

import (
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/4inzOoalGown/VexWard/internal/alerts"
	"github.com/4inzOoalGown/VexWard/internal/classify"
	"github.com/4inzOoalGown/VexWard/internal/config"
	"github.com/4inzOoalGown/VexWard/internal/provenance"
	"github.com/4inzOoalGown/VexWard/internal/recorder"
)

// Like the NVIDIA tool GIGABYTE's Control Center runs from Temp: started long
// before VexWard was watching, so it can't tell; but it's genuine.
func lateFacts() facts {
	cov := watchedAll()
	cov[0].Watched, cov[0].Since, cov[0].Why = false, start.Add(time.Hour), "VexWard only started watching it at 15:00:00, after the program started"
	cov[1].Watched, cov[1].Since, cov[1].Why = false, start.Add(time.Hour), "VexWard only started watching it at 15:00:00, after the program started"
	return facts{recorderOn: true, start: start, baitAt: baitAt, res: recorder.Result{Stores: cov}, vendor: "NVIDIA Corporation"}
}

func TestGenuineProgramGetsNoPasswordList(t *testing.T) {
	a := run(lateFacts())
	if a.Answer != alerts.AnswerUnknown {
		t.Fatalf("answer = %s: still can't tell", a.Answer)
	}
	if len(a.Steps) != 0 {
		t.Errorf("steps = %q", a.Steps)
	}
	if a.Vendor != "NVIDIA Corporation" || !strings.Contains(a.Headline, "NVIDIA Corporation's genuine program") {
		t.Errorf("vendor %q headline %q", a.Vendor, a.Headline)
	}
	all := strings.Join(a.Summary, " ")
	if !strings.Contains(all, "only started watching") || !strings.Contains(all, "never installed anything from NVIDIA Corporation") {
		t.Errorf("summary must say why, and what to do if it isn't theirs: %q", a.Summary)
	}
	if len(a.Unsure) == 0 {
		t.Error("why it can't tell must still be listed")
	}
}

func TestGenuineButSomethingPointsAgainstIt(t *testing.T) {
	for name, change := range map[string]func(*facts){
		"not vouched for": func(f *facts) { f.vendor = "" },
		"left something":  func(f *facts) { f.suspect = true },
		"a lead":          func(f *facts) { f.leads = []string{"The archive x.zip holds Login Data, named like your Chrome's."} },
		"a doubt": func(f *facts) {
			f.res.Doubts = []recorder.Doubt{{Store: "exodus", StoreName: "your Exodus wallet", At: baitAt, Why: "it had exited"}}
		},
	} {
		f := lateFacts()
		change(&f)
		a := run(f)
		if len(a.Steps) == 0 || a.Vendor != "" {
			t.Errorf("%s: steps %q vendor %q", name, a.Steps, a.Vendor)
		}
	}
}

func TestStepsOnlyOnce(t *testing.T) {
	cov := []recorder.Coverage{
		{Store: "credman", Name: "your Windows Credential Manager", Files: 1, Since: start.Add(time.Hour), Why: "not yet"},
		{Store: "credman-local", Name: "your Windows Credential Manager", Files: 1, Since: start.Add(time.Hour), Why: "not yet"},
	}
	a := run(facts{recorderOn: true, start: start, baitAt: baitAt, res: recorder.Result{Stores: cov}})
	if len(a.Steps) != 1 {
		t.Errorf("steps = %q", a.Steps)
	}
}

func TestVendorOfChecksAllItsCode(t *testing.T) {
	valid := map[string]bool{`C:\Temp\INS_1.TMP`: true, `C:\Program Files\NVIDIA\a.dll`: true}
	h := Hooks{Verify: func(p string) provenance.Result { return provenance.Result{Valid: valid[p]} }}
	c := Case{Image: `C:\Temp\INS_1.TMP`, Signer: "NVIDIA Corporation"}
	a := &alerts.Autopsy{}
	if v := vendorOf(c, h, []string{`C:\Program Files\NVIDIA\a.dll`}, a); v != "NVIDIA Corporation" {
		t.Errorf("all signed: %q", v)
	}
	if v := vendorOf(c, h, []string{`C:\Program Files\NVIDIA\a.dll`, `C:\Temp\version.dll`}, a); v != "" || len(a.Notes) != 1 {
		t.Errorf("a library nobody signed: %q, notes %q", v, a.Notes)
	}
	if v := vendorOf(c, h, nil, a); v != "" {
		t.Errorf("its code unknown: %q", v)
	}
	c.Signer = ""
	if v := vendorOf(c, h, []string{`C:\Program Files\NVIDIA\a.dll`}, a); v != "" {
		t.Errorf("no signer: %q", v)
	}
}

func TestSignerFor(t *testing.T) {
	if runtime.GOOS != "windows" {
		if s := SignerFor(&alerts.Alert{Process: &alerts.Process{Image: "x", Signature: provenance.Result{Valid: true, Signer: "x"}}}); s != "" {
			t.Errorf("only on Windows: %q", s)
		}
		return
	}
	alert := func(tier config.Tier, image, signer string) *alerts.Alert {
		return &alerts.Alert{Verdict: classify.Verdict{Tier: tier},
			Process: &alerts.Process{Image: image, Signature: provenance.Result{Valid: signer != "", Signer: signer}}}
	}
	if s := SignerFor(alert(config.TierWarn, `C:\Temp\INS_1.TMP`, "NVIDIA Corporation")); s != "NVIDIA Corporation" {
		t.Errorf("warn, signed: %q", s)
	}
	for name, a := range map[string]*alerts.Alert{
		"critical":    alert(config.TierCritical, `C:\Temp\x.exe`, "NVIDIA Corporation"),
		"unsigned":    alert(config.TierWarn, `C:\Temp\x.exe`, ""),
		"script host": alert(config.TierWarn, "python.exe", "Python Software Foundation"),
	} {
		if s := SignerFor(a); s != "" {
			t.Errorf("%s: %q", name, s)
		}
	}
	a := alert(config.TierWarn, `C:\Temp\x.exe`, "NVIDIA Corporation")
	a.Verdict.Evasion = true
	if s := SignerFor(a); s != "" {
		t.Errorf("a trick: %q", s)
	}
	// Windows' own tools run code they're given
	if classify.OSVendor("Microsoft Corporation") {
		if s := SignerFor(alert(config.TierWarn, `C:\Temp\x.exe`, "Microsoft Corporation")); s != "" {
			t.Errorf("os vendor: %q", s)
		}
	}
}
