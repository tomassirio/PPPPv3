package score

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math/bits"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

var ErrBadRecord = errors.New("no such record")

// RecordKind is a record (4e): a Pib's personal best, all time since the world reset. Low ones are
// speed records: lower is better. IDs are stable (rows keep them); names are copy.
type RecordKind struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Low  bool   `json:"low"`
}

// RecordKinds is every record, in the order the trainer card shows them.
var RecordKinds = []RecordKind{
	{"playtime", "Playtime", false}, // seconds; not stored: the run's clock (scores.play_seconds)
	{"owned", "Pokédex owned", false},
	{"catches", "Catches", false},
	{"shinies", "Shinies held", false},
	{"toplevel", "Highest level", false},
	{"tower", "Best Battle Tower streak", false},
	{"trainers", "Trainers beaten", false},
	{"ribbons", "Contest ribbons", false},
	{"badges8", "Fastest to 8 badges", true}, // the play clock (seconds) when the 8th badge first showed
	{"champion", "Fastest Champion", true},   // the play clock when GameClear first showed
	{"turf", "Turf points, best season", false},
	{"streak", "Longest report streak", false},
}

func recordKind(id string) (RecordKind, bool) {
	i := slices.IndexFunc(RecordKinds, func(k RecordKind) bool { return k.ID == id })
	if i < 0 {
		return RecordKind{}, false
	}
	return RecordKinds[i], true
}

// Record is a record as one Pib holds it: At nil (and Rank 0) until they set it; Rank among everyone.
type Record struct {
	RecordKind
	Value float64    `json:"value"`
	At    *time.Time `json:"at"`
	Rank  int        `json:"rank"`
}

// RecordRow is a Pib on a record's board.
type RecordRow struct {
	Rank    int       `json:"rank"`
	Pib     int64     `json:"pib"`
	Name    string    `json:"name"`
	Handle  string    `json:"handle"`
	Picture string    `json:"picture,omitempty"`
	Side    runs.Side `json:"side"`
	Value   float64   `json:"value"`
	At      time.Time `json:"at"`
}

// RecordBoard is one record's board: the top Pibs, and the asker's row when it is below them.
type RecordBoard struct {
	Record RecordKind  `json:"record"`
	Rows   []RecordRow `json:"rows"`
	Me     *RecordRow  `json:"me"`
}

// BoardTop is how many rows a record's board shows.
const BoardTop = 50

// recordValues is what a check knows of a Pib's records: the snapshot's (snap nil: none), the best
// streak (every check reads it) and, at a full check, the best season's turf.
func recordValues(have map[string]int, snap *gen3.Snapshot, c Counts, full bool) map[string]float64 {
	v := map[string]float64{"streak": float64(c.Streak)}
	if full {
		v["turf"] = c.SeasonTurf
	}
	if snap != nil {
		clock := float64(int(snap.PlayHours)*3600 + int(snap.PlayMinutes)*60 + int(snap.PlaySeconds))
		v["owned"], v["catches"], v["shinies"] = float64(have["own50"]), float64(have["catch100"]), float64(len(snap.Shinies))
		v["toplevel"], v["tower"], v["trainers"], v["ribbons"] = float64(have["lv50"]), float64(have["tower21"]), float64(have["trainers50"]), float64(have["ribbons10"])
		if bits.OnesCount8(snap.Badges) == 8 && clock > 0 {
			v["badges8"] = clock
		}
		if snap.GameClear && clock > 0 {
			v["champion"] = clock
		}
	}
	return v
}

