package app

import (
	"context"

	"github.com/tomassirio/PPPPv3/backend/internal/mentor"
	"github.com/tomassirio/PPPPv3/backend/internal/score"
)

// mentorsOf is score.Service.Mentors: a pupil's mentors, who earn the mentor bonus.
func mentorsOf(m *mentor.Service) func(context.Context, int64) ([]score.Mentor, error) {
	return func(ctx context.Context, pupil int64) ([]score.Mentor, error) {
		ms, err := m.Mentors(ctx, pupil)
		out := make([]score.Mentor, len(ms))
		for i, x := range ms {
			out[i] = score.Mentor(x)
		}
		return out, err
	}
}
