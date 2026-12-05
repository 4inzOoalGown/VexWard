package procinfo

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// A program deleted while it runs goes by the name it had only if that
// can't make it pass for the file now there: an upgrade of the system's own
// program keeps its name; a file that wasn't root's, deleted and replaced by
// one that is, is named through the process's own view instead.
func TestDeletedImage(t *testing.T) {
	sleep, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip("no sleep program")
	}
	run := func(t *testing.T, prog string, uid int, replace bool) uint32 {
		t.Helper()
		b, err := os.ReadFile(sleep)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(prog, b, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chown(prog, uid, uid); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(prog, "30")
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
		pid := uint32(cmd.Process.Pid)
		for i := 0; i < 100; i++ { // until it runs prog, not the test binary
			if l, _ := os.Readlink(fmt.Sprintf("/proc/%d/exe", pid)); l == prog {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if err := os.Remove(prog); err != nil {
			t.Fatal(err)
		}
		if replace { // the genuine program at that name now
			if err := os.WriteFile(prog, b, 0o755); err != nil {
				t.Fatal(err)
			}
		}
		return pid
	}

	// Not where only root can put files: nothing vouches for the name.
	prog := filepath.Join(t.TempDir(), "prog")
	if img, err := ImagePath(run(t, prog, os.Geteuid(), false)); err != nil || img != prog {
		t.Errorf("deleted, in a temp folder: %q, %v; want %q", img, err, prog)
	}

	if os.Geteuid() != 0 {
		t.Skip("the rest needs root: a folder only root can write to")
	}
	dir, err := os.MkdirTemp("/var/lib", "vexward-procinfo-test-")
	if err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })

	upgraded := filepath.Join(dir, "upgraded")
	if img, _ := ImagePath(run(t, upgraded, 0, true)); img != upgraded {
		t.Errorf("root's program, replaced: %q, want %q", img, upgraded)
	}
	forged := filepath.Join(dir, "forged")
	pid := run(t, forged, 65534, true)
	if img, _ := ImagePath(pid); img != fmt.Sprintf("/proc/%d/root%s", pid, forged) {
		t.Errorf("someone else's file, deleted, root's at its name now: %q", img)
	}
}

func TestMapFile(t *testing.T) {
	if got := mapFile(7, "00400000-00452000"); got != "/proc/7/map_files/400000-452000" {
		t.Errorf("mapFile = %q", got)
	}
	if got := mapFile(7, "garbage"); got != "" {
		t.Errorf("mapFile(garbage) = %q", got)
	}
}
