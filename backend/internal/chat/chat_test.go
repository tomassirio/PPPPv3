package chat_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/chat"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

type ping struct {
	pib  int64
	kind string
	line int64
}

// world is a chat service on real Postgres and Redis, with live sends, map positions and pings
// recorded.
type world struct {
	t     *testing.T
	s     *chat.Service
	db    *pgxpool.Pool
	pibs  *pibs.Service
	mu    sync.Mutex
	sent  map[int64][]any
	pings []ping
	maps  map[int64]string // pib → map key, for Near
}

var limits = chat.Limits{MaxLen: 300, Every: time.Second, MassEvery: 10 * time.Minute, Retention: 180 * 24 * time.Hour}

func newWorld(t *testing.T, lim chat.Limits) *world {
	db := testkit.Postgres(t)
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ps := pibs.New(db)
	w := &world{t: t, db: db, pibs: ps, sent: map[int64][]any{}, maps: map[int64]string{}}
	w.s = chat.New(db, testkit.Redis(t), ps, runs.New(db, cs, ps), lim)
	w.s.Send = func(pib int64, v any) {
		w.mu.Lock()
		defer w.mu.Unlock()
		w.sent[pib] = append(w.sent[pib], v)
	}
	w.s.Online = func(pib int64) bool { return pib%2 == 1 }
	w.s.Near = func(pib int64) (string, []int64) {
		key := w.maps[pib]
		if key == "" {
			return "", nil
		}
		var on []int64
		for p, k := range w.maps {
			if k == key {
				on = append(on, p)
			}
		}
		slices.Sort(on)
		return key, on
	}
	w.s.OnPing = func(_ context.Context, pib int64, kind string, l chat.Line) {
		w.pings = append(w.pings, ping{pib, kind, l.ID})
	}
	return w
}

// pib makes a Pib named name, on side ("" for no run).
func (w *world) pib(name string, side runs.Side) pibs.Pib {
	ctx := context.Background()
	p, err := w.pibs.Ensure(ctx, name+"@x.io", name)
	if err != nil {
		w.t.Fatal(err)
	}
	if side != "" {
		var cart int64
		if err := w.db.QueryRow(ctx, "INSERT INTO cartridges (game, revision, sha1) VALUES ('emerald', '1.0', $1) RETURNING id", name).Scan(&cart); err != nil {
			w.t.Fatal(err)
		}
		if _, err := w.db.Exec(ctx, "INSERT INTO runs (pib_id, cartridge_id, game, side) VALUES ($1, $2, 'emerald', $3)", p.ID, cart, side); err != nil {
			w.t.Fatal(err)
		}
	}
	return p
}

// got is the ids of the lines pib was sent, in order; reset clears sends and pings.
func (w *world) got(pib int64) []int64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	var ids []int64
	for _, v := range w.sent[pib] {
		if l, ok := v.(chat.Line); ok {
			ids = append(ids, l.ID)
		}
	}
	return ids
}

func (w *world) reset() {
	w.mu.Lock()
	defer w.mu.Unlock()
	clear(w.sent)
	w.pings = nil
}

// post sends a line (worlds that post fast have Every: 0, no rate limit).
func (w *world) post(from pibs.Pib, ch chat.Channel, to, text string) (chat.Line, error) {
	return w.s.Post(context.Background(), from, ch, to, text)
}

func TestMentionsParse(t *testing.T) {
	for text, want := range map[string][]string{
		"@JO wanna 2v2?":         {"jo"},
		"hi @ana, @Jo and @ANA!": {"ana", "jo"},
		"mail me a@b.io":         nil,
		"@x too short, @ok":      {"ok"},
		"@seventeen_chars_x no":  nil,
		"@team go! @all":         {"team", "all"},
		"ñ@jo (@cami)":           {"jo", "cami"},
		"@jo@ana":                nil,
		"nothing here":           nil,
	} {
		if got := chat.Mentions(text); !slices.Equal(got, want) {
			t.Errorf("Mentions(%q) = %v, want %v", text, got, want)
		}
	}
	if got := chat.Clean(" hi\x00 there\n​😀 \xff"); got != "hi there​😀" {
		t.Errorf("Clean = %q", got)
	}
}

