// Package veterans is the rewards for PPPPv1 and v2 players (spec 2026-12-14-veterans-design): the
// collections read from the old saves (v1's one Red, everyone's; each v2 veteran's own Gold, Silver
// or Crystal; v1's rewards only for v1's players), the milestones a run reaches at or after its Hall of Fame, what they unlock (the
// Pokémon to withdraw into the PC, the old Pokédex written into the game), and the Veterans page.
// app delivers the withdrawals and Pokédexes through fleet.
package veterans

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/gen12"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
)

// The milestones, each once per run.
const (
	HallOfFame = "hall_of_fame" // v2 veterans: their collection and their Pokédex
	Tower21    = "tower21"      // everyone: v1's Pokédex
	HoennDex   = "hoenn_dex"    // everyone: v1's Pokémon
)

var (
	ErrNoMon    = errors.New("no such Pokémon")
	ErrLocked   = errors.New("not unlocked yet")
	ErrEgg      = errors.New("eggs stay behind")
	ErrTaken    = errors.New("already brought over")
	ErrNoRun    = errors.New("start a run first")
	errNotFound = pgx.ErrNoRows
)

// Collection is one old save as the import reads it.
type Collection struct {
	Source  string // v1, v2
	Email   string // the v2 veteran's; "" for v1
	Game    string // red, gold, silver, crystal
	Trainer string
	Badges  uint16 // gen12.Save's
	Minutes int    // play time
	Seen    []byte // bit n-1 = National Dex n
	Caught  []byte
	Mons    []Mon
}

// Mon is one of its Pokémon: where the old save kept it (box 0 the party, slots from 0) and what it
// will be in Gen 3. An egg carries its species only.
type Mon struct {
	Box, Slot int
	Egg       bool
	gen3.Foreign
}

type Service struct {
	db  *pgxpool.Pool
	Now func() time.Time
	// Player and Delivery append an ev:player (a withdrawal) or ev:delivery (a Pokémon or Pokédex
	// written into the game) event and wait for the veterans reader to apply it (app wires them);
	// nil: applied at once (tests).
	Player, Delivery func(context.Context, events.Event) error
	// Admin appends an ev:admin event (an import) and waits for the veterans reader (app wires it);
	// nil: applied at once (tests, tools).
	Admin func(context.Context, events.Event) error
}

func New(db *pgxpool.Pool) *Service { return &Service{db: db, Now: time.Now} }

// imported is ev:admin's vet_collection: a collection with the ids the import reserved (kept from an
// earlier import of the same save, by box and slot: withdrawals keep pointing at them).
type imported struct {
	ID      int64         `json:"id"`
	Source  string        `json:"source"`
	Email   string        `json:"email"`
	Game    string        `json:"game"`
	Trainer string        `json:"trainer"`
	Badges  int           `json:"badges"`
	Minutes int           `json:"minutes"`
	Seen    []byte        `json:"seen"`
	Caught  []byte        `json:"caught"`
	Mons    []importedMon `json:"mons"`
}

type importedMon struct {
	ID   int64           `json:"id"`
	Box  int             `json:"box"`
	Slot int             `json:"slot"`
	Egg  bool            `json:"egg,omitempty"`
	Mon  json.RawMessage `json:"mon"`
}

