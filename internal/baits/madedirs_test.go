package baits

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/vulnix0x4/a-better-antivirus/internal/config"
	"github.com/vulnix0x4/a-better-antivirus/internal/paths"
)

// Blend hands the person only folders ABA made: the ones it recorded and
// those on the way from them to files it made, not others found inside.
func TestMadeDirs(t *testing.T) {
	root := filepath.Join(t.TempDir(), "AppData")
	top := filepath.Join(root, "Exodus")
	bs := &config.BaitState{
		CreatedDirs: []string{top},
		Files: []config.BaitFile{
			{Path: filepath.Join(top, "exodus.wallet", "seed.seco"), Created: true},
			{Path: filepath.Join(top, "exodus.wallet", "info.seco"), Created: true},
			{Path: filepath.Join(top, "adopted", "mine.txt"), Created: false},
			{Path: filepath.Join(root, "Other", "x.txt"), Created: true},
		},
	}
	want := []string{top, filepath.Join(top, "exodus.wallet")}
	if got := madeDirs(bs); !reflect.DeepEqual(got, want) {
		t.Errorf("madeDirs = %v, want %v", got, want)
	}
}

// Ageing a folder ABA made leaves alone a folder something else made inside
// it since (another app's, in ~/.config): only ABA's own get new dates.
func TestAgeTreeOnlyMadeDirs(t *testing.T) {
	tmp := t.TempDir()
	fs := newFS(config.UserInfo{Profile: tmp})
	root := filepath.Join(tmp, "config")
	mine := filepath.Join(root, "wallet")
	other := filepath.Join(root, "autostart")
	for _, d := range []string{mine, other} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	bait := filepath.Join(mine, "seed.txt")
	os.WriteFile(bait, []byte("x"), 0o644)
	ageFile(fs, bait)
	os.WriteFile(filepath.Join(other, "app.desktop"), []byte("y"), 0o644)
	then := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := os.Chtimes(other, then, then); err != nil {
		t.Fatal(err)
	}
	ageTree(fs, root, map[string]bool{paths.Key(root): true, paths.Key(mine): true})
	if fi, err := os.Stat(other); err != nil || !fi.ModTime().Equal(then) {
		t.Errorf("another app's folder was re-dated: %v %v", fi.ModTime(), err)
	}
	if fi, err := os.Stat(mine); err != nil || fi.ModTime().After(time.Now().Add(-24*time.Hour)) {
		t.Errorf("VexWard's own folder wasn't aged: %v %v", fi.ModTime(), err)
	}
}
