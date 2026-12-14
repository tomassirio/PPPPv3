// Package mentor is Mentors and gifts for Rookies (spec 2026-12-12-gifts-design): an Experienced or
// Never Taxi Pib picks one Rookie of their side as their pupil, earns a share of the pupil's Points
// (score pays it, asking Mentors), and sends them gifts from a weekly allowance into the in-game PC
// (app delivers them through fleet, with the daily report's).
package mentor

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

const (
	MaxMentors  = 2                  // a Rookie's mentors at most
	PerWeek     = 3                  // gifts a mentor sends a week (Monday 00:00 in the turf time zone)
	SwitchEvery = 7 * 24 * time.Hour // a mentor picks a pupil at most this often
)

var (
	ErrNotMentor  = errors.New("only Experienced and Never Taxi players can mentor")
	ErrNoRun      = errors.New("start a run first")
	ErrNotRookie  = errors.New("they are not a Rookie")
	ErrOtherSide  = errors.New("they are not on your side")
	ErrPupilNoRun = errors.New("they have no run yet")
	ErrFull       = errors.New("they have 2 mentors already")
	ErrSwitched   = errors.New("you can pick a new pupil once every 7 days")
	ErrNoPupil    = errors.New("pick a pupil first")
	ErrBadGift    = errors.New("no such gift")
	ErrOnce       = errors.New("you sent them that one already")
	ErrAllowance  = errors.New("you sent your 3 gifts this week")
)

// Gift is an entry of the list mentors send from. The client names its ID, never an item or a count.
// Item ids from pret's include/constants/items.h, the same in Ruby, Sapphire and Emerald.
type Gift struct {
	ID   string `json:"id"`
	Item uint16 `json:"-"`
	Qty  uint16 `json:"qty"`
	Name string `json:"name"` // the item: "Rare Candy"
	What string `json:"-"`    // the gift in a sentence: "3 Rare Candies"
	Why  string `json:"why"`
	Once bool   `json:"once,omitempty"` // once per pupil
}

var List = []Gift{
	{ID: "rare-candy", Item: 68, Qty: 3, Name: "Rare Candy", What: "3 Rare Candies", Why: "Levels up any Pokémon by one"},
	{ID: "ultra-ball", Item: 2, Qty: 5, Name: "Ultra Ball", What: "5 Ultra Balls", Why: "Catches better than a Great Ball"},
	{ID: "full-restore", Item: 19, Qty: 2, Name: "Full Restore", What: "2 Full Restores", Why: "Heals all HP and any status"},
	{ID: "max-revive", Item: 25, Qty: 2, Name: "Max Revive", What: "2 Max Revives", Why: "Brings back a fainted Pokémon at full HP"},
	{ID: "pp-up", Item: 69, Qty: 1, Name: "PP Up", What: "a PP Up", Why: "A move gets more PP, for good"},
	{ID: "fire-stone", Item: 95, Qty: 1, Name: "Fire Stone", What: "a Fire Stone", Why: "Evolves Vulpix, Growlithe, Eevee"},
	{ID: "water-stone", Item: 97, Qty: 1, Name: "Water Stone", What: "a Water Stone", Why: "Evolves Poliwhirl, Staryu, Lombre, Eevee"},
	{ID: "thunder-stone", Item: 96, Qty: 1, Name: "Thunderstone", What: "a Thunderstone", Why: "Evolves Pikachu, Eevee"},
	{ID: "leaf-stone", Item: 98, Qty: 1, Name: "Leaf Stone", What: "a Leaf Stone", Why: "Evolves Gloom, Nuzleaf, Exeggcute"},
	{ID: "moon-stone", Item: 94, Qty: 1, Name: "Moon Stone", What: "a Moon Stone", Why: "Evolves Clefairy, Jigglypuff, Skitty"},
	{ID: "exp-share", Item: 182, Qty: 1, Name: "Exp. Share", What: "an Exp. Share", Why: "The holder gets Exp. without battling", Once: true},
	{ID: "lucky-egg", Item: 197, Qty: 1, Name: "Lucky Egg", What: "a Lucky Egg", Why: "The holder earns 1.5× Exp.", Once: true},
}

