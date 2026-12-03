package provenance

import (
	"runtime"
	"strings"
)

// SignerIs reports whether signer (a Result's) is maker's: on Windows and
// macOS, maker is the signer's name or its first words ("Discord" for
// "Discord Inc.", "Discord, Inc. (53Q6R32WPB)", "Amazon" for "Amazon.com
// Services LLC"), never a name that merely has it inside ("Not Discord Ltd"
// is anyone's certificate). On Linux the signer is the package or sandbox
// that owns a root-only file ("telegram-desktop", "io.atomicwallet.
// AtomicWallet"), which only root can install, so it's enough that maker is
// in it.
func SignerIs(signer, maker string) bool {
	signer, maker = strings.ToLower(strings.TrimSpace(signer)), strings.ToLower(strings.TrimSpace(maker))
	if maker == "" {
		return false
	}
	if runtime.GOOS == "linux" {
		return strings.Contains(signer, maker)
	}
	if !strings.HasPrefix(signer, maker) {
		return false
	}
	if len(signer) == len(maker) {
		return true
	}
	return strings.ContainsRune(" ,.(", rune(signer[len(maker)]))
}