// Import stores c through ev:admin, replacing what an earlier import of the same save stored: its
// Pokémon by box and slot, and those no longer in the save are dropped unless withdrawn (withdrawals
// keep pointing at them), so the import can run again while the old game is still played. One event
// per save: a few hundred kB at most (a full Gold, Silver or Crystal PC).
// ponytail: a withdrawn Pokémon's slot taken by another since is overwritten; withdraw after the last import.
func (s *Service) Import(ctx context.Context, c Collection) error {
	email := strings.ToLower(strings.TrimSpace(c.Email))
	if c.Source == "v1" {
		email = ""
	}
	d := imported{Source: c.Source, Email: email, Game: c.Game, Trainer: c.Trainer, Badges: int(c.Badges), Minutes: c.Minutes, Seen: c.Seen, Caught: c.Caught}
	next := func(table string) (id int64, err error) {
		err = s.db.QueryRow(ctx, "SELECT nextval(pg_get_serial_sequence($1, 'id'))", table).Scan(&id)
		return id, err
	}
	err := s.db.QueryRow(ctx, "SELECT id FROM vet_collections WHERE source = $1 AND email = $2", c.Source, email).Scan(&d.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		d.ID, err = next("vet_collections")
	}
	if err != nil {
		return fmt.Errorf("import %s collection: %w", c.Source, err)
	}
	for _, m := range c.Mons {
		j, err := json.Marshal(m.Foreign)
		if err != nil {
			return err
		}
		im := importedMon{Box: m.Box, Slot: m.Slot, Egg: m.Egg, Mon: j}
		err = s.db.QueryRow(ctx, "SELECT id FROM vet_mons WHERE collection = $1 AND box = $2 AND slot = $3", d.ID, m.Box, m.Slot).Scan(&im.ID)
		if errors.Is(err, pgx.ErrNoRows) {
			im.ID, err = next("vet_mons")
		}
		if err != nil {
			return fmt.Errorf("import %s pokémon: %w", c.Source, err)
		}
		d.Mons = append(d.Mons, im)
	}
	if err := events.Do(ctx, s.db, s.Admin, Apply, events.Event{Kind: "vet_collection", Data: events.Data(d)}); err != nil {
		return fmt.Errorf("import %s collection: %w", c.Source, err)
	}
	return nil
}

// ImportV1Players replaces v1's players with emails (v1's allowlist: everyone who could sign in, and
// all of them played), through ev:admin; n is how many distinct ones it stored. Lines without an @
// are skipped.
func (s *Service) ImportV1Players(ctx context.Context, emails []string) (n int, err error) {
	set := []string{}
	for _, e := range emails {
		e = strings.ToLower(strings.TrimSpace(e))
		if strings.Contains(e, "@") && !slices.Contains(set, e) {
			set = append(set, e)
		}
	}
	if err := events.Do(ctx, s.db, s.Admin, Apply, events.Event{Kind: "vet_v1_players", Data: events.Data(map[string]any{"emails": set})}); err != nil {
		return 0, fmt.Errorf("import v1 players: %w", err)
	}
	return len(set), nil
}

// applyImport is ev:admin's imports in tx at e.At.
func applyImport(ctx context.Context, tx pgx.Tx, e events.Event) error {
	if e.Kind == "vet_v1_players" {
		var d struct{ Emails []string }
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM vet_v1_players"); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "INSERT INTO vet_v1_players (email) SELECT unnest($1::text[]) ON CONFLICT DO NOTHING", d.Emails)
		return err
	}
	var c imported
	if err := json.Unmarshal(e.Data, &c); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO vet_collections (id, source, email, game, trainer, seen, caught, imported_at, badges, minutes)
		OVERRIDING SYSTEM VALUE VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (source, email) DO UPDATE SET game = $4, trainer = $5, seen = $6, caught = $7, imported_at = $8, badges = $9, minutes = $10`,
		c.ID, c.Source, c.Email, c.Game, c.Trainer, c.Seen, c.Caught, e.At, c.Badges, c.Minutes); err != nil {
		return err
	}
	for _, m := range c.Mons {
		if _, err := tx.Exec(ctx, `INSERT INTO vet_mons (id, collection, box, slot, egg, mon) OVERRIDING SYSTEM VALUE VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (collection, box, slot) DO UPDATE SET egg = $5, mon = $6`, m.ID, c.ID, m.Box, m.Slot, m.Egg, m.Mon); err != nil {
			return err
		}
	}
	boxes, slots := make([]int, len(c.Mons)), make([]int, len(c.Mons))
	for i, m := range c.Mons {
		boxes[i], slots[i] = m.Box, m.Slot
	}
	_, err := tx.Exec(ctx, `DELETE FROM vet_mons m WHERE collection = $1
		AND NOT EXISTS (SELECT 1 FROM unnest($2::int[], $3::int[]) k(box, slot) WHERE k.box = m.box AND k.slot = m.slot)
		AND NOT EXISTS (SELECT 1 FROM vet_withdrawals w WHERE w.mon = m.id)`, c.ID, boxes, slots)
	return err
}

// Veterans is the v1 players' and the v2 veterans' emails, lower case.
func (s *Service) Veterans(ctx context.Context) (v1, v2 map[string]bool, err error) {
	rows, err := s.db.Query(ctx, "SELECT email, false FROM vet_v1_players UNION ALL SELECT email, true FROM vet_collections WHERE source = 'v2'")
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	v1, v2 = map[string]bool{}, map[string]bool{}
	for rows.Next() {
		var e string
		var two bool
		if err := rows.Scan(&e, &two); err != nil {
			return nil, nil, err
		}
		if two {
			v2[e] = true
		} else {
			v1[e] = true
		}
	}
	return v1, v2, rows.Err()
}

// Who says whether the Pib with email played v1 and has a v2 collection: the Veterans tab shows for either.
func (s *Service) Who(ctx context.Context, email string) (v1, v2 bool, err error) {
	email = strings.ToLower(email)
	err = s.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM vet_v1_players WHERE email = $1),
		EXISTS (SELECT 1 FROM vet_collections WHERE source = 'v2' AND email = $1)`, email).Scan(&v1, &v2)
	if err != nil {
		return false, false, fmt.Errorf("veterans: who: %w", err)
	}
	return v1, v2, nil
}

