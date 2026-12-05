//go:build linux || darwin

package install

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVexwardLink(t *testing.T) {
	d := t.TempDir()
	link := filepath.Join(d, "bin", "vexward")
	prog := filepath.Join(d, "lib", "vexward")
	if err := linkAlias(link, prog); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.Readlink(link); got != prog {
		t.Fatalf("link goes to %q", got)
	}
	if err := linkAlias(link, prog); err != nil {
		t.Fatalf("second time: %v", err)
	}
	moved := filepath.Join(d, "lib2", "vexward")
	if err := linkAlias(link, moved); err != nil {
		t.Fatalf("an older link of ours: %v", err)
	}
	if got, _ := os.Readlink(link); got != moved {
		t.Fatalf("link not moved: %q", got)
	}
	unlinkAlias(link, prog)
	if _, err := os.Lstat(link); err != nil {
		t.Fatal("removed a link that goes elsewhere")
	}
	unlinkAlias(link, moved)
	if _, err := os.Lstat(link); err == nil {
		t.Fatal("link still there")
	}

	os.WriteFile(link, []byte("someone else's"), 0o755)
	if err := linkAlias(link, prog); err == nil {
		t.Fatal("wrote over a file that isn't ours")
	}
	os.Remove(link)
	os.Symlink("/usr/bin/other", link)
	if err := linkAlias(link, prog); err == nil {
		t.Fatal("wrote over someone else's link")
	}
	unlinkAlias(link, prog)
	if _, err := os.Lstat(link); err != nil {
		t.Fatal("removed someone else's link")
	}
}