func giftOf(id string) (Gift, bool) {
	for _, g := range List {
		if g.ID == id {
			return g, true
		}
	}
	return Gift{}, false
}

// WeekStart is Monday 00:00 of t's week in loc: when the allowance starts again.
func WeekStart(t time.Time, loc *time.Location) time.Time {
	t = t.In(loc)
	y, m, d := t.Date()
	return time.Date(y, m, d-(int(t.Weekday())+6)%7, 0, 0, 0, 0, loc)
}

// Mentor is a live pupil's mentor: their pib and their run (the bonus is paid into it).
type Mentor struct{ Pib, Run int64 }

// Who is a Pib in the views.
type Who struct {
	Pib    int64  `json:"pib"`
	Name   string `json:"name"`
	Handle string `json:"handle"`
}

// Sent is a gift a mentor sent: State "waiting" (for the pupil to play), "full" (their PC was) or
// "delivered" (in their PC).
type Sent struct {
	ID    int64     `json:"id"`
	What  string    `json:"what"`
	To    string    `json:"to"`
	At    time.Time `json:"at"`
	State string    `json:"state"`
}

// Offer is a gift of the list for the mentor's pupil; Used: a once-only gift they sent them already.
type Offer struct {
	Gift
	Used bool `json:"used"`
}

// View is the Mentor panel and the Rookie's "Your mentors" box (GET /api/v1/mentor).
type View struct {
	Can      string           `json:"can"` // why you cannot mentor; "" you can
	Pupil    *Who             `json:"pupil"`
	SwitchAt *time.Time       `json:"switchAt"` // when you may pick another pupil; null: now
	Sent     int              `json:"sent"`     // gifts this week
	PerWeek  int              `json:"perWeek"`
	Gifts    []Offer          `json:"gifts"`
	Week     []Sent           `json:"week"` // this week's gifts, newest first
	Bonus    int              `json:"bonus"`
	Mentors  []Who            `json:"mentors"` // a Rookie's own
	Rookies  map[int64]string `json:"rookies"` // the Rookies of your side: "" you may mentor them, "full", "switched"
}

// Parcel is a gift on its way into a pupil's PC.
type Parcel struct {
	ID   int64
	Item uint16
	Qty  uint16
	Name string // the item
	From string // the mentor's name
}

type Service struct {
	db   *pgxpool.Pool
	runs *runs.Service
	pibs *pibs.Service
	loc  *time.Location

	Now   func() time.Time
	Bonus func(ctx context.Context, pib int64) (int, error)            // the mentor bonus pib earned (score.MentorBonus); nil: 0
	Alert func(ctx context.Context, pib int64, text, ref string) error // a mentor alert on pib's bell
	// Player and Delivery append an ev:player (picks, drops, gifts sent) or ev:delivery (a gift's
	// outcome) event and wait for the mentor reader to apply it (app wires them); nil: applied at once.
	Player, Delivery func(context.Context, events.Event) error
}

// New makes the service; loc is the turf's time zone (PPPP_TURF_TZ), where the week starts.
func New(db *pgxpool.Pool, r *runs.Service, p *pibs.Service, loc *time.Location) *Service {
	return &Service{db: db, runs: r, pibs: p, loc: loc, Now: time.Now}
}

func canMentor(mode string) bool { return mode == "experienced" || mode == "nuzlocke" }

type pair struct{ mentor, mentorRun, pupil, pupilRun int64 }

// live says whether a pair still holds: both runs the active ones, the mentor still not a Rookie.
func (s *Service) live(ctx context.Context, p pair) (bool, error) {
	for _, x := range [][2]int64{{p.mentor, p.mentorRun}, {p.pupil, p.pupilRun}} {
		r, err := s.runs.Current(ctx, x[0])
		if errors.Is(err, runs.ErrNoRun) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if r.ID != x[1] {
			return false, nil
		}
	}
	m, err := s.pibs.ByID(ctx, p.mentor)
	return err == nil && canMentor(m.Mode), err
}