// Progress is a run's way toward the milestones, from its latest report.
type Progress struct {
	Badges     int  `json:"badges"`
	HallOfFame bool `json:"hallOfFame"`
	Tower      int  `json:"tower"` // best streak, either level
	Hoenn      int  `json:"hoenn"` // Hoenn Pokédex caught, of 200
}

// SetProgress stores the run's progress in tx (ev:game's veterans reader) and says whether the run
// has entered the Hall of Fame: once it has, it stays so (a new game in the cartridge keeps it).
func (s *Service) SetProgress(ctx context.Context, tx pgx.Tx, run int64, p Progress) (hallOfFame bool, err error) {
	err = tx.QueryRow(ctx, `INSERT INTO vet_progress (run_id, badges, hall_of_fame, tower, hoenn) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (run_id) DO UPDATE SET badges = $2, hall_of_fame = vet_progress.hall_of_fame OR $3, tower = $4, hoenn = $5
		RETURNING hall_of_fame`, run, p.Badges, p.HallOfFame, p.Tower, p.Hoenn).Scan(&hallOfFame)
	if err != nil {
		return false, fmt.Errorf("veterans: progress: %w", err)
	}
	return hallOfFame, nil
}

// Reset puts the imports, progress, milestones, withdrawals and Pokédexes written back to genesis (a
// replay).
func Reset(ctx context.Context, tx pgx.Tx) error {
	if err := events.RestoreAll(ctx, tx, "vet_collections", "vet_mons", "vet_withdrawals", "vet_dex_imports"); err != nil {
		return err
	}
	for _, t := range []string{"vet_progress", "vet_milestones", "vet_v1_players"} {
		if err := events.Restore(ctx, tx, t, ""); err != nil {
			return err
		}
	}
	return nil
}

// Apply is the veterans reader's handler for what is not a report: ev:game's game clear (the Hall
// of Fame, for good), ev:player's withdrawals, ev:delivery's Pokémon and Pokédexes written into
// the game and ev:admin's imports. It changes the tables in tx, at e.At.
func Apply(ctx context.Context, tx pgx.Tx, e events.Event) error {
	var d struct {
		What string
		ID   int64
		Mon  int64
	}
	if err := json.Unmarshal(e.Data, &d); err != nil {
		return fmt.Errorf("veterans: %s: %w", e.Kind, err)
	}
	var err error
	switch {
	case e.Kind == "vet_collection" || e.Kind == "vet_v1_players": // ev:admin
		err = applyImport(ctx, tx, e)
	case e.Kind == "cleared":
		_, err = tx.Exec(ctx, `INSERT INTO vet_progress (run_id, badges, hall_of_fame, tower, hoenn) VALUES ($1, 0, true, 0, 0)
			ON CONFLICT (run_id) DO UPDATE SET hall_of_fame = true`, e.Run)
	case e.Kind == "withdrawn": // once: asked again (two clicks), nothing
		_, err = tx.Exec(ctx, "INSERT INTO vet_withdrawals (run_id, mon, asked_at) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING", e.Run, d.Mon, e.At)
	case d.What == "vet_mon" && e.Kind == "delivered":
		_, err = tx.Exec(ctx, "UPDATE vet_withdrawals SET delivered_at = $3, full_at = NULL WHERE run_id = $1 AND mon = $2", e.Run, d.ID, e.At)
	case d.What == "vet_mon" && e.Kind == "full":
		_, err = tx.Exec(ctx, "UPDATE vet_withdrawals SET full_at = $3 WHERE run_id = $1 AND mon = $2", e.Run, d.ID, e.At)
	case d.What == "vet_dex" && e.Kind == "delivered":
		_, err = tx.Exec(ctx, "INSERT INTO vet_dex_imports (run_id, collection, at) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING", e.Run, d.ID, e.At)
	}
	if err != nil {
		return fmt.Errorf("veterans: %s: %w", e.Kind, err)
	}
	return nil
}

