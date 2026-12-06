package appapi

import (
	"encoding/json"
	"os"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/4inzOoalGown/VexWard/internal/netshield"
	"github.com/4inzOoalGown/VexWard/internal/whatsnew"
)

// NetShield on the Settings screen (`Settings().netshield`).
type NetShieldView struct {
	Supported bool   `json:"supported"`
	Why       string `json:"why,omitempty"` // why it isn't (when not supported)
	On        bool   `json:"on"`
	// Filtering: the system's lookups go through it now. Problem says why
	// not (lists still downloading, a VPN in charge of DNS...).
	Filtering   bool       `json:"filtering"`
	Problem     string     `json:"problem,omitempty"`
	PausedUntil *time.Time `json:"pausedUntil,omitempty"`
	// Names is how many names the lists that are on block (each once).
	Names    int             `json:"names"`
	Lists    []NetShieldList `json:"lists"`
	Allow    []string        `json:"allow"`
	Today    NetShieldToday  `json:"today"`
	Recent   []NetShieldHit  `json:"recent"` // newest first, at most 50
	Source   string          `json:"source"` // who makes the lists, and their license
	MaxAllow int             `json:"maxAllow"`
	// Werbeblock-Stufe
	Level  string           `json:"level"`
	Levels []NetShieldLevel `json:"levels"`
	// Selbst gesperrt
	Block    []string `json:"block"`
	MaxBlock int      `json:"maxBlock"`
	// Eigene Listen
	Custom    []NetShieldCustom `json:"custom"`
	MaxCustom int               `json:"maxCustom"`
	History   NetShieldHistory  `json:"history"`
}

// Stufe
type NetShieldLevel struct {
	ID    string `json:"id"` // for Act netshield-level
	Label string `json:"label"`
	Says  string `json:"says"`
	Names int    `json:"names"` // in the copy on this PC (0: not downloaded)
}

// Eigene Liste
type NetShieldCustom struct {
	Address string     `json:"address"` // for Act netshield-uncustom
	Name    string     `json:"name"`    // host › file
	Names   int        `json:"names"`   // in the copy on this PC (0: not downloaded yet)
	Updated *time.Time `json:"updated,omitempty"`
	Problem string     `json:"problem,omitempty"` // why the last download wasn't taken
}

// Verlauf, 30 Tage
type NetShieldHistory struct {
	Days    []NetShieldDay `json:"days"`
	Week    int            `json:"week"`  // the last 7 days, today included
	Month   int            `json:"month"` // the last 30
	AllTime int            `json:"allTime"`
	Since   string         `json:"since,omitempty"` // 2006-01-02
}

// Ein Tag
type NetShieldDay struct {
	Day     string `json:"day"` // 2006-01-02
	Blocked int    `json:"blocked"`
}

// NetShieldList is one switch (a category of block lists).
type NetShieldList struct {
	ID           string     `json:"id"` // for Act netshield-list
	Label        string     `json:"label"`
	Says         string     `json:"says"`
	Caveat       string     `json:"caveat,omitempty"`
	Warn         string     `json:"warn,omitempty"` // a few words for next to its switch (the welcome tour)
	On           bool       `json:"on"`
	Recommended  bool       `json:"recommended"`
	Names        int        `json:"names"`             // in the copies on this PC (0: not downloaded)
	Updated      *time.Time `json:"updated,omitempty"` // the oldest of its copies
	Problem      string     `json:"problem,omitempty"` // why the last download wasn't taken
	BlockedToday int        `json:"blockedToday"`
}

// NetShieldToday is today's counts.
type NetShieldToday struct {
	Blocked int `json:"blocked"`
	// Answered: lookups passed on to the PC's DNS servers and answered;
	// AvgMs: how long those took on average.
	Answered int     `json:"answered"`
	AvgMs    float64 `json:"avgMs"`
	// Eigene Listen, selbst gesperrt
	Custom int `json:"custom"`
	Mine   int `json:"mine"`
}

