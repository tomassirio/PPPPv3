// Package pibs owns the Pibs (players) and the access requests of people not yet let in.
package pibs

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Role string

const (
	RolePib   Role = "pib"
	RoleAdmin Role = "admin"
)

type Pib struct {
	ID          int64      `json:"id"`
	Email       string     `json:"email"`
	Name        string     `json:"name"`
	Picture     string     `json:"picture,omitempty"` // Google profile picture URL
	Sprite      string     `json:"sprite,omitempty"`  // custom character sprite id ("" = default Brendan/May)
	Role        Role       `json:"role"`
	DefectedAt  *time.Time `json:"defectedAt,omitempty"` // last side switch: the Defector tag
	Handle      string     `json:"handle"`               // for @mentions and name tags; unique, case-blind
	MutedUntil  *time.Time `json:"mutedUntil,omitempty"` // an admin's mute: no chat lines, no notes
	EmailAlerts bool       `json:"emailAlerts"`          // a digest of unread alerts by email (Settings)
	Mode        string     `json:"mode"`                 // "rookie", "experienced" or "nuzlocke"; "" until picked on /mode
	Advice      bool       `json:"advice"`               // battle advice for a Rookie (Settings); on by default
}

// Muted says whether the Pib may not send lines or leave notes at now.
func (p Pib) Muted(now time.Time) bool { return p.MutedUntil != nil && now.Before(*p.MutedUntil) }

type AccessRequest struct {
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Picture   string    `json:"picture,omitempty"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

var (
	ErrNotFound    = errors.New("pib not found")
	ErrBadHandle   = errors.New("a handle is 2 to 16 letters, digits or _")
	ErrHandleTaken = errors.New("that handle is taken")
	ErrBadMode     = errors.New("a mode is rookie, experienced or nuzlocke")
	ErrModeUp      = errors.New("modes only go down: Never Taxi, then Experienced, then Rookie")
)

type Service struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Service { return &Service{db: db} }

func norm(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

const cols = "id, email, name, picture, sprite, role, defected_at, handle, muted_until, email_alerts, coalesce(mode, ''), advice"

func scan(row pgx.Row) (Pib, error) {
	var p Pib
	err := row.Scan(&p.ID, &p.Email, &p.Name, &p.Picture, &p.Sprite, &p.Role, &p.DefectedAt, &p.Handle, &p.MutedUntil, &p.EmailAlerts, &p.Mode, &p.Advice)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}

func (s *Service) ByID(ctx context.Context, id int64) (Pib, error) {
	return scan(s.db.QueryRow(ctx, "SELECT "+cols+" FROM pibs WHERE id = $1", id))
}

func (s *Service) ByEmail(ctx context.Context, email string) (Pib, error) {
	return scan(s.db.QueryRow(ctx, "SELECT "+cols+" FROM pibs WHERE email = $1", norm(email)))
}

// All is every Pib, by handle.
func (s *Service) All(ctx context.Context) ([]Pib, error) {
	rows, err := s.db.Query(ctx, "SELECT "+cols+" FROM pibs ORDER BY lower(handle)")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Pib, error) { return scan(r) })
}

var handleRe = regexp.MustCompile(`^[A-Za-z0-9_]{2,16}$`)

// validHandle says whether h may be a handle: the shape, and not a mass mention's name.
func validHandle(h string) bool {
	return handleRe.MatchString(h) && !strings.EqualFold(h, "team") && !strings.EqualFold(h, "all")
}

// SetHandle changes a Pib's handle (new Pibs get one from their name, in the database).
func (s *Service) SetHandle(ctx context.Context, id int64, handle string) (Pib, error) {
	if !validHandle(handle) {
		return Pib{}, ErrBadHandle
	}
	p, err := scan(s.db.QueryRow(ctx, "UPDATE pibs SET handle = $2 WHERE id = $1 RETURNING "+cols, id, handle))
	if pe := (*pgconn.PgError)(nil); errors.As(err, &pe) && pe.Code == "23505" {
		return p, ErrHandleTaken
	}
	return p, err
}

// Mute keeps a Pib from sending lines and leaving notes for d from now; 0 lifts it.
func (s *Service) Mute(ctx context.Context, id int64, d time.Duration) (Pib, error) {
	var until *time.Time
	if d > 0 {
		t := time.Now().Add(d)
		until = &t
	}
	return scan(s.db.QueryRow(ctx, "UPDATE pibs SET muted_until = $2 WHERE id = $1 RETURNING "+cols, id, until))
}

// insertPib creates a Pib or returns the existing one with that email (the no-op update makes
// RETURNING give the row either way).
const insertPib = `INSERT INTO pibs (email, name) VALUES ($1, $2)
	ON CONFLICT (email) DO UPDATE SET email = EXCLUDED.email RETURNING ` + cols

// Ensure returns the Pib with this email, creating it if missing. Only the dev login uses it.
func (s *Service) Ensure(ctx context.Context, email, name string) (Pib, error) {
	return scan(s.db.QueryRow(ctx, insertPib, norm(email), name))
}

// SeedAdmins makes each email an admin, creating the Pib (named after the email's local part) if needed.
func (s *Service) SeedAdmins(ctx context.Context, emails []string) error {
	for _, e := range emails {
		if e = norm(e); e == "" {
			continue
		}
		name, _, _ := strings.Cut(e, "@")
		if _, err := s.db.Exec(ctx, `INSERT INTO pibs (email, name, role) VALUES ($1, $2, 'admin')
			ON CONFLICT (email) DO UPDATE SET role = 'admin'`, e, name); err != nil {
			return err
		}
	}
	return nil
}

// RequestAccess records a request; asking again changes nothing (a denied one stays denied).
func (s *Service) RequestAccess(ctx context.Context, email, name, picture string) error {
	_, err := s.db.Exec(ctx, `INSERT INTO access_requests (email, name, picture) VALUES ($1, $2, $3)
		ON CONFLICT (email) DO NOTHING`, norm(email), name, picture)
	return err
}

func (s *Service) PendingRequests(ctx context.Context) ([]AccessRequest, error) {
	rows, err := s.db.Query(ctx, `SELECT email, name, picture, status, created_at FROM access_requests
		WHERE status = 'pending' ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[AccessRequest])
}

