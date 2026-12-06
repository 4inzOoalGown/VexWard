package netshield

import (
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestLevels(t *testing.T) {
	ads, _ := CategoryByID("ads")
	for id, want := range map[string]string{"": "hagezi-multi", "normal": "hagezi-multi", "strong": "hagezi-pro", "strict": "hagezi-pro.plus", "x": "hagezi-multi"} {
		got := ads.SourcesAt(id)
		if len(got) != 2 || got[0].ID != want || got[1].ID != "hagezi-popupads" {
			t.Errorf("%q: %v", id, got)
		}
	}
	if ads.Sources[0].ID != "hagezi-multi" {
		t.Fatal("SourcesAt changed the catalog")
	}
	mal, _ := CategoryByID("malware")
	if len(mal.SourcesAt("strict")) != 2 {
		t.Fatal("only ads has levels")
	}
	if (Choice{Categories: []string{"ads"}}).Key() == (Choice{Categories: []string{"ads"}, Level: "strong"}).Key() {
		t.Fatal("key ignores the level")
	}
}

func TestParseListURL(t *testing.T) {
	good := map[string]string{
		"https://Example.com/list.txt#x":   "https://example.com/list.txt",
		" https://lists.example.org/a?b=1": "https://lists.example.org/a?b=1",
		"https://example.com:8443/l":       "https://example.com:8443/l",
	}
	for in, want := range good {
		if got, err := ParseListURL(in); err != nil || got != want {
			t.Errorf("%q: %q %v", in, got, err)
		}
	}
	for _, in := range []string{"http://example.com/l", "https://u:p@example.com/l", "https://1.2.3.4/l", "https://localhost/l",
		"file:///etc/hosts", "example.com/l", "", "https://" + strings.Repeat("a", 2000) + ".com"} {
		if got, err := ParseListURL(in); err == nil {
			t.Errorf("%q: took it: %q", in, got)
		}
	}
	a, b := CustomSource("https://example.com/a.txt"), CustomSource("https://example.com/b.txt")
	if a.ID == b.ID || !strings.HasPrefix(a.ID, "custom-") || !a.Lenient || a.Name != "example.com › a.txt" {
		t.Fatalf("%+v %+v", a, b)
	}
	srcs := Sources(Choice{Categories: []string{"malware"}, Lists: []string{"https://example.com/a.txt"}})
	if srcs[len(srcs)-1].ID != a.ID {
		t.Fatalf("%v", srcs)
	}
}

func TestLenientList(t *testing.T) {
	body := "||ads.example.com^\n||track.example.net^$third-party\nexample.org##.banner\nbad.example.com\n"
	if _, err := ParseList(strings.NewReader(body), 100); err == nil {
		t.Fatal("strict parse took a mixed list")
	}
	l, err := parseList(strings.NewReader(body), 100, true)
	if err != nil || len(l.Hashes) != 2 {
		t.Fatalf("%v %v", l, err)
	}
	if _, err := parseList(strings.NewReader("<html>\n<body>\nNot Found\n</body>\n"), 100, true); err == nil {
		t.Fatal("took an error page")
	}
}

func TestOwnBlocks(t *testing.T) {
	r := NewResolver(netip.MustParseAddr("127.97.98.97"))
	r.SetOn(true)
	r.SetBlock([]string{"example.com", "ads.example.org"})
	r.SetAllow([]string{"good.example.com", "example.org"})
	cases := map[string]Verdict{
		"example.com":       {Blocked: true, Category: MineCategory, Listed: "example.com"},
		"www.example.com":   {Blocked: true, Category: MineCategory, Listed: "example.com"},
		"good.example.com":  {Why: "allowed", Listed: "good.example.com"},
		"x.ads.example.org": {Blocked: true, Category: MineCategory, Listed: "ads.example.org"},
		"www.example.org":   {Why: "allowed", Listed: "example.org"},
		"other.test":        {},
	}
	for name, want := range cases {
		if got := r.Decide(name); got != want {
			t.Errorf("%s: %+v, want %+v", name, got, want)
		}
	}
	r.SetBlock([]string{"windowsupdate.com"})
	if v := r.Decide("windowsupdate.com"); v.Blocked {
		t.Fatal("blocked a protected name")
	}
}

func TestHistory(t *testing.T) {
	s := NewStats()
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	s.Day = yesterday
	s.Blocked["ads"] = 7
	s.Block("a.example.com", "", "ads")
	v := s.Snapshot()
	if v.Day != today() || v.BlockedTotal != 1 || len(v.Days) != 1 || v.Days[0] != (DayCount{yesterday, 7}) || v.AllTime != 1 {
		t.Fatalf("%+v", v)
	}
	h := v.History(today(), 30)
	if len(h) != 30 || h[29].Blocked != 1 || h[28] != (DayCount{yesterday, 7}) {
		t.Fatalf("%v", h)
	}
	// Saved yesterday, read today: yesterday counts among the days before.
	old := StatsView{Day: yesterday, Blocked: map[string]int{"ads": 3}, BlockedTotal: 3, AllTime: 50, Since: "2026-01-01"}
	if h := old.History(today(), 2); h[0].Blocked != 3 || h[1].Blocked != 0 {
		t.Fatalf("%v", h)
	}
	r := NewStats()
	r.Restore(old)
	if v := r.Snapshot(); v.BlockedTotal != 0 || len(v.Days) != 1 || v.Days[0].Blocked != 3 || v.AllTime != 50 || v.Since != "2026-01-01" {
		t.Fatalf("%+v", v)
	}
	long := []DayCount{{"2000-01-01", 5}, {yesterday, 1}, {yesterday, 2}, {today(), 9}}
	if k := keepDays(long, today()); len(k) != 1 || k[0].Blocked != 3 {
		t.Fatalf("%v", k)
	}
}
