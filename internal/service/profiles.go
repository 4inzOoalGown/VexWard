package service

import (
	"strings"
	"sync"
	"time"

	"github.com/vulnix0x4/a-better-antivirus/internal/baits"
	"github.com/vulnix0x4/a-better-antivirus/internal/config"
)

var moving sync.Mutex

// lastMove is when fake profiles were last moved (under moving). A fake
// profile's folder is one you can write to, so two files dropped in it make
// it look taken over: moves are kept to one per moveEvery, or something
// running as you could have the baits replanted over and over.
var lastMove time.Time

const moveEvery = 3 * time.Hour

// A fake profile inside a real browser has to stay out of that browser's
// way. A Chromium browser names the profile you add "Profile N", N from how
// many it has ever made, and walks right into a folder of that name: it wipes
// the fake profile and makes the folder a real one (see baits.Crowded,
// baits.TakenOver). So when that count comes near a fake profile's number,
// or the browser has taken its folder all the same, the fake profile is
// planted afresh under a name further out. Quietly: nothing happened that
// you need to act on, and the bait stays.

// profilesToMove lists the fake profiles that are to be moved, and why.
func profilesToMove(cfg *config.Config, st *config.State) map[string]string {
	out := map[string]string{}
	for id, bs := range st.Baits {
		if bs.Status == "retired" || (bs.Owner != "" && bs.Owner != cfg.User.SID) {
			continue // (another account's: moved to cfg.User's folders by the next setup)
		}
		spec, ok := baits.SpecByID(cfg, id)
		if !ok || spec.Inside == nil {
			continue
		}
		switch {
		case baits.Adopted(spec, cfg.User) || baits.TakenOver(spec, cfg.User):
			out[id] = "the browser made its folder a profile of its own"
		case baits.Crowded(spec, cfg.User):
			out[id] = "the browser is about to name a new profile after its folder"
		}
	}
	return out
}

// moveCrowdedProfiles moves every fake profile that's in a browser's way (see
// above). It reports whether it moved any (the configuration and the baits
// were reloaded).
func (s *server) moveCrowdedProfiles(cfg *config.Config) bool {
	moving.Lock() // one at a time: the health check, an alert and a held-open bait can all ask
	defer moving.Unlock()
	if s.mu.Lock(); s.cfg != nil {
		cfg = s.cfg // another move may have just changed it
	}
	s.mu.Unlock()
	st, err := config.LoadState()
	if err != nil {
		return false
	}
	ids := profilesToMove(cfg, st)
	if len(ids) == 0 {
		return false
	}
	if !lastMove.IsZero() && time.Since(lastMove) < moveEvery {
		if s.once("profile move put off", time.Hour) {
			s.log.Printf("WARNING: fake profiles want moving again %v after the last move (%v): put off until %s. A browser adding profiles that fast is unusual; something dropping files into a fake profile's folder could be trying to get the baits replanted",
				time.Since(lastMove).Round(time.Minute), ids, lastMove.Add(moveEvery).Format(time.RFC3339))
		}
		return false
	}
	if !s.moveProfiles(ids) {
		return false
	}
	lastMove = time.Now()
	return true
}

// moveProfiles plants the fake profiles ids (id -> why) afresh under new
// names and takes the old ones away. Only what ABA made and that is as it
// made it is removed: a profile the browser made in that folder stays.
func (s *server) moveProfiles(ids map[string]string) bool {
	if len(ids) == 0 {
		return false
	}
	c2, err := config.LoadConfig()
	if err != nil {
		s.log.Printf("moving fake profiles out of the browsers' way: %v", err)
		return false
	}
	if c2.User.Embedded == nil {
		c2.User.Embedded = map[string]string{}
	}
	from := map[string]string{}
	for id := range ids {
		spec, ok := baits.SpecByID(c2, id)
		if !ok || spec.Inside == nil {
			continue
		}
		old := baits.ProfileFolder(c2.User, id)
		name := baits.FreeProfile(spec, c2.User)
		if strings.EqualFold(name, old) {
			continue
		}
		from[id] = old
		c2.User.Embedded[id] = name
	}
	if len(from) == 0 {
		return false
	}
	if err := config.SaveConfig(c2); err != nil {
		s.log.Printf("moving fake profiles out of the browsers' way: %v", err)
		return false
	}
	s.guard(guardedExcept(c2, from)) // let go of the files about to be removed; reload re-arms the rest
	config.UpdateState(func(st *config.State) error {
		g := baits.GenFromPersona(st.Persona)
		for id, old := range from {
			bs := st.Baits[id]
			spec, ok := baits.SpecByID(c2, id)
			if bs == nil || bs.Status == "retired" || !ok {
				continue
			}
			if err := baits.Remove(bs, c2.User); err != nil {
				s.log.Printf("moving the fake %s: taking away %s: %v (it stays for now)", bs.Name, old, err)
			}
			nb, err := baits.Create(spec, c2.User, g)
			if err != nil {
				s.log.Printf("moving the fake %s to %s: %v", bs.Name, c2.User.Embedded[id], err)
			}
			if nb != nil && len(nb.Files) > 0 {
				st.Baits[id] = nb
			}
			s.log.Printf("%s (%s): moved the fake %s to %s", old, ids[id], bs.Name, c2.User.Embedded[id])
		}
		return nil
	})
	if err := s.reload(); err != nil {
		s.log.Printf("reload after moving fake profiles: %v", err)
	}
	return true
}

// guardedExcept lists the bait files to keep guarded while the baits skip
// are moved: all the others (as reload arms them), so that moving one fake
// profile doesn't leave every bait unguarded meanwhile. With no state to go
// by, none.
func guardedExcept(cfg *config.Config, skip map[string]string) []string {
	st, err := config.LoadState()
	if err != nil || !cfg.InstantFreeze {
		return nil
	}
	var files []string
	for id, bs := range st.Baits {
		if _, moved := skip[id]; moved || bs.Status == "retired" {
			continue
		}
		for _, f := range bs.Files {
			if f.Audit {
				files = append(files, f.Path)
			}
		}
	}
	return files
}

// tookProfile reports whether path is a file of a fake profile whose folder
// the real browser has made its own: the browser holding it open is just the
// browser using its own profile (see onBlocked).
func (s *server) tookProfile(path string, st *config.State) bool {
	s.mu.Lock()
	cfg := s.cfg
	s.mu.Unlock()
	id, ok := s.eng.IsBait(path)
	if !ok || cfg == nil || st == nil || st.Baits[id] == nil {
		return false
	}
	spec, ok := baits.SpecByID(cfg, id)
	return ok && spec.Inside != nil && (baits.Adopted(spec, cfg.User) || baits.TakenOver(spec, cfg.User))
}
