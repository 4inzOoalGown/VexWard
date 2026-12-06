package netshield

import (
	"crypto/sha256"
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Eigene Listen und selbst gesperrte Seiten

const (
	CustomCategory = "custom"
	MineCategory   = "mine"
)

// Höchstzahlen
const (
	MaxCustom        = 5
	MaxCustomEntries = 1_000_000
)

const customBit = uint16(1) << 8

// Adresse prüfen
func ParseListURL(s string) (string, error) {
	s = strings.TrimSpace(s)
	if len(s) > 2000 {
		return "", fmt.Errorf("that address is too long for a list")
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("%s isn't a list's address (like https://example.com/list.txt)", quote(s))
	}
	if !strings.EqualFold(u.Scheme, "https") {
		return "", fmt.Errorf("a list is only fetched over https:// (%s isn't)", quote(s))
	}
	if u.User != nil {
		return "", fmt.Errorf("a list's address can't hold a user name or password")
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if !ValidName(host) {
		return "", fmt.Errorf("%s isn't a host name VexWard fetches lists from", quote(u.Hostname()))
	}
	port := u.Port()
	u.Scheme, u.Fragment, u.RawFragment, u.Host = "https", "", "", host
	if port != "" {
		u.Host = host + ":" + port
	}
	return u.String(), nil
}

// Quelle
func CustomSource(addr string) Source {
	sum := sha256.Sum256([]byte(addr))
	return Source{
		ID: fmt.Sprintf("custom-%x", sum[:8]), Name: CustomName(addr),
		URLs: []string{addr}, Home: addr,
		MinEntries: 1, MaxEntries: MaxCustomEntries, Lenient: true,
	}
}

// Kurzname
func CustomName(addr string) string {
	u, err := url.Parse(addr)
	if err != nil {
		return addr
	}
	if f := path.Base(u.Path); f != "" && f != "/" && f != "." {
		return u.Hostname() + " › " + f
	}
	return u.Hostname()
}

// Hosts nie sperren
func CustomHosts(addrs []string) []string {
	var out []string
	for _, a := range addrs {
		if u, err := url.Parse(a); err == nil && !slices.Contains(out, u.Hostname()) {
			out = append(out, u.Hostname())
		}
	}
	return out
}

// Alte Kopien löschen
func Prune(ch Choice) error {
	keep := map[string]bool{}
	for _, a := range ch.Lists {
		keep[CustomSource(a).ID] = true
	}
	ix := LoadIndex()
	changed := false
	for id := range ix.Sources {
		if strings.HasPrefix(id, "custom-") && !keep[id] {
			delete(ix.Sources, id)
			changed = true
		}
	}
	files, _ := filepath.Glob(filepath.Join(listsDir(), "custom-*.bin"))
	for _, f := range files {
		if !keep[strings.TrimSuffix(filepath.Base(f), ".bin")] {
			os.Remove(f)
		}
	}
	if changed {
		return SaveIndex(ix)
	}
	return nil
}