// best writes pib's records that vals beat, in one statement: a record not beaten writes nothing.
// A 0 is no record.
func (s *Service) best(ctx context.Context, tx pgx.Tx, pib int64, vals map[string]float64, now time.Time) error {
	var ids, low []string
	var vs []float64
	for _, k := range RecordKinds {
		if v := vals[k.ID]; v > 0 {
			ids, vs = append(ids, k.ID), append(vs, v)
		}
		if k.Low {
			low = append(low, k.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	_, err := tx.Exec(ctx, `INSERT INTO records (pib_id, id, value, at) SELECT $1, i, v, $4 FROM unnest($2::text[], $3::float8[]) AS u (i, v)
		ON CONFLICT (pib_id, id) DO UPDATE SET value = EXCLUDED.value, at = EXCLUDED.at
		WHERE CASE WHEN records.id = ANY($5) THEN EXCLUDED.value < records.value ELSE EXCLUDED.value > records.value END`,
		pib, ids, vs, now, low)
	if err != nil {
		return fmt.Errorf("records: %w", err)
	}
	return nil
}

// ranked is every record's holders, best first (ties to who set it first), ranked among everyone:
// the stored records and the latest run's playtime, for every Pib with a Trainer Score.
// ponytail: reads every Pib's records per call; a window query per record when Pibs are thousands.
func (s *Service) ranked(ctx context.Context) (map[string][]RecordRow, error) {
	all, err := s.pibs.All(ctx)
	if err != nil {
		return nil, err
	}
	names := map[int64][3]string{}
	for _, p := range all {
		names[p.ID] = [3]string{p.Name, p.Handle, p.Picture}
	}
	rows, err := s.db.Query(ctx, `WITH latest AS (SELECT DISTINCT ON (pib_id) pib_id, team_side, play_seconds, updated_at
			FROM scores ORDER BY pib_id, updated_at DESC)
		SELECT r.id, r.pib_id, l.team_side, r.value, r.at FROM records r JOIN latest l USING (pib_id)
		UNION ALL SELECT 'playtime', pib_id, team_side, play_seconds, updated_at FROM latest WHERE play_seconds > 0`)
	if err != nil {
		return nil, err
	}
	out := map[string][]RecordRow{}
	var id string
	var r RecordRow
	if _, err := pgx.ForEachRow(rows, []any{&id, &r.Pib, &r.Side, &r.Value, &r.At}, func() error {
		r.Name, r.Handle, r.Picture = names[r.Pib][0], names[r.Pib][1], names[r.Pib][2]
		out[id] = append(out[id], r)
		return nil
	}); err != nil {
		return nil, err
	}
	for _, k := range RecordKinds {
		rs := out[k.ID]
		slices.SortFunc(rs, func(a, b RecordRow) int {
			c := cmp.Compare(b.Value, a.Value)
			if k.Low {
				c = -c
			}
			return cmp.Or(c, a.At.Compare(b.At), cmp.Compare(a.Pib, b.Pib))
		})
		for i := range rs {
			rs[i].Rank = i + 1
		}
	}
	return out, nil
}

// Board is record id's board, or one side's (ranked within it): the top BoardTop, and me's row
// when it is below them.
func (s *Service) RecordBoard(ctx context.Context, id string, side runs.Side, me int64) (RecordBoard, error) {
	k, ok := recordKind(id)
	if !ok {
		return RecordBoard{}, ErrBadRecord
	}
	if side != "" && side != runs.Magma && side != runs.Aqua {
		return RecordBoard{}, ErrBadSide
	}
	all, err := s.ranked(ctx)
	if err != nil {
		return RecordBoard{}, fmt.Errorf("record board: %w", err)
	}
	b := RecordBoard{Record: k, Rows: []RecordRow{}}
	rank := 0
	for _, r := range all[id] {
		if side != "" && r.Side != side {
			continue
		}
		rank++
		r.Rank = rank
		if rank <= BoardTop {
			b.Rows = append(b.Rows, r)
		} else if r.Pib == me {
			b.Me = &r
			break
		}
	}
	return b, nil
}

// Records is every record as pib holds it, with their rank among everyone.
func (s *Service) Records(ctx context.Context, pib int64) ([]Record, error) {
	all, err := s.ranked(ctx)
	if err != nil {
		return nil, fmt.Errorf("records: %w", err)
	}
	out := make([]Record, 0, len(RecordKinds))
	for _, k := range RecordKinds {
		r := Record{RecordKind: k}
		for _, x := range all[k.ID] {
			if x.Pib == pib {
				r.Value, r.At, r.Rank = x.Value, &x.At, x.Rank
				break
			}
		}
		out = append(out, r)
	}
	return out, nil
}

// Holder is a record's current #1 (the Hall of Fame).
type Holder struct {
	ID     string    `json:"id"`
	Record string    `json:"record"`
	Low    bool      `json:"low"`
	Pib    int64     `json:"pib"`
	Name   string    `json:"name"`
	Side   runs.Side `json:"side"`
	Value  float64   `json:"value"`
	At     time.Time `json:"at"`
}

// Holders is every set record's #1, in RecordKinds' order.
func (s *Service) Holders(ctx context.Context) ([]Holder, error) {
	all, err := s.ranked(ctx)
	if err != nil {
		return nil, fmt.Errorf("holders: %w", err)
	}
	out := []Holder{}
	for _, k := range RecordKinds {
		if rs := all[k.ID]; len(rs) > 0 {
			out = append(out, Holder{k.ID, k.Name, k.Low, rs[0].Pib, rs[0].Name, rs[0].Side, rs[0].Value, rs[0].At})
		}
	}
	return out, nil
}

// First is a server first (the Hall of Fame): the first badge and Champion the ledger paid, and the
// first Pib to unlock each gold achievement.
type First struct {
	What string    `json:"what"`
	Hint string    `json:"hint"`
	Pib  int64     `json:"pib"`
	Name string    `json:"name"`
	Side runs.Side `json:"side"`
	At   time.Time `json:"at"`
}

// Firsts is every server first, newest first. The gold Champion achievement is the ledger's
// first_champion already; first catches are the Pokédex's.
func (s *Service) Firsts(ctx context.Context) ([]First, error) {
	golds := map[string]Entry{}
	var ids []string
	for _, e := range Entries {
		if e.Tier == "gold" && e.ID != "champion" {
			golds[e.ID] = e
			ids = append(ids, e.ID)
		}
	}
	all, err := s.pibs.All(ctx)
	if err != nil {
		return nil, fmt.Errorf("firsts: %w", err)
	}
	names := map[int64]string{}
	for _, p := range all {
		names[p.ID] = p.Name
	}
	rows, err := s.db.Query(ctx, `WITH f AS (
			SELECT source AS what, pib_id, at FROM trainer_points WHERE source = 'first_champion' OR (source = 'first_badge' AND ref = 1)
			UNION ALL (SELECT DISTINCT ON (id) id, pib_id, unlocked_at FROM achievements WHERE id = ANY($1) ORDER BY id, unlocked_at, pib_id))
		SELECT f.what, f.pib_id, coalesce((SELECT team_side FROM scores s WHERE s.pib_id = f.pib_id ORDER BY updated_at DESC LIMIT 1), ''), f.at
		FROM f ORDER BY f.at DESC, f.what`, ids)
	if err != nil {
		return nil, fmt.Errorf("firsts: %w", err)
	}
	out := []First{}
	var f First
	if _, err := pgx.ForEachRow(rows, []any{&f.What, &f.Pib, &f.Side, &f.At}, func() error {
		switch f.What {
		case "first_badge":
			f.What, f.Hint = "First badge", "The server's first gym badge"
		case "first_champion":
			f.What, f.Hint = "First Champion", "The server's first trip to the Hall of Fame"
		default:
			e := golds[f.What]
			f.What, f.Hint = e.Name, e.Hint
		}
		f.Name = names[f.Pib]
		out = append(out, f)
		return nil
	}); err != nil {
		return nil, fmt.Errorf("firsts: %w", err)
	}
	return out, nil
}
