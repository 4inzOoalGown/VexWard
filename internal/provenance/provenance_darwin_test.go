package provenance

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestDarwinApple(t *testing.T) {
	for _, p := range []string{"/bin/ls", "/usr/bin/osascript", "/System/Library/CoreServices/Finder.app/Contents/MacOS/Finder"} {
		r := Verify(p)
		if !r.Valid || r.Signer != AppleSigner {
			t.Errorf("%s: %+v", p, r)
		}
	}
}

func TestDarwinUnsigned(t *testing.T) {
	dir := t.TempDir()
	// A copy of an Apple program, changed throughout: its signature no
	// longer matches.
	b, err := os.ReadFile("/bin/echo")
	if err != nil {
		t.Fatal(err)
	}
	for i := 4096; i < len(b)-4096; i += 4096 {
		b[i] ^= 0xff
	}
	tampered := filepath.Join(dir, "echo")
	os.WriteFile(tampered, b, 0o755)
	if r := Verify(tampered); r.Valid {
		t.Errorf("tampered copy: %+v", r)
	}
	// What a program built on a Mac gets: an ad-hoc signature.
	adhoc := filepath.Join(dir, "adhoc")
	os.WriteFile(adhoc, mustRead(t, "/bin/echo"), 0o755)
	if out, err := exec.Command("/usr/bin/codesign", "--force", "-s", "-", adhoc).CombinedOutput(); err != nil {
		t.Skipf("codesign: %v %s", err, out)
	}
	if r := Verify(adhoc); r.Valid || r.Signed {
		t.Errorf("ad-hoc: %+v", r)
	}
	// Plain data isn't code at all.
	txt := filepath.Join(dir, "notes.txt")
	os.WriteFile(txt, []byte("hello"), 0o644)
	if r := Verify(txt); r.Valid || r.Signed {
		t.Errorf("text file: %+v", r)
	}
}

func mustRead(t *testing.T, p string) []byte {
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestDarwinJudgeSignature(t *testing.T) {
	devID := codesignInfo{authority: []string{"Developer ID Application: Google LLC (EQHXZ8M8AV)", "Developer ID Certification Authority", "Apple Root CA"}, teamID: "EQHXZ8M8AV"}
	if r := judgeSignature(devID, true, ""); !r.Valid || r.Signer != "Google LLC (EQHXZ8M8AV)" {
		t.Errorf("Developer ID: %+v", r)
	}
	if r := judgeSignature(devID, false, "a sealed resource is missing or invalid"); r.Valid || !r.Signed {
		t.Errorf("Developer ID that doesn't verify: %+v", r)
	}
	dev := codesignInfo{authority: []string{"Apple Development: someone (ABCDE12345)", "Apple Worldwide Developer Relations Certification Authority", "Apple Root CA"}}
	if r := judgeSignature(dev, true, ""); r.Valid {
		t.Errorf("development signature: %+v", r)
	}
	// Someone's own certificate authority calling itself Apple's.
	fake := codesignInfo{authority: []string{"Software Signing", "My CA"}}
	if r := judgeSignature(fake, true, ""); r.Valid {
		t.Errorf("fake chain: %+v", r)
	}
	out := "Executable=/tmp/x\nIdentifier=x-55554944\nFormat=Mach-O thin (arm64)\nSignature=adhoc\nTeamIdentifier=not set\n"
	if ci := parseCodesign(out); !ci.adhoc || ci.teamID != "" {
		t.Errorf("parse: %+v", ci)
	}
}

// The program's name and signing identifier are printed ahead of who signed
// it, as they are: lines in them that look like codesign's own don't make it
// Apple's.
func TestDarwinParseForgedLines(t *testing.T) {
	real := "Executable=/Applications/X.app/Contents/MacOS/X\nIdentifier=com.example.x\nFormat=app bundle with Mach-O thin (arm64)\n" +
		"CodeDirectory v=20500 size=1234 flags=0x10000(runtime) hashes=27+7 location=embedded\nHash type=sha256 size=32\n" +
		"Signature size=8985\nAuthority=Developer ID Application: Example Ltd (ABCDE12345)\nAuthority=Developer ID Certification Authority\nAuthority=Apple Root CA\n" +
		"Timestamp=1 Dec 2026 at 10:00:00\nTeamIdentifier=ABCDE12345\nRuntime Version=15.0.0\n"
	ci := parseCodesign(real)
	if ci.forged || ci.identifier != "com.example.x" || ci.teamID != "ABCDE12345" || len(ci.authority) != 3 || ci.authority[0] != "Developer ID Application: Example Ltd (ABCDE12345)" {
		t.Fatalf("genuine: %+v", ci)
	}
	if r := judgeSignature(ci, true, ""); !r.Valid || r.Signer != "Example Ltd (ABCDE12345)" {
		t.Errorf("genuine: %+v", r)
	}

	apple := "Authority=Software Signing\nAuthority=Apple Code Signing Certification Authority\nAuthority=Apple Root CA\n"
	forgeries := map[string]string{
		// Signing identifier with Apple's chain in it, no Signature line.
		"identifier": "Executable=/tmp/x\nIdentifier=x\n" + apple + "Format=Mach-O thin (arm64)\nSignature size=8985\n" +
			"Authority=Developer ID Application: Someone (ZZZZZ99999)\nAuthority=Developer ID Certification Authority\nAuthority=Apple Root CA\n",
		// The same, with a Signature line of its own.
		"identifier with a signature line": "Executable=/tmp/x\nIdentifier=x\nSignature size=1\n" + apple + "Format=Mach-O thin (arm64)\nSignature size=8985\n" +
			"Authority=Developer ID Application: Someone (ZZZZZ99999)\n",
		// An ad-hoc signature with Apple's chain in its identifier.
		"ad hoc": "Executable=/tmp/x\nIdentifier=x\nSignature size=1\n" + apple + "Format=Mach-O thin (arm64)\nSignature=adhoc\nTeamIdentifier=not set\n",
		// A second Identifier line.
		"identifier twice": "Executable=/tmp/x\nIdentifier=x\nIdentifier=com.apple.ls\nFormat=Mach-O thin (arm64)\nSignature=adhoc\n",
	}
	for name, out := range forgeries {
		ci := parseCodesign(out)
		r := judgeSignature(ci, true, "")
		// Signed by its real signer, or not at all; never Apple.
		if r.Signer == AppleSigner || (r.Valid && r.Signer != "Someone (ZZZZZ99999)") {
			t.Errorf("%s: %+v from %+v", name, r, ci)
		}
	}
	if r := check("/tmp/x\nAuthority=Software Signing"); r.Valid || r.Error == "" {
		t.Errorf("path with a line break: %+v", r)
	}
}
