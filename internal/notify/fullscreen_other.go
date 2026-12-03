//go:build !windows

package notify

// WaitForFullScreen is game mode, which only Windows has for now: it
// returns at once.
func WaitForFullScreen(pids ...int) {}
