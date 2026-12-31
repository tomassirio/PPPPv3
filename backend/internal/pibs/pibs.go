// Package pibs owns the Pibs (players) and the access requests of people not yet let in.
package pibs

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
)

type Role string

const (
	RolePib   Role = "pib"
	RoleAdmin Role = "admin"
)

type Origin string

const (
	OriginGoogle Origin = "google"
	OriginDev    Origin = "dev"
	OriginSeed   Origin = "seed"
)

type Pib struct {
	ID          int64      `json:"id"`
	Email       string     `json:"email"`
	Name        string     `json:"name"`
	Picture     string     `json:"picture,omitempty"` // what everyone sees: Photo, or a Pokémon (avatar.go)
	Photo       string     `json:"photo,omitempty"`   // Google profile picture URL ("" = none)
	Sprite      string     `json:"sprite,omitempty"`  // custom character sprite id ("" = default Brendan/May)
	Role        Role       `json:"role"`
	Origin      Origin     `json:"origin"`
	DefectedAt  *time.Time `json:"defectedAt,omitempty"`  // last side switch: the Defector tag
	Handle      string     `json:"handle"`                // for @mentions and name tags; unique, case-blind
	MutedUntil  *time.Time `json:"mutedUntil,omitempty"`  // an admin's mute: no chat lines, no notes
	EmailAlerts bool       `json:"emailAlerts"`           // a digest of unread alerts by email (Settings)
	Mode        string     `json:"mode"`                  // "rookie", "experienced" or "nuzlocke"; "" until picked on /mode
	Advice      bool       `json:"advice"`                // battle advice for a Rookie (Settings); on by default
	Toured      bool       `json:"toured"`                // saw or skipped the first day tour (ev:player's toured)
	Avatar      string     `json:"avatar"`                // what they picked: see avatar.go
	AlertsOff   []string   `json:"alertsOff"`             // alert kinds the Pib turned off (Settings): never stored nor pushed
	EarlyAccess bool       `json:"earlyAccess,omitempty"` // invited alpha tester: may pass the Coming Soon launch gate
}

// CanPassGate says whether the Pib may sign in and play while the Coming Soon launch gate is closed.
func (p Pib) CanPassGate() bool { return p.Role == RoleAdmin || p.EarlyAccess }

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
	ErrModeUp      = errors.New("modes only go down: USOABDNTT, then Experienced, then Rookie")
)

type Service struct {
	db *pgxpool.Pool
	// Player appends an ev:player event and waits for the pibs reader to apply it (app wires it);
	// nil: applied at once (tests, tools).
	Player func(context.Context, events.Event) error
	// Admin appends an ev:admin event (a mute, v2's Trainer Scores) and waits for the pibs reader to
	// apply it (app wires it); nil: applied at once (tests, tools).
	Admin func(context.Context, events.Event) error
}

func New(db *pgxpool.Pool) *Service { return &Service{db: db} }

func norm(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

var cols = `id, email, name, ` + pictureCol + `, picture,
	sprite, role, origin, defected_at, handle, muted_until, email_alerts, coalesce(mode, ''), advice, toured_at IS NOT NULL, avatar, alerts_off, early_access`

func scan(row pgx.Row) (Pib, error) {
	var p Pib
	err := row.Scan(&p.ID, &p.Email, &p.Name, &p.Picture, &p.Photo, &p.Sprite, &p.Role, &p.Origin, &p.DefectedAt, &p.Handle, &p.MutedUntil, &p.EmailAlerts, &p.Mode, &p.Advice, &p.Toured, &p.Avatar, &p.AlertsOff, &p.EarlyAccess)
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

// validHandle says whether h may be a handle: the shape, not a mass mention's name, and not "__…"
// (a replay's placeholder, see Reset).
func validHandle(h string) bool {
	return handleRe.MatchString(h) && !strings.EqualFold(h, "team") && !strings.EqualFold(h, "all") && !strings.HasPrefix(h, "__")
}

func (s *Service) do(ctx context.Context, e events.Event) error {
	return events.Do(ctx, s.db, s.Player, Apply, e)
}

// SetHandle changes a Pib's handle (new Pibs get one from their name, in the database).
func (s *Service) SetHandle(ctx context.Context, id int64, handle string) (Pib, error) {
	if !validHandle(handle) {
		return Pib{}, ErrBadHandle
	}
	var taken bool
	if err := s.db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pibs WHERE lower(handle) = lower($2) AND id <> $1)", id, handle).Scan(&taken); err != nil {
		return Pib{}, err
	}
	if taken {
		return Pib{}, ErrHandleTaken
	}
	if err := s.do(ctx, events.Event{Kind: "handle", Pib: id, Data: events.Data(map[string]string{"handle": handle})}); err != nil {
		return Pib{}, err
	}
	p, err := s.ByID(ctx, id)
	if err == nil && p.Handle != handle { // taken in the same instant: the first one has it
		return p, ErrHandleTaken
	}
	return p, err
}

