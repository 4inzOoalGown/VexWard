//go:build linux || darwin

package install

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/4inzOoalGown/VexWard/internal/paths"
)

// aba, the second name people can type, is a link next to vexward's.
const aliasLink = "/usr/local/bin/" + paths.AliasName

// AddToPath makes `vexward` and `aba` in dir something people can type in a terminal.
func AddToPath(dir string) error { return errors.Join(addCommandLink(dir), AddAlias(dir)) }

// RemoveFromPath undoes AddToPath.
func RemoveFromPath(dir string) error { return errors.Join(removeCommandLink(dir), removeAlias(dir)) }

// AddAlias links /usr/local/bin/aba to the program in dir. A link of
// VexWard's to an older place or name is replaced; anything else is left alone.
func AddAlias(dir string) error {
	return linkAlias(aliasLink, filepath.Join(dir, paths.CLIExe))
}

func linkAlias(link, target string) error {
	if t, err := os.Readlink(link); err == nil {
		if t == target {
			return nil
		}
		if filepath.Base(t) != filepath.Base(target) && filepath.Dir(t) != filepath.Dir(target) {
			return fmt.Errorf("%s already exists and isn't VexWard's: run %s directly, or remove it", link, target)
		}
		os.Remove(link)
	} else if _, err := os.Lstat(link); err == nil {
		return fmt.Errorf("%s already exists and isn't VexWard's: run %s directly, or remove it", link, target)
	}
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		return err
	}
	return os.Symlink(target, link)
}

func removeAlias(dir string) error {
	return unlinkAlias(aliasLink, filepath.Join(dir, paths.CLIExe))
}

func unlinkAlias(link, target string) error {
	if t, err := os.Readlink(link); err != nil || (t != target && filepath.Dir(t) != filepath.Dir(target)) {
		return nil
	}
	return os.Remove(link)
}
