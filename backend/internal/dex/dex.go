// Package dex is the Pibs' Pokédex: one for the server, filled from every Pib's game (who saw and
// who caught each species, and who was first), with what the cartridges say of each species: its
// name, its front sprite and where it lives wild in each game. The brain's recorder hands it every
// report (Record).
package dex

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

const (
	species = 386
	tornAt  = 10 // more new species than this in one report is a torn memory read (score's rule)
)

var (
	ErrNoSpecies = errors.New("no such species")
	ErrNoSprite  = errors.New("no cartridge to draw it from yet")
	ErrNoBadge   = errors.New("no such badge: 1 to 8")
	ErrUnseen    = errors.New("no Pib has seen it yet") // its sprite would spoil it
)

// games is the order a species' name and sprite are looked for, and its where-to-find shown.
var games = []carts.Game{carts.GameEmerald, carts.GameRuby, carts.GameSapphire}

// Tier is a species' tier letter and what it is worth (the Score's).
type Tier struct {
	Letter string
	Points int
}

// First is a server-first catch: the first caught row of a species.
type First struct {
	Pib         int64
	Name        string // the Pib's
	Side        runs.Side
	Species     uint16
	SpeciesName string // "" before a cartridge is read
}

type Service struct {
	db    *pgxpool.Pool
	runs  *runs.Service
	pibs  *pibs.Service
	carts *carts.Service

	Now func() time.Time // tests set a fixed clock
	// Firsts is when a run's game first reported each species seen and caught (app: the report's
	// own seen and catch events): the times of a Pib's first report. Nil: none, every such row is
	// "before records".
	Firsts func(ctx context.Context, run int64) (seen, caught map[uint16]time.Time, err error)
	// Tiers is every species' tier, by National Dex number (score.Tiers). Nil: none shown.
	Tiers func(ctx context.Context) [387]Tier
	// Known, if set, says whether a species no Pib has seen may still show its sprite
	// (veterans.Species: it is in an imported collection). Nil: only seen species.
	Known func(ctx context.Context, dex uint16) (bool, error)
	// OnFirst, if set, is told each server-first catch, after it is stored.
	OnFirst func(First)

	mu           sync.Mutex
	books        map[carts.Game]*book // once each game's cartridge is read
	sprites      map[uint16][]byte    // PNGs, from the first cartridge read
	shinySprites map[uint16][]byte    // shiny PNGs, from the first cartridge read
	icons        map[uint16][]byte    // party menu icons as PNGs, from the first cartridge read
	badges       [][]byte             // the 8 gym badges as PNGs, from the first cartridge read
}

// book is what one game's cartridge says of the species.
type book struct {
	names []string               // National Dex order: names[0] is Bulbasaur
	wild  map[uint16][]gen3.Slot // by species
}

func New(db *pgxpool.Pool, r *runs.Service, p *pibs.Service, c *carts.Service) *Service {
	return &Service{db: db, runs: r, pibs: p, carts: c, Now: time.Now, books: map[carts.Game]*book{}}
}

// read reads every game's cartridge not read yet: names and wild slots, and the first time one is
// read, every front sprite as a PNG. A game without a cartridge is tried again at the next call.
//
// ponytail: one lock over every read, so a first ask waits for the ROMs; once read, a game's book
// stays until the brain restarts (a newer cartridge of the game too: every revision has the same species).
func (s *Service) read(ctx context.Context) map[carts.Game]*book {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, g := range games {
		if s.books[g] != nil {
			continue
		}
		c, err := s.carts.ForGame(ctx, g)
		if err != nil {
			if !errors.Is(err, carts.ErrNotFound) {
				slog.Error("dex: cartridge", "game", g, "err", err)
			}
			continue
		}
		rom, err := s.carts.Load(ctx, c.ID)
		if err != nil {
			slog.Error("dex: cartridge not loaded", "cartridge", c.ID, "err", err)
			continue
		}
		words, ok1 := gen3.Words(rom)
		slots, ok2 := gen3.Wild(rom)
		if !ok1 || !ok2 {
			slog.Error("dex: gen3 cannot read the cartridge", "cartridge", c.ID)
			continue
		}
		b := &book{names: words.Pokemon, wild: map[uint16][]gen3.Slot{}}
		for _, sl := range slots {
			b.wild[sl.Dex] = append(b.wild[sl.Dex], sl)
		}
		s.books[g] = b
		if s.sprites == nil {
			s.sprites = sprites(rom, gen3.FrontSprite)
			s.shinySprites = sprites(rom, gen3.FrontSpriteShiny)
			s.icons = sprites(rom, gen3.MonIcon)
			s.badges = badges(rom)
		}
	}
	out := make(map[carts.Game]*book, len(s.books))
	for g, b := range s.books {
		out[g] = b
	}
	return out
}