// Species says whether any imported collection holds this species (not an egg): its sprite may show
// on the Veterans page before any Pib has seen it in Hoenn.
func (s *Service) Species(ctx context.Context, dex uint16) (bool, error) {
	var ok bool
	err := s.db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM vet_mons WHERE NOT egg AND (mon->>'dex')::int = $1)", dex).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("veterans: species: %w", err)
	}
	return ok, nil
}

// Reach records the run's milestone kind in tx, reached at at (its report's time); fresh when it is new.
func (s *Service) Reach(ctx context.Context, tx pgx.Tx, at time.Time, run int64, kind string) (fresh bool, err error) {
	tag, err := tx.Exec(ctx, "INSERT INTO vet_milestones (run_id, kind, at) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING", run, kind, at)
	if err != nil {
		return false, fmt.Errorf("milestone %s: %w", kind, err)
	}
	return tag.RowsAffected() == 1, nil
}

func (s *Service) milestones(ctx context.Context, run int64) (map[string]time.Time, error) {
	rows, err := s.db.Query(ctx, "SELECT kind, at FROM vet_milestones WHERE run_id = $1", run)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]time.Time{}
	for rows.Next() {
		var k string
		var at time.Time
		if err := rows.Scan(&k, &at); err != nil {
			return nil, err
		}
		out[k] = at
	}
	return out, rows.Err()
}

// opens says which milestone opens a source's Pokémon and its Pokédex.
func opens(source string) (mons, dex string) {
	if source == "v2" {
		return HallOfFame, HallOfFame
	}
	return HoennDex, Tower21
}

// collections is the ones the Pib with email sees: v1's if they played v1, and their own v2 save.
func (s *Service) collections(ctx context.Context, email string) ([]coll, error) {
	rows, err := s.db.Query(ctx, `SELECT id, source, game, trainer, seen, caught, badges, minutes FROM vet_collections
		WHERE $1 <> '' AND (email = $1 OR source = 'v1' AND EXISTS (SELECT 1 FROM vet_v1_players WHERE email = $1))
		ORDER BY source DESC`, strings.ToLower(email))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (coll, error) {
		var c coll
		err := r.Scan(&c.id, &c.source, &c.game, &c.trainer, &c.seen, &c.caught, &c.badges, &c.minutes)
		return c, err
	})
}

type coll struct {
	id                    int64
	source, game, trainer string
	seen, caught          []byte
	badges, minutes       *int // nil: imported before they were read
}

// Withdraw asks for Pokémon mon to come into the run's PC: app delivers it. The Pib with email must
// see its collection, and have it unlocked; an egg never comes, nor one already on its way or here.
func (s *Service) Withdraw(ctx context.Context, run int64, email string, mon int64) error {
	var source, owner string
	var egg, v1 bool
	err := s.db.QueryRow(ctx, `SELECT c.source, c.email, m.egg, EXISTS (SELECT 1 FROM vet_v1_players WHERE email = $2)
		FROM vet_mons m JOIN vet_collections c ON c.id = m.collection WHERE m.id = $1`, mon, strings.ToLower(email)).Scan(&source, &owner, &egg, &v1)
	if errors.Is(err, errNotFound) || err == nil && (source == "v2" && owner != strings.ToLower(email) || source == "v1" && !v1) {
		return ErrNoMon
	}
	if err != nil {
		return fmt.Errorf("withdraw: %w", err)
	}
	if egg {
		return ErrEgg
	}
	ms, err := s.milestones(ctx, run)
	if err != nil {
		return fmt.Errorf("withdraw: %w", err)
	}
	if k, _ := opens(source); ms[k].IsZero() {
		return ErrLocked
	}
	var taken bool
	if err := s.db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM vet_withdrawals WHERE run_id = $1 AND mon = $2)", run, mon).Scan(&taken); err != nil {
		return fmt.Errorf("withdraw: %w", err)
	}
	if taken {
		return ErrTaken
	}
	if err := events.Do(ctx, s.db, s.Player, Apply, events.Event{At: s.Now(), Kind: "withdrawn", Run: run,
		Data: events.Data(map[string]int64{"mon": mon})}); err != nil {
		return fmt.Errorf("withdraw: %w", err)
	}
	return nil
}

