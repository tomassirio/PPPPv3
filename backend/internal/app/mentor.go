package app

import (
	"context"

	"github.com/tomassirio/PPPPv3/backend/internal/alerts"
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

// mentorAlert rings a bell for a mentor's gift that landed: the pupil's and the mentor's.
func mentorAlert(as *alerts.Service) func(ctx context.Context, pib int64, text, ref string) error {
	return func(ctx context.Context, pib int64, text, ref string) error {
		_, err := as.Add(ctx, pib, alerts.Mentor, text, ref)
		return err
	}
}
