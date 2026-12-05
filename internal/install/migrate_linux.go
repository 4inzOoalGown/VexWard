package install

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/4inzOoalGown/VexWard/internal/paths"
)

// Migrate moves an install over to VexWard's names. An update is installed
// by the version before it, which puts the new program where it looked (aba,
// aba-app): the new service, as it starts, does the rest. Safe to repeat.
func Migrate() error {
	dir := paths.InstallDir()
	var errs []error
	cli := filepath.Join(dir, paths.CLIExe)
	if src := paths.InstalledService(); !sameContent(src, cli) {
		if err := CopyFile(src, cli); err != nil {
			return err
		}
		os.Chmod(cli, 0o755)
	}
	if err := AddToPath(dir); err != nil {
		errs = append(errs, err)
	} else if old := filepath.Join(dir, paths.LegacyCLIExe); fileExists(old) {
		errs = append(errs, os.Remove(old))
	}
	refresh := false
	if old := filepath.Join(dir, paths.LegacyAppExe); fileExists(old) {
		if fileExists(paths.InstalledApp()) {
			errs = append(errs, os.Remove(old))
		} else {
			errs = append(errs, os.Rename(old, paths.InstalledApp()))
		}
		refresh = true
	}
	if old := filepath.Join(dir, paths.LegacyAppOffName); fileExists(old) {
		if fileExists(paths.AppOffFile()) {
			os.Remove(old)
		} else {
			errs = append(errs, os.Rename(old, paths.AppOffFile()))
		}
	}
	for _, p := range paths.LegacyAppFiles() {
		if fileExists(p) {
			errs = append(errs, os.Remove(p))
			refresh = true
		}
	}
	if _, err := LabelProgramFiles(); err != nil {
		errs = append(errs, err)
	}
	if refresh && fileExists(paths.InstalledApp()) {
		errs = append(errs, appInPlace())
	}
	return errors.Join(errs...)
}
