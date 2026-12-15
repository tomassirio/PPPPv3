package score

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

var (
	ErrNoScore = errors.New("no trainer score yet")
	ErrBadSort = errors.New("sort by score, week, badges, dex or turf")
	ErrBadSide = errors.New("side is magma or aqua")
)

// Sorts are the scoreboard's sort chips. "score" ranks by Score × 10000 + Points; "week" by this week's Points, then Score.
var Sorts = []string{"score", "week", "badges", "dex", "turf"}

type Mon struct {
	Dex   uint16 `json:"dex"`
	Level uint8  `json:"level"`
	Tier  string `json:"tier"`
}

type Where struct {
	Zone   string    `json:"zone,omitempty"` // "Route 110"; empty inside maps that earn nothing
	Online bool      `json:"online"`
	At     time.Time `json:"at"` // the latest report
}

type Row struct {
	Rank        int       `json:"rank"`
	Pib         int64     `json:"pib"`
	Name        string    `json:"name"`
	Handle      string    `json:"handle"`
	Picture     string    `json:"picture,omitempty"`
	Sprite      string    `json:"sprite,omitempty"`
	Side        runs.Side `json:"side"`
	Title       string    `json:"title"` // with the side: "Magma Ace Trainer"
	Grade       string    `json:"grade"`
	Score       int       `json:"score"`
	Points      int       `json:"points"`
	Week        int       `json:"week"` // Points since this week's start (WeekStart)
	Badges      int       `json:"badges"`
	Dex         int       `json:"dex"`
	Turf        float64   `json:"turf"`
	PlaySeconds int       `json:"playSeconds"`
	Party       []Mon     `json:"party"`
	Where       Where     `json:"where"`
	Veteran     *Veteran  `json:"veteran,omitempty"` // a PPPPv1 player or PPPPv2 veteran: the tag
	Traitor     bool      `json:"traitor,omitempty"` // switched sides (the Defector tag): the Traitor title (8f)

	reached time.Time
}

// Veteran is the tag of a Pib who played the old games: PPPPv1, PPPPv2 with its Trainer Tier (the
// title and grade of their v2 Trainer Score, when it was imported).
type Veteran struct {
	V1    bool   `json:"v1,omitempty"`
	V2    bool   `json:"v2,omitempty"`
	Title string `json:"title,omitempty"`
	Grade string `json:"grade,omitempty"`
}

type Recent struct {
	ID     int64     `json:"id"`
	Source string    `json:"source"`
	Ref    int64     `json:"ref"`
	Points int       `json:"points"`
	At     time.Time `json:"at"`
	Name   string    `json:"name,omitempty"` // an achievement's; a mentor bonus's pupil
}

type Card struct {
	Row
	Game       string   `json:"game"`
	Parts      Parts    `json:"parts"`
	HallOfFame bool     `json:"hallOfFame"`
	BadgeFlags int      `json:"badgeFlags"` // bit n-1 = badge n
	Recent     []Recent `json:"recent"`     // the latest awards, a page (History)
	Records    []Record `json:"records"`    // every record as the Pib holds it, ranked among everyone
	// Tiers is when the card's run reached each grade; one reached before tier dates were kept is missing.
	Tiers map[string]time.Time `json:"tiers"`
}