// pairs is the live pairs where col (mentor_id or pupil_id) is pib.
func (s *Service) pairs(ctx context.Context, col string, pib int64) ([]pair, error) {
	rows, err := s.db.Query(ctx, `SELECT mentor_id, mentor_run, pupil_id, pupil_run FROM mentors
		WHERE pupil_id IS NOT NULL AND `+col+` = $1 ORDER BY mentor_id`, pib)
	if err != nil {
		return nil, err
	}
	all, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (p pair, err error) {
		err = r.Scan(&p.mentor, &p.mentorRun, &p.pupil, &p.pupilRun)
		return p, err
	})
	if err != nil {
		return nil, err
	}
	out := []pair{}
	for _, p := range all {
		ok, err := s.live(ctx, p)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, p)
		}
	}
	return out, nil
}

// Mentors is pupil's mentors now, with their runs.
func (s *Service) Mentors(ctx context.Context, pupil int64) ([]Mentor, error) {
	ps, err := s.pairs(ctx, "pupil_id", pupil)
	if err != nil {
		return nil, fmt.Errorf("mentors: %w", err)
	}
	out := make([]Mentor, len(ps))
	for i, p := range ps {
		out[i] = Mentor{p.mentor, p.mentorRun}
	}
	return out, nil
}

// MentorIDs is pupil's mentors' pibs (Help me's alert words); none on an error, logged.
func (s *Service) MentorIDs(ctx context.Context, pupil int64) []int64 {
	ms, err := s.Mentors(ctx, pupil)
	if err != nil {
		slog.Error("mentor ids", "pupil", pupil, "err", err)
	}
	out := make([]int64, len(ms))
	for i, m := range ms {
		out[i] = m.Pib
	}
	return out
}

// pupilOf is mentor's live pair; ok false without one.
func (s *Service) pupilOf(ctx context.Context, mentor int64) (pair, bool, error) {
	ps, err := s.pairs(ctx, "mentor_id", mentor)
	if err != nil || len(ps) == 0 {
		return pair{}, false, err
	}
	return ps[0], true, nil
}

// Pick makes pupil mentor's one pupil: a Rookie of their side with fewer than MaxMentors, at most
// once per SwitchEvery (the first pick any time). Picking the pupil they have changes nothing.
func (s *Service) Pick(ctx context.Context, mentor, pupil int64) error {
	m, err := s.pibs.ByID(ctx, mentor)
	if err != nil {
		return fmt.Errorf("pick: %w", err)
	}
	if !canMentor(m.Mode) {
		return ErrNotMentor
	}
	mr, err := s.runs.Current(ctx, mentor)
	if errors.Is(err, runs.ErrNoRun) {
		return ErrNoRun
	}
	if err != nil {
		return fmt.Errorf("pick: %w", err)
	}
	p, err := s.pibs.ByID(ctx, pupil)
	if errors.Is(err, pibs.ErrNotFound) || err == nil && p.Mode != "rookie" {
		return ErrNotRookie
	}
	if err != nil {
		return fmt.Errorf("pick: %w", err)
	}
	pr, err := s.runs.Current(ctx, pupil)
	if errors.Is(err, runs.ErrNoRun) {
		return ErrPupilNoRun
	}
	if err == nil && pr.Side != mr.Side {
		return ErrOtherSide
	}
	if err != nil {
		return fmt.Errorf("pick: %w", err)
	}
	// Read through the pool before the transaction opens, not during it. Under the lock the count is
	// checked again in SQL: the live mentors read here, plus any picked since.
	now := s.Now()
	cur, ok, err := s.pupilOf(ctx, mentor)
	if err != nil {
		return fmt.Errorf("pick: %w", err)
	}
	if ok && cur.pupil == pupil {
		return nil
	}
	live := []int64{}
	ms, err := s.Mentors(ctx, pupil)
	if err != nil {
		return fmt.Errorf("pick: %w", err)
	}
	for _, m := range ms {
		live = append(live, m.Pib)
	}
	var picked time.Time
	err = s.db.QueryRow(ctx, "SELECT picked_at FROM mentors WHERE mentor_id = $1", mentor).Scan(&picked)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("pick: %w", err)
	}
	if err == nil && now.Before(picked.Add(SwitchEvery)) {
		return ErrSwitched
	}
	d := pairPicked{Pupil: pupil, MentorRun: mr.ID, PupilRun: pr.ID, Live: live}
	if n, err := countOthers(ctx, s.db, mentor, d, now); err != nil || n >= MaxMentors {
		return cmp.Or(err, ErrFull)
	}
	if err := events.Do(ctx, s.db, s.Player, Apply, events.Event{At: now, Kind: "mentor_picked", Pib: mentor, Data: events.Data(d)}); err != nil {
		return fmt.Errorf("pick: %w", err)
	}
	var got *int64
	if err := s.db.QueryRow(ctx, "SELECT pupil_id FROM mentors WHERE mentor_id = $1", mentor).Scan(&got); err != nil {
		return fmt.Errorf("pick: %w", err)
	}
	if got == nil || *got != pupil { // another mentor picked them in the same instant
		return ErrFull
	}
	return nil
}

