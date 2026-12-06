package install

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/4inzOoalGown/VexWard/internal/paths"
)

// Umzug auf die VexWard-Namen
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
