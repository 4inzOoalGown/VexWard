package install

import (
	"bytes"
	_ "embed"
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows/registry"

	"github.com/4inzOoalGown/VexWard/internal/paths"
)

// VexWard's notifications show "VexWard" and its gem as who they're from, not
// "Windows PowerShell" (the toast is shown by a fixed PowerShell script, see
// package notify): Windows takes the name and icon of a notification's app
// ID from HKLM\SOFTWARE\Classes\AppUserModelId\<ID> for a program that isn't
// a packaged app. Machine-wide and admin-only, like the program folder the
// icon is in. Without it (an install from before, not refreshed yet),
// notify falls back to PowerShell's ID, which Windows always shows.

// toastKeyPath is the app ID's key under HKLM.
const toastKeyPath = `SOFTWARE\Classes\AppUserModelId\` + paths.ToastAppID

// ToastIconName is the gem next to vexward.exe, for the notifications.
const ToastIconName = "vexward-icon.png"

//go:embed toast-icon.png
var toastIcon []byte

// registerToast puts the icon in the program folder and names VexWard's
// notification app ID. Safe to repeat.
func (e appEntry) registerToast() error {
	if e.toastKey == "" {
		return nil
	}
	icon := filepath.Join(e.dir, ToastIconName)
	if b, err := os.ReadFile(icon); err != nil || !bytes.Equal(b, toastIcon) {
		if err := os.WriteFile(icon, toastIcon, 0o644); err != nil {
			return err
		}
	}
	k, _, err := registry.CreateKey(e.root, e.toastKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	for name, v := range map[string]string{"DisplayName": "VexWard", "IconUri": icon} {
		if err := k.SetStringValue(name, v); err != nil {
			return err
		}
	}
	return nil
}

func (e appEntry) unregisterToast() error {
	if e.toastKey == "" {
		return nil
	}
	if err := registry.DeleteKey(e.root, e.toastKey); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}