// Drop ends pupil's pairing with mentor (the Rookie's choice, any time); none is no error.
func (s *Service) Drop(ctx context.Context, pupil, mentor int64) error {
	err := events.Do(ctx, s.db, s.Player, Apply, events.Event{At: s.Now(), Kind: "mentor_dropped", Pib: pupil,
		Data: events.Data(map[string]int64{"mentor": mentor})})
	if err != nil {
		return fmt.Errorf("drop mentor: %w", err)
	}
	return nil
}

func state(delivered, full bool) string {
	switch {
	case delivered:
		return "delivered"
	case full:
		return "full"
	}
	return "waiting"
}

// Send sends gift id of the list to mentor's pupil, from this week's allowance; a once-only gift once
// per pupil.
func (s *Service) Send(ctx context.Context, mentor int64, id string) (Sent, error) {
	g, ok := giftOf(id)
	if !ok {
		return Sent{}, ErrBadGift
	}
	p, ok, err := s.pupilOf(ctx, mentor)
	if err != nil {
		return Sent{}, fmt.Errorf("send gift: %w", err)
	}
	if !ok {
		return Sent{}, ErrNoPupil
	}
	to, err := s.pibs.ByID(ctx, p.pupil)
	if err != nil {
		return Sent{}, fmt.Errorf("send gift: %w", err)
	}
	now := s.Now()
	sent := Sent{What: g.What, To: to.Name, At: now, State: "waiting"}
	d := giftSent{Pupil: p.pupil, Gift: g.ID, Item: g.Item, Qty: g.Qty, Week: WeekStart(now, s.loc)}
	if n, once, err := allowance(ctx, s.db, mentor, d); err != nil {
		return Sent{}, fmt.Errorf("send gift: %w", err)
	} else if n >= PerWeek {
		return Sent{}, ErrAllowance
	} else if once {
		return Sent{}, ErrOnce
	}
	if err := s.db.QueryRow(ctx, "SELECT nextval(pg_get_serial_sequence('mentor_gifts', 'id'))").Scan(&d.ID); err != nil {
		return Sent{}, fmt.Errorf("send gift: %w", err)
	}
	if err := events.Do(ctx, s.db, s.Player, Apply, events.Event{At: now, Kind: "mentor_gift", Pib: mentor, Data: events.Data(d)}); err != nil {
		return Sent{}, fmt.Errorf("send gift: %w", err)
	}
	var in bool
	if err := s.db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM mentor_gifts WHERE id = $1)", d.ID).Scan(&in); err != nil {
		return Sent{}, fmt.Errorf("send gift: %w", err)
	}
	if !in { // two at once: the allowance was used meanwhile
		return Sent{}, ErrAllowance
	}
	sent.ID = d.ID
	return sent, nil
}

