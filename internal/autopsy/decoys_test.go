package autopsy

import (
	"path/filepath"
	"testing"

	"github.com/vulnix0x4/a-better-antivirus/internal/baits"
	"github.com/vulnix0x4/a-better-antivirus/internal/recorder"
)

// A decoy the recorder took for a real store isn't a reason to be unsure;
// a real store next to the same baits still is.
func TestDropDecoys(t *testing.T) {
	var decoy baits.Spec
	for _, s := range baits.Catalog {
		if s.Root != nil && s.Inside == nil && s.Kind != baits.KindFile {
			decoy = s
			break
		}
	}
	if decoy.ID == "" {
		t.Skip("no decoy app in this system's catalog")
	}
	root := filepath.Join(t.TempDir(), "decoy")
	c := Case{
		Stores:    []baits.Store{{ID: decoy.ID, Root: root}, {ID: "real", Root: filepath.Join(root, "..", "real")}},
		BaitFiles: map[string]string{filepath.Join(root, "x", "file"): decoy.Name, filepath.Join(root, "..", "real", "list.txt"): "Some other bait"},
	}
	got := dropDecoys([]recorder.Coverage{{Store: decoy.ID, Why: "it's no longer one of your stores"}, {Store: "real", Why: "not watched"}}, c)
	if len(got) != 1 || got[0].Store != "real" {
		t.Fatalf("got %+v, want only the real store", got)
	}
	// The decoy's files elsewhere (not planted here): the store is real.
	c.BaitFiles = map[string]string{filepath.Join(t.TempDir(), "file"): decoy.Name}
	if got := dropDecoys([]recorder.Coverage{{Store: decoy.ID}}, c); len(got) != 1 {
		t.Fatalf("a real store was dropped: %+v", got)
	}
}
