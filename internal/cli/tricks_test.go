package cli

import (
	"runtime"
	"testing"
)

func TestUnderProgramFiles(t *testing.T) {
	t.Setenv("ProgramFiles", `C:\Program Files`)
	t.Setenv("ProgramFiles(x86)", `C:\Program Files (x86)`)
	t.Setenv("ProgramW6432", "")
	for dir, want := range map[string]bool{
		`C:\Program Files\Backup\`:      true,
		`c:\program files (x86)\Tool\`:  true,
		`C:\Program Files\`:             false,
		`C:\Windows\`:                   false,
		`C:\Program FilesX\`:            false,
		`C:\Users\bob\Program Files\a\`: false,
	} {
		if got := underProgramFiles(dir); got != want {
			t.Errorf("%s: %v", dir, got)
		}
	}
}

// Outside Windows, a pattern with a wildcard that allows evasion-like reads
// needs a publisher.
func TestTricksPatternNeedsSigner(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("ignore_windows_test.go")
	}
	if tricksRuleProblem("/usr/bin/*", "", true) == "" {
		t.Error("a wildcard pattern passed without a signer")
	}
	if tricksRuleProblem("/usr/bin/*", "pkg", true) != "" || tricksRuleProblem("/usr/bin/*", "", false) != "" {
		t.Error("refused")
	}
}
