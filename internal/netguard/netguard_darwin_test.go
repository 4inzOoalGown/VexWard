package netguard

import (
	"strings"
	"testing"
)

func TestCountRules(t *testing.T) {
	cases := map[string]struct {
		out  string
		want int
	}{
		// What pfctl prints for VexWard's anchor on a Mac it never isolated
		// (macOS 26): the anchor is empty, pfctl exits 0. Not isolated.
		"empty anchor": {"No ALTQ support in kernel\nALTQ related functions disabled\npfctl: DIOCGETRULES: Invalid argument", 0},
		"nothing":      {"", 0},
		"only ALTQ":    {"No ALTQ support in kernel\nALTQ related functions disabled", 0},
		// Isolated: the rules isolationRules writes, as pfctl shows them.
		"isolated": {"No ALTQ support in kernel\nALTQ related functions disabled\n" +
			"pass quick on lo0 all flags S/SA keep state\n" +
			"pass out quick inet proto udp from any port = 68 to any port = 67 user = 0 keep state\n" +
			"pass in quick inet proto udp from any port = 67 to any port = 68 keep state\n" +
			"pass quick inet6 proto ipv6-icmp all icmp6-type routersol keep state\n" +
			"pass quick inet6 proto ipv6-icmp all icmp6-type routeradv keep state\n" +
			"pass quick inet6 proto ipv6-icmp all icmp6-type neighbrsol keep state\n" +
			"pass quick inet6 proto ipv6-icmp all icmp6-type neighbradv keep state\n" +
			"pass out quick inet6 proto udp from any port = 546 to any port = 547 user = 0 keep state\n" +
			"pass in quick inet6 proto udp from any port = 547 to any port = 546 keep state\n" +
			"block drop quick all", 10},
	}
	for name, c := range cases {
		if got := countRules(c.out); got != c.want {
			t.Errorf("%s: %d rules, want %d", name, got, c.want)
		}
	}
	if isolationRules(nil) == "" || countRules(isolationRules([]string{"1.2.3.4"})) != 8 {
		t.Errorf("isolationRules doesn't read back as rules: %q", isolationRules([]string{"1.2.3.4"}))
	}
}

// What keeps the Mac's address isn't a way out for anything else: DHCP only
// from root, and no ICMPv6 but router and neighbour discovery.
func TestIsolationRulesAreNarrow(t *testing.T) {
	for _, l := range strings.Split(strings.TrimSpace(isolationRules(nil)), "\n") {
		switch {
		case strings.HasPrefix(l, "pass out") && strings.Contains(l, "proto udp") && !strings.Contains(l, " user root "):
			t.Errorf("DHCP out from anyone: %q", l)
		case strings.Contains(l, "ipv6-icmp") && !strings.Contains(l, "icmp6-type { routersol routeradv neighbrsol neighbradv }"):
			t.Errorf("ICMPv6 beyond neighbour discovery: %q", l)
		}
	}
}
