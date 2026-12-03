package i18n

import "golang.org/x/sys/windows"

// System is the signed-in person's preferred languages, most preferred
// first, as Windows lists them ("de-DE", "en-US"). It's the person's own
// setting: call it from a process running as them.
func System() []string {
	l, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	if err != nil {
		return nil
	}
	return l
}
