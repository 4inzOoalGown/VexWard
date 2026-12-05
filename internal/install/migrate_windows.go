package install

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows/registry"

	"github.com/4inzOoalGown/VexWard/internal/paths"
)

// Migrate moves an install over to VexWard's names. An update is installed
// by the version before it, which puts the new program where it looked
// (aba.exe, aba-app.exe): the new service, as it starts, does the rest.
// Safe to repeat; anything it can't do now it tries again next start.
func Migrate() error {
	dir := paths.InstallDir()
	errs := []error{syncCommands(dir)}
	oldApp := filepath.Join(dir, paths.LegacyAppExe)
	if fileExists(oldApp) {
		errs = append(errs, migrateApp(oldApp))
	}
	if old := filepath.Join(dir, paths.LegacyAppOffName); fileExists(old) {
		if fileExists(paths.AppOffFile()) {
			os.Remove(old)
		} else {
			errs = append(errs, os.Rename(old, paths.AppOffFile()))
		}
	}
	errs = append(errs, migrateToast(dir))
	return errors.Join(errs...)
}

// syncCommands makes vexward.exe and aba.exe the program the service runs
// (famsvc.exe, the same file).
func syncCommands(dir string) error {
	src := filepath.Join(dir, paths.ServiceExe)
	var errs []error
	for _, name := range []string{paths.CLIExe, paths.AliasName + ".exe"} {
		dst := filepath.Join(dir, name)
		if !sameContent(src, dst) {
			errs = append(errs, CopyFile(src, dst))
		}
	}
	return errors.Join(errs...)
}

func migrateApp(oldApp string) error {
	if !fileExists(paths.InstalledApp()) {
		if err := CopyFile(oldApp, paths.InstalledApp()); err != nil {
			return err
		}
	}
	// Still open in a session, maybe: moved aside, gone at the next restart.
	gone := fmt.Sprintf("%s.old-%d", oldApp, time.Now().UnixNano())
	if err := os.Rename(oldApp, gone); err != nil {
		return err
	}
	scheduleDelete(gone)
	e, err := systemAppEntry()
	if err != nil {
		return err
	}
	if fileExists(e.appShortcut()) {
		return e.addAppShortcut()
	}
	return nil
}

func migrateToast(dir string) error {
	old := `SOFTWARE\Classes\AppUserModelId\` + paths.LegacyToastAppID
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, old, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	if err == nil {
		k.Close()
	}
	e, err := systemAppEntry()
	if err != nil {
		return err
	}
	if err := e.registerToast(); err != nil {
		return err
	}
	os.Remove(filepath.Join(dir, "aba-icon.png"))
	err = registry.DeleteKey(registry.LOCAL_MACHINE, old)
	if err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}
