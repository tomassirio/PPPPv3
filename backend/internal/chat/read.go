package chat

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// Conversation is one of a Pib's DMs: the other Pib and the newest line.
type Conversation struct {
	With Person `json:"with"`
	Last Line   `json:"last"`
}

const lineCols = "id, pib_id, ch, side, to_pib, text, at, system"

// lines reads lineCols rows into Lines, naming Pibs by their handle now.
func lines(rows pgx.Rows, people map[int64]Person) ([]Line, error) {
	out := []Line{}
	for rows.Next() {
		var l Line
		var side *string
		var to *int64
		if err := rows.Scan(&l.ID, &l.From.Pib, &l.Ch, &side, &to, &l.Text, &l.At, &l.System); err != nil {
			return nil, err
		}
		l.T, l.Mentions, l.From.Handle = "line", []int64{}, people[l.From.Pib].Handle
		if side != nil {
			l.From.Side = runs.Side(*side)
		}
		if to != nil {
			l.To = &To{*to, people[*to].Handle}
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// History is up to 50 lines of a channel before the line id before (0: the newest), newest
// first, as reader may read them: team is reader's side's; dm is reader's with the Pib with; log is
// team (none without a side), all and every DM of reader's; say is never read back.
func (s *Service) History(ctx context.Context, reader int64, ch Channel, with, before int64) ([]Line, error) {
	people, err := s.people(ctx)
	if err != nil {
		return nil, err
	}
	if before <= 0 {
		before = math.MaxInt64
	}
	const tail = " AND id < $1 AND deleted_at IS NULL ORDER BY id DESC LIMIT 50"
	var rows pgx.Rows
	switch ch {
	case Team:
		side := people[reader].Side
		if side == "" {
			return nil, ErrNoSide
		}
		rows, err = s.db.Query(ctx, "SELECT "+lineCols+" FROM messages WHERE ch = 'team' AND side = $2"+tail, before, side)
	case All:
		rows, err = s.db.Query(ctx, "SELECT "+lineCols+" FROM messages WHERE ch = 'all'"+tail, before)
	case DM:
		if _, ok := people[with]; !ok || with == reader {
			return nil, ErrNoTarget
		}
		rows, err = s.db.Query(ctx, "SELECT "+lineCols+` FROM messages WHERE ch = 'dm'
			AND least(pib_id, to_pib) = least($2::bigint, $3::bigint) AND greatest(pib_id, to_pib) = greatest($2::bigint, $3::bigint)`+tail,
			before, reader, with)
	case Log:
		rows, err = s.db.Query(ctx, "SELECT "+lineCols+` FROM messages WHERE (ch = 'all' OR (ch = 'team' AND side = $2)
			OR (ch = 'dm' AND (pib_id = $3 OR to_pib = $3)))`+tail, before, string(people[reader].Side), reader)
	default:
		return nil, ErrBadChan
	}
	if err != nil {
		return nil, fmt.Errorf("history: %w", err)
	}
	defer rows.Close()
	return lines(rows, people)
}

// DMs is every conversation pib has, the most recent first.
func (s *Service) DMs(ctx context.Context, pib int64) ([]Conversation, error) {
	people, err := s.people(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, `SELECT DISTINCT ON (least(pib_id, to_pib), greatest(pib_id, to_pib)) `+lineCols+`
		FROM messages WHERE ch = 'dm' AND deleted_at IS NULL AND (pib_id = $1 OR to_pib = $1)
		ORDER BY least(pib_id, to_pib), greatest(pib_id, to_pib), id DESC`, pib)
	if err != nil {
		return nil, fmt.Errorf("dms: %w", err)
	}
	defer rows.Close()
	last, err := lines(rows, people)
	if err != nil {
		return nil, fmt.Errorf("dms: %w", err)
	}
	out := make([]Conversation, 0, len(last))
	for _, l := range last {
		other := l.From.Pib
		if other == pib {
			other = l.To.Pib
		}
		p := people[other]
		p.Online = s.Online(other)
		out = append(out, Conversation{p, l})
	}
	slices.SortFunc(out, func(a, b Conversation) int { return cmp.Compare(b.Last.ID, a.Last.ID) })
	return out, nil
}

// People is every Pib, by handle, with whether they have the site open: the @ list and new DMs.
func (s *Service) People(ctx context.Context) ([]Person, error) {
	people, err := s.people(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Person, 0, len(people))
	for _, p := range people {
		p.Online = s.Online(p.Pib)
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b Person) int { return strings.Compare(strings.ToLower(a.Handle), strings.ToLower(b.Handle)) })
	return out, nil
}
