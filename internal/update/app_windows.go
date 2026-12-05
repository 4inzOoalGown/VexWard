package update

import (
	"github.com/4inzOoalGown/VexWard/internal/install"
	"github.com/4inzOoalGown/VexWard/internal/paths"
)

func installedApp() string            { return paths.InstalledApp() }
func appIsWanted() bool               { return install.AppWanted() }
func installAppFile(src string) error { return install.InstallApp(src) }