// NetShieldHit is one recent block. Name comes from a lookup some program
// made: plain text only.
type NetShieldHit struct {
	Time     time.Time `json:"time"`
	Name     string    `json:"name"`
	Listed   string    `json:"listed,omitempty"` // the listed name it's under
	Category string    `json:"category"`
	Count    int       `json:"count"`
}

// NetShieldSummary is NetShield on Home (`Snapshot().traps.netshield`).
type NetShieldSummary struct {
	Supported    bool            `json:"supported"`
	On           bool            `json:"on"`
	Filtering    bool            `json:"filtering"`
	Paused       bool            `json:"paused"`
	BlockedToday int             `json:"blockedToday"`
	ByCategory   []CategoryCount `json:"byCategory"` // most first
	Lists        int             `json:"lists"`      // how many are on
}

// CategoryCount is one category's blocks today.
type CategoryCount struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

// ShieldData is what NetShield's models are built from.
type ShieldData struct {
	Supported bool
	Why       string
	Stats     netshield.StatsView
	Index     netshield.Index
	Engaged   bool
}

// LoadShield reads NetShield's files (the data folder: administrators only).
func LoadShield() *ShieldData {
	d := &ShieldData{Supported: netshield.Supported(), Why: netshield.Unsupported(), Index: netshield.LoadIndex()}
	if b, err := os.ReadFile(netshield.StatsFile()); err == nil {
		json.Unmarshal(b, &d.Stats)
	}
	d.Engaged, _ = netshield.Engaged()
	return d
}

func (s *Source) shield() *ShieldData {
	if s.Shield == nil {
		return &ShieldData{Index: netshield.Index{Sources: map[string]netshield.SourceState{}}}
	}
	return s.Shield
}

// statsToday: the counts, when they're today's.
func (s *Source) statsToday() netshield.StatsView {
	v := s.shield().Stats
	if v.Day != s.Now.Format("2006-01-02") {
		v.Blocked, v.BlockedTotal, v.Answered, v.UpstreamAvgMs = map[string]int{}, 0, 0, 0
	}
	if v.Blocked == nil {
		v.Blocked = map[string]int{}
	}
	return v
}

// shieldHealth is the service's own word on NetShield (its health check).
func (s *Source) shieldHealth() (ok bool, detail string, known bool) {
	for _, h := range s.state().Health {
		if h.Name == "NetShield" {
			return h.OK, h.Detail, true
		}
	}
	return false, "", false
}

