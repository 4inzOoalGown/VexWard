package baits

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"image/jpeg"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/4inzOoalGown/VexWard/internal/config"
)

func earlySpecs(t *testing.T) []Spec {
	t.Helper()
	var out []Spec
	for _, s := range Catalog {
		if s.Category == EarlyCategory {
			out = append(out, s)
		}
	}
	if len(out) != 4 {
		t.Fatalf("%d early-warning baits in the catalog, want 4 (Documents, Desktop, Pictures, Downloads)", len(out))
	}
	return out
}

func earlyHome(t *testing.T, variant string) config.UserInfo {
	home := t.TempDir()
	u := config.UserInfo{
		Variant: variant, Profile: home,
		Desktop: j(home, "Desktop"), Documents: j(home, "Documents"), Downloads: j(home, "Downloads"), Pictures: j(home, "Pictures"),
		LocalAppData: j(home, "AppData", "Local"), RoamingAppData: j(home, "AppData", "Roaming"),
	}
	for _, d := range []string{u.Desktop, u.Documents, u.Downloads, u.Pictures, u.LocalAppData, u.RoamingAppData} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return u
}

// ntfsLess orders two names the way NTFS keeps a folder's entries, and so
// the way FindFirstFile lists them: UTF-16 code units, compared after
// upper-casing.
func ntfsLess(a, b string) bool {
	ua, ub := utf16.Encode([]rune(strings.ToUpper(a))), utf16.Encode([]rune(strings.ToUpper(b)))
	for i := 0; i < len(ua) && i < len(ub); i++ {
		if ua[i] != ub[i] {
			return ua[i] < ub[i]
		}
	}
	return len(ua) < len(ub)
}

// The point of these baits: in a Windows folder listing they come before
// anything a person or an app names a file.
func TestEarlyWarningNamesComeFirst(t *testing.T) {
	theirs := []string{
		"0.jpg", "00001.jpg", "1 - Intro.docx", "2024 Taxes.pdf", "#notes.txt", "$RECYCLE.BIN", "&co.pdf", "(1).pdf",
		"+plus.txt", "-draft.docx", ".hidden", "@home.jpg", "A.docx", "aaa.txt", "Desktop.ini", "IMG_0001.jpg",
		"Screenshot 2025-01-01.png", "_archive", "~$Notes.docx", "Zoo.jpg", "Ärger.txt",
	}
	for _, s := range earlySpecs(t) {
		for _, variant := range []string{"", "a1b2c3", "ffeedd", "0badc0de", "77"} {
			u := earlyHome(t, variant)
			for _, f := range s.Files(u) {
				name := filepath.Base(f.Path)
				if !strings.HasPrefix(name, "!") {
					t.Errorf("%s: %q doesn't start with \"!\"", s.ID, name)
				}
				for _, n := range theirs {
					if !ntfsLess(name, n) {
						t.Errorf("%s: %q doesn't come before %q in a Windows folder", s.ID, name, n)
					}
				}
				// Nor after the other baits in the same folder.
				for _, other := range Catalog {
					if other.Category == EarlyCategory || other.Files == nil || other.Inside != nil {
						continue
					}
					for _, of := range other.Files(u) {
						if filepath.Dir(of.Path) == filepath.Dir(f.Path) && !ntfsLess(name, filepath.Base(of.Path)) {
							t.Errorf("%s: %q comes after %s's %q", s.ID, name, other.ID, filepath.Base(of.Path))
						}
					}
				}
			}
		}
	}
}

func TestEarlyWarningIsOptInAndWatched(t *testing.T) {
	u := earlyHome(t, "a1b2c3")
	want := map[string]string{"early-documents": u.Documents, "early-desktop": u.Desktop, "early-pictures": u.Pictures, "early-downloads": u.Downloads}
	for _, s := range earlySpecs(t) {
		if s.Default {
			t.Errorf("%s is planted unless asked: it's the first thing a person sees in that folder, so it's their choice", s.ID)
		}
		if s.Kind != KindFile || s.Caveat == "" || s.Root != nil || s.Inside != nil {
			t.Errorf("%s: kind %q, caveat %q: want a file bait with a caveat", s.ID, s.Kind, s.Caveat)
		}
		files := s.Files(u)
		if len(files) == 0 {
			t.Fatalf("%s has no files", s.ID)
		}
		for _, f := range files {
			if filepath.Dir(f.Path) != want[s.ID] {
				t.Errorf("%s: %s isn't directly in %s", s.ID, f.Path, want[s.ID])
			}
			if !f.Audit || f.Text || f.Gen == nil || f.Alt == nil {
				t.Errorf("%s: %s: audit %v, text %v, alt %v", s.ID, f.Path, f.Audit, f.Text, f.Alt)
			}
		}
	}
}

