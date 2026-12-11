package ground

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestRender(t *testing.T) {
	two := func(c int) *int { return &c }
	for _, c := range []struct {
		phrase  int
		word    string
		conj    *int
		phrase2 int
		word2   string
		want    string
	}{
		{0, "Team Magma", nil, 0, "", "Team Magma ahead"},
		{2, "Team Aqua", two(1), 8, "rain", "Beware of Team Aqua\nbut praise rain!"},
		{0, "Team Magma", two(2), 3, "diving", "Team Magma ahead\ntherefore try diving"},
		{3, "Surf", two(0), 0, "Kyogre", "Try Surf\nand then Kyogre ahead"},                // starts with the word: as written
		{2, "a trap", two(8), 13, "the rival", "Beware of a trap,\nDon't trust the rival"}, // "," keeps the capital
		{6, "Potion", two(3), 6, "Elixir", "If only I had Potion...\nor if only I had Elixir..."},
	} {
		if got := Render(c.phrase, c.word, c.conj, c.phrase2, c.word2); got != c.want {
			t.Errorf("got %q, want %q", got, c.want)
		}
	}
}

// inbox records every live message, by Pib.
type inbox struct {
	mu  sync.Mutex
	got map[int64][]any
}

func (i *inbox) send(pib int64, v any) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.got[pib] = append(i.got[pib], v)
}

// notes is the last "ground" notes message pib got.
func (i *inbox) notes(t *testing.T, pib int64) NotesHere {
	t.Helper()
	i.mu.Lock()
	defer i.mu.Unlock()
	for j := len(i.got[pib]) - 1; j >= 0; j-- {
		if m, ok := i.got[pib][j].(NotesHere); ok {
			return m
		}
	}
	t.Fatalf("no notes sent to %d", pib)
	return NotesHere{}
}

