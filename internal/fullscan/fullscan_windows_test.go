package fullscan

import "testing"

func TestThreatsIn(t *testing.T) {
	for _, c := range []struct {
		name, out string
		n, items  int
	}{
		{"clean", "Scan starting...\nScan finished.\nScanning C:\\x\\bash.exe found no threats.\n", 0, 0},
		{"failed", "Scan starting...\nCmdTool: Failed with hr = 0x80508023. Check C:\\x\\MpCmdRun.log for more information\n", 0, 0},
		{"nothing said", "", 0, 0},
		{"a count only", "Scanning C:\\x found 2 threats.\n", 2, 0},
		{"listed", "Scanning C:\\x found 1 threats.\n\nThreat                  : Virus:DOS/EICAR_Test_File\n", 1, 1},
		{"listed, no count", "Threat                  : Virus:DOS/EICAR_Test_File\n", 1, 1},
	} {
		if n, items := threatsIn(c.out); n != c.n || len(items) != c.items {
			t.Errorf("%s: %d %q, want %d and %d listed", c.name, n, items, c.n, c.items)
		}
	}
}
