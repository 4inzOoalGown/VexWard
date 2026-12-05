package baits

import "github.com/4inzOoalGown/VexWard/internal/config"

// earlySynced: on a Mac whose Desktop and Documents are in iCloud Drive, the
// early-warning documents there are uploaded too (see syncedIn).
func earlySynced(dir func(u config.UserInfo) string) func(u config.UserInfo) string {
	return syncedIn(dir)
}
