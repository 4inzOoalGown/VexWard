package i18n

import (
	"os"
	"path/filepath"
	"testing"
)

// A process started without a desktop's environment (the popup, started by
// the service) still finds the system's language in its locale file.
func TestLocaleFile(t *testing.T) {
	dir := t.TempDir()
	for body, want := range map[string]string{
		"LANG=de_DE.UTF-8\n":                "de_DE.UTF-8",
		"# comment\nLANG=\"fr_FR.UTF-8\"\n": "fr_FR.UTF-8",
		"LC_TIME=de_DE.UTF-8\nLANG=C\n":     "",
		"LANGUAGE=es\n":                     "",
	} {
		p := filepath.Join(dir, "locale.conf")
		os.WriteFile(p, []byte(body), 0o644)
		if got := localeFile(p); got != want {
			t.Errorf("%q: got %q, want %q", body, got, want)
		}
	}
	if Match([]string{localeFile(filepath.Join(dir, "nothing"))}) != "en" {
		t.Error("no file: English")
	}
}