// Waiting is a withdrawal on its way into the PC.
type Waiting struct {
	Mon int64
	gen3.Foreign
}

// Pending is what the run still has to receive: withdrawals, and the unlocked Pokédexes (of the
// collections the Pib with email sees) not written yet.
func (s *Service) Pending(ctx context.Context, run int64, email string) ([]Waiting, []Dex, error) {
	rows, err := s.db.Query(ctx, `SELECT m.id, m.mon FROM vet_withdrawals w JOIN vet_mons m ON m.id = w.mon
		WHERE w.run_id = $1 AND w.delivered_at IS NULL ORDER BY w.asked_at, m.id`, run)
	if err != nil {
		return nil, nil, err
	}
	mons, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Waiting, error) {
		var w Waiting
		var j []byte
		if err := r.Scan(&w.Mon, &j); err != nil {
			return w, err
		}
		return w, json.Unmarshal(j, &w.Foreign)
	})
	if err != nil {
		return nil, nil, err
	}
	cs, err := s.collections(ctx, email)
	if err != nil {
		return nil, nil, err
	}
	ms, err := s.milestones(ctx, run)
	if err != nil {
		return nil, nil, err
	}
	done, err := s.dexDone(ctx, run)
	if err != nil {
		return nil, nil, err
	}
	var dexes []Dex
	for _, c := range cs {
		if _, k := opens(c.source); !ms[k].IsZero() && done[c.id].IsZero() {
			dexes = append(dexes, Dex{c.id, c.source, c.seen, c.caught, count(c.caught)})
		}
	}
	return mons, dexes, nil
}

// Dex is a collection's Pokédex to write into a game.
type Dex struct {
	Collection   int64
	Source       string
	Seen, Caught []byte
	N            int // species caught
}

func (s *Service) dexDone(ctx context.Context, run int64) (map[int64]time.Time, error) {
	rows, err := s.db.Query(ctx, "SELECT collection, at FROM vet_dex_imports WHERE run_id = $1", run)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]time.Time{}
	for rows.Next() {
		var id int64
		var at time.Time
		if err := rows.Scan(&id, &at); err != nil {
			return nil, err
		}
		out[id] = at
	}
	return out, rows.Err()
}

// Delivered marks a withdrawal written into the game (ev:delivery).
func (s *Service) Delivered(ctx context.Context, run, mon int64) error {
	return s.delivery(ctx, "delivered", "vet_mon", run, mon, "")
}

// Full marks a withdrawal the boxes had no room for (ev:delivery), once until it lands.
func (s *Service) Full(ctx context.Context, run, mon int64) error {
	var full bool
	err := s.db.QueryRow(ctx, "SELECT full_at IS NOT NULL FROM vet_withdrawals WHERE run_id = $1 AND mon = $2", run, mon).Scan(&full)
	if err != nil || full {
		return err
	}
	return s.delivery(ctx, "full", "vet_mon", run, mon, "")
}

// DexWritten marks a collection's Pokédex written into the run's game (ev:delivery).
func (s *Service) DexWritten(ctx context.Context, run, collection int64) error {
	return s.delivery(ctx, "delivered", "vet_dex", run, collection, "")
}

// Failed records that writing what (vet_mon, vet_dex) id into the run's game failed (ev:delivery);
// it stays pending.
func (s *Service) Failed(ctx context.Context, what string, run, id int64, why error) error {
	return s.delivery(ctx, "failed", what, run, id, why.Error())
}

func (s *Service) delivery(ctx context.Context, kind, what string, run, id int64, why string) error {
	d := map[string]any{"what": what, "id": id}
	if why != "" {
		d["error"] = why
	}
	if err := events.Do(ctx, s.db, s.Delivery, Apply, events.Event{At: s.Now(), Kind: kind, Run: run, Data: events.Data(d)}); err != nil {
		return fmt.Errorf("veterans: %s %s: %w", what, kind, err)
	}
	return nil
}

func count(b []byte) (n int) {
	for _, x := range b {
		for ; x != 0; x &= x - 1 {
			n++
		}
	}
	return n
}

