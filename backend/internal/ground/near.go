package ground

import "slices"

// Near is pib's map key and every Pib on it, pib included, sorted: who a "say" line reaches. key is
// "" when pib has no position or stands on a map with no key (a link room); then pibs is nil.
func (s *Service) Near(pib int64) (key string, pibs []int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	me := s.at[pib]
	if me == nil || me.key == "" {
		return "", nil
	}
	for p, sp := range s.at {
		if sp.key == me.key {
			pibs = append(pibs, p)
		}
	}
	slices.Sort(pibs)
	return me.key, pibs
}