func TestNotes(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	pib := func(name string) int64 {
		var id int64
		if err := db.QueryRow(ctx, "INSERT INTO pibs (email, name) VALUES ($1, $1) RETURNING id", name+"@x.io").Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	ana, jo, lu := pib("ana"), pib("jo"), pib("lu")
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	in := &inbox{got: map[int64][]any{}}
	s := New(in.send, cs)
	n := NewNotes(db, s, cs, 2, time.Hour)

	w, err := n.Words(ctx)
	if err != nil || len(w.Phrases) != 17 || len(w.Conjunctions) != 9 || len(w.Words[CatThings]) != 45 || len(w.Words[CatPokemon]) != 0 {
		t.Fatalf("words without a cartridge: %v %+v", err, w)
	}

	aqua := Draft{Phrase: 0, Cat: CatThings, Word: "Team Aqua", Scope: "public"}
	if _, err := n.Leave(ctx, ana, aqua); !errors.Is(err, ErrNotStanding) {
		t.Fatalf("no position: %v", err)
	}
	now := time.Now()
	s.Playing(ana, Who{Handle: "ANA", Side: "magma", Game: gen3.Ruby})
	s.Playing(jo, Who{Handle: "JO", Side: "aqua", Game: gen3.Emerald})
	s.Playing(lu, Who{Handle: "LU", Side: "magma", Game: gen3.Sapphire})
	s.move(ana, route101, now)
	s.move(jo, route101, now) // Emerald's Route 101 is the same map, the same tile
	s.move(lu, route101, now)

	for _, bad := range []Draft{
		{Phrase: 0, Cat: CatPokemon, Word: "Bulbasaur", Scope: "public"}, // no cartridge: no Pokémon yet
		{Phrase: 17, Cat: CatThings, Word: "rain", Scope: "public"},
		{Phrase: 0, Cat: CatThings, Word: "rain", Scope: "everyone"},
		{Phrase: 0, Cat: CatThings, Word: "rain", Scope: "public", Cat2: CatThings, Word2: "fog"}, // a second part without a conjunction
		{Phrase: 0, Cat: CatThings, Word: "rain", Scope: "public", Conj: new(int)},                // a conjunction without a second part
	} {
		if _, err := n.Leave(ctx, ana, bad); !errors.Is(err, ErrBadNote) {
			t.Errorf("%+v: %v", bad, err)
		}
	}

	note, err := n.Leave(ctx, ana, aqua)
	if err != nil || note.Text != "Team Aqua ahead" || note.X != 5 || note.Y != 7 || !note.Mine || note.Side != "magma" {
		t.Fatalf("leave: %v %+v", err, note)
	}
	if m := in.notes(t, jo); m.Map != "MAP_ROUTE101" || len(m.Notes) != 1 || m.Notes[0].Mine || m.Notes[0].Handle != "ANA" {
		t.Fatalf("JO sees %+v", m)
	}
	if _, err := n.Leave(ctx, jo, aqua); !errors.Is(err, ErrTaken) {
		t.Fatalf("a second public note on the tile: %v", err)
	}
	team := Draft{Phrase: 2, Cat: CatThings, Word: "a trap", Scope: "team"}
	if _, err := n.Leave(ctx, jo, team); err != nil {
		t.Fatalf("Aqua's team note: %v", err)
	}
	if _, err := n.Leave(ctx, lu, team); err != nil {
		t.Fatalf("Magma's team note on the same tile: %v", err)
	}
	if m := in.notes(t, ana); len(m.Notes) != 2 || m.Notes[1].Handle != "LU" {
		t.Fatalf("ANA reads Magma's notes only: %+v", m.Notes)
	}
	if m := in.notes(t, jo); len(m.Notes) != 2 || m.Notes[1].Handle != "JO" || m.Notes[1].Scope != "team" {
		t.Fatalf("JO reads Aqua's notes only: %+v", m.Notes)
	}

	// Good: not your own, once, never a team note you cannot read. Its author hears of it.
	var told []int64
	n.OnGood = func(_ context.Context, author int64) { told = append(told, author) }
	if err := n.Good(ctx, ana, note.ID); !errors.Is(err, ErrOwnNote) {
		t.Fatalf("own note: %v", err)
	}
	for range 2 {
		if err := n.Good(ctx, jo, note.ID); err != nil {
			t.Fatal(err)
		}
	}
	if m := in.notes(t, jo); m.Notes[0].Goods != 1 || !m.Notes[0].Good {
		t.Fatalf("JO found it good once: %+v", m.Notes[0])
	}
	if len(told) == 0 || told[0] != ana {
		t.Fatalf("OnGood told %v, want ana", told)
	}
	if _, best, _ := n.Feats(ctx, ana); best != 1 {
		t.Fatalf("ana's best note has %d goods, want 1", best)
	}
	if m := in.notes(t, ana); m.Notes[0].Goods != 1 || m.Notes[0].Good {
		t.Fatalf("ANA sees the count: %+v", m.Notes[0])
	}
	joTeam := in.notes(t, jo).Notes[1].ID
	if err := n.Good(ctx, ana, joTeam); !errors.Is(err, ErrNoNote) {
		t.Fatalf("the other side's team note: %v", err)
	}

	// Not free (a text box, a menu): no note.
	busy := route101
	busy.X, busy.Free = 6, false
	s.move(ana, busy, now)
	if _, err := n.Leave(ctx, ana, aqua); !errors.Is(err, ErrNotStanding) {
		t.Fatalf("not free: %v", err)
	}

	// Remove: the author or an admin.
	if err := n.Remove(ctx, jo, false, note.ID); !errors.Is(err, ErrNotYours) {
		t.Fatalf("someone else's: %v", err)
	}
	if err := n.Remove(ctx, lu, true, note.ID); err != nil {
		t.Fatalf("admin: %v", err)
	}
	if m := in.notes(t, ana); len(m.Notes) != 1 {
		t.Fatalf("after the remove ANA reads %+v", m.Notes)
	}

	// The cap: ANA keeps her 2 newest.
	var ids []int64
	for x := int16(10); x < 13; x++ {
		at := route101
		at.X = x
		s.move(ana, at, now)
		nt, err := n.Leave(ctx, ana, aqua)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, nt.ID)
	}
	var kept []int64
	rows, _ := db.Query(ctx, "SELECT id FROM notes WHERE pib_id = $1 ORDER BY id", ana)
	for rows.Next() {
		var id int64
		_ = rows.Scan(&id)
		kept = append(kept, id)
	}
	if len(kept) != 2 || kept[0] != ids[1] || kept[1] != ids[2] {
		t.Fatalf("kept %v of %v", kept, ids)
	}
	// Feats count every note ANA left, kept or not; her good note went with the cap.
	if left, best, err := n.Feats(ctx, ana); err != nil || left != 4 || best != 0 {
		t.Fatalf("ana's feats = %d %d %v, want 4 0", left, best, err)
	}
	if left, best, _ := n.Feats(ctx, jo); left != 1 || best != 0 {
		t.Fatalf("jo's feats = %d %d", left, best)
	}

	// Expired: unread, and its tile is free again.
	if _, err := db.Exec(ctx, "UPDATE notes SET at = now() - interval '2 hours' WHERE id = $1", ids[2]); err != nil {
		t.Fatal(err)
	}
	n.Enter(jo, "MAP_ROUTE101")
	for _, v := range in.notes(t, jo).Notes {
		if v.ID == ids[2] {
			t.Fatal("an expired note is sent")
		}
	}
	at := route101
	at.X = 12
	s.move(jo, at, now)
	if _, err := n.Leave(ctx, jo, aqua); err != nil {
		t.Fatalf("on an expired note's tile: %v", err)
	}
}
