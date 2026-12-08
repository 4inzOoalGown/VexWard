package notify

import (
	"strings"
	"testing"

	"github.com/4inzOoalGown/VexWard/internal/alerts"
)

func TestGenuineProgramInOtherWords(t *testing.T) {
	a := &alerts.Alert{Autopsy: &alerts.Autopsy{Answer: alerts.AnswerUnknown, Sent: alerts.SentUnknown, Vendor: "NVIDIA Corporation",
		Headline: "VexWard can't tell whether it read anything real, but it's NVIDIA Corporation's genuine program", Unsure: []string{"Your Edge: VexWard only started watching it at 20:10:36."}}}
	h := autopsyHeadlinesIn(a, "de")["de"]
	if !strings.Contains(h, "echte Programm von NVIDIA Corporation") || strings.Contains(h, "zur Sicherheit") {
		t.Errorf("de: %q", h)
	}
}
