//go:build !windows

package notify

// flashScreen: only Windows draws the flash for now (see flash_windows.go).
func flashScreen() {}
