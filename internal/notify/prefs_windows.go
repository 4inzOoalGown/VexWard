package notify

import (
	"path/filepath"

	"github.com/4inzOoalGown/VexWard/internal/paths"
)

// prefsPath: the desktop app's settings, in its admin-only folder. The
// service reads them (and hands the language to the popup); the popup,
// running as the person, usually can't.
func prefsPath() string { return filepath.Join(paths.AppDir(), "prefs.json") }
