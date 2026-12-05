package svcctl

import (
	"strings"
	"testing"
)

// `vexward doctor` shows the program the unit runs: the one VexWard wrote there.
func TestProgramOfTheUnit(t *testing.T) {
	exe := "/usr/lib/file access monitor/famsvc"
	if got, err := execStart(unitText(exe)); err != nil || got != exe {
		t.Fatalf("%q, %v", got, err)
	}
	if _, err := execStart("[Unit]\nDescription=x\n"); err == nil {
		t.Fatal("a unit with no ExecStart")
	}
}

// A service that keeps crashing is started again however often it crashes:
// systemd's own start limit would leave it stopped for good.
func TestUnitHasNoStartLimit(t *testing.T) {
	u := unitText("/usr/bin/famsvc")
	unit := u[:strings.Index(u, "[Service]")]
	if !strings.Contains(unit, "\nStartLimitIntervalSec=0\n") || !strings.Contains(u, "\nRestart=always\n") {
		t.Fatalf("unit doesn't restart without limit:\n%s", u)
	}
}
