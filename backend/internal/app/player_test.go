package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/chat"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/mentor"
	"github.com/tomassirio/PPPPv3/backend/internal/nuzlocke"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/config"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
	"github.com/tomassirio/PPPPv3/backend/internal/report"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/score"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
	"github.com/tomassirio/PPPPv3/backend/internal/turf"
	"github.com/tomassirio/PPPPv3/backend/internal/veterans"
)

// quiet are the projection tables the whole-system journey leaves empty: what needs a tick, a
// season, a spy or a week, which the ev:world test covers (game_test.go).
var quiet = []string{"pack_picks", "records", "ticks", "zone_days", "weeks", "seasons", "turf_handicaps", "spy_targets", "turf_pibs",
	"achievements", "achievement_checks", "nuzlocke_balls", "scores"}

// caughtUp waits until every reader has applied the last event of each of its topics.
func caughtUp(t *testing.T, db *pgxpool.Pool, rdb *redis.Client, rs []events.Reader) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	for _, r := range rs {
		for _, topic := range r.Topics {
			last, err := events.Before(ctx, rdb, topic, "", 1)
			if err != nil {
				t.Fatal(err)
			}
			if len(last) == 0 {
				continue
			}
			if err := events.Wait(ctx, db, r.Name, topic, last[0].ID); err != nil {
				t.Fatalf("%s on %s: %v", r.Name, topic, err)
			}
		}
	}
}

