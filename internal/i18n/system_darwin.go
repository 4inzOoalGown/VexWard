package i18n

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

// System is the person's preferred languages, most preferred first, as
// macOS lists them (AppleLanguages: "de-DE", "en"). Call it from a process
// running as them.
func System() []string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	b, err := exec.CommandContext(ctx, "/usr/bin/defaults", "read", "-g", "AppleLanguages").Output()
	if err != nil {
		return nil
	}
	var l []string
	for _, f := range strings.FieldsFunc(string(b), func(r rune) bool { return strings.ContainsRune("(),\"\n\t ", r) }) {
		if f != "" {
			l = append(l, f)
		}
	}
	return l
}