// Without per-install names, a program could skip "!Notes.docx" by name.
func TestEarlyWarningNamesDifferPerInstall(t *testing.T) {
	names := map[string]bool{}
	for _, v := range []string{"a1", "b2", "c3", "d4", "e5", "f6", "07", "18"} {
		u := earlyHome(t, v)
		for _, s := range earlySpecs(t) {
			for _, f := range s.Files(u) {
				names[s.ID+"/"+filepath.Base(f.Path)] = true
			}
		}
	}
	if len(names) < 4*3 {
		t.Errorf("eight installs share their names: %v", names)
	}
}

// A configuration from before VexWard knew where Pictures is: the bait waits,
// and is never planted somewhere else instead.
func TestEarlyWarningWaitsForItsFolder(t *testing.T) {
	u := earlyHome(t, "a1b2c3")
	u.Pictures = ""
	s, _ := ByID("early-pictures")
	if f := s.Files(u); len(f) != 0 {
		t.Fatalf("files without a Pictures folder: %v", f)
	}
	for _, a := range Plan(u, nil) {
		switch a.Spec.ID {
		case "early-pictures":
			if a.Available || !strings.Contains(a.Reason, "doesn't know where") {
				t.Errorf("early-pictures without a known folder: available %v (%s)", a.Available, a.Reason)
			}
		case "early-documents", "early-desktop", "early-downloads":
			if !a.Available {
				t.Errorf("%s doesn't fit: %s", a.Spec.ID, a.Reason)
			}
		}
	}
	// A folder that's known but not there isn't made for it.
	u = earlyHome(t, "a1b2c3")
	os.Remove(u.Pictures)
	for _, a := range Plan(u, nil) {
		if a.Spec.ID == "early-pictures" && a.Available {
			t.Error("early-pictures fits a Pictures folder that isn't there")
		}
	}
}

// A file of yours already called "!Notes.docx" is never taken over.
func TestEarlyWarningKeepsOffYourFiles(t *testing.T) {
	u := earlyHome(t, "a1b2c3")
	s, _ := ByID("early-desktop")
	mine := s.Files(u)[0].Path
	if err := os.WriteFile(mine, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if in := Settle(s, &u, nil); len(in) != 0 {
		t.Fatalf("nothing else to pick: %v", in)
	}
	if got := s.Files(u)[0].Path; got == mine || !strings.HasPrefix(filepath.Base(got), "!") {
		t.Fatalf("picked %q (yours is %q)", got, mine)
	}
	if b, _ := os.ReadFile(mine); string(b) != "mine" {
		t.Fatal("your file was changed")
	}
}

func wellFormed(t *testing.T, what string, b []byte) {
	t.Helper()
	d := xml.NewDecoder(bytes.NewReader(b))
	for {
		_, err := d.Token()
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			t.Fatalf("%s isn't well-formed XML: %v", what, err)
		}
	}
}

func openXML(t *testing.T, b []byte, want ...string) map[string][]byte {
	t.Helper()
	r, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatalf("not a zip: %v", err)
	}
	parts := map[string][]byte{}
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		parts[f.Name], _ = io.ReadAll(rc)
		rc.Close()
		wellFormed(t, f.Name, parts[f.Name])
		if f.Modified.IsZero() || f.Modified.Year() < 2000 {
			t.Errorf("%s isn't dated like a saved file: %v", f.Name, f.Modified)
		}
	}
	if r.File[0].Name != "[Content_Types].xml" {
		t.Errorf("first part is %s: Office expects [Content_Types].xml", r.File[0].Name)
	}
	for _, w := range append(want, "[Content_Types].xml", "_rels/.rels", "docProps/core.xml") {
		if _, ok := parts[w]; !ok {
			t.Errorf("no %s", w)
		}
	}
	return parts
}

