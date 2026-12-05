package fullscan

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ClamAV, where it's installed: clamdscan when its daemon runs (it has
// the signatures loaded already), else clamscan.
func clam() (exe string, daemon bool) {
	if p, err := exec.LookPath("clamdscan"); err == nil && clamdRunning() {
		return p, true
	}
	if p, err := exec.LookPath("clamscan"); err == nil {
		return p, false
	}
	return "", false
}

// clamdRunning: clamd's socket is there.
func clamdRunning() bool {
	for _, s := range []string{"/run/clamav/clamd.ctl", "/var/run/clamav/clamd.ctl", "/run/clamd.scan/clamd.sock", "/var/run/clamd.scan/clamd.sock"} {
		if fi, err := os.Stat(s); err == nil && fi.Mode()&os.ModeSocket != 0 {
			return true
		}
	}
	return false
}

func scanner() string {
	if exe, _ := clam(); exe != "" {
		return "ClamAV"
	}
	return ""
}

// run scans the person's home folder and the places anyone may write to
// (where a stealer stages what it drops) at the lowest priority. ClamAV
// only reports: what it found stays where it is. Exit code 1: found.
func run(ctx context.Context, home string) (int, []string, error) {
	exe, daemon := clam()
	if exe == "" {
		return 0, nil, ErrNoScanner
	}
	var dirs []string
	for _, d := range []string{home, "/tmp", "/var/tmp", "/dev/shm"} {
		if d != "" && filepath.IsAbs(d) {
			if fi, err := os.Stat(d); err == nil && fi.IsDir() {
				dirs = append(dirs, d)
			}
		}
	}
	return clamScan(ctx, exe, daemon, dirs)
}

// scanPaths has ClamAV look at just these files and folders.
func scanPaths(ctx context.Context, paths []string) (int, []string, error) {
	exe, daemon := clam()
	if exe == "" {
		return 0, nil, ErrNoScanner
	}
	return clamScan(ctx, exe, daemon, paths)
}

func clamScan(ctx context.Context, exe string, daemon bool, dirs []string) (int, []string, error) {
	args := []string{"--infected", "--no-summary"}
	if daemon {
		args = append(args, "--fdpass", "--multiscan")
	} else {
		args = append(args, "--recursive", "--cross-fs=no")
	}
	args = append(args, "--")
	args = append(args, dirs...)
	name := exe
	if nice, err := exec.LookPath("nice"); err == nil {
		name, args = nice, append([]string{"-n", "19", exe}, args...)
	}
	cmd := exec.CommandContext(ctx, name, args...)
	out, err := cmd.Output()
	n, items := 0, []string(nil)
	for _, l := range strings.Split(string(out), "\n") {
		// "/home/sam/x.exe: Win.Trojan.Agent-123 FOUND"
		if !strings.HasSuffix(l, " FOUND") {
			continue
		}
		n++
		if i := strings.LastIndex(l, ": "); i >= 0 {
			items = addItem(items, strings.TrimSuffix(l[i+2:], " FOUND")+" ("+filepath.Base(l[:i])+")")
		}
	}
	var ee *exec.ExitError
	switch {
	case err == nil:
		return 0, nil, nil
	case ctx.Err() != nil:
		return n, items, ctx.Err()
	case errors.As(err, &ee) && ee.ExitCode() == 1:
		return max(n, 1), items, nil
	case n > 0:
		return n, items, nil // (some files couldn't be read, but it found these)
	}
	why := ""
	if errors.As(err, &ee) {
		why = lastLine(string(ee.Stderr))
	}
	if why == "" {
		why = err.Error()
	}
	return n, items, errors.New("ClamAV: " + why)
}
