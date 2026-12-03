package engine

import (
	"testing"

	"github.com/vulnix0x4/a-better-antivirus/internal/alerts"
	"github.com/vulnix0x4/a-better-antivirus/internal/classify"
)

// The weekly self-test's alert is removed straight after it's caught: no
// autopsy may save it again, and nobody is told.
func TestSelfTestQuiet(t *testing.T) {
	a := &alerts.Alert{Kind: alerts.KindTest, Test: true, Process: &alerts.Process{PID: 42}}
	if !wantsAutopsy(a, classify.Verdict{}, []uint32{42}) {
		t.Fatal("the safe test should get its autopsy")
	}
	a.SelfTest = true
	if wantsAutopsy(a, classify.Verdict{}, []uint32{42}) {
		t.Fatal("the self-test got an autopsy")
	}
}