// TestPlayerReplayIsDeterministic is the whole system's replay (phase 6's proof): a scripted journey
// through the services as the brain wires them (each write appended to its topic, then applied by
// the live readers): access asked and approved, a handle, a mode, the first day tour, a run, reports, a claim and its
// gifts delivered, a mentor's pick, gift and drop, a veterans import, withdrawal and Pokédex
// delivered, a game clear, a USOABDNTT run's Nuzlocke deaths and game over and the next run, chat
// lines and a delete, notes, a mute, v2's scores, v1's players, an invasion won. Every projection
// table wiped (truncated) and every reader replayed: each table comes back the same, rows from before
// go-live (genesis) included.
func TestPlayerReplayIsDeterministic(t *testing.T) {
	ctx := context.Background()
	db, rdb := testkit.Postgres(t), testkit.Redis(t)
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range []string{"sapphire", "emerald"} {
		if _, err := db.Exec(ctx, "INSERT INTO cartridges (game, revision, sha1) VALUES ($1, '1.0', $1)", g); err != nil {
			t.Fatal(err)
		}
	}
	// Before go-live: Gus, an Experienced Pib with a Magma run, in the tables and their genesis copies.
	var gus, gusRun int64
	if err := db.QueryRow(ctx, "INSERT INTO pibs (email, name, mode) VALUES ('gus@x.io', 'Gus', 'experienced') RETURNING id").Scan(&gus); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `INSERT INTO runs (pib_id, cartridge_id, game, side, tone, tier_seen)
		SELECT $1, id, 'sapphire', 'magma', 0, 'C' FROM cartridges WHERE game = 'sapphire' RETURNING id`, gus).Scan(&gusRun); err != nil {
		t.Fatal(err)
	}
	// Gus was a Gym Leader when tier-ups shipped (migration 0055): seen already.
	if _, err := db.Exec(ctx, "INSERT INTO genesis_tiers VALUES ($1, 'C')", gusRun); err != nil {
		t.Fatal(err)
	}
	for _, tb := range []string{"pibs", "runs"} {
		if _, err := db.Exec(ctx, "INSERT INTO genesis_"+tb+" SELECT * FROM "+tb); err != nil {
			t.Fatal(err)
		}
	}

	ps := pibs.New(db)
	rs := runs.New(db, cs, ps)
	rs.Strength = func(context.Context) (map[runs.Side]float64, error) {
		return map[runs.Side]float64{runs.Magma: 1, runs.Aqua: 1}, nil
	}
	t0 := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	tick := turf.LastTick(t0)
	re := report.New(db, rs, ps)
	re.Tick, re.NextTick = func(context.Context) (time.Time, error) { return tick, nil }, turf.NextTick
	me := mentor.New(db, rs, ps, time.UTC)
	var bells int
	me.Alert = func(context.Context, int64, string, string) error { bells++; return nil }
	vs := veterans.New(db)
	pibUUIDs(db)
	t.Cleanup(func() { events.PibUUID, events.PibOf = nil, nil })
	wire(db, rdb, ps, rs, re, me, vs)
	w := gameWorld{db: db, rdb: rdb, rs: rs, ps: ps, cs: cs, tables: projectionTables(), nz: func(context.Context, int64) (nuzlocke.World, bool) {
		names := make([]string, 412)
		names[gen3.SpeciesOf(277)], names[gen3.SpeciesOf(265)], names[gen3.SpeciesOf(288)] = "Treecko", "Wurmple", "Zigzagoon"
		areas := make([]string, 20)
		areas[16], areas[17] = "Route 104", "Route 102"
		return nuzlocke.World{Game: gen3.Emerald, Areas: gen3.NewAreas([][]uint8{{16, 17}}, areas), Species: names}, true
	}}
	readers := func() []events.Reader { return append(append(w.readers(), playerReaders()...), socialReaders()...) }
	live, stop := context.WithCancel(ctx)
	defer stop()
	lr := readers()
	for _, r := range lr {
		if err := r.Ensure(ctx, db, rdb); err != nil { // as the brain: before anything appends
			t.Fatal(err)
		}
		go r.Run(live, db, rdb)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	// Olga joined in phase 4, when joined carried no id or uuid: migration 0038 kept hers by email
	// (genesis_pib_ids), so a replay gives her the same, whatever the tables hold.
	must(events.Do(ctx, db, writer(db, rdb, evPlayer, "pibs"), pibs.Apply, events.Event{Kind: "joined",
		Data: events.Data(map[string]string{"email": "olga@x.io", "name": "Olga"})}))
	olga, err := ps.ByEmail(ctx, "olga@x.io")
	must(err)
	var olgaUUID string
	must(db.QueryRow(ctx, "INSERT INTO genesis_pib_ids SELECT email, id, uuid FROM pibs WHERE id = $1 RETURNING uuid::text", olga.ID).Scan(&olgaUUID))
	_, err = ps.SetHandle(ctx, olga.ID, "Olga") // stamped with her uuid
	must(err)
	if last, err := events.Before(ctx, rdb, evPlayer, "", 1); err != nil || last[0].Kind != "handle" || last[0].UUID != olgaUUID {
		t.Fatalf("olga's handle event %+v %v: want her uuid %s", last, err, olgaUUID)
	}

	// Rae asks for access and is let in; Dee is not; an admin joins.
	must(ps.RequestAccess(ctx, "rae@x.io", "Rae", ""))
	must(ps.RequestAccess(ctx, "dee@x.io", "Dee", ""))
	must(ps.RequestAccess(ctx, "rae@x.io", "Rae", "")) // again: nothing
	rae, err := ps.Approve(ctx, "rae@x.io")
	must(err)
	must(ps.Deny(ctx, "dee@x.io"))
	must(ps.SeedAdmins(ctx, []string{"boss@x.io"}))
	if _, err := ps.SetHandle(ctx, rae.ID, "Roo"); err != nil {
		t.Fatal(err)
	}
	if _, err := ps.SetHandle(ctx, gus, "Roo"); err != pibs.ErrHandleTaken {
		t.Fatalf("a taken handle: %v", err)
	}
	_, err = ps.SetMode(ctx, rae.ID, "rookie")
	must(err)
	_, err = ps.SetSprite(ctx, rae.ID, "steven")
	must(err)
	_, err = ps.Toured(ctx, rae.ID) // the first day tour
	must(err)
	raeRun, err := rs.Start(ctx, rae.ID, runs.Magma, carts.GameSapphire)
	must(err)
	if _, err := rs.Start(ctx, rae.ID, runs.Magma, carts.GameSapphire); err != runs.ErrHasRun {
		t.Fatalf("a second start: %v", err)
	}
	// Nia plays USOABDNTT on Aqua.
	nia, err := ps.Ensure(ctx, "nia@x.io", "Nia")
	must(err)
	_, err = ps.SetMode(ctx, nia.ID, "nuzlocke")
	must(err)
	niaRun, err := rs.Start(ctx, nia.ID, runs.Aqua, carts.GameEmerald)
	must(err)
	if raeRun.Tone != 1 || niaRun.Tone != 0 { // Gus has Magma's 0
		t.Fatalf("tones rae %d nia %d", raeRun.Tone, niaRun.Tone)
	}
	// Tier-ups seen: Rae's up to D (then a stale tab's E changes nothing), Nia's E on her first run.
	_, err = rs.SeenTier(ctx, rae.ID, "D")
	must(err)
	if r, err := rs.SeenTier(ctx, rae.ID, "E"); err != nil || r.TierSeen != "D" {
		t.Fatalf("rae's tier seen %q %v", r.TierSeen, err)
	}
	_, err = rs.SeenTier(ctx, nia.ID, "E")
	must(err)

	// Reports, each with its Who as the brain's recorder sends it.
	sc := score.New(db, rs, ps)
	g := newGameLog(rdb)
	g.who = func(ctx context.Context, r runs.Run) (score.Who, error) { return sc.WhoOf(ctx, r, false) }
	rae1 := gen3.Snapshot{Name: "RAE", Badges: 1, Party: []gen3.Mon{{Dex: 252, Level: 7}}, Owned: dexSet(252), Seen: dexSet(252)}
	must(g.report(ctx, t0, raeRun, rae1, []gen3.Event{{Kind: "seen", Data: map[string]any{"dex": 252}}}, true))
	// Nia's USOABDNTT: Treecko faints to a wild Zigzagoon on Route 104 (the rules see the battle).
	leafy := gen3.Mon{Personality: 1, OTID: 0xABCD1234, Species: gen3.SpeciesOf(277), Dex: 277, Level: 5, HP: 20, MaxHP: 20, Met: 16, MetLevel: 5, Nick: "LEAFY"}
	wurm := gen3.Mon{Personality: 2, OTID: 0xABCD1234, Species: gen3.SpeciesOf(265), Dex: 265, Level: 5, HP: 20, MaxHP: 20, Met: 16, MetLevel: 5, Nick: "WURMPLE"}
	nia1 := gen3.Snapshot{Name: "NIA", TrainerID: 0x1234, OTID: 0xABCD1234, Party: []gen3.Mon{leafy, wurm}, Balls: 5}
	must(g.report(ctx, t0.Add(time.Second), niaRun, nia1, nil, true))
	leafy.HP = 0
	nia1.Party, nia1.PlaySeconds = []gen3.Mon{leafy, wurm}, 9
	nia1.Battle = gen3.Battle{On: true, Wild: true, Mons: []gen3.BattleMon{{Species: gen3.SpeciesOf(277)}, {Foe: true, Species: gen3.SpeciesOf(288)}}}
	must(g.report(ctx, t0.Add(2*time.Second), niaRun, nia1, nil, true))

	// Settings and gags (8e, 8f): Rae picks a Spinda, turns zone alerts off and types the Konami code
	// (twice: it pays once).
	_, err = ps.SetAvatar(ctx, rae.ID, "mon:280")
	must(err)
	_, err = ps.SetAlertsOff(ctx, rae.ID, []string{"flip"})
	must(err)
	if off, err := ps.Quiet(ctx, rae.ID, "flip"); !off || err != nil {
		t.Fatalf("rae's zone alerts: off %v %v", off, err)
	}
	_, err = re.Konami(ctx, rae.ID)
	must(err)
	if _, err := re.Konami(ctx, rae.ID); err != report.ErrKonami {
		t.Fatalf("konami twice: %v", err)
	}

	// Gus mentors Rae and sends a gift; Rae claims the day's reward; the gifts land.
	must(me.Pick(ctx, gus, rae.ID))
	_, err = me.Send(ctx, gus, "rare-candy")
	must(err)
	_, err = re.Claim(ctx, rae.ID, nil)
	must(err)
	if _, err := re.Claim(ctx, rae.ID, nil); err != report.ErrClaimed {
		t.Fatalf("claimed twice: %v", err)
	}
	var landed []report.Gift
	gifts(rs.ByID, re, me, func(_ int64, gf report.Gift) error { landed = append(landed, gf); return nil }, func(int64, any) {})(raeRun.ID)
	if len(landed) < 3 || bells != 2 {
		t.Fatalf("landed %v, bells %d", landed, bells)
	}
	must(me.Drop(ctx, rae.ID, gus))

	// Rae, a v2 veteran, enters the Hall of Fame: her Pokémon and Pokédex come over.
	must(vs.Import(ctx, veterans.Collection{Source: "v2", Email: "rae@x.io", Game: "gold", Trainer: "RAE", Seen: []byte{1}, Caught: []byte{1},
		Mons: []veterans.Mon{{Box: 0, Slot: 0, Foreign: gen3.Foreign{Dex: 1, Name: "BULBASAUR", Level: 9}}}}))
	rae1.GameClear = true
	must(g.report(ctx, t0.Add(time.Minute), raeRun, rae1, nil, true))
	cleared, err := rs.Clear(ctx, raeRun.ID, "rookie") // the hook, on the game clear: ev:game
	must(err)
	if !cleared {
		t.Fatal("not cleared")
	}
	caughtUp(t, db, rdb, lr)
	var mon int64
	must(db.QueryRow(ctx, "SELECT id FROM vet_mons").Scan(&mon))
	must(vs.Withdraw(ctx, raeRun.ID, "rae@x.io", mon))
	var wrote, dexes int
	vetDeliverOnce(vets{run: rs.ByID, pib: ps.ByID, svc: vs, trust: func(int64, int64) {},
		mon: func(int64, gen3.Foreign) error { wrote++; return nil }, dex: func(int64, []byte, []byte) error { dexes++; return nil },
		toast: func(int64, string) {}, send: func(int64, any) {}})(rae.ID, raeRun.ID)
	if wrote != 1 || dexes != 1 {
		t.Fatalf("veterans wrote %d Pokémon, %d Pokédexes", wrote, dexes)
	}
	if p, _ := ps.ByID(ctx, rae.ID); p.Mode != "experienced" || p.Handle != "Roo" || p.Sprite != "steven" {
		t.Fatalf("rae after the clear: %+v", p)
	}

	// Nia's game over (the hook: ev:game), then her next run.
	must(rs.End(ctx, niaRun.ID, "nuzlocke"))
	caughtUp(t, db, rdb, lr)
	if p, _ := ps.ByID(ctx, nia.ID); p.Mode != "" {
		t.Fatalf("nia's mode after the game over: %q", p.Mode)
	}
	again, err := rs.Again(ctx, nia.ID)
	must(err)
	if again.Tone != 0 || again.Side != runs.Aqua || again.TierSeen != "" {
		t.Fatalf("nia's next run %+v", again)
	}
	caughtUp(t, db, rdb, lr)

	// ev:social: Rae says hello to everyone and whispers to Nia; an admin deletes the whisper. Notes
	// through the notes reader: Rae's, found good by Nia; Nia's, removed.
	ch := chat.New(db, rdb, ps, rs, chat.Limits{MaxLen: 200})
	ch.Social, ch.Admin, ch.Send = writer(db, rdb, evSocial, "chat"), writer(db, rdb, evAdmin, "chat"), func(int64, any) {}
	raeNow, err := ps.ByID(ctx, rae.ID)
	must(err)
	_, err = ch.Post(ctx, raeNow, chat.All, "", "hello all")
	must(err)
	niaNow, err := ps.ByID(ctx, nia.ID)
	must(err)
	dm, err := ch.Post(ctx, raeNow, chat.DM, niaNow.Handle, "psst")
	must(err)
	boss, err := ps.ByEmail(ctx, "boss@x.io")
	must(err)
	must(ch.Delete(ctx, boss, dm.ID))
	notes := writer(db, rdb, evSocial, "notes")
	note := func(kind string, pib int64, d map[string]any) int64 {
		t.Helper()
		if kind == "note" {
			var id int64
			must(db.QueryRow(ctx, "SELECT nextval(pg_get_serial_sequence('notes', 'id'))").Scan(&id))
			d["id"] = id
			d["map"], d["scope"], d["side"], d["text"], d["before"], d["perPib"] = "0.9", "public", "magma", "Try Zigzagoon", t0.Add(-time.Hour), 5
		}
		must(events.Do(ctx, db, notes, ground.ApplyNotes, events.Event{Kind: kind, Pib: pib, Data: events.Data(d)}))
		id, _ := d["id"].(int64)
		return id
	}
	n1 := note("note", rae.ID, map[string]any{"handle": "Roo", "x": 3, "y": 4})
	note("note_good", nia.ID, map[string]any{"id": n1, "author": rae.ID})
	n2 := note("note", nia.ID, map[string]any{"handle": niaNow.Handle, "x": 5, "y": 4})
	note("note_removed", nia.ID, map[string]any{"id": n2})

	// ev:admin: Nia muted for an hour; v2's Trainer Scores; v1's players.
	_, err = ps.Mute(ctx, boss.ID, nia.ID, time.Hour)
	must(err)
	if _, _, err := ps.ImportV2(ctx, strings.NewReader("email,score\nrae@x.io,1234\nnobody@x.io,1\n")); err != nil {
		t.Fatal(err)
	}
	_, err = vs.ImportV1Players(ctx, []string{"rae@x.io", "old@x.io"})
	must(err)

	// Admin 8b: a Mystery Gift to Rae (an item) and to everyone (a Pokémon); Gus's mode overridden;
	// the system lines cleared after one more, and one posted after.
	must(re.Mystery(ctx, boss.ID, []int64{rae.ID}, 68, 2, 0, 0))
	must(re.Mystery(ctx, boss.ID, []int64{rae.ID, again.PibID}, 0, 0, 25, 10))
	if p, err := re.Pending(ctx, rae.ID); err != nil || len(p) != 2 || !p[0].Mystery || p[1].Species != 25 {
		t.Fatalf("rae's mystery gifts %+v %v", p, err)
	}
	_, err = ps.AdminMode(ctx, boss.ID, gus, "rookie")
	must(err)
	if _, err := ps.AdminMode(ctx, boss.ID, gus, "nuzlocke"); err != pibs.ErrIntoNuzlocke {
		t.Fatalf("into USOABDNTT: %v", err)
	}
	must(ch.Announce(ctx, rae.ID, "ROO unlocked something"))
	if n, err := ch.ClearSystem(ctx, boss.ID); err != nil || n != 1 {
		t.Fatalf("cleared %d %v", n, err)
	}
	must(ch.Announce(ctx, rae.ID, "ROO again"))

	// ev:link: Nia's next run wins an invasion (turf pays it as her run was then).
	niaWho, err := sc.WhoOf(ctx, again, false)
	must(err)
	_, err = events.Append(ctx, rdb, evLink, events.Event{At: t0.Add(3 * time.Minute), Kind: "invasion_won", Pib: nia.ID, Run: again.ID,
		Data: events.Data(map[string]any{"who": niaWho, "game": "emerald", "group": 0, "num": 9, "mode": "pvp", "pibs": []int64{rae.ID, nia.ID}})})
	must(err)
	caughtUp(t, db, rdb, lr)
	stop()

	before := w.dump(t)
	for tb, rows := range before {
		if rows == "[]" && !slices.Contains(quiet, tb) {
			t.Errorf("%s is empty after the live readers", tb)
		}
	}
	// Wiped (every projection table truncated) and replayed by fresh readers, as `pppp3 replay all` runs them.
	all := readers()
	sortReaders(all)
	if _, err := db.Exec(ctx, "TRUNCATE "+strings.Join(projectionTables(), ", ")+" CASCADE"); err != nil {
		t.Fatal(err)
	}
	for _, r := range all {
		if err := r.Replay(ctx, db, rdb, true); err != nil {
			t.Fatal(err)
		}
	}
	var id int64
	if err := db.QueryRow(ctx, "SELECT id FROM pibs WHERE uuid = $1 AND email = 'olga@x.io' AND handle = 'Olga'", olgaUUID).Scan(&id); err != nil || id != olga.ID {
		t.Fatalf("olga after the replay: id %d (want %d) %v", id, olga.ID, err)
	}
	after := w.dump(t)
	for _, tb := range w.tables {
		if before[tb] != after[tb] {
			t.Errorf("%s differs after a replay:\nlive     %s\nreplayed %s", tb, before[tb], after[tb])
		}
	}
	for _, r := range readers() {
		if n, err := r.Step(ctx, db, rdb); err != nil || n != 0 {
			t.Fatalf("%s after the replay: %d %v", r.Name, n, err)
		}
	}

	// The admin's view of Nia: her events across topics, and her rows now and before her DM came.
	h := history{db: db, rdb: rdb, cfg: config.Config{DataDir: t.TempDir(), TurfTZ: "UTC", NotesPerPib: 5, NotesRetention: time.Hour}}
	get := func(path string, f http.HandlerFunc, v any) {
		t.Helper()
		r := httptest.NewRequest("GET", path, nil)
		r.SetPathValue("pib", strconv.FormatInt(nia.ID, 10))
		rec := httptest.NewRecorder()
		f(rec, r)
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), v) != nil {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
		}
	}
	var list struct{ Events []historyEntry }
	get("/?topic=", h.Events, &list)
	kinds := map[string]bool{}
	for _, e := range list.Events {
		kinds[e.Topic+" "+e.Kind] = true
	}
	for _, k := range []string{"ev:player joined", "ev:player run_started", "ev:game report", "ev:game game_over", "ev:social line", "ev:social note_good",
		"ev:admin muted", "ev:link invasion_won"} {
		if !kinds[k] {
			t.Errorf("nia's events lack %s: %v", k, kinds)
		}
	}
	var only struct{ Events []historyEntry }
	get("/?topic=ev:admin&kind=muted", h.Events, &only)
	if len(only.Events) != 1 || only.Events[0].Summary == "" {
		t.Fatalf("filtered: %+v", only.Events)
	}
	var now, then struct{ Tables map[string][]map[string]any }
	get("/", h.State, &now)
	if len(now.Tables["pibs"]) != 1 || now.Tables["pibs"][0]["muted_until"] == nil || len(now.Tables["runs"]) != 2 {
		t.Fatalf("nia now: %v", now.Tables)
	}
	get("/?at="+url.QueryEscape(dm.At.Add(-time.Millisecond).Format(time.RFC3339Nano)), h.State, &then)
	if len(then.Tables["pibs"]) != 1 || then.Tables["pibs"][0]["muted_until"] != nil {
		t.Fatalf("nia before her mute: %v", then.Tables["pibs"])
	}
	if after := w.dump(t); after["pibs"] != before["pibs"] || after["messages"] != before["messages"] {
		t.Fatal("the state at a time changed the live tables")
	}
}

