package runs

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// ActiveSides is every Pib's side by their active run; a Pib with no run is absent. Chat reads it to
// know who a team line reaches.
func (s *Service) ActiveSides(ctx context.Context) (map[int64]Side, error) {
	rows, err := s.db.Query(ctx, "SELECT pib_id, side FROM runs WHERE active")
	if err != nil {
		return nil, err
	}
	out := map[int64]Side{}
	var pib int64
	var side Side
	_, err = pgx.ForEachRow(rows, []any{&pib, &side}, func() error { out[pib] = side; return nil })
	return out, err
}
