package engine

import (
	"testing"
	"time"

	"github.com/4inzOoalGown/VexWard/internal/config"
	"github.com/4inzOoalGown/VexWard/internal/detect"
)

// OneDrive woke just as something else touched a wallet bait: frozen at once,
// but Windows' log never named it.
func TestBystanderIsLetGoAgain(t *testing.T) {
	const (
		tool    = `C:\Users\bob\AppData\Local\Tool\Tool.exe`
		stealer = `C:\Users\bob\AppData\Local\Temp\x\stealer.exe`
	)
	world := func(image string) (*Engine, *fakeOps) {
		e, f := setup("balanced")
		e.cfg.InstantFreeze = true
		e.cfg.Responses[config.TierWarn] = []config.Action{config.ActionFreeze}
		e.logWait, e.logGrace = 150*time.Millisecond, 150*time.Millisecond
		f.logs = true
		signed(f, tool, "Some Tool Ltd")
		f.images[100] = image
		return e, f
	}
	caught := func(t *testing.T, e *Engine, bait string) time.Time {
		t.Helper()
		if ok, why := e.DecideInstantWhy(100, bait); !ok {
			t.Fatalf("not frozen in the open: %s", why)
		}
		return time.Now()
	}
	alerted := func(t *testing.T, f *fakeOps, want bool) {
		t.Helper()
		if want && (len(f.saved) != 1 || len(f.resumed) != 0) {
			t.Fatalf("want it kept frozen with an alert: alerts %d, resumed %v", len(f.saved), f.resumed)
		}
		if !want && (len(f.saved) != 0 || len(f.resumed) != 1 || len(f.state.Frozen) != 0 || len(f.state.Pending) != 0) {
			t.Fatalf("want it let go quietly: alerts %d, resumed %v, state %+v %+v", len(f.saved), f.resumed, f.state.Frozen, f.state.Pending)
		}
	}

	t.Run("the log doesn't name it", func(t *testing.T) {
		e, f := world(tool)
		e.HandleOpen(100, metamaskBait, caught(t, e, metamaskBait), []uint32{100})
		alerted(t, f, false)
		// It reads one after all: caught like anything else.
		e.HandleAccess(ev(100, tool, metamaskBait, 1))
		if len(f.saved) != 1 || len(f.suspended) != 1 {
			t.Fatalf("its real read later: alerts %d, suspended %v", len(f.saved), f.suspended)
		}
	})
	t.Run("three times by chance is no sweep", func(t *testing.T) {
		e, f := world(tool)
		for _, b := range []string{metamaskBait, chromeBait, awsBait} {
			if ok, _ := e.DecideInstantWhy(100, b); ok {
				e.HandleOpen(100, b, time.Now(), []uint32{100})
			}
		}
		if len(f.saved) != 0 {
			t.Fatalf("%d alerts", len(f.saved))
		}
	})
	t.Run("the log names it a moment later", func(t *testing.T) {
		e, f := world(tool)
		at := caught(t, e, metamaskBait)
		go func() {
			time.Sleep(60 * time.Millisecond)
			e.HandleAccess(ev(100, tool, metamaskBait, 1))
		}()
		e.HandleOpen(100, metamaskBait, at, []uint32{100})
		alerted(t, f, true)
	})
	for name, change := range map[string]func(f *fakeOps){
		"the log doesn't work":     func(f *fakeOps) { f.logs = false },
		"it runs a stranger's DLL": func(f *fakeOps) { f.sideDLL[100] = `C:\Users\bob\AppData\Local\Tool\version.dll` },
	} {
		t.Run(name, func(t *testing.T) {
			e, f := world(tool)
			change(f)
			e.HandleOpen(100, metamaskBait, caught(t, e, metamaskBait), []uint32{100})
			alerted(t, f, true)
		})
	}
	t.Run("a critical reader stays frozen", func(t *testing.T) {
		e, f := world(stealer)
		e.HandleOpen(100, metamaskBait, caught(t, e, metamaskBait), []uint32{100})
		alerted(t, f, true)
	})
	t.Run("an open to change the bait", func(t *testing.T) {
		e, f := world(tool)
		if ok, why := e.DecideInstantOpWhy(100, desktopBait, detect.OpWrite); !ok {
			t.Fatal(why)
		}
		e.HandleOpenOp(100, desktopBait, detect.OpWrite, time.Now(), []uint32{100})
		alerted(t, f, true)
	})
}
