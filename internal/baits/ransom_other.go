//go:build !darwin

package baits

import "github.com/vulnix0x4/a-better-antivirus/internal/config"

// earlySynced: only macOS asks before planting in a folder that syncs (the
// other file baits on Windows and Linux don't either).
func earlySynced(func(u config.UserInfo) string) func(u config.UserInfo) string { return nil }