func TestReach(t *testing.T) {
	w := newWorld(t, chat.Limits{MaxLen: 10, MassEvery: 10 * time.Minute})
	ana, jo, cami, lu := w.pib("ana", runs.Magma), w.pib("jo", runs.Magma), w.pib("cami", runs.Aqua), w.pib("lu", "")

	l, err := w.post(ana, chat.Team, "", "hi team")
	if err != nil || l.From.Handle != "ana" || l.From.Side != runs.Magma || l.To != nil {
		t.Fatalf("team: %+v %v", l, err)
	}
	if !slices.Equal(w.got(ana.ID), []int64{l.ID}) || !slices.Equal(w.got(jo.ID), []int64{l.ID}) || w.got(cami.ID) != nil || w.got(lu.ID) != nil {
		t.Fatalf("team reached %v", w.sent)
	}
	if _, err := w.post(lu, chat.Team, "", "hi"); !errors.Is(err, chat.ErrNoSide) {
		t.Fatalf("team without a side: %v", err)
	}

	w.reset()
	l, _ = w.post(lu, chat.All, "", "hello all")
	for _, p := range []pibs.Pib{ana, jo, cami, lu} {
		if !slices.Equal(w.got(p.ID), []int64{l.ID}) {
			t.Fatalf("all: %s got %v", p.Handle, w.got(p.ID))
		}
	}

	w.reset()
	l, err = w.post(ana, chat.DM, "@CAMI", "rematch?")
	if err != nil || l.To == nil || l.To.Pib != cami.ID || w.got(jo.ID) != nil || w.got(cami.ID) == nil || w.got(ana.ID) == nil {
		t.Fatalf("dm: %+v %v %v", l, err, w.sent)
	}
	if !slices.Equal(w.pings, []ping{{cami.ID, "dm", l.ID}}) {
		t.Fatalf("dm pings: %v", w.pings)
	}
	for _, to := range []string{"nobody", "ana", ""} {
		if _, err := w.post(ana, chat.DM, to, "hi"); !errors.Is(err, chat.ErrNoTarget) {
			t.Fatalf("dm to %q: %v", to, err)
		}
	}

	w.reset()
	if _, err := w.post(ana, chat.Say, "", "hey"); !errors.Is(err, chat.ErrNowhere) {
		t.Fatalf("say from nowhere: %v", err)
	}
	w.maps[ana.ID], w.maps[cami.ID], w.maps[jo.ID] = "MAP_ROUTE101", "MAP_ROUTE101", "MAP_ROUTE102"
	l, err = w.post(ana, chat.Say, "", "hey")
	if err != nil || w.got(cami.ID) == nil || w.got(jo.ID) != nil {
		t.Fatalf("say: %v %v", err, w.sent)
	}

	for _, c := range []struct {
		ch   chat.Channel
		text string
		want error
	}{
		{chat.All, " \n ", chat.ErrBadText}, {chat.All, "12345678901", chat.ErrTooLong}, {"shout", "hi", chat.ErrBadChan},
	} {
		if _, err := w.post(ana, c.ch, "", c.text); !errors.Is(err, c.want) {
			t.Errorf("%s %q: %v, want %v", c.ch, c.text, err, c.want)
		}
	}
	if _, err := w.post(ana, chat.All, "", "😀😀😀😀😀😀😀😀😀😀"); err != nil {
		t.Errorf("10 emoji are 10 runes: %v", err)
	}
}