// rows reads every Pib's score row, unranked, with what the scoreboard shows beside it.
func (s *Service) rows(ctx context.Context, pib int64) ([]Row, map[int64]Card, error) {
	q := `SELECT s.pib_id, s.team_side, s.total, s.title, s.grade, s.reached_at, s.badges, s.dex_owned, s.play_seconds,
			s.party, s.game, s.map_group, s.map_num, s.updated_at, s.story, s.pokedex, s.team, s.key_items, s.side_quests,
			s.rarities, s.hall_of_fame, coalesce((SELECT sum(points) FROM trainer_points p WHERE p.pib_id = s.pib_id), 0),
			coalesce((SELECT sum(points) FROM trainer_points p WHERE p.pib_id = s.pib_id AND p.at >= $2), 0)
		FROM (SELECT DISTINCT ON (s.pib_id) s.* FROM scores s JOIN runs r ON r.id = s.run_id
			WHERE $1 = 0 OR s.pib_id = $1 ORDER BY s.pib_id, r.active DESC, s.updated_at DESC) s` // one row a Pib: its live run's (a game over leaves the ended run's)
	all, err := s.pibs.All(ctx)
	if err != nil {
		return nil, nil, err
	}
	names, v1, v2 := map[int64][4]string{}, map[string]bool{}, map[string]bool{}
	if s.Veterans != nil {
		if v1, v2, err = s.Veterans(ctx); err != nil {
			return nil, nil, err
		}
	}
	v2Scores, err := s.pibs.V2Scores(ctx)
	if err != nil {
		return nil, nil, err
	}
	veteran, traitor := map[int64]*Veteran{}, map[int64]bool{}
	for _, p := range all {
		names[p.ID] = [4]string{p.Name, p.Handle, p.Picture, p.Sprite}
		traitor[p.ID] = p.DefectedAt != nil
		e := strings.ToLower(p.Email)
		v2score, scored := v2Scores[p.ID]
		if v := (Veteran{V1: v1[e], V2: v2[e] || scored}); v.V1 || v.V2 {
			if scored {
				v.Title, v.Grade = pibs.V2Tier(v2score)
			}
			veteran[p.ID] = &v
		}
	}
	turf := map[int64]float64{}
	if s.TurfOf != nil {
		if turf, err = s.TurfOf(ctx); err != nil {
			return nil, nil, err
		}
	}
	t := s.tiersNow(ctx)
	rows, err := s.db.Query(ctx, q, pib, s.WeekStart(s.Now()))
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	out := []Row{} // an empty board is [], not null
	cards := map[int64]Card{}
	for rows.Next() {
		var r Row
		var c Card
		var party []dot
		var group, num int
		var badges int
		if err := rows.Scan(&r.Pib, &r.Side, &r.Score, &r.Title, &r.Grade, &r.reached, &badges, &r.Dex, &r.PlaySeconds,
			&party, &c.Game, &group, &num, &r.Where.At, &c.Parts.Story, &c.Parts.Pokedex, &c.Parts.Team, &c.Parts.KeyItems,
			&c.Parts.Side, &c.Parts.Rarities, &c.HallOfFame, &r.Points, &r.Week); err != nil {
			return nil, nil, err
		}
		r.Name, r.Handle, r.Picture, r.Sprite = names[r.Pib][0], names[r.Pib][1], names[r.Pib][2], names[r.Pib][3]
		r.Veteran, r.Traitor = veteran[r.Pib], traitor[r.Pib]
		r.Title = Titled(r.Side, r.Title)
		r.Turf = turf[r.Pib]
		r.Party = []Mon{}
		for _, d := range party {
			r.Party = append(r.Party, Mon{d.Dex, d.Level, t.Of(d.Dex).Letter})
		}
		for b := badges; b != 0; b &= b - 1 {
			r.Badges++
		}
		// A dark Pib's zone stays hidden, as their footprints do. ponytail: hidden from their own card
		// too; they know where they are.
		if id, ok := gen3.ZoneOf(gen3.Game(c.Game), int8(group), int8(num)); ok && (s.Dark == nil || !s.Dark(ctx, r.Pib)) {
			for _, z := range gen3.Zones {
				if z.ID == id {
					r.Where.Zone = z.Name
				}
			}
		}
		r.Where.Online = s.Online != nil && s.Online(r.Pib)
		c.BadgeFlags = badges
		out = append(out, r)
		cards[r.Pib] = c
	}
	return out, cards, rows.Err()
}

