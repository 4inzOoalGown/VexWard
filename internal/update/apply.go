package update

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/4inzOoalGown/VexWard/internal/install"
	"github.com/4inzOoalGown/VexWard/internal/minertrap"
	"github.com/4inzOoalGown/VexWard/internal/paths"
	"github.com/4inzOoalGown/VexWard/internal/svcctl"
)

// Dir holds downloaded updates and the rollback copy, somewhere only
// administrators and the service can write to (updatesDir, per system).
func Dir() string { return dirOf() }

// What Apply works on (tests point them at folders of their own and a fake
// service).
var (
	dirOf         = updatesDir
	cliTarget     = paths.InstalledCLI
	serviceTarget = paths.InstalledService
	poolsTarget   = minertrap.PoolsFile
	serviceStop   = svcctl.Stop
	serviceStart  = svcctl.Start
	labelProgram  = install.LabelProgramFiles
	addAlias      = func() error { return install.AddAlias(paths.InstallDir()) }
)

// Apply installs the verified exe at src as the CLI and the service binary,
// with the list of mining pools and the desktop app that came with it, then
// restarts the service. If the new service doesn't come up, the previous
// binaries (the app's too) are put back and restarted.
func Apply(src string, logf func(string, ...any)) error {
	if logf == nil {
		logf = func(string, ...any) {}
	}
	if !paths.Under(src, Dir()) {
		return fmt.Errorf("refusing to install %s: updates must come from %s", src, Dir())
	}
	backup := filepath.Join(Dir(), "rollback.exe")
	if _, err := os.Stat(serviceTarget()); err == nil {
		if err := install.CopyFile(serviceTarget(), backup); err != nil {
			return fmt.Errorf("back up the current version: %w", err)
		}
	}
	// The app that came with it (Download checked it like the exe). Without
	// one, the new service fetches its own (KeepApp).
	appSrc := AppBeside(src)
	withApp := fileExists(appSrc)
	appBackup := filepath.Join(Dir(), "rollback-app.exe")
	hadApp := false
	if withApp {
		var err error
		if hadApp, err = backupApp(appBackup); err != nil {
			return fmt.Errorf("back up the current app: %w", err)
		}
	}
	swap := func(from string) error {
		for _, dst := range []string{cliTarget(), serviceTarget()} {
			if err := install.CopyFile(from, dst); err != nil {
				return fmt.Errorf("%s: %w", dst, err)
			}
		}
		return nil
	}
	if err := serviceStop(); err != nil {
		// (A stop that gave up waiting may still finish: start it again,
		// or it stays off, and a clean stop isn't restarted by anything.)
		serviceStart()
		return fmt.Errorf("stop the service: %w", err)
	}
	if err := swap(src); err != nil {
		logf("update: install failed (%v); restoring the previous version", err)
		swap(backup)
		serviceStart()
		return err
	}
	// The list of mining pools that came with it (Download checked it like
	// the exe). Without one the service fetches its own (see minertrap).
	if pools := PoolsBeside(src); fileExists(pools) {
		if err := install.CopyFile(pools, poolsTarget()); err != nil {
			logf("update: the list of mining pools wasn't installed: %v", err)
		}
	}
	// SELinux: an install from before VexWard labelled its program files (or a
	// system relabelled since) gets them labelled now, so that the new
	// service runs as an ordinary service and can watch the baits.
	if how, err := labelProgram(); err != nil {
		logf("update: labelling the program for SELinux: %v", err)
	} else if how != "" {
		logf("update: program files labelled for SELinux (%s)", how)
	}
	// Not worth failing the update over: protection doesn't depend on it.
	if withApp {
		if err := appInstall(appSrc); err != nil {
			logf("update: the VexWard app wasn't installed: %v", err)
		}
	}
	if err := serviceStart(); err != nil {
		logf("update: new version did not start (%v); rolling back", err)
		if e := swap(backup); e != nil {
			logf("update: rollback copy failed: %v", e)
		}
		if withApp {
			if e := restoreApp(appBackup, hadApp); e != nil {
				logf("update: putting back the previous app failed: %v", e)
			}
		}
		if e := serviceStart(); e != nil {
			logf("update: previous version did not start either: %v", e)
		}
		return fmt.Errorf("the new version failed to start, so the previous one was restored: %w", err)
	}
	// vexward, the second name (an update from before it existed gets it now).
	if err := addAlias(); err != nil {
		logf("update: the vexward command wasn't set up: %v", err)
	}
	return nil
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

// Cleanup removes old downloads, keeping keep (the file in use, if any, with
// what came with it) and the rollback copies.
func Cleanup(keep string) {
	var all []string
	for _, pattern := range []string{"vexward-*.exe*", "vexward-*.pools.txt*", "aba-*.exe*", "aba-*.pools.txt*"} {
		found, _ := filepath.Glob(filepath.Join(Dir(), pattern))
		all = append(all, found...)
	}
	for _, f := range all {
		if keep != "" && (paths.Same(f, keep) || paths.Same(f, PoolsBeside(keep)) || paths.Same(f, AppBeside(keep))) {
			continue
		}
		if strings.HasSuffix(strings.ToLower(f), "rollback.exe") {
			continue
		}
		os.Remove(f)
	}
}
