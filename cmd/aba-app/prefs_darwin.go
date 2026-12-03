package main

import (
	"context"
	"os/exec"
	"strings"
	"time"

	"github.com/vulnix0x4/a-better-antivirus/internal/i18n"
)

const configDir = "Library/Application Support"

// systemLanguages are the person's macOS languages, most preferred first.
func systemLanguages() []string { return i18n.System() }

// systemTheme: macOS says "Dark" when it's dark; nothing when it's light.
func systemTheme() string {
	if strings.TrimSpace(defaultsRead("AppleInterfaceStyle")) == "Dark" {
		return "dark"
	}
	return "light"
}

func defaultsRead(key string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	b, err := exec.CommandContext(ctx, "/usr/bin/defaults", "read", "-g", key).Output()
	if err != nil {
		return ""
	}
	return string(b)
}
