package provenance

import (
	"runtime"
	"testing"
)

func TestSignerIs(t *testing.T) {
	for _, c := range []struct {
		signer, maker string
		want          bool
	}{
		{"Discord Inc.", "Discord", true},
		{"Discord, Inc. (53Q6R32WPB)", "discord", true},
		{"Amazon.com Services LLC", "Amazon", true},
		{"Opera Norway AS", "Opera Norway", true},
		{"Tim Kosse", "Tim Kosse", true},
		{"Telegram FZ-LLC", "", false},
		{"Not Discord Ltd", "Discord", runtime.GOOS == "linux"},
		{"Discordia Games", "Discord", runtime.GOOS == "linux"},
	} {
		if got := SignerIs(c.signer, c.maker); got != c.want {
			t.Errorf("SignerIs(%q, %q) = %v", c.signer, c.maker, got)
		}
	}
	if runtime.GOOS == "linux" && !SignerIs("io.atomicwallet.AtomicWallet", "atomic") {
		t.Error("a flatpak's id")
	}
}