// Board is the scoreboard: every Pib with a score, or one side's, sorted and ranked. Ties go to who
// got there first (Score), then the Pib's id.
func (s *Service) Board(ctx context.Context, side runs.Side, sort string) ([]Row, error) {
	if side != "" && side != runs.Magma && side != runs.Aqua {
		return nil, ErrBadSide
	}
	if sort == "" {
		sort = "score"
	}
	if !slices.Contains(Sorts, sort) {
		return nil, ErrBadSort
	}
	rows, _, err := s.rows(ctx, 0)
	if err != nil {
		return nil, fmt.Errorf("scoreboard: %w", err)
	}
	rows = slices.DeleteFunc(rows, func(r Row) bool { return side != "" && r.Side != side })
	key := func(r Row) float64 {
		switch sort {
		case "week":
			return float64(r.Week)*10000 + float64(r.Score)
		case "badges":
			return float64(r.Badges)
		case "dex":
			return float64(r.Dex)
		case "turf":
			return r.Turf
		}
		return float64(r.Score)*10000 + float64(r.Points)
	}
	slices.SortFunc(rows, func(a, b Row) int {
		return cmp.Or(cmp.Compare(key(b), key(a)), a.reached.Compare(b.reached), cmp.Compare(a.Pib, b.Pib))
	})
	for i := range rows {
		rows[i].Rank = i + 1
	}
	return rows, nil
}

// Card is a Pib's trainer card: their scoreboard row (ranked by Score among everyone), the parts,
// and their latest awards (a page of History).
func (s *Service) Card(ctx context.Context, pib int64) (Card, error) {
	_, cards, err := s.rows(ctx, pib)
	if err != nil {
		return Card{}, fmt.Errorf("trainer card: %w", err)
	}
	c, ok := cards[pib]
	if !ok {
		return Card{}, ErrNoScore
	}
	board, err := s.Board(ctx, "", "score")
	if err != nil {
		return Card{}, err
	}
	for _, r := range board {
		if r.Pib == pib {
			c.Row = r
		}
	}
	if c.Recent, err = s.History(ctx, pib, 0); err != nil {
		return Card{}, fmt.Errorf("trainer card: %w", err)
	}
	if c.Records, err = s.Records(ctx, pib); err != nil {
		return Card{}, fmt.Errorf("trainer card: %w", err)
	}
	if c.Tiers, err = s.tierDates(ctx, pib); err != nil {
		return Card{}, fmt.Errorf("trainer card: %w", err)
	}
	return c, nil
}

// tierDates is when pib's card run (as rows picks it: the live run, else the latest) reached each grade.
func (s *Service) tierDates(ctx context.Context, pib int64) (map[string]time.Time, error) {
	rows, err := s.db.Query(ctx, `SELECT grade, at FROM tier_ups WHERE run_id = (SELECT s.run_id FROM scores s
		JOIN runs r ON r.id = s.run_id WHERE s.pib_id = $1 ORDER BY r.active DESC, s.updated_at DESC LIMIT 1)`, pib)
	if err != nil {
		return nil, err
	}
	m := map[string]time.Time{}
	var g string
	var at time.Time
	_, err = pgx.ForEachRow(rows, []any{&g, &at}, func() error { m[g] = at; return nil })
	return m, err
}

// HistoryPage is how many awards History gives at once.
const HistoryPage = 20

// History is a page of a Pib's awards, newest first: the latest, or those before award id before.
func (s *Service) History(ctx context.Context, pib, before int64) ([]Recent, error) {
	rows, err := s.db.Query(ctx, `SELECT t.id, t.source, t.ref, t.points, t.at, coalesce(p.handle, '') FROM trainer_points t
		LEFT JOIN trainer_points src ON t.source = $4 AND src.id = t.ref LEFT JOIN pibs p ON p.id = src.pib_id
		WHERE t.pib_id = $1 AND ($2 = 0 OR (t.at, t.id) < (SELECT at, id FROM trainer_points WHERE id = $2))
		ORDER BY t.at DESC, t.id DESC LIMIT $3`, pib, before, HistoryPage, srcMentor)
	if err != nil {
		return nil, fmt.Errorf("awards: %w", err)
	}
	rs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Recent, error) {
		var r Recent
		err := row.Scan(&r.ID, &r.Source, &r.Ref, &r.Points, &r.At, &r.Name) // a mentor row's: the pupil's handle
		if r.Source == srcAchievement {
			r.Name = ""
			for _, e := range Entries {
				if ref(e.ID) == r.Ref {
					r.Name = e.Name
				}
			}
		}
		return r, err
	})
	if err != nil {
		return nil, fmt.Errorf("awards: %w", err)
	}
	return rs, nil
}
