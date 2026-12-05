package cli

import (
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/vulnix0x4/a-better-antivirus/internal/alerts"
	"github.com/vulnix0x4/a-better-antivirus/internal/config"
	"github.com/vulnix0x4/a-better-antivirus/internal/engine"
	"github.com/vulnix0x4/a-better-antivirus/internal/paths"
	"github.com/vulnix0x4/a-better-antivirus/internal/procinfo"
)

// runSelfTest is the weekly self-test (`vexward test --self-test`, which the
// service starts): the safe test's harmless fake stealer reads a bait, with
// nobody told (no popup, no phone: engine.TestRequest.Quiet). What came of
// it goes on record (State.SelfTest) for the weekly summary; its alert is
// removed again, and so is the fake stealer.
func runSelfTest() error {
	now := time.Now()
	res := config.SelfTestState{Tried: now, Time: now}
	record := func() error {
		setDetails(res)
		return config.UpdateState(func(st *config.State) error { st.SelfTest = res; return nil })
	}
	fail := func(missed bool, why string) error {
		res.Missed, res.Detail = missed, why
		if err := record(); err != nil {
			return err
		}
		return exitf("self-test: %s", why)
	}
	st, err := config.LoadState()
	if err != nil {
		return err
	}
	target := testTarget(st)
	if target == "" {
		return fail(false, "no active baits to test with")
	}
	if _, err := os.Stat(paths.TestFile()); err == nil {
		return fail(false, "another test is running")
	}
	self, _ := os.Executable()
	b, err := os.ReadFile(self)
	if err != nil {
		return fail(false, err.Error())
	}
	reader, err := startTestReader(b, target)
	if err != nil {
		return fail(false, "the fake stealer didn't start: "+err.Error())
	}
	defer reader.Close()
	pid := reader.PID
	tr, _ := json.Marshal(engine.TestRequest{PID: pid, Nonce: strconv.Itoa(int(pid)), Since: now, Quiet: true})
	if err := os.WriteFile(paths.TestFile(), tr, 0o644); err != nil {
		return fail(false, err.Error())
	}
	defer os.Remove(paths.TestFile())
	var found *alerts.Alert
	for start := time.Now(); time.Since(start) < 20*time.Second && found == nil; {
		time.Sleep(200 * time.Millisecond)
		list, _ := alerts.List(5)
		for _, a := range list {
			if a.Test && a.Process != nil && a.Process.PID == pid {
				found = a
			}
		}
	}
	died := !procinfo.Alive(pid, 0)
	reader.Close()
	if found == nil {
		if died {
			return fail(false, "the fake stealer stopped before it read anything")
		}
		return fail(true, "VexWard didn't react within 20 seconds")
	}
	res.OK, res.LatencyMS = true, found.LatencyMS
	// Nothing of it stays: the alert, and the frozen fake on record.
	time.Sleep(time.Second) // (what the service still adds to the alert)
	config.UpdateState(func(st *config.State) error {
		keep := st.Frozen[:0]
		for _, f := range st.Frozen {
			if f.AlertID != found.ID {
				keep = append(keep, f)
			}
		}
		st.Frozen = keep
		return nil
	})
	if err := alerts.Remove(found.ID); err != nil && !errors.Is(err, os.ErrNotExist) {
		res.Detail = "its alert stayed: " + err.Error()
	}
	return record()
}