// Approve lets the requester in: the request is marked approved and the Pib created, together.
func (s *Service) Approve(ctx context.Context, email string) (Pib, error) {
	var p Pib
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var name, picture string
		err := tx.QueryRow(ctx, `UPDATE access_requests SET status = 'approved' WHERE email = $1
			RETURNING name, picture`, norm(email)).Scan(&name, &picture)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		p, err = scan(tx.QueryRow(ctx, `INSERT INTO pibs (email, name, picture) VALUES ($1, $2, $3)
			ON CONFLICT (email) DO UPDATE SET picture = CASE WHEN EXCLUDED.picture != '' THEN EXCLUDED.picture ELSE pibs.picture END
			RETURNING `+cols, norm(email), name, picture))
		return err
	})
	return p, err
}

// SetPicture updates a Pib's Google profile picture URL.
func (s *Service) SetPicture(ctx context.Context, id int64, picture string) error {
	tag, err := s.db.Exec(ctx, "UPDATE pibs SET picture = $2 WHERE id = $1", id, picture)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// SetSprite updates a Pib's chosen custom character sprite ("" = default Brendan/May).
func (s *Service) SetSprite(ctx context.Context, id int64, sprite string) (Pib, error) {
	return scan(s.db.QueryRow(ctx, "UPDATE pibs SET sprite = $2 WHERE id = $1 RETURNING "+cols, id, sprite))
}

func (s *Service) Deny(ctx context.Context, email string) error {
	tag, err := s.db.Exec(ctx, "UPDATE access_requests SET status = 'denied' WHERE email = $1", norm(email))
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (s *Service) Seen(ctx context.Context, id int64) error {
	_, err := s.db.Exec(ctx, "UPDATE pibs SET last_seen_at = now() WHERE id = $1", id)
	return err
}

// modeRank orders the modes: a Pib may only move down (Nuzlocke, the Ultra Super Omega Archi Big-D
// Never Taxi Trainer, then Experienced, then Rookie), so nobody starts a Nuzlocke with a full bag.
var modeRank = map[string]int{"rookie": 0, "experienced": 1, "nuzlocke": 2}

// Rate is what a mode multiplies a Pib's turf points by, as they are earned: its weight in the war.
// Rookie less, Never Taxi more, Experienced and no mode yet as they are. After the run's game clear
// (cleared: the mode it was cleared in, runs.Run.ClearedMode) a Champion's weight follows that mode:
// Never Taxi ×1.6, Experienced ×1.2, Rookie ×1 (the Rookie became Experienced).
func Rate(mode, cleared string) float64 {
	switch cleared {
	case "nuzlocke":
		return 1.6
	case "experienced":
		return 1.2
	case "rookie":
		return 1
	}
	if mode == "rookie" {
		return 0.75
	}
	return PointsRate(mode, "")
}

// PointsRate is what a mode multiplies a Pib's Points by (never the Trainer Score): Rookies earn as
// much as Experienced Pibs, only their turf counts less; Never Taxi earns more of both until the
// game clear (cleared not ""), then ×1 like everyone.
func PointsRate(mode, cleared string) float64 {
	if mode == "nuzlocke" && cleared == "" {
		return 1.6
	}
	return 1
}

// ResetMode sets the Pib's mode whatever it was: the game's own changes, not the Pib's (a Never Taxi
// game over clears it to "", none chosen; a Rookie who beats the Champion becomes Experienced).
func (s *Service) ResetMode(ctx context.Context, id int64, mode string) (Pib, error) {
	if _, ok := modeRank[mode]; !ok && mode != "" {
		return Pib{}, ErrBadMode
	}
	return scan(s.db.QueryRow(ctx, "UPDATE pibs SET mode = nullif($2, '') WHERE id = $1 RETURNING "+cols, id, mode))
}

// SetMode sets the Pib's play mode: any first pick, then only down (ErrModeUp).
func (s *Service) SetMode(ctx context.Context, id int64, mode string) (Pib, error) {
	rank, ok := modeRank[mode]
	if !ok {
		return Pib{}, ErrBadMode
	}
	p, err := s.ByID(ctx, id)
	if err != nil {
		return Pib{}, err
	}
	if p.Mode != "" && rank > modeRank[p.Mode] {
		return Pib{}, ErrModeUp
	}
	return scan(s.db.QueryRow(ctx, "UPDATE pibs SET mode = $2 WHERE id = $1 RETURNING "+cols, id, mode))
}

// SetAdvice turns the Pib's battle advice on or off.
func (s *Service) SetAdvice(ctx context.Context, id int64, on bool) (Pib, error) {
	return scan(s.db.QueryRow(ctx, "UPDATE pibs SET advice = $2 WHERE id = $1 RETURNING "+cols, id, on))
}

// SetEmailAlerts turns the Pib's email digest of unread alerts on or off.
func (s *Service) SetEmailAlerts(ctx context.Context, id int64, on bool) error {
	tag, err := s.db.Exec(ctx, "UPDATE pibs SET email_alerts = $2 WHERE id = $1", id, on)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// Mailable gives the email of every Pib with email alerts on, by id.
func (s *Service) Mailable(ctx context.Context) (map[int64]string, error) {
	rows, err := s.db.Query(ctx, "SELECT id, email FROM pibs WHERE email_alerts")
	if err != nil {
		return nil, err
	}
	out := map[int64]string{}
	var id int64
	var email string
	_, err = pgx.ForEachRow(rows, []any{&id, &email}, func() error { out[id] = email; return nil })
	return out, err
}

// V2Scores gives each Pib's PPPPv2 Trainer Score, for those who had one.
func (s *Service) V2Scores(ctx context.Context) (map[int64]int, error) {
	rows, err := s.db.Query(ctx, "SELECT id, v2_trainer_score FROM pibs WHERE v2_trainer_score IS NOT NULL")
	if err != nil {
		return nil, err
	}
	out := map[int64]int{}
	var id int64
	var score int
	_, err = pgx.ForEachRow(rows, []any{&id, &score}, func() error { out[id] = score; return nil })
	return out, err
}

// v2Floors, v2Titles and v2Grades are PPPPv2's Trainer Score tiers (v2's TrainerScoring FLOOR, TITLE,
// GRADE): the lowest score of each, best first.
var (
	v2Floors = [8]int{920, 800, 600, 450, 300, 200, 100, 0}
	v2Titles = [8]string{"Pokémon Master", "Mt. Silver Legend", "Champion", "Elite Four", "Gym Leader", "Ace Trainer", "Bug Catcher", "Youngster"}
	v2Grades = [8]string{"S+", "S", "A", "B", "C", "D", "E", "F"}
)

// V2Tier is the title and grade PPPPv2 gave a Trainer Score: the v2 veteran tag's mark of honour.
func V2Tier(score int) (title, grade string) {
	t := 0
	for t < 7 && score < v2Floors[t] {
		t++
	}
	return v2Titles[t], v2Grades[t]
}

// ImportV2 reads "email,trainer_score" lines (PPPPv2's Trainer Scores) into the Pibs with those
// emails. A line that is not that (a header, say) or names no Pib is skipped; importing again
// overwrites.
func (s *Service) ImportV2(ctx context.Context, r io.Reader) (matched, skipped int, err error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	for {
		rec, rerr := cr.Read()
		if rerr == io.EOF {
			return matched, skipped, nil
		}
		if rerr != nil {
			return matched, skipped, fmt.Errorf("import v2: %w", rerr)
		}
		if len(rec) != 2 {
			skipped++
			continue
		}
		score, aerr := strconv.Atoi(strings.TrimSpace(rec[1]))
		if aerr != nil {
			skipped++
			continue
		}
		tag, xerr := s.db.Exec(ctx, "UPDATE pibs SET v2_trainer_score = $2 WHERE email = $1", norm(rec[0]), score)
		if xerr != nil {
			return matched, skipped, fmt.Errorf("import v2: %w", xerr)
		}
		if tag.RowsAffected() == 1 {
			matched++
		} else {
			skipped++
		}
	}
}