// Pending is the gifts on their way into pupil's PC, oldest first (sent before a pairing ended, too).
func (s *Service) Pending(ctx context.Context, pupil int64) ([]Parcel, error) {
	rows, err := s.db.Query(ctx, "SELECT id, mentor_id, gift, item, qty FROM mentor_gifts WHERE pupil_id = $1 AND delivered_at IS NULL ORDER BY id", pupil)
	if err != nil {
		return nil, fmt.Errorf("mentor gifts: %w", err)
	}
	var out []Parcel
	var mentor int64
	var p Parcel
	var id string
	_, err = pgx.ForEachRow(rows, []any{&p.ID, &mentor, &id, &p.Item, &p.Qty}, func() error {
		g, _ := giftOf(id)
		m, err := s.pibs.ByID(ctx, mentor)
		p.Name, p.From = g.Name, m.Name
		out = append(out, p)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("mentor gifts: %w", err)
	}
	return out, nil
}

// Full marks gift id as waiting for room in its pupil's PC (ev:delivery), once.
func (s *Service) Full(ctx context.Context, id int64) error {
	var pupil int64
	var full bool
	if err := s.db.QueryRow(ctx, "SELECT pupil_id, full_at IS NOT NULL FROM mentor_gifts WHERE id = $1", id).Scan(&pupil, &full); err != nil || full {
		return err
	}
	return s.delivery(ctx, "full", pupil, id, "")
}

// Failed records that writing gift id into its pupil's game failed (ev:delivery); it stays pending.
func (s *Service) Failed(ctx context.Context, id int64, why error) error {
	var pupil int64
	if err := s.db.QueryRow(ctx, "SELECT pupil_id FROM mentor_gifts WHERE id = $1", id).Scan(&pupil); err != nil {
		return err
	}
	return s.delivery(ctx, "failed", pupil, id, why.Error())
}

func (s *Service) delivery(ctx context.Context, kind string, pupil, id int64, why string) error {
	d := map[string]any{"what": "mentor_gift", "id": id}
	if why != "" {
		d["error"] = why
	}
	if err := events.Do(ctx, s.db, s.Delivery, Apply, events.Event{At: s.Now(), Kind: kind, Pib: pupil, Data: events.Data(d)}); err != nil {
		return fmt.Errorf("mentor gift %s: %w", kind, err)
	}
	return nil
}

// Delivered marks gift id as in its pupil's PC (ev:delivery) and rings both bells, once.
func (s *Service) Delivered(ctx context.Context, id int64) error {
	var mentor, pupil int64
	var gid string
	var done bool
	err := s.db.QueryRow(ctx, "SELECT mentor_id, pupil_id, gift, delivered_at IS NOT NULL FROM mentor_gifts WHERE id = $1", id).
		Scan(&mentor, &pupil, &gid, &done)
	if errors.Is(err, pgx.ErrNoRows) || done {
		return nil
	}
	if err != nil {
		return fmt.Errorf("mentor gift delivered: %w", err)
	}
	if err := s.delivery(ctx, "delivered", pupil, id, ""); err != nil {
		return err
	}
	// From here the gift is in: a failed lookup or alert is logged, never an error.
	m, err := s.pibs.ByID(ctx, mentor)
	if err != nil {
		slog.Error("mentor gift: mentor", "gift", id, "err", err)
		return nil
	}
	p, err := s.pibs.ByID(ctx, pupil)
	if err != nil {
		slog.Error("mentor gift: pupil", "gift", id, "err", err)
		return nil
	}
	g, _ := giftOf(gid)
	them := "them"
	if g.Qty == 1 {
		them = "it"
	}
	for _, a := range []struct {
		pib       int64
		text, ref string
	}{
		{pupil, m.Name + " sent you " + g.What + ". Pick " + them + " up at any Pokémon Center PC.", "gift:" + strconv.FormatInt(mentor, 10)},
		{mentor, "Your gift reached " + p.Name, "reached:" + strconv.FormatInt(pupil, 10)},
	} {
		if err := s.Alert(ctx, a.pib, a.text, a.ref); err != nil {
			slog.Error("mentor gift: alert", "pib", a.pib, "err", err)
		}
	}
	return nil
}

func who(p pibs.Pib) Who { return Who{Pib: p.ID, Name: p.Name, Handle: p.Handle} }

// View is me's Mentor panel (Experienced and Never Taxi) or "Your mentors" (a Rookie).
// ponytail: a few queries per Rookie of the side; one batch when sides grow past a few dozen.
func (s *Service) View(ctx context.Context, me int64) (View, error) {
	v := View{PerWeek: PerWeek, Gifts: []Offer{}, Week: []Sent{}, Mentors: []Who{}, Rookies: map[int64]string{}}
	fail := func(err error) (View, error) { return View{}, fmt.Errorf("mentor view: %w", err) }
	p, err := s.pibs.ByID(ctx, me)
	if err != nil {
		return fail(err)
	}
	r, err := s.runs.Current(ctx, me)
	if errors.Is(err, runs.ErrNoRun) {
		v.Can = ErrNoRun.Error()
		return v, nil
	}
	if err != nil {
		return fail(err)
	}
	if !canMentor(p.Mode) {
		v.Can = ErrNotMentor.Error()
		ms, err := s.Mentors(ctx, me)
		if err != nil {
			return fail(err)
		}
		for _, m := range ms {
			mp, err := s.pibs.ByID(ctx, m.Pib)
			if err != nil {
				return fail(err)
			}
			v.Mentors = append(v.Mentors, who(mp))
		}
		return v, nil
	}
	now := s.Now()
	var picked time.Time
	if err := s.db.QueryRow(ctx, "SELECT picked_at FROM mentors WHERE mentor_id = $1", me).Scan(&picked); err == nil {
		if at := picked.Add(SwitchEvery); now.Before(at) {
			v.SwitchAt = &at
		}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return fail(err)
	}
	cur, ok, err := s.pupilOf(ctx, me)
	if err != nil {
		return fail(err)
	}
	if ok {
		pp, err := s.pibs.ByID(ctx, cur.pupil)
		if err != nil {
			return fail(err)
		}
		w := who(pp)
		v.Pupil = &w
	}
	used := map[string]bool{}
	rows, err := s.db.Query(ctx, `SELECT g.id, g.gift, g.pupil_id, g.sent_at, g.delivered_at IS NOT NULL, g.full_at IS NOT NULL
		FROM mentor_gifts g WHERE g.mentor_id = $1 AND (g.sent_at >= $2 OR g.pupil_id = $3) ORDER BY g.id DESC`, me, WeekStart(now, s.loc), cur.pupil)
	if err != nil {
		return fail(err)
	}
	var x Sent
	var gid string
	var to int64
	var delivered, full bool
	names := map[int64]string{}
	_, err = pgx.ForEachRow(rows, []any{&x.ID, &gid, &to, &x.At, &delivered, &full}, func() error {
		g, _ := giftOf(gid)
		if ok && to == cur.pupil && g.Once {
			used[gid] = true
		}
		if x.At.Before(WeekStart(now, s.loc)) {
			return nil
		}
		if _, ok := names[to]; !ok {
			tp, err := s.pibs.ByID(ctx, to)
			if err != nil {
				return err
			}
			names[to] = tp.Name
		}
		x.What, x.To, x.State = g.What, names[to], state(delivered, full)
		v.Week = append(v.Week, x)
		return nil
	})
	if err != nil {
		return fail(err)
	}
	v.Sent = len(v.Week)
	for _, g := range List {
		v.Gifts = append(v.Gifts, Offer{Gift: g, Used: used[g.ID]})
	}
	if s.Bonus != nil {
		if v.Bonus, err = s.Bonus(ctx, me); err != nil {
			return fail(err)
		}
	}
	mates, err := s.runs.OnSide(ctx, r.Side)
	if err != nil {
		return fail(err)
	}
	for _, id := range mates {
		mp, err := s.pibs.ByID(ctx, id)
		if err != nil {
			return fail(err)
		}
		if mp.Mode != "rookie" {
			continue
		}
		ms, err := s.Mentors(ctx, id)
		if err != nil {
			return fail(err)
		}
		switch {
		case ok && cur.pupil == id:
			v.Rookies[id] = ""
		case len(ms) >= MaxMentors:
			v.Rookies[id] = "full"
		case v.SwitchAt != nil:
			v.Rookies[id] = "switched"
		default:
			v.Rookies[id] = ""
		}
	}
	return v, nil
}