// Names is what the page calls species, moves and items, from a cartridge (app reads it).
type Names struct {
	Species []string // National Dex n at n-1
	Moves   []string // move id n at n-1
	Items   map[uint16]string
}

// View is the Veterans page: whether the Pib played v1 and has a v2 collection, their run's progress
// toward the milestones (nil: no run, or no report yet), a source per collection they see.
type View struct {
	V1       bool      `json:"v1"`
	V2       bool      `json:"v2"`
	Progress *Progress `json:"progress"`
	Sources  []Source  `json:"sources"`
}

type Source struct {
	ID      int64       `json:"id"`
	Source  string      `json:"source"` // v1, v2
	Game    string      `json:"game"`
	Trainer string      `json:"trainer"`
	Badges  *int        `json:"badges"`  // bit n-1 = badge n (Gold/Silver/Crystal: Johto's 8, then Kanto's); null: not read
	Minutes *int        `json:"minutes"` // play time; null: not read
	Mons    Lock        `json:"mons"`
	Dex     Lock        `json:"dex"`
	Seen    int         `json:"seen"`
	Caught  int         `json:"caught"`
	DexAt   *time.Time  `json:"dexAt"` // when the Pokédex was written into the game
	Party   []MonView   `json:"party"`
	Boxes   [][]MonView `json:"boxes"` // the old PC's boxes, box 1 first, slot order
}

// Lock is whether a reward is open, and what opens it: the milestone Need (HallOfFame, Tower21, HoennDex).
type Lock struct {
	Open bool       `json:"open"`
	At   *time.Time `json:"at,omitempty"`
	Need string     `json:"need"`
	How  string     `json:"how"`
}

// MonView is one Pokémon as the page shows it; State: "" here to take, "waiting" on its way into
// the PC, "full" the PC had no room, "hoenn" brought over.
type MonView struct {
	ID      int64    `json:"id"`
	Egg     bool     `json:"egg,omitempty"`
	Dex     uint16   `json:"dex"`
	Species string   `json:"species"`
	Name    string   `json:"name,omitempty"`
	Level   uint8    `json:"level,omitempty"`
	Shiny   bool     `json:"shiny,omitempty"`
	Gender  string   `json:"gender,omitempty"` // m, f, "" genderless
	Nature  string   `json:"nature,omitempty"`
	Item    string   `json:"item,omitempty"`
	Moves   []string `json:"moves,omitempty"`
	OT      string   `json:"ot,omitempty"`
	IVs     [6]uint8 `json:"ivs"`
	EVs     [6]uint8 `json:"evs"`
	Ribbon  string   `json:"ribbon,omitempty"`
	State   string   `json:"state,omitempty"`
}

var how = map[string]string{
	HallOfFame: "Beat the Elite Four in v3",
	Tower21:    "Win 21 Battle Tower battles in a row in v3",
	HoennDex:   "Complete the Hoenn Pokédex in v3",
}

// Natures in personality % 25 order (pret include/constants/pokemon.h).
var natures = [25]string{"Hardy", "Lonely", "Brave", "Adamant", "Naughty", "Bold", "Docile", "Relaxed", "Impish", "Lax",
	"Timid", "Hasty", "Serious", "Jolly", "Naive", "Modest", "Mild", "Quiet", "Bashful", "Rash",
	"Calm", "Gentle", "Sassy", "Careful", "Quirky"}