// Mute keeps a Pib from sending lines and leaving notes for d from now; 0 lifts it.
func (s *Service) Mute(ctx context.Context, by, id int64, d time.Duration) (Pib, error) {
	if _, err := s.ByID(ctx, id); err != nil {
		return Pib{}, err
	}
	now := time.Now()
	var until *time.Time
	if d > 0 {
		t := now.Add(d)
		until = &t
	}
	if err := events.Do(ctx, s.db, s.Admin, Apply, events.Event{At: now, Kind: "muted", Pib: id,
		Data: events.Data(map[string]any{"until": until, "by": by})}); err != nil {
		return Pib{}, err
	}
	return s.ByID(ctx, id)
}

// SetEarlyAccess grants or revokes alpha access past the Coming Soon launch gate (ev:admin).
func (s *Service) SetEarlyAccess(ctx context.Context, by, id int64, on bool) (Pib, error) {
	if _, err := s.ByID(ctx, id); err != nil {
		return Pib{}, err
	}
	if err := events.Do(ctx, s.db, s.Admin, Apply, events.Event{Kind: "early_access", Pib: id,
		Data: events.Data(map[string]any{"on": on, "by": by})}); err != nil {
		return Pib{}, err
	}
	return s.ByID(ctx, id)
}

// Invite pre-creates a Google-origin Pib for email (or finds an existing one) and optionally grants
// alpha access past the Coming Soon launch gate.
func (s *Service) Invite(ctx context.Context, by int64, email string, earlyAccess bool) (Pib, error) {
	e := norm(email)
	if !strings.Contains(e, "@") {
		return Pib{}, errors.New("enter an email address")
	}
	p, err := s.ByEmail(ctx, e)
	if errors.Is(err, ErrNotFound) {
		name, _, _ := strings.Cut(e, "@")
		id, uuid, err := s.nextID(ctx)
		if err != nil {
			return Pib{}, err
		}
		if err := s.do(ctx, events.Event{Kind: "joined", Pib: id, UUID: uuid,
			Data: events.Data(joined{ID: id, UUID: uuid, Email: e, Name: name, Origin: OriginGoogle})}); err != nil {
			return Pib{}, err
		}
		p, err = s.ByEmail(ctx, e)
		if err != nil {
			return Pib{}, err
		}
	} else if err != nil {
		return Pib{}, err
	}
	if earlyAccess && !p.EarlyAccess {
		return s.SetEarlyAccess(ctx, by, p.ID, true)
	}
	return p, nil
}

// Ensure returns the Pib with this email, creating it if missing (ev:player's joined). Only the dev
// login uses it.
func (s *Service) Ensure(ctx context.Context, email, name string) (Pib, error) {
	if p, err := s.ByEmail(ctx, email); !errors.Is(err, ErrNotFound) {
		return p, err
	}
	id, uuid, err := s.nextID(ctx)
	if err != nil {
		return Pib{}, err
	}
	if err := s.do(ctx, events.Event{Kind: "joined", Pib: id, UUID: uuid, Data: events.Data(joined{ID: id, UUID: uuid, Email: norm(email), Name: name, Origin: OriginDev})}); err != nil {
		return Pib{}, err
	}
	return s.ByEmail(ctx, email)
}

// nextID reserves a Pib's id and makes its uuid: the event that creates it carries them, so a
// replay into emptied tables gives it the same.
func (s *Service) nextID(ctx context.Context) (id int64, uuid string, err error) {
	err = s.db.QueryRow(ctx, "SELECT nextval(pg_get_serial_sequence('pibs', 'id')), gen_random_uuid()::text").Scan(&id, &uuid)
	return id, uuid, err
}