func TestMentionReach(t *testing.T) {
	w := newWorld(t, chat.Limits{MaxLen: 300, MassEvery: 10 * time.Minute})
	ana, jo, jose, cami := w.pib("ana", runs.Magma), w.pib("jo", runs.Magma), w.pib("jose", runs.Aqua), w.pib("cami", runs.Aqua)
	pinged := func(l chat.Line) []int64 { s := slices.Clone(l.Mentions); slices.Sort(s); return s }

	// In Aqua's team channel, Magma's JO hears nothing, so is not pinged; @cami is.
	l, _ := w.post(jose, chat.Team, "", "@jo @cami @jose look")
	if !slices.Equal(pinged(l), []int64{cami.ID}) || !slices.Equal(w.pings, []ping{{cami.ID, "mention", l.ID}}) {
		t.Fatalf("team mentions: %v %v", l.Mentions, w.pings)
	}
	// @all in a team channel reaches the team only.
	w.reset()
	l, _ = w.post(ana, chat.Team, "", "@all regroup")
	if !slices.Equal(pinged(l), []int64{jo.ID}) {
		t.Fatalf("@all in team: %v", l.Mentions)
	}
	// Ana's mass mention slot is used: @team in all now goes without pings; JO's own is free.
	l, _ = w.post(ana, chat.All, "", "@team now")
	if len(l.Mentions) != 0 {
		t.Fatalf("over the mass limit: %v", l.Mentions)
	}
	l, _ = w.post(jo, chat.All, "", "@team now")
	if !slices.Equal(pinged(l), []int64{ana.ID}) {
		t.Fatalf("@team in all: %v", l.Mentions)
	}
	// say: x is pinged only on the map.
	w.maps[ana.ID], w.maps[cami.ID] = "MAP_ROUTE101", "MAP_ROUTE101"
	l, _ = w.post(ana, chat.Say, "", "@cami @jo here")
	if !slices.Equal(pinged(l), []int64{cami.ID}) {
		t.Fatalf("say mentions: %v", l.Mentions)
	}
	// A DM's receiver mentioned in it gets one ping, the dm.
	w.reset()
	l, _ = w.post(ana, chat.DM, "jo", "@jo hi")
	if !slices.Equal(w.pings, []ping{{jo.ID, "dm", l.ID}}) {
		t.Fatalf("dm + mention: %v", w.pings)
	}
}

func TestLimits(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t, limits)
	ana := w.pib("ana", runs.Magma)
	if _, err := w.post(ana, chat.All, "", "one"); err != nil {
		t.Fatal(err)
	}
	var wait chat.WaitError
	if _, err := w.post(ana, chat.All, "", "two"); !errors.As(err, &wait) || wait.Muted || time.Until(wait.Until) > time.Second {
		t.Fatalf("too fast: %v", err)
	}
	if _, err := w.post(ana, chat.All, "", ""); !errors.Is(err, chat.ErrBadText) {
		t.Fatalf("a bad line is refused before the rate limit: %v", err)
	}
	muted, _ := w.pibs.Mute(ctx, 0, ana.ID, time.Hour)
	if _, err := w.post(muted, chat.All, "", "three"); !errors.As(err, &wait) || !wait.Muted || !strings.Contains(err.Error(), "muted until") {
		t.Fatalf("muted: %v", err)
	}
}