// They're what their names say: ransomware that checks a file before it
// encrypts it finds a document, a workbook, a PDF and a photo.
func TestEarlyWarningContentIsReal(t *testing.T) {
	g := NewGen()
	g.Last = `O'Brien & <Sons>` // escaped wherever it goes

	doc := openXML(t, genDocx(g), "word/document.xml")
	if !bytes.Contains(doc["word/document.xml"], []byte("<w:t")) || !bytes.Contains(doc["docProps/core.xml"], []byte("O&#39;Brien &amp; &lt;Sons&gt;")) &&
		!bytes.Contains(doc["docProps/core.xml"], []byte("O'Brien &amp; &lt;Sons&gt;")) {
		t.Errorf("document: %s / %s", doc["word/document.xml"], doc["docProps/core.xml"])
	}

	xl := openXML(t, genXlsx(g), "xl/workbook.xml", "xl/_rels/workbook.xml.rels", "xl/worksheets/sheet1.xml")
	if n := bytes.Count(xl["xl/worksheets/sheet1.xml"], []byte("<row ")); n != 13 {
		t.Errorf("the budget has %d rows, want a heading and 12 months", n)
	}

	pdf := genPDF(g)
	if !bytes.HasPrefix(pdf, []byte("%PDF-1.")) || !bytes.HasSuffix(pdf, []byte("%%EOF\n")) {
		t.Fatalf("not a PDF: %q…", pdf[:20])
	}
	// Every object is where the cross-reference table says it is.
	m := regexp.MustCompile(`startxref\n(\d+)\n`).FindSubmatch(pdf)
	if m == nil {
		t.Fatal("no startxref")
	}
	at, _ := strconv.Atoi(string(m[1]))
	if !bytes.HasPrefix(pdf[at:], []byte("xref\n")) {
		t.Fatalf("startxref %d doesn't point at the xref table", at)
	}
	entries := regexp.MustCompile(`(\d{10}) 00000 n `).FindAllSubmatch(pdf[at:], -1)
	if len(entries) != 6 {
		t.Fatalf("%d objects in the xref, want 6", len(entries))
	}
	for i, e := range entries {
		off, _ := strconv.Atoi(string(e[1]))
		if want := strconv.Itoa(i+1) + " 0 obj\n"; !bytes.HasPrefix(pdf[off:], []byte(want)) {
			t.Errorf("object %d isn't at %d", i+1, off)
		}
	}
	if l := regexp.MustCompile(`/Length (\d+) >>\nstream\n`).FindSubmatchIndex(pdf); l == nil {
		t.Error("no content stream")
	} else {
		n, _ := strconv.Atoi(string(pdf[l[2]:l[3]]))
		if !bytes.HasPrefix(pdf[l[1]+n:], []byte("endstream")) {
			t.Error("the content stream's /Length is wrong")
		}
	}
	if !bytes.Contains(pdf, []byte(`O'Brien & <Sons>`)) || bytes.Contains(pdf, []byte("((")) {
		t.Error("the PDF doesn't name its persona")
	}

	jpg := genJPEG(g)
	img, err := jpeg.Decode(bytes.NewReader(jpg))
	if err != nil {
		t.Fatalf("not a JPEG: %v", err)
	}
	if b := img.Bounds(); b.Dx() != 1024 || b.Dy() != 768 {
		t.Errorf("photo is %v", b)
	}
	if len(jpg) < 20<<10 {
		t.Errorf("a %d-byte photo looks like a placeholder", len(jpg))
	}
	// Two photos aren't the same photo.
	if bytes.Equal(jpg, genJPEG(g)) {
		t.Error("every install's photo is the same file")
	}
}

// Planted for real: the files are there, whole, and come back out.
func TestEarlyWarningPlantsAndRemoves(t *testing.T) {
	if testing.Short() {
		t.Skip("plants files")
	}
	u := earlyHome(t, "a1b2c3")
	if os.Geteuid() == 0 {
		// As root, VexWard only plants with the folder's owner's rights (see
		// asPerson): the home has to be someone's. As TestPlantingAsTheOwner.
		name := os.Getenv("VEXWARD_TEST_USER")
		if os.Getenv("VEXWARD_INTEGRATION") != "1" || name == "" {
			t.Skip("as root: set VEXWARD_INTEGRATION=1 and VEXWARD_TEST_USER to run")
		}
		usr, err := user.Lookup(name)
		if err != nil {
			t.Fatal(err)
		}
		uid, _ := strconv.Atoi(usr.Uid)
		gid, _ := strconv.Atoi(usr.Gid)
		// (t.TempDir's folders are private to root: the person has to get in.)
		for d := filepath.Dir(u.Profile); d != os.TempDir() && d != filepath.Dir(d); d = filepath.Dir(d) {
			os.Chmod(d, 0o755)
		}
		filepath.Walk(u.Profile, func(p string, _ os.FileInfo, _ error) error { return os.Chown(p, uid, gid) })
		u.SID = usr.Uid
	}
	g := NewGen()
	for _, s := range earlySpecs(t) {
		bs, err := Create(s, u, g)
		if err != nil {
			if errors.Is(err, os.ErrPermission) || strings.Contains(err.Error(), "tripwire") || strings.Contains(err.Error(), "fanotify") {
				t.Skipf("can't plant here: %v", err)
			}
			t.Fatalf("%s: %v", s.ID, err)
		}
		if len(bs.Files) != len(s.Files(u)) {
			t.Fatalf("%s: %d files planted, want %d", s.ID, len(bs.Files), len(s.Files(u)))
		}
		for _, f := range bs.Files {
			b, err := os.ReadFile(f.Path)
			if err != nil || len(b) < 500 {
				t.Errorf("%s: %s: %d bytes, %v", s.ID, f.Path, len(b), err)
			}
		}
		if err := Remove(bs, u); err != nil {
			t.Fatalf("%s: remove: %v", s.ID, err)
		}
		for _, f := range bs.Files {
			if _, err := os.Lstat(f.Path); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("%s: %s is still there after removing the bait", s.ID, f.Path)
			}
		}
	}
	// The folders themselves are the person's: they stay.
	for _, d := range []string{u.Desktop, u.Documents, u.Downloads, u.Pictures} {
		if _, err := os.Stat(d); err != nil {
			t.Errorf("%s went with the baits: %v", d, err)
		}
	}
}
