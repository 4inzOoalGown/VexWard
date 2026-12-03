package i18n

import (
	"os"
	"strings"
)

// System is the person's preferred languages, most preferred first: the
// environment's (LANGUAGE, then LC_ALL, LC_MESSAGES, LANG), else the
// system's default locale (/etc/locale.conf, /etc/default/locale), for a
// process started without a desktop's environment.
func System() []string {
	var l []string
	if v := os.Getenv("LANGUAGE"); v != "" {
		l = append(l, strings.Split(v, ":")...)
	}
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(k); v != "" && v != "C" && v != "POSIX" {
			l = append(l, v)
		}
	}
	if len(l) > 0 {
		return l
	}
	for _, f := range []string{"/etc/locale.conf", "/etc/default/locale"} {
		if v := localeFile(f); v != "" {
			return []string{v}
		}
	}
	return nil
}

// localeFile is the LANG in a locale file (LANG=de_DE.UTF-8, maybe quoted).
func localeFile(path string) string {
	b, err := os.ReadFile(path)
	if err != nil || len(b) > 64<<10 {
		return ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(line), "LANG="); ok {
			v = strings.Trim(v, `"'`)
			if v != "" && v != "C" && v != "POSIX" {
				return v
			}
		}
	}
	return ""
}
