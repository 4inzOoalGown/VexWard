//go:build preview

package engine

import (
	"github.com/4inzOoalGown/VexWard/internal/classify"
	"github.com/4inzOoalGown/VexWard/internal/detect"
)

// MineVerdictForPreview is a miner's verdict, for the screen previews.
func MineVerdictForPreview(m *detect.Mine, image string) classify.Verdict {
	return mineVerdict(m, image, true)
}
