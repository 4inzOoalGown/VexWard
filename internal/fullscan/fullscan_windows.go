package fullscan

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
)

// Microsoft Defender's command line: the newest platform's copy (updated
// with Defender), else the one Windows ships.
func mpCmdRun() string {
	pd := os.Getenv("ProgramData")
	if pd == "" {
		pd = `C:\ProgramData`
	}
	if dirs, _ := filepath.Glob(filepath.Join(pd, "Microsoft", "Windows Defender", "Platform", "*", "MpCmdRun.exe")); len(dirs) > 0 {
		sort.Strings(dirs) // 4.18.24090.11-0 < 4.18.25010.5-0
		return dirs[len(dirs)-1]
	}
	pf := os.Getenv("ProgramFiles")
	if pf == "" {
		pf = `C:\Program Files`
	}
	if p := filepath.Join(pf, "Windows Defender", "MpCmdRun.exe"); fileExists(p) {
		return p
	}
	return ""
}

func fileExists(p string) bool { fi, err := os.Stat(p); return err == nil && !fi.IsDir() }

func scanner() string {
	if mpCmdRun() == "" {
		return ""
	}
	return "Microsoft Defender"
}

var threatRe = regexp.MustCompile(`(?m)^\s*Threat\s*:\s*(.+?)\s*$`)

// run asks Defender for its full scan (-ScanType 2). It deals with what it
// finds itself (quarantine, as it's set up), and lists it in Windows
// Security's protection history.
func run(ctx context.Context, home string) (int, []string, error) {
	return mpScan(ctx, "-Scan", "-ScanType", "2")
}

// scanPaths asks Defender for a custom scan (-ScanType 3) of each path.
func scanPaths(ctx context.Context, paths []string) (int, []string, error) {
	total, all := 0, []string(nil)
	for _, p := range paths {
		n, items, err := mpScan(ctx, "-Scan", "-ScanType", "3", "-File", p)
		total += n
		for _, it := range items {
			all = addItem(all, it)
		}
		if err != nil {
			return total, all, err
		}
	}
	return total, all, nil
}

// threatsIn is what Defender's output says it found. Exit code 2 alone
// doesn't: a scan that failed ends with it too.
func threatsIn(text string) (n int, items []string) {
	for _, m := range threatRe.FindAllStringSubmatch(text, -1) {
		items = addItem(items, m[1])
	}
	return max(countFound(text), len(items)), items
}

func mpScan(ctx context.Context, args ...string) (int, []string, error) {
	exe := mpCmdRun()
	if exe == "" {
		return 0, nil, ErrNoScanner
	}
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	out, err := cmd.CombinedOutput()
	text := strings.ReplaceAll(string(out), "\r", "")
	n, items := threatsIn(text)
	var ee *exec.ExitError
	switch {
	case err == nil:
		return 0, nil, nil
	case ctx.Err() != nil:
		return 0, items, ctx.Err()
	case errors.As(err, &ee) && ee.ExitCode() == 2 && n > 0:
		return n, items, nil
	}
	why := lastLine(text)
	if strings.Contains(strings.ToLower(text), "0x800106ba") || strings.Contains(strings.ToLower(text), "service") {
		why = "Microsoft Defender isn't running (another antivirus may be in charge): " + why
	}
	if why == "" {
		why = err.Error()
	}
	return 0, items, fmt.Errorf("%s", why)
}
