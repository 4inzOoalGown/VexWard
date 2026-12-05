//go:build !windows

package classify

import (
	"github.com/4inzOoalGown/VexWard/internal/config"
	"github.com/4inzOoalGown/VexWard/internal/procinfo"
	"github.com/4inzOoalGown/VexWard/internal/provenance"
)

// ChangerBait is the bait ID of the Defender watch (Windows only).
const ChangerBait = "defender"

// Changer judges the program behind a change that blinds Defender or a
// browser: only Windows watches for those (see changer_windows.go).
func (c *Classifier) Changer(image string, pid uint32, sig provenance.Result, chain []procinfo.Ancestor, strong bool) (Verdict, procinfo.Ancestor) {
	t := config.TierWarn
	if strong {
		t = config.TierCritical
	}
	return Verdict{Tier: t, Reasons: []string{"done by " + image}}, procinfo.Ancestor{}
}