// sprites draws every species' front sprite or icon as a PNG (a few hundred KB in all). Never written to
// disk: ROM-derived art stays out of files and the repo.
func sprites(rom []byte, of func([]byte, uint16) (*image.Paletted, bool)) map[uint16][]byte {
	out := map[uint16][]byte{}
	for dex := uint16(1); dex <= species; dex++ {
		img, ok := of(rom, dex)
		if !ok {
			continue
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err == nil {
			out[dex] = buf.Bytes()
		}
	}
	return out
}

// badges draws the 8 gym badges as PNGs (gen3.Badge); like the sprites, never written to disk.
func badges(rom []byte) [][]byte {
	var out [][]byte
	for n := 1; n <= 8; n++ {
		img, ok := gen3.Badge(rom, n)
		var buf bytes.Buffer
		if !ok || png.Encode(&buf, img) != nil {
			return nil
		}
		out = append(out, buf.Bytes())
	}
	return out
}

// names is the species' names from the first game read; nil before any is.
func names(books map[carts.Game]*book) []string {
	for _, g := range games {
		if b := books[g]; b != nil {
			return b.names
		}
	}
	return nil
}

// publicSprites are legendary/mythical species shown in seasonal broadcasts, Grand Champion packs,
// and cartridge covers before any Pib has encountered them in regular gameplay.
var publicSprites = map[uint16]bool{
	144: true, 145: true, 146: true, // Articuno, Zapdos, Moltres
	150: true, 151: true, // Mewtwo, Mew
	243: true, 244: true, 245: true, // Raikou, Entei, Suicune
	249: true, 250: true, 251: true, // Lugia, Ho-Oh, Celebi
	377: true, 378: true, 379: true, // Regirock, Regice, Registeel
	380: true, 381: true, // Latias, Latios
	382: true, 383: true, 384: true, // Kyogre, Groudon, Rayquaza
	385: true, 386: true, // Jirachi, Deoxys
}

// Sprite is species dex's front sprite as a PNG, once some Pib has seen it (no spoilers).
func (s *Service) Sprite(ctx context.Context, dex uint16) ([]byte, error) {
	if dex < 1 || dex > species {
		return nil, ErrNoSpecies
	}
	var seen bool
	if err := s.db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM dex_owners WHERE species = $1)", dex).Scan(&seen); err != nil {
		return nil, fmt.Errorf("dex: %w", err)
	}
	if !seen && s.Known != nil {
		var err error
		if seen, err = s.Known(ctx, dex); err != nil {
			return nil, err
		}
	}
	if !seen {
		return nil, ErrUnseen
	}
	return s.drawSprite(ctx, dex, &s.sprites)
}

// SpriteShiny is species dex's shiny front sprite as a PNG. Shiny Ditto (Mr. Slave, the Nuzlocke
// HM helper) is always served even before any wild Ditto is seen.
func (s *Service) SpriteShiny(ctx context.Context, dex uint16) ([]byte, error) {
	if dex < 1 || dex > species {
		return nil, ErrNoSpecies
	}
	if dex != gen3.DittoDex {
		var seen bool
		if err := s.db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM dex_owners WHERE species = $1)", dex).Scan(&seen); err != nil {
			return nil, fmt.Errorf("dex: %w", err)
		}
		if !seen && s.Known != nil {
			var err error
			if seen, err = s.Known(ctx, dex); err != nil {
				return nil, err
			}
		}
		if !seen {
			return nil, ErrUnseen
		}
	}
	return s.drawSprite(ctx, dex, &s.shinySprites)
}

// Shadow is Sprite for a species some Pib has seen, else its silhouette: every visible pixel one
// dark colour, so a grid of every species (the note composer) is whole without spoiling one.
func (s *Service) Shadow(ctx context.Context, dex uint16) ([]byte, error) {
	b, err := s.Sprite(ctx, dex)
	if !errors.Is(err, ErrUnseen) {
		return b, err
	}
	if b, err = s.drawSprite(ctx, dex, &s.sprites); err != nil {
		return nil, err
	}
	return silhouette(b)
}

// silhouette is a PNG with its visible pixels painted one dark slate, the transparent ones kept.
func silhouette(b []byte) ([]byte, error) {
	src, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("dex: silhouette: %w", err)
	}
	r := src.Bounds()
	dst := image.NewNRGBA(r)
	draw.Draw(dst, r, src, r.Min, draw.Src)
	shade := color.NRGBA{R: 0x2a, G: 0x2e, B: 0x3a, A: 0xff}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if dst.NRGBAAt(x, y).A != 0 {
				dst.SetNRGBA(x, y, shade)
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return nil, fmt.Errorf("dex: silhouette: %w", err)
	}
	return buf.Bytes(), nil
}