// SeedAdmins makes each email an admin, creating the Pib (named after the email's local part) if
// needed: ev:player's joined, for those not admins yet.
func (s *Service) SeedAdmins(ctx context.Context, emails []string) error {
	for _, e := range emails {
		if e = norm(e); e == "" {
			continue
		}
		if p, err := s.ByEmail(ctx, e); err == nil && p.Role == RoleAdmin {
			continue
		} else if err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
		name, _, _ := strings.Cut(e, "@")
		id, uuid, err := s.nextID(ctx)
		if err != nil {
			return err
		}
		if err := s.do(ctx, events.Event{Kind: "joined", Pib: id, UUID: uuid, Data: events.Data(joined{ID: id, UUID: uuid, Email: e, Name: name, Admin: true})}); err != nil {
			return err
		}
	}
	return nil
}

// RequestAccess records a request; asking again changes nothing (a denied one stays denied).
func (s *Service) RequestAccess(ctx context.Context, email, name, picture string) error {
	var asked bool
	if err := s.db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM access_requests WHERE email = $1)", norm(email)).Scan(&asked); err != nil || asked {
		return err
	}
	return s.do(ctx, events.Event{Kind: "access_asked", Data: events.Data(access{Email: norm(email), Name: name, Picture: picture})})
}

// request says whether there is an access request from email (Approve and Deny: ErrNotFound).
func (s *Service) request(ctx context.Context, email string) error {
	var ok bool
	if err := s.db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM access_requests WHERE email = $1)", norm(email)).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	return nil
}