// A brain restarted between a Pokédex import and its report: the write's ev:delivery outcome lets
// the next torn-looking report of that run through, once; the live trust is not taken twice.
func TestTrustFromDelivery(t *testing.T) {
	ctx := context.Background()
	rdb := testkit.Redis(t)
	t0 := time.Now()
	r := runs.Run{ID: 5, PibID: 2}
	var torn []gen3.Event
	for n := 1; n <= 15; n++ {
		torn = append(torn, gen3.Event{Kind: "seen", Data: map[string]any{"dex": n}})
	}
	reports := func() int64 { n, _ := rdb.XLen(ctx, evGame).Result(); return n }
	delivered := func() {
		if _, err := events.Append(ctx, rdb, evDelivery, events.Event{At: t0, Kind: "delivered", Run: r.ID, Data: events.Data(map[string]any{"what": "vet_dex", "id": 1})}); err != nil {
			t.Fatal(err)
		}
	}
	g := newGameLog(rdb) // the brain before the restart wrote the Pokédex; this one never saw its import
	delivered()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(g.report(ctx, t0.Add(time.Second), r, gen3.Snapshot{Name: "A"}, torn, true))
	must(g.report(ctx, t0.Add(2*time.Second), r, gen3.Snapshot{Name: "B"}, torn, true))
	if n := reports(); n != 1 {
		t.Fatalf("after a restart: %d reports, want 1", n)
	}
	g = newGameLog(rdb) // live: the import's trust takes the report, the outcome after it takes none
	must(g.imported(ctx, t0, r.PibID, r.ID))
	must(g.report(ctx, t0.Add(3*time.Second), r, gen3.Snapshot{Name: "C"}, torn, true))
	delivered()
	must(g.report(ctx, t0.Add(4*time.Second), r, gen3.Snapshot{Name: "D"}, torn, true))
	if n := reports(); n != 3 { // 1 + dex_import + C
		t.Fatalf("live: %d events on ev:game, want 3", n)
	}
}
