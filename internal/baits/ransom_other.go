//go:build !darwin

package baits

import "github.com/4inzOoalGown/VexWard/internal/config"

// earlySynced: only macOS asks before planting in a folder that syncs (the
// other file baits on Windows and Linux don't either).
func earlySynced(func(u config.UserInfo) string) func(u config.UserInfo) string { return nil }
