//go:build linux || darwin

package notify

import (
	"os/user"
	"path/filepath"
	"runtime"
)

// prefsPath: the desktop app's settings, in the person's own settings
// folder (the app runs as them there; see cmd/vexward-app's prefsFile). Found
// from the user database, not the environment. The service, running as
// root, has none: the popup, running as the person, reads them itself.
func prefsPath() string {
	u, err := user.Current()
	if err != nil || u.HomeDir == "" || u.HomeDir == "/" || u.Uid == "0" {
		return ""
	}
	dir := ".config"
	if runtime.GOOS == "darwin" {
		dir = "Library/Application Support"
	}
	return filepath.Join(u.HomeDir, dir, "ABA", "app-prefs.json")
}