// View is the page for the Pib with email on run (0: no run, nothing unlocked); names may be empty.
func (s *Service) View(ctx context.Context, run int64, email string, names Names) (View, error) {
	v := View{Sources: []Source{}}
	cs, err := s.collections(ctx, email)
	if err != nil {
		return v, err
	}
	var p Progress
	switch err := s.db.QueryRow(ctx, "SELECT badges, hall_of_fame, tower, hoenn FROM vet_progress WHERE run_id = $1", run).Scan(&p.Badges, &p.HallOfFame, &p.Tower, &p.Hoenn); {
	case err == nil:
		v.Progress = &p
	case !errors.Is(err, errNotFound):
		return v, err
	}
	ms, err := s.milestones(ctx, run)
	if err != nil {
		return v, err
	}
	done, err := s.dexDone(ctx, run)
	if err != nil {
		return v, err
	}
	states := map[int64]string{}
	rows, err := s.db.Query(ctx, `SELECT mon, CASE WHEN delivered_at IS NOT NULL THEN 'hoenn' WHEN full_at IS NOT NULL THEN 'full' ELSE 'waiting' END
		FROM vet_withdrawals WHERE run_id = $1`, run)
	if err != nil {
		return v, err
	}
	for rows.Next() {
		var id int64
		var st string
		if err := rows.Scan(&id, &st); err != nil {
			rows.Close()
			return v, err
		}
		states[id] = st
	}
	rows.Close()
	lock := func(kind string) Lock {
		l := Lock{Need: kind, How: how[kind]}
		if at, ok := ms[kind]; ok {
			l.Open, l.At = true, &at
		}
		return l
	}
	for _, c := range cs {
		v.V1, v.V2 = v.V1 || c.source == "v1", v.V2 || c.source == "v2"
		mk, dk := opens(c.source)
		src := Source{ID: c.id, Source: c.source, Game: c.game, Trainer: c.trainer, Badges: c.badges, Minutes: c.minutes, Mons: lock(mk), Dex: lock(dk),
			Seen: count(c.seen), Caught: count(c.caught), Party: []MonView{}, Boxes: [][]MonView{}}
		if at, ok := done[c.id]; ok {
			src.DexAt = &at
		}
		rows, err := s.db.Query(ctx, "SELECT id, box, slot, egg, mon FROM vet_mons WHERE collection = $1 ORDER BY box, slot", c.id)
		if err != nil {
			return v, err
		}
		for rows.Next() {
			var id int64
			var box, slot int
			var egg bool
			var j []byte
			var f gen3.Foreign
			if err := rows.Scan(&id, &box, &slot, &egg, &j); err != nil {
				rows.Close()
				return v, err
			}
			if err := json.Unmarshal(j, &f); err != nil {
				rows.Close()
				return v, err
			}
			m := view(id, egg, f, names)
			m.State = states[id]
			if box == 0 {
				src.Party = append(src.Party, m)
				continue
			}
			for len(src.Boxes) < box {
				src.Boxes = append(src.Boxes, []MonView{})
			}
			src.Boxes[box-1] = append(src.Boxes[box-1], m)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return v, err
		}
		v.Sources = append(v.Sources, src)
	}
	return v, nil
}

func view(id int64, egg bool, f gen3.Foreign, n Names) MonView {
	at := func(list []string, i int, none string) string { // none: no cartridge to name it yet
		if i < 1 || i > len(list) || list[i-1] == "" {
			return fmt.Sprintf(none, i)
		}
		return list[i-1]
	}
	m := MonView{ID: id, Egg: egg, Dex: f.Dex, Species: at(n.Species, int(f.Dex), "#%03d")}
	if egg {
		return m
	}
	m.Name, m.Level, m.OT, m.IVs, m.EVs = f.Name, f.Level, f.OTName, f.IVs, f.EVs
	m.Shiny = uint16(f.OTID>>16)^uint16(f.OTID)^uint16(f.PID>>16)^uint16(f.PID) < 8
	m.Gender = gen12.Gender(f.Dex, f.PID)
	m.Nature = natures[f.PID%25]
	m.Item = n.Items[f.Item]
	for _, mv := range f.Moves {
		if mv != 0 {
			m.Moves = append(m.Moves, at(n.Moves, int(mv), "Move %d"))
		}
	}
	switch f.Ribbon {
	case gen3.RibbonV1:
		m.Ribbon = "PPPPv1 Ribbon"
	case gen3.RibbonV2:
		m.Ribbon = "PPPPv2 Ribbon"
	}
	return m
}

// FromSave is an old save as a collection: source v1 (everyone's) or v2 (email's). Eggs are listed
// with their species only; a Pokémon the conversion refuses is left out.
func FromSave(source, email string, s gen12.Save) Collection {
	c := Collection{Source: source, Email: email, Game: s.Game, Trainer: s.Trainer, Badges: s.Badges, Minutes: s.Minutes, Seen: s.Seen[:], Caught: s.Caught[:]}
	for _, m := range s.Mons {
		if m.IsEgg {
			c.Mons = append(c.Mons, Mon{Box: m.Box, Slot: m.Slot, Egg: true, Foreign: gen3.Foreign{Dex: m.Dex}})
			continue
		}
		if f, ok := gen12.Convert(s.Game, m); ok {
			c.Mons = append(c.Mons, Mon{Box: m.Box, Slot: m.Slot, Foreign: f})
		}
	}
	return c
}
