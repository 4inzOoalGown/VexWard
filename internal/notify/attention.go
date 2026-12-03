package notify

import (
	"github.com/vulnix0x4/a-better-antivirus/internal/alerts"
	"github.com/vulnix0x4/a-better-antivirus/internal/config"
)

// How a catch gets the person's attention on this computer: the sound of
// its notification and, where the system can, the screen flashing. The
// service reads them from the config (admin-only) and hands them over in
// the Envelope; UseAttention sets them for this process.
var (
	alertSound = ""    // one of config.Sounds; "": as before there was a choice
	alertFlash = false // flash the screen at a catch
)

// UseAttention sets this process's sound and flash (Envelope.Sound and
// Flash). A sound ABA doesn't know is the alarm.
func UseAttention(sound string, flash bool) {
	alertSound = (&config.Config{AlertSound: sound}).Sound()
	alertFlash = flash
}

// Attention flashes the screen for a catch, if that's switched on and the
// alert is one the person is told about (not one only noted). It returns at
// once; done is closed when the flash is over.
func Attention(a *alerts.Alert) (done <-chan struct{}) {
	c := make(chan struct{})
	if !alertFlash || a == nil || (a.Tier == config.TierInfo && !a.Test) {
		close(c)
		return c
	}
	go func() {
		defer close(c)
		flashScreen()
	}()
	return c
}