// PublicSprite serves front sprites for broadcast prize, pack, and cover legendary species even
// before any Pib has seen them in-game.
func (s *Service) PublicSprite(ctx context.Context, dex uint16) ([]byte, error) {
	if dex < 1 || dex > species {
		return nil, ErrNoSpecies
	}
	if !publicSprites[dex] {
		return nil, ErrUnseen
	}
	return s.drawSprite(ctx, dex, &s.sprites)
}

// Avatar is any species' front sprite, seen or not: a Pib's picture.
func (s *Service) Avatar(ctx context.Context, dex uint16) ([]byte, error) {
	if dex < 1 || dex > species {
		return nil, ErrNoSpecies
	}
	return s.drawSprite(ctx, dex, &s.sprites)
}

// Icon is any species' party menu icon (two frames), seen or not, as its Avatar.
func (s *Service) Icon(ctx context.Context, dex uint16) ([]byte, error) {
	if dex < 1 || dex > species {
		return nil, ErrNoSpecies
	}
	return s.drawSprite(ctx, dex, &s.icons)
}

// drawSprite is dex's picture in one of the maps read fills.
func (s *Service) drawSprite(ctx context.Context, dex uint16, from *map[uint16][]byte) ([]byte, error) {
	s.mu.Lock()
	drawn := s.sprites != nil
	s.mu.Unlock()
	if !drawn { // a grid asks for hundreds: read the cartridges only until the sprites are drawn
		s.read(ctx)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if b, ok := (*from)[dex]; ok {
		return b, nil
	}
	return nil, ErrNoSprite
}

// Badge is gym badge n (1 Stone .. 8 Rain) as a PNG, 16x16, drawn from a cartridge as the sprites are.
func (s *Service) Badge(ctx context.Context, n int) ([]byte, error) {
	if n < 1 || n > 8 {
		return nil, ErrNoBadge
	}
	s.mu.Lock()
	drawn := s.badges != nil
	s.mu.Unlock()
	if !drawn {
		s.read(ctx)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.badges == nil {
		return nil, ErrNoSprite
	}
	return s.badges[n-1], nil
}

func has(set [52]byte, dex uint16) bool { return set[(dex-1)/8]>>((dex-1)%8)&1 == 1 }

// SideCaught reports whether any Pib on side has caught species (National Dex 1..386).
func (s *Service) SideCaught(ctx context.Context, side runs.Side, dex uint16) (bool, error) {
	if dex == 0 || dex > species {
		return false, nil
	}
	ids, err := s.runs.OnSide(ctx, side)
	if err != nil || len(ids) == 0 {
		return false, err
	}
	var caught bool
	err = s.db.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM dex_owners WHERE species = $1 AND kind = 'caught' AND pib_id = ANY($2)
	)`, dex, ids).Scan(&caught)
	return caught, err
}

type mark struct {
	dex  uint16
	kind string // seen, caught
}

// Record adds what a report's Pokédex shows that the Pib had not: each species seen and caught
// (caught counts as seen too; a species held in the party or PC counts as caught). A Pib's first report fills their rows with the times their run's
// game events give, NULL where none does, and toasts nothing; later rows are timed now, and a
// species' first caught row on the server is a server first (OnFirst). Reports must not be recorded
// concurrently (the brain's recorder is one goroutine): that decides who was first. A report of an
// inactive run, or with more than 10 new species after the first (a torn read), changes nothing.
func (s *Service) Record(ctx context.Context, runID int64, snap gen3.Snapshot) error {
	r, err := s.runs.ByID(ctx, runID)
	if err != nil {
		return fmt.Errorf("dex: %w", err)
	}
	if !r.Active {
		return nil
	}
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error { return s.Apply(ctx, tx, s.Now(), runID, snap, nil) })
}

// Apply is Record for a report of ev:game, in tx at the report's time now; ev:game has no reports
// of inactive runs (app drops them). Reports must be applied in order, one at a time (ev:game's dex
// reader): stream order decides who was first. A report that looks torn is recorded whole when
// imported (nil: never) says it is a Pokédex written into the game on purpose (veterans: ev:game's
// dex_import before it; taken once); an import toasts no server firsts.
func (s *Service) Apply(ctx context.Context, tx pgx.Tx, now time.Time, runID int64, snap gen3.Snapshot, imported func() bool) error {
	r, err := s.runs.ByID(ctx, runID)
	if err != nil {
		return fmt.Errorf("dex: %w", err)
	}
	rows, err := tx.Query(ctx, "SELECT species, kind FROM dex_owners WHERE pib_id = $1", r.PibID)
	if err != nil {
		return fmt.Errorf("dex: %w", err)
	}
	had := map[mark]bool{}
	var m mark
	if _, err := pgx.ForEachRow(rows, []any{&m.dex, &m.kind}, func() error { had[m] = true; return nil }); err != nil {
		return fmt.Errorf("dex: %w", err)
	}
	var news []mark
	for dex := uint16(1); dex <= species; dex++ {
		caught := has(snap.Owned, dex) || has(snap.Held, dex) // prizes given before gen3.BoxMon set the Pokédex flags
		if (caught || has(snap.Seen, dex)) && !had[mark{dex, "seen"}] {
			news = append(news, mark{dex, "seen"})
		}
		if caught && !had[mark{dex, "caught"}] {
			news = append(news, mark{dex, "caught"})
		}
	}
	first, fresh := len(had) == 0, map[uint16]bool{}
	for _, m := range news {
		fresh[m.dex] = true
	}
	if len(fresh) == 0 {
		return nil
	}
	trusted := false
	if !first && len(fresh) > tornAt {
		if trusted = imported != nil && imported(); !trusted {
			slog.Warn("dex: report dropped as a torn read", "run", runID, "species", len(fresh))
			return nil
		}
	}
	at := func(mark) *time.Time { return &now }
	if first {
		var seenAt, caughtAt map[uint16]time.Time
		if s.Firsts != nil {
			if seenAt, caughtAt, err = s.Firsts(ctx, runID); err != nil {
				return fmt.Errorf("dex: first times: %w", err)
			}
		}
		at = func(m mark) *time.Time {
			t, ok := caughtAt[m.dex]
			if m.kind == "seen" {
				if st, ok2 := seenAt[m.dex]; ok2 && (!ok || st.Before(t)) {
					t, ok = st, true
				}
			}
			if !ok {
				return nil // before records
			}
			return &t
		}
	}
	var firsts []uint16
	err = pgx.BeginFunc(ctx, tx, func(tx pgx.Tx) error {
		for _, m := range news {
			if _, err := tx.Exec(ctx, `INSERT INTO dex_owners (pib_id, species, kind, at) VALUES ($1, $2, $3, $4)
				ON CONFLICT DO NOTHING`, r.PibID, m.dex, m.kind, at(m)); err != nil {
				return err
			}
			if first || trusted || m.kind != "caught" { // an import toasts no server firsts
				continue
			}
			var alone bool
			if err := tx.QueryRow(ctx, `SELECT NOT EXISTS (SELECT 1 FROM dex_owners
				WHERE species = $1 AND kind = 'caught' AND pib_id <> $2)`, m.dex, r.PibID).Scan(&alone); err != nil {
				return err
			}
			if alone {
				firsts = append(firsts, m.dex)
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("dex: %w", err)
	}
	if len(firsts) == 0 || s.OnFirst == nil {
		return nil
	}
	p, err := s.pibs.ByID(ctx, r.PibID)
	if err != nil {
		return fmt.Errorf("dex: first catch: %w", err)
	}
	n := names(s.read(ctx))
	for _, dex := range firsts {
		f := First{Pib: r.PibID, Name: p.Name, Side: r.Side, Species: dex}
		if n != nil {
			f.SpeciesName = n[dex-1]
		}
		s.OnFirst(f)
	}
	return nil
}

// FirstsBetween is the server-first catches in [from, to), oldest first: species whose first caught
// row has a time in it. A species someone caught before records has no first.
func (s *Service) FirstsBetween(ctx context.Context, from, to time.Time) ([]First, error) {
	rows, err := s.db.Query(ctx, `SELECT species, pib_id FROM (SELECT DISTINCT ON (species) species, pib_id, at
			FROM dex_owners WHERE kind = 'caught' ORDER BY species, at NULLS FIRST, pib_id) f
		WHERE at >= $1 AND at < $2 ORDER BY at, species`, from, to)
	if err != nil {
		return nil, fmt.Errorf("firsts: %w", err)
	}
	out := []First{}
	var f First
	if _, err := pgx.ForEachRow(rows, []any{&f.Species, &f.Pib}, func() error { out = append(out, f); return nil }); err != nil {
		return nil, fmt.Errorf("firsts: %w", err)
	}
	if len(out) == 0 {
		return out, nil
	}
	n := names(s.read(ctx))
	for i := range out {
		p, err := s.pibs.ByID(ctx, out[i].Pib)
		if err != nil {
			return nil, fmt.Errorf("firsts: %w", err)
		}
		r, err := s.runs.Current(ctx, out[i].Pib)
		if err != nil && !errors.Is(err, runs.ErrNoRun) { // archived since: no side, still the first
			return nil, fmt.Errorf("firsts: %w", err)
		}
		out[i].Name, out[i].Side = p.Name, r.Side
		if n != nil {
			out[i].SpeciesName = n[out[i].Species-1]
		}
	}
	return out, nil
}