func TestDeleteAndPrune(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t, chat.Limits{MaxLen: 300, Retention: 24 * time.Hour})
	ana, jo := w.pib("ana", runs.Magma), w.pib("jo", runs.Magma)
	admin := w.pib("boss", "")
	if err := w.pibs.SeedAdmins(ctx, []string{"boss@x.io"}); err != nil {
		t.Fatal(err)
	}
	admin, _ = w.pibs.ByID(ctx, admin.ID)
	l1, _ := w.post(ana, chat.All, "", "one")
	l2, _ := w.post(ana, chat.All, "", "two")
	if err := w.s.Delete(ctx, jo, l1.ID); !errors.Is(err, chat.ErrNotYours) {
		t.Fatalf("someone else's: %v", err)
	}
	w.reset()
	if err := w.s.Delete(ctx, ana, l1.ID); err != nil {
		t.Fatal(err)
	}
	if got := w.sent[jo.ID]; len(got) != 1 || got[0] != (chat.Del{T: "del", ID: l1.ID}) {
		t.Fatalf("del sent: %v", got)
	}
	if err := w.s.Delete(ctx, ana, l1.ID); !errors.Is(err, chat.ErrNotFound) {
		t.Fatalf("deleted twice: %v", err)
	}
	if err := w.s.Delete(ctx, admin, l2.ID); err != nil {
		t.Fatalf("admin: %v", err)
	}
	var by int64
	if err := w.db.QueryRow(ctx, "SELECT deleted_by FROM messages WHERE id = $1", l2.ID).Scan(&by); err != nil || by != admin.ID {
		t.Fatalf("deleted_by %d %v", by, err)
	}

	if _, err := w.db.Exec(ctx, "UPDATE messages SET at = now() - interval '25 hours' WHERE id = $1", l1.ID); err != nil {
		t.Fatal(err)
	}
	if n, err := w.s.Prune(ctx, time.Now()); err != nil || n != 1 {
		t.Fatalf("prune: %d %v", n, err)
	}
	forever := chat.New(w.db, nil, w.pibs, nil, chat.Limits{})
	if n, err := forever.Prune(ctx, time.Now().Add(1000*time.Hour)); err != nil || n != 0 {
		t.Fatalf("retention 0 prunes nothing: %d %v", n, err)
	}
}

func TestAnnounce(t *testing.T) {
	w := newWorld(t, limits)
	ana, jo := w.pib("ana", runs.Magma), w.pib("jo", "")
	if err := w.s.Announce(context.Background(), ana.ID, "ana unlocked Champion!"); err != nil {
		t.Fatal(err)
	}
	if len(w.got(ana.ID)) != 1 || len(w.got(jo.ID)) != 1 || len(w.pings) != 0 {
		t.Fatalf("announce reached %v, pinged %v", w.sent, w.pings)
	}
	h, err := w.s.History(context.Background(), jo.ID, chat.All, 0, 0)
	if err != nil || len(h) != 1 || !h[0].System || h[0].From.Pib != ana.ID || h[0].Text != "ana unlocked Champion!" {
		t.Fatalf("history = %+v %v", h, err)
	}
	// A system line is not the Pib's to delete, even though it is about them; an admin may.
	if err := w.s.Delete(context.Background(), ana, h[0].ID); !errors.Is(err, chat.ErrNotYours) {
		t.Fatalf("ana deleted the system line about her: %v", err)
	}
	boss := w.pib("boss", "")
	if err := w.pibs.SeedAdmins(context.Background(), []string{"boss@x.io"}); err != nil {
		t.Fatal(err)
	}
	boss, _ = w.pibs.ByID(context.Background(), boss.ID)
	if err := w.s.Delete(context.Background(), boss, h[0].ID); err != nil {
		t.Fatalf("admin: %v", err)
	}
}

// A team system line (the daily spy) reaches one side only, live and in its history.
func TestAnnounceTeam(t *testing.T) {
	w := newWorld(t, limits)
	ana, jo, mo := w.pib("ana", runs.Magma), w.pib("jo", runs.Aqua), w.pib("mo", runs.Magma)
	ctx := context.Background()
	if err := w.s.AnnounceTeam(ctx, runs.Magma, jo.ID, "Today's spy target: jo (Aqua)"); err != nil {
		t.Fatal(err)
	}
	if len(w.got(ana.ID)) != 1 || len(w.got(mo.ID)) != 1 || len(w.got(jo.ID)) != 0 || len(w.pings) != 0 {
		t.Fatalf("reached %v, pinged %v", w.sent, w.pings)
	}
	h, err := w.s.History(ctx, mo.ID, chat.Team, 0, 0)
	if err != nil || len(h) != 1 || !h[0].System || h[0].From.Pib != jo.ID || h[0].Text != "Today's spy target: jo (Aqua)" {
		t.Fatalf("magma history = %+v %v", h, err)
	}
	if h, err := w.s.History(ctx, jo.ID, chat.Team, 0, 0); err != nil || len(h) != 0 {
		t.Fatalf("the target's side read it: %+v %v", h, err)
	}
}