func (s *Service) PendingRequests(ctx context.Context) ([]AccessRequest, error) {
	rows, err := s.db.Query(ctx, `SELECT email, name, picture, status, created_at FROM access_requests
		WHERE status = 'pending' ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[AccessRequest])
}

// Approve lets the requester in: the request is marked approved and the Pib created, together
// (ev:player's access_approved).
func (s *Service) Approve(ctx context.Context, email string) (Pib, error) {
	if err := s.request(ctx, email); err != nil {
		return Pib{}, err
	}
	id, uuid, err := s.nextID(ctx)
	if err != nil {
		return Pib{}, err
	}
	if err := s.do(ctx, events.Event{Kind: "access_approved", Pib: id, UUID: uuid, Data: events.Data(access{ID: id, UUID: uuid, Email: norm(email)})}); err != nil {
		return Pib{}, err
	}
	return s.ByEmail(ctx, email)
}

// SetPicture updates a Pib's Google profile picture URL.
func (s *Service) SetPicture(ctx context.Context, id int64, picture string) error {
	tag, err := s.db.Exec(ctx, "UPDATE pibs SET picture = $2 WHERE id = $1", id, picture)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// SetOrigin records how a Pib signed in (e.g. upgrading a dev-created account to google on real OAuth).
func (s *Service) SetOrigin(ctx context.Context, id int64, origin Origin) error {
	tag, err := s.db.Exec(ctx, "UPDATE pibs SET origin = $2 WHERE id = $1", id, origin)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// Toured marks the first day tour seen (done or skipped): an ev:player event the first time only.
func (s *Service) Toured(ctx context.Context, id int64) (Pib, error) {
	p, err := s.ByID(ctx, id)
	if err != nil || p.Toured {
		return p, err
	}
	if err := s.do(ctx, events.Event{Kind: "toured", Pib: id, Data: events.Data(struct{}{})}); err != nil {
		return Pib{}, err
	}
	return s.ByID(ctx, id)
}

// SetSprite updates a Pib's chosen custom character sprite ("" = default Brendan/May).
func (s *Service) SetSprite(ctx context.Context, id int64, sprite string) (Pib, error) {
	if err := s.do(ctx, events.Event{Kind: "sprite", Pib: id, Data: events.Data(map[string]string{"sprite": sprite})}); err != nil {
		return Pib{}, err
	}
	return s.ByID(ctx, id)
}

func (s *Service) Deny(ctx context.Context, email string) error {
	if err := s.request(ctx, email); err != nil {
		return err
	}
	return s.do(ctx, events.Event{Kind: "access_denied", Data: events.Data(access{Email: norm(email)})})
}

func (s *Service) Seen(ctx context.Context, id int64) error {
	_, err := s.db.Exec(ctx, "UPDATE pibs SET last_seen_at = now() WHERE id = $1", id)
	return err
}

// modeRank orders the modes: a Pib may only move down (Nuzlocke, the Ultra Super Omega Archi Big-D
// USOABDNTT, then Experienced, then Rookie), so nobody starts a Nuzlocke with a full bag.
var modeRank = map[string]int{"rookie": 0, "experienced": 1, "nuzlocke": 2}

// Rate is what a mode multiplies a Pib's turf points by, as they are earned: its weight in the war.
// Rookie less, USOABDNTT more, Experienced and no mode yet as they are. After the run's game clear
// (cleared: the mode it was cleared in, runs.Run.ClearedMode) a Champion's weight follows that mode:
// USOABDNTT ×1.6, Experienced ×1.2, Rookie ×1 (the Rookie became Experienced).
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
// much as Experienced Pibs, only their turf counts less; USOABDNTT earns more of both until the
// game clear (cleared not ""), then ×1 like everyone.
func PointsRate(mode, cleared string) float64 {
	if mode == "nuzlocke" && cleared == "" {
		return 1.6
	}
	return 1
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
	if err := s.do(ctx, events.Event{Kind: "mode", Pib: id, Data: events.Data(map[string]string{"mode": mode})}); err != nil {
		return Pib{}, err
	}
	return s.ByID(ctx, id)
}

// ErrIntoNuzlocke refuses an admin's move into USOABDNTT: its rules judge a game from its start.
var ErrIntoNuzlocke = errors.New("only a new run can be USOABDNTT: its rules judge the game from its start")

// AdminMode is an admin's (by) override of the Pib's mode (ev:admin): any way between Rookie and
// Experienced, and out of USOABDNTT; never into it (ErrIntoNuzlocke).
func (s *Service) AdminMode(ctx context.Context, by, id int64, mode string) (Pib, error) {
	if _, ok := modeRank[mode]; !ok {
		return Pib{}, ErrBadMode
	}
	p, err := s.ByID(ctx, id)
	if err != nil {
		return Pib{}, err
	}
	if mode == "nuzlocke" && p.Mode != "nuzlocke" {
		return Pib{}, ErrIntoNuzlocke
	}
	if err := events.Do(ctx, s.db, s.Admin, Apply, events.Event{Kind: "mode", Pib: id,
		Data: events.Data(map[string]any{"mode": mode, "by": by})}); err != nil {
		return Pib{}, err
	}
	return s.ByID(ctx, id)
}

// SetAdvice turns the Pib's battle advice on or off.
func (s *Service) SetAdvice(ctx context.Context, id int64, on bool) (Pib, error) {
	return scan(s.db.QueryRow(ctx, "UPDATE pibs SET advice = $2 WHERE id = $1 RETURNING "+cols, id, on))
}

// SetAlertsOff sets the alert kinds the Pib turned off (alerts checks them; Quiet).
func (s *Service) SetAlertsOff(ctx context.Context, id int64, kinds []string) (Pib, error) {
	if kinds == nil {
		kinds = []string{}
	}
	if err := s.do(ctx, events.Event{Kind: "alerts_off", Pib: id, Data: events.Data(map[string][]string{"off": kinds})}); err != nil {
		return Pib{}, err
	}
	return s.ByID(ctx, id)
}

// Quiet says whether the Pib turned alerts of kind off.
func (s *Service) Quiet(ctx context.Context, id int64, kind string) (bool, error) {
	var off bool
	err := s.db.QueryRow(ctx, "SELECT $2 = ANY(alerts_off) FROM pibs WHERE id = $1", id, kind).Scan(&off)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return off, err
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
// emails, as one ev:admin event. A line that is not that (a header, say) or names no Pib is skipped;
// importing again overwrites.
func (s *Service) ImportV2(ctx context.Context, r io.Reader) (matched, skipped int, err error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	var scores []v2Score
	var who []int64 // the Pibs it is about (the admin's history of each)
	for {
		rec, rerr := cr.Read()
		if rerr == io.EOF {
			break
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
		p, err := s.ByEmail(ctx, rec[0])
		if errors.Is(err, ErrNotFound) {
			skipped++
			continue
		} else if err != nil {
			return matched, skipped, fmt.Errorf("import v2: %w", err)
		}
		scores, who = append(scores, v2Score{norm(rec[0]), score}), append(who, p.ID)
		matched++
	}
	if len(scores) == 0 {
		return matched, skipped, nil
	}
	err = events.Do(ctx, s.db, s.Admin, Apply, events.Event{Kind: "v2_scores", Data: events.Data(map[string]any{"scores": scores, "pibs": who})})
	if err != nil {
		return 0, skipped, fmt.Errorf("import v2: %w", err)
	}
	return matched, skipped, nil
}

// v2Score is one line of an import: [email, score].
type v2Score struct {
	Email string
	Score int
}

func (v v2Score) MarshalJSON() ([]byte, error) { return json.Marshal([]any{v.Email, v.Score}) }

func (v *v2Score) UnmarshalJSON(b []byte) error {
	return json.Unmarshal(b, &[]any{&v.Email, &v.Score})
}
