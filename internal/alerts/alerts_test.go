package alerts

import (
	"strings"
	"testing"
	"time"
)

// An ID reaches a file name: nothing that leaves the alerts folder.
func TestValidID(t *testing.T) {
	for _, id := range []string{"20260101-000000-abcd", NewID(time.Now()), "x"} {
		if !ValidID(id) {
			t.Errorf("%q refused", id)
		}
	}
	for _, id := range []string{"", "../x", `..\..\x`, "a/b", "a.json", "C:x", strings.Repeat("a", 65)} {
		if ValidID(id) {
			t.Errorf("%q taken", id)
		}
		if _, err := Load(id); err == nil {
			t.Errorf("Load(%q) worked", id)
		}
	}
}
