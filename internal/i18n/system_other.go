//go:build !windows && !linux && !darwin

package i18n

// System: no way to ask here.
func System() []string { return nil }
