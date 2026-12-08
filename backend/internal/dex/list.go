package dex

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// Sides counts Pibs by side.
type Sides struct {
	Magma int `json:"magma"`
	Aqua  int `json:"aqua"`
}

// Who is a Pib in the Pokédex: never their email.
type Who struct {
	Pib  int64      `json:"pib"`
	Name string     `json:"name"`
	Side runs.Side  `json:"side"`
	At   *time.Time `json:"at"` // null: before records
}

// Entry is one species as the grid shows it.
type Entry struct {
	N           uint16 `json:"n"`     // National Dex number
	Hoenn       int    `json:"hoenn"` // Hoenn Dex number; 0 outside it
	Name        string `json:"name"`  // "" until a Pib has seen it, or before a cartridge is read
	Tier        string `json:"tier"`  // "" before the Score's tiers are wired
	Points      int    `json:"points"`
	Seen        Sides  `json:"seen"` // Pibs who saw it, those who caught it included
	Caught      Sides  `json:"caught"`
	FirstSeen   *Who   `json:"firstSeen"`
	FirstCaught *Who   `json:"firstCaught"`
	Mine        string `json:"mine"` // the asking Pib: "caught", "seen" or ""
}

// Leader is a Pib by their server-first catches with a known time.
type Leader struct {
	Pib    int64     `json:"pib"`
	Name   string    `json:"name"`
	Side   runs.Side `json:"side"`
	Firsts int       `json:"firsts"`
}

// Dex is the whole Pokédex: every species in National order and the top 5 first catchers.
type Dex struct {
	Species []Entry  `json:"species"`
	Leaders []Leader `json:"leaders"`
}

// Place is where a species lives wild in one game.
type Place struct {
	Game  carts.Game  `json:"game"`
	Only  bool        `json:"only"`  // wild in this game alone (known once all three cartridges are read)
	Slots []gen3.Slot `json:"slots"` // empty: evolve, trade or an event
}

// Species is one species' card: its entry, who caught it by side (earliest first) and where to find
// it in each game with a cartridge (null while no Pib has seen it).
type Species struct {
	Entry
	Owners struct {
		Magma []Who `json:"magma"`
		Aqua  []Who `json:"aqua"`
	} `json:"owners"`
	Where []Place `json:"where"`
}

// build reads every row (earliest first per species and kind) into the entries, and who caught each
// species in that order.
//
// ponytail: every row on every ask (386 × 2 per Pib); an aggregate query when the Pibs are many.
func (s *Service) build(ctx context.Context, me int64) ([]Entry, [species + 1][]Who, []Leader, error) {
	var caught [species + 1][]Who
	side := map[int64]runs.Side{}
	for _, sd := range []runs.Side{runs.Magma, runs.Aqua} {
		ids, err := s.runs.OnSide(ctx, sd)
		if err != nil {
			return nil, caught, nil, err
		}
		for _, id := range ids {
			side[id] = sd
		}
	}
	all, err := s.pibs.All(ctx)
	if err != nil {
		return nil, caught, nil, err
	}
	name := map[int64]string{}
	for _, p := range all {
		name[p.ID] = p.Name
	}
	var tiers [387]Tier
	if s.Tiers != nil {
		tiers = s.Tiers(ctx)
	}
	n := names(s.read(ctx))
	out := make([]Entry, species)
	for i := range out {
		dex := uint16(i + 1)
		out[i] = Entry{N: dex, Tier: tiers[dex].Letter, Points: tiers[dex].Points}
		out[i].Hoenn = slices.Index(gen3.HoennDex[:], dex) + 1
	}
	rows, err := s.db.Query(ctx, "SELECT species, kind, pib_id, at FROM dex_owners ORDER BY species, kind, at NULLS LAST, pib_id")
	if err != nil {
		return nil, caught, nil, err
	}
	var dex uint16
	var kind string
	var pib int64
	var at *time.Time
	_, err = pgx.ForEachRow(rows, []any{&dex, &kind, &pib, &at}, func() error {
		e := &out[dex-1]
		w := Who{Pib: pib, Name: name[pib], Side: side[pib], At: at}
		count, firstOf := &e.Seen, &e.FirstSeen
		if kind == "caught" {
			count, firstOf = &e.Caught, &e.FirstCaught
			caught[dex] = append(caught[dex], w)
		}
		switch w.Side {
		case runs.Magma:
			count.Magma++
		case runs.Aqua:
			count.Aqua++
		}
		if *firstOf == nil {
			*firstOf = &w
		}
		if w.Pib == me && (kind == "caught" || e.Mine == "") {
			e.Mine = kind
		}
		return nil
	})
	if err != nil {
		return nil, caught, nil, err
	}
	firsts := map[int64]int{}
	for i := range out {
		if e := &out[i]; e.FirstSeen == nil {
			e.Tier, e.Points = "", 0 // no spoilers: an unseen S+ is a legend
		} else if n != nil {
			e.Name = n[i]
		}
		if f := out[i].FirstCaught; f != nil && f.At != nil {
			firsts[f.Pib]++
		}
	}
	leaders := []Leader{}
	for pib, c := range firsts {
		leaders = append(leaders, Leader{pib, name[pib], side[pib], c})
	}
	slices.SortFunc(leaders, func(a, b Leader) int { return cmp.Or(cmp.Compare(b.Firsts, a.Firsts), cmp.Compare(a.Pib, b.Pib)) })
	return out, caught, leaders[:min(5, len(leaders))], nil
}

// List is the Pokédex as the Pib me sees it.
func (s *Service) List(ctx context.Context, me int64) (Dex, error) {
	entries, _, leaders, err := s.build(ctx, me)
	if err != nil {
		return Dex{}, fmt.Errorf("dex: %w", err)
	}
	return Dex{entries, leaders}, nil
}

// Card is species dex's card as the Pib me sees it.
func (s *Service) Card(ctx context.Context, me int64, dex uint16) (Species, error) {
	if dex < 1 || dex > species {
		return Species{}, ErrNoSpecies
	}
	entries, caught, _, err := s.build(ctx, me)
	if err != nil {
		return Species{}, fmt.Errorf("dex: %w", err)
	}
	c := Species{Entry: entries[dex-1]}
	c.Owners.Magma, c.Owners.Aqua = []Who{}, []Who{}
	for _, w := range caught[dex] {
		if w.Side == runs.Aqua {
			c.Owners.Aqua = append(c.Owners.Aqua, w)
		} else {
			c.Owners.Magma = append(c.Owners.Magma, w)
		}
	}
	if c.FirstSeen == nil {
		return c, nil // nobody has seen it: no spoilers
	}
	books := s.read(ctx)
	c.Where = []Place{}
	wild := 0
	for _, g := range []carts.Game{carts.GameRuby, carts.GameSapphire, carts.GameEmerald} {
		if b := books[g]; b != nil {
			c.Where = append(c.Where, Place{Game: g, Slots: append([]gen3.Slot{}, b.wild[dex]...)})
			if len(b.wild[dex]) > 0 {
				wild++
			}
		}
	}
	for i := range c.Where {
		c.Where[i].Only = len(books) == len(games) && wild == 1 && len(c.Where[i].Slots) > 0
	}
	return c, nil
}
