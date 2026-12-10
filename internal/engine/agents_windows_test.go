package engine

import (
	"testing"

	"github.com/4inzOoalGown/VexWard/internal/config"
	"github.com/4inzOoalGown/VexWard/internal/detect"
	"github.com/4inzOoalGown/VexWard/internal/procinfo"
	"github.com/4inzOoalGown/VexWard/internal/provenance"
)

// Coding agents at work (see classify's agents.go): a signed one, and the
// shell it ran, is noted quietly; one installed with npm and typed at a
// terminal is a warning; neither is ever frozen, even at Strict (which
// freezes for a warning); the same reads without the agent's trust still
// are.
func TestCodingAgentsAreNeverFrozen(t *testing.T) {
	const (
		claude   = `C:\Users\bob\.local\bin\claude.exe`
		ps       = `C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe`
		pwsh     = `C:\Program Files\PowerShell\7\pwsh.exe`
		wt       = `C:\Program Files\WindowsApps\Microsoft.WindowsTerminal_1.21.3231.0_x64__8wekyb3d8bbwe\WindowsTerminal.exe`
		svchost  = `C:\Windows\System32\svchost.exe`
		node     = `C:\Program Files\nodejs\node.exe`
		codexPkg = `C:\Users\bob\AppData\Roaming\npm\node_modules\@openai\codex`
		codex    = codexPkg + `\node_modules\@openai\codex-win32-x64\vendor\x86_64-pc-windows-msvc\codex\codex.exe`
		rg       = codexPkg + `\node_modules\@openai\codex-win32-x64\vendor\x86_64-pc-windows-msvc\path\rg.exe`
	)
	docs := `C:\Users\bob\Documents\passwords.txt`
	world := func(preset string) (*Engine, *fakeOps) {
		e, f := setup(preset)
		st := stateWithAll()
		st.Baits["documents-passwords"] = &config.BaitState{ID: "documents-passwords", Name: "passwords.txt in Documents", Files: []config.BaitFile{{Path: docs, Audit: true}}}
		e.Configure(e.cfg, st)
		signed(f, claude, "Anthropic, PBC")
		signed(f, codex, "OpenAI OpCo, LLC")
		signed(f, node, "OpenJS Foundation")
		for _, p := range []string{ps, pwsh, wt, svchost} {
			signed(f, p, "Microsoft Corporation")
		}
		// (Not the real programs' version information and environment.)
		e.classifier.Product = func(img string) string {
			if img == claude {
				return "Claude Code"
			}
			return ""
		}
		e.classifier.Environ = func(uint32) []string { return nil }
		e.cfg.InstantFreeze = true
		return e, f
	}
	typed := []procinfo.Ancestor{{PID: 20, Image: pwsh, CreateTime: 1}, {PID: 10, Image: wt, CreateTime: 1}}

	t.Run("Claude Code's PowerShell, at Strict", func(t *testing.T) {
		e, f := world("strict")
		f.images[40], f.images[30] = ps, claude
		f.cmdlines[40] = `powershell.exe -NoProfile -Command "Get-Content x"`
		f.cmdlines[30], f.cmdlines[20] = "claude", `"`+pwsh+`"`
		f.parents[40] = append([]procinfo.Ancestor{{PID: 30, Image: claude, CreateTime: 1}}, typed...)
		f.parents[30] = typed
		if ok, why := e.DecideInstantWhy(40, chromeBait); ok {
			t.Fatalf("frozen mid-open: %s", why)
		}
		for _, bait := range []string{chromeBait, awsBait, metamaskBait, desktopBait} {
			e.HandleAccess(ev(40, ps, bait, 1))
		}
		a := lastAlert(f)
		if a == nil || a.Tier != config.TierInfo || a.Verdict.Agent != "Claude Code" || len(a.Actions) != 0 {
			t.Fatalf("%+v", a)
		}
		if len(f.suspended) != 0 || len(f.killed) != 0 || len(f.blocked) != 0 || f.isolated != 0 || len(f.desktop) != 0 {
			t.Fatalf("stopped or told: suspended=%v killed=%v blocked=%v isolated=%d desktop=%v", f.suspended, f.killed, f.blocked, f.isolated, f.desktop)
		}
	})

	t.Run("Claude Code rewriting documents in two folders", func(t *testing.T) {
		e, f := world("balanced")
		f.images[30] = claude
		f.cmdlines[30], f.cmdlines[20] = "claude", `"`+pwsh+`"`
		f.parents[30] = typed
		if ok, why := e.DecideInstantOpWhy(30, desktopBait, detect.OpWrite); ok {
			t.Fatalf("one overwrite frozen: %s", why)
		}
		if ok, why := e.DecideInstantOpWhy(30, docs, detect.OpWrite); !ok {
			t.Fatalf("a second folder's overwrite let through: %s", why)
		}
		e, f = world("balanced")
		f.images[30] = claude
		f.cmdlines[30], f.cmdlines[20] = "claude", `"`+pwsh+`"`
		f.parents[30] = typed
		e.HandleAccess(ev(30, claude, desktopBait, 0x2))
		e.HandleAccess(ev(30, claude, docs, 0x2))
		if a := lastAlert(f); a == nil || a.Tier != config.TierCritical || !a.Did(config.ActionFreeze) {
			t.Fatalf("overwrites in two folders: %+v", a)
		}
	})

	// Git's bash lists a folder in a copy of itself, gone before the event
	// arrives; its certificate has run out.
	const bash = `C:\Program Files\Git\usr\bin\bash.exe`
	finished := func(preset, cmd string) (*Engine, *fakeOps) {
		e, f := world(preset)
		f.sigs[bash] = provenance.Result{Signed: true, Signer: "Johannes Schindelin"}
		f.gone[70], f.gone[65] = true, true
		f.recorded = map[uint32]string{70: bash}
		f.images[60], f.images[30] = bash, claude
		f.cmdlines[60], f.cmdlines[30], f.cmdlines[20] = cmd, "claude", `"`+pwsh+`"`
		up := append([]procinfo.Ancestor{{PID: 30, Image: claude, CreateTime: 1}}, typed...)
		f.parents[60], f.parents[30] = up, typed
		f.lineage[70] = append([]procinfo.Ancestor{{PID: 65, Image: bash, CreateTime: 1, Exited: true}, {PID: 60, Image: bash, CreateTime: 1}}, up...)
		return e, f
	}
	t.Run("a finished copy of Claude Code's bash", func(t *testing.T) {
		e, f := finished("strict", `"`+bash+`" -c "ls -d ~/*/ | head"`)
		e.HandleAccess(ev(70, bash, desktopBait, 1))
		a := lastAlert(f)
		if a == nil || a.Tier != config.TierWarn || !a.Verdict.NoStop || a.Verdict.Agent != "Claude Code" {
			t.Fatalf("%+v", a)
		}
		if len(f.suspended) != 0 || len(f.blocked) != 0 || f.isolated != 0 {
			t.Fatalf("stopped: suspended=%v blocked=%v isolated=%d", f.suspended, f.blocked, f.isolated)
		}
	})
	t.Run("the whole command over, only Claude Code still running", func(t *testing.T) {
		e, f := finished("strict", "")
		f.gone[60] = true
		f.lineage[70][1].Exited = true
		e.HandleAccess(ev(70, bash, desktopBait, 1))
		if a := lastAlert(f); a == nil || a.Tier != config.TierWarn || !a.Verdict.NoStop || len(f.blocked) != 0 {
			t.Fatalf("%+v blocked=%v", a, f.blocked)
		}
	})
	for name, change := range map[string]func(f *fakeOps){
		"over, and started by something else": func(f *fakeOps) {
			f.gone[60] = true
			f.lineage[70] = append(f.lineage[70][:2:2], typed...)
			f.lineage[70][1].Exited = true
		},
		"its shell ran a script":       func(f *fakeOps) { f.cmdlines[60] = `"` + bash + `" ./setup.sh` },
		"the record doesn't know it":   func(f *fakeOps) { f.recorded = nil },
		"the record names another one": func(f *fakeOps) { f.recorded[70] = node },
		"something else in between":    func(f *fakeOps) { f.lineage[70][0].Image = node },
		"no agent above":               func(f *fakeOps) { f.parents[60] = typed },
	} {
		t.Run("a finished bash: "+name, func(t *testing.T) {
			e, f := finished("balanced", `"`+bash+`" -c "ls -d ~/*/ | head"`)
			change(f)
			e.HandleAccess(ev(70, bash, desktopBait, 1))
			if a := lastAlert(f); a == nil || a.Tier != config.TierCritical || a.Verdict.NoStop {
				t.Fatalf("%+v", a)
			}
		})
	}

	npm := func(f *fakeOps, started []procinfo.Ancestor) {
		f.images[60], f.images[50], f.images[45] = rg, codex, node
		f.cmdlines[60], f.cmdlines[50] = "rg key", "codex"
		f.cmdlines[45] = `"` + node + `" "` + codexPkg + `\bin\codex.js"`
		f.cmdlines[20] = `"` + pwsh + `"`
		f.parents[60] = append([]procinfo.Ancestor{{PID: 50, Image: codex, CreateTime: 1}, {PID: 45, Image: node, CreateTime: 1}}, started...)
		f.parents[50] = f.parents[60][1:]
		f.parents[45] = started
	}
	t.Run("npm's Codex typed in a terminal, its unsigned rg, at Strict", func(t *testing.T) {
		e, f := world("strict")
		npm(f, typed)
		if ok, why := e.DecideInstantWhy(60, chromeBait); ok {
			t.Fatalf("frozen mid-open: %s", why)
		}
		for _, bait := range []string{chromeBait, awsBait, metamaskBait, desktopBait} {
			e.HandleAccess(ev(60, rg, bait, 1))
		}
		a := lastAlert(f)
		if a == nil || a.Tier != config.TierWarn || a.Verdict.Agent != "Codex" || a.Did(config.ActionFreeze) {
			t.Fatalf("%+v", a)
		}
		if len(f.suspended) != 0 || len(f.killed) != 0 || len(f.blocked) != 0 || f.isolated != 0 {
			t.Fatalf("stopped: suspended=%v killed=%v blocked=%v isolated=%d", f.suspended, f.killed, f.blocked, f.isolated)
		}
	})
	t.Run("the same rg, Codex started by a scheduled task's command", func(t *testing.T) {
		e, f := world("balanced")
		f.cmdlines[25] = `powershell -c "codex exec x"`
		npm(f, []procinfo.Ancestor{{PID: 25, Image: ps, CreateTime: 1}, {PID: 5, Image: svchost, CreateTime: 1}})
		e.HandleAccess(ev(60, rg, chromeBait, 1))
		a := lastAlert(f)
		if a == nil || a.Tier != config.TierCritical || !a.Did(config.ActionFreeze) || a.Verdict.NoStop {
			t.Fatalf("%+v", a)
		}
	})
}