// NetShield builds NetShield's part of Settings.
func (s *Source) NetShield() NetShieldView {
	cfg, d := s.cfg(), s.shield()
	ns := cfg.NetShield
	out := NetShieldView{Supported: d.Supported, On: ns.On && d.Supported, Lists: []NetShieldList{}, Allow: nonNil(slices.Clone(ns.Allow)),
		Recent: []NetShieldHit{}, Source: "HaGeZi's DNS blocklists (github.com/hagezi/dns-blocklists, GPL-3.0)", MaxAllow: 500,
		Level: netshield.LevelByID(ns.Level).ID, Levels: []NetShieldLevel{}, Block: nonNil(slices.Clone(ns.Block)), MaxBlock: 500,
		Custom: []NetShieldCustom{}, MaxCustom: netshield.MaxCustom}
	if !d.Supported {
		out.Why = d.Why
	}
	if ns.Paused(s.Now) {
		out.PausedUntil = tp(ns.PausedUntil)
	}
	st := s.statsToday()
	out.Today = NetShieldToday{Blocked: st.BlockedTotal, Answered: st.Answered, AvgMs: st.UpstreamAvgMs,
		Custom: st.Blocked[netshield.CustomCategory], Mine: st.Blocked[netshield.MineCategory]}
	for _, l := range netshield.Levels {
		out.Levels = append(out.Levels, NetShieldLevel{ID: l.ID, Label: l.Label, Says: l.Says, Names: d.Index.Sources[l.Source.ID].Count})
	}
	for _, a := range ns.Lists {
		ss := d.Index.Sources[netshield.CustomSource(a).ID]
		out.Custom = append(out.Custom, NetShieldCustom{Address: a, Name: netshield.CustomName(a), Names: ss.Count, Updated: tp(ss.Fetched), Problem: ss.LastError})
	}
	out.History = s.shieldHistory()
	for _, c := range netshield.Categories {
		l := NetShieldList{ID: c.ID, Label: c.Label, Says: c.Says, Caveat: c.Caveat, Warn: c.Warn, Recommended: c.Recommended,
			On: slices.Contains(ns.Categories, c.ID), BlockedToday: st.Blocked[c.ID]}
		var oldest time.Time
		for _, src := range c.SourcesAt(ns.Level) {
			ss := d.Index.Sources[src.ID]
			l.Names += ss.Count
			if !ss.Fetched.IsZero() && (oldest.IsZero() || ss.Fetched.Before(oldest)) {
				oldest = ss.Fetched
			}
			if ss.LastError != "" && l.Problem == "" {
				l.Problem = ss.LastError
			}
		}
		l.Updated = tp(oldest)
		if l.On {
			out.Names += l.Names // (an upper bound: a name on two lists counts twice)
		}
		out.Lists = append(out.Lists, l)
	}
	for i := len(st.Recent) - 1; i >= 0; i-- {
		b := st.Recent[i]
		out.Recent = append(out.Recent, NetShieldHit{Time: b.Time, Name: netshield.SafeName(b.Name), Listed: netshield.SafeName(b.Listed), Category: netshield.SafeName(b.Category), Count: b.Count})
	}
	if out.On {
		ok, detail, known := s.shieldHealth()
		out.Filtering = d.Engaged && (ok || !known)
		if !out.Filtering {
			out.Problem = strings.TrimPrefix(detail, "not filtering: ")
			if out.Problem == "" {
				out.Problem = "starting up: the block lists are downloading"
			}
		}
	}
	return out
}

// Verlauf
func (s *Source) shieldHistory() NetShieldHistory {
	st := s.shield().Stats
	out := NetShieldHistory{Days: []NetShieldDay{}, AllTime: st.AllTime, Since: st.Since}
	h := st.History(s.Now.Format("2006-01-02"), netshield.KeepDays)
	for i, d := range h {
		out.Days = append(out.Days, NetShieldDay{Day: d.Day, Blocked: d.Blocked})
		out.Month += d.Blocked
		if i >= len(h)-7 {
			out.Week += d.Blocked
		}
	}
	return out
}

// netShieldSummary is NetShield's tile on Home.
func (s *Source) netShieldSummary() NetShieldSummary {
	v := s.NetShield()
	out := NetShieldSummary{Supported: v.Supported, On: v.On, Filtering: v.Filtering, Paused: v.PausedUntil != nil,
		BlockedToday: v.Today.Blocked, ByCategory: []CategoryCount{}}
	for _, l := range v.Lists {
		if l.On {
			out.Lists++
		}
		if l.BlockedToday > 0 {
			out.ByCategory = append(out.ByCategory, CategoryCount{ID: l.ID, Label: l.Label, Count: l.BlockedToday})
		}
	}
	for _, c := range []CategoryCount{{netshield.CustomCategory, "Your lists", v.Today.Custom}, {netshield.MineCategory, "Blocked by you", v.Today.Mine}} {
		if c.Count > 0 {
			out.ByCategory = append(out.ByCategory, c)
		}
	}
	sort.SliceStable(out.ByCategory, func(i, j int) bool { return out.ByCategory[i].Count > out.ByCategory[j].Count })
	return out
}

// WhatsNewFacts is NetShield as the "What's new" card needs it (package
// whatsnew): whether it works here, whether it's on, and its lists.
func (v NetShieldView) WhatsNewFacts() *whatsnew.NetShieldFacts {
	f := &whatsnew.NetShieldFacts{Supported: v.Supported, On: v.On}
	for _, l := range v.Lists {
		f.Lists = append(f.Lists, whatsnew.Choice{ID: l.ID, Label: l.Label, On: l.On})
	}
	return f
}
