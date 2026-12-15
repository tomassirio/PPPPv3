package ground

// Spectators (/ws/watch) see what the watched Pib's /play shows on the ground: every "here" and
// "ground" part ground sends that Pib is copied to each of their spectators as it goes out, so the
// parts are built once for the Pib (their map, their look) and shared.

// watcher is one spectator socket: C gets the parts, hideTeam drops the watched side's team notes.
type watcher struct {
	c        chan any
	hideTeam bool
}

// watchBuffer is how many parts a spectator may lag behind before parts are skipped.
const watchBuffer = 32

// Watch subscribes a spectator to pib's ground parts. The current "here" comes first, then the map's
// parts again (OnEnter's hooks run for pib: their own tabs get them again too). hideTeam (a spy
// watching the other side) leaves the watched side's team notes out: the spectator never reads
// what they could not read on the map themselves. stop ends it; C is never closed.
func (s *Service) Watch(pib int64, hideTeam bool) (c <-chan any, stop func()) {
	w := &watcher{c: make(chan any, watchBuffer), hideTeam: hideTeam}
	s.wmu.Lock()
	if s.watchers[pib] == nil {
		s.watchers[pib] = map[*watcher]bool{}
	}
	s.watchers[pib][w] = true
	s.wmu.Unlock()
	s.mu.Lock()
	sp := s.at[pib]
	if sp != nil {
		w.give(s.here(pib))
	}
	s.mu.Unlock()
	if sp != nil {
		s.Entered(pib, sp.key)
	}
	return w.c, func() {
		s.wmu.Lock()
		defer s.wmu.Unlock()
		delete(s.watchers[pib], w)
		if len(s.watchers[pib]) == 0 {
			delete(s.watchers, pib)
		}
	}
}

// spectate copies v, a part sent to pib, to pib's spectators. It never blocks.
func (s *Service) spectate(pib int64, v any) {
	s.wmu.Lock()
	defer s.wmu.Unlock()
	for w := range s.watchers[pib] {
		w.give(v)
	}
}

// give queues v for the spectator, its team notes taken out if it may not read them; a full queue
// skips it (the next map entry or change sends the part again).
func (w *watcher) give(v any) {
	if n, ok := v.(NotesHere); ok && w.hideTeam {
		public := NotesHere{T: n.T, Map: n.Map, Notes: []Note{}}
		for _, x := range n.Notes {
			if x.Scope != "team" {
				public.Notes = append(public.Notes, x)
			}
		}
		v = public
	}
	select {
	case w.c <- v:
	default:
	}
}
