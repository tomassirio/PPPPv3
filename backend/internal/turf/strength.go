package turf

import "github.com/tomassirio/PPPPv3/backend/internal/runs"

func (s *Service) handicapOf(side runs.Side) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.handicap[side]
}
