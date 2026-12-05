package service

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/vulnix0x4/a-better-antivirus/internal/alerts"
	"github.com/vulnix0x4/a-better-antivirus/internal/fullscan"
	"github.com/vulnix0x4/a-better-antivirus/internal/notify"
	"github.com/vulnix0x4/a-better-antivirus/internal/platform"
)

// ScanCaught is engine.Ops.ScanCaught: the system's scanner looks at the
// caught program's file and the folder it came from.
func (s *server) ScanCaught(a *alerts.Alert) *alerts.Scan {
	if a.Process == nil || fullscan.Scanner() == "" {
		return nil
	}
	s.mu.Lock()
	cfg := s.cfg
	s.mu.Unlock()
	home := ""
	if cfg != nil {
		home = cfg.User.Profile
	}
	targets := scanTargets(a.Process.Image, home)
	if len(targets) == 0 {
		return nil
	}
	res := &alerts.Scan{Scanner: fullscan.Scanner(), Time: time.Now(), Paths: targets}
	n, items, err := fullscan.ScanPaths(context.Background(), targets)
	res.Found, res.Threats = n, items
	if err != nil {
		res.Error = err.Error()
	}
	s.log.Printf("scan after %s (%s): %d found %v %s", a.ID, strings.Join(targets, ", "), n, items, res.Error)
	if n > 0 {
		title, body := notify.CatchScanFoundIn(notify.PhoneLang(), a.ExeName(), res, platform.PC)
		s.sendPhone(notify.Message{Title: title, Body: body, Priority: 4}, "scan after a catch found something", 3)
	}
	return res
}

// scanTargets is what to scan after a catch: the folder the program was in,
// unless that's a system folder, a drive or your whole home folder: then
// the file alone.
func scanTargets(image, home string) []string {
	if image == "" || !filepath.IsAbs(image) {
		return nil
	}
	var file []string
	if fi, err := os.Stat(image); err == nil && !fi.IsDir() {
		file = []string{image}
	}
	dir := filepath.Dir(image)
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return file
	}
	if dir == filepath.Dir(dir) || (home != "" && samePath(dir, home)) || systemFolder(dir) {
		return file
	}
	return []string{dir}
}

func samePath(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// systemFolder: a folder the system or installed programs keep their files
// in (scanning one of these whole could take hours).
func systemFolder(dir string) bool {
	var roots []string
	if runtime.GOOS == "windows" {
		for _, v := range []string{"SystemRoot", "ProgramFiles", "ProgramFiles(x86)", "ProgramW6432", "ProgramData"} {
			if p := os.Getenv(v); p != "" {
				roots = append(roots, p)
			}
		}
	} else {
		roots = []string{"/usr", "/bin", "/sbin", "/lib", "/lib64", "/opt", "/snap", "/etc", "/var/lib", "/System", "/Library", "/Applications"}
	}
	for _, r := range roots {
		if samePath(dir, r) {
			return true
		}
		rel, err := filepath.Rel(r, dir)
		if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
			continue
		}
		if runtime.GOOS == "windows" && strings.EqualFold(r, os.Getenv("ProgramData")) && !strings.HasPrefix(strings.ToLower(rel), "microsoft") {
			continue // where droppers like to hide: its folder is scanned
		}
		return true
	}
	return false
}
