package install

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/4inzOoalGown/VexWard/internal/paths"
)

// Migrate moves an install over to VexWard's names: the commands (vexward,
// and aba beside it), and the app, which before v0.12.4 was ABA.app (the
// service fetches VexWard.app; the old one goes once it's there).
func Migrate() error {
	errs := []error{AddToPath(paths.InstallDir())}
	if old := filepath.Join(paths.SupportDir(), paths.LegacyAppOffName); fileExists(old) {
		if fileExists(paths.AppOffFile()) {
			os.Remove(old)
		} else {
			errs = append(errs, os.Rename(old, paths.AppOffFile()))
		}
	}
	if fileExists(paths.LegacyAppBundlePath()) && fileExists(paths.InstalledApp()) {
		errs = append(errs, removeBundle(paths.LegacyAppBundlePath()))
	}
	return errors.Join(errs...)
}
