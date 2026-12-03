package main

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/vulnix0x4/a-better-antivirus/internal/i18n"
)

const configDir = ".config"

// systemLanguages: the locale settings, as programs read them (LANGUAGE is
// a list).
func systemLanguages() []string { return i18n.System() }

// systemTheme: GNOME's (and most desktops') colour scheme, when it says.
func systemTheme() string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if b, err := exec.CommandContext(ctx, "gsettings", "get", "org.gnome.desktop.interface", "color-scheme").Output(); err == nil {
		if strings.Contains(string(b), "dark") {
			return "dark"
		}
		if strings.Contains(string(b), "light") || strings.Contains(string(b), "default") {
			return "light"
		}
	}
	if strings.Contains(strings.ToLower(os.Getenv("GTK_THEME")), "dark") {
		return "dark"
	}
	return "dark"
}
