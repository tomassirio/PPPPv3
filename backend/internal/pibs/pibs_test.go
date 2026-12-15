package pibs_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestSeedAdminsUpgradesAndCreates(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	if _, err := s.Ensure(ctx, "a@x.io", "A"); err != nil {
		t.Fatal(err)
	}
	if err := s.SeedAdmins(ctx, []string{" A@X.io ", "b@x.io", ""}); err != nil {
		t.Fatal(err)
	}
	for _, e := range []string{"a@x.io", "b@x.io"} {
		p, err := s.ByEmail(ctx, e)
		if err != nil || p.Role != pibs.RoleAdmin {
			t.Fatalf("%s: %+v %v", e, p, err)
		}
	}
	if b, _ := s.ByEmail(ctx, "b@x.io"); b.Name != "b" {
		t.Fatalf("seeded name = %q, want the email's local part", b.Name)
	}
}

func TestAccessRequestApproveAndDeny(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	if _, err := s.ByEmail(ctx, "new@x.io"); !errors.Is(err, pibs.ErrNotFound) {
		t.Fatalf("unknown email: %v", err)
	}
	for _, e := range []string{"New@x.io", "new@x.io", "no@x.io"} { // a repeat is not an error
		if err := s.RequestAccess(ctx, e, "N", "https://lh3.googleusercontent.com/pic"); err != nil {
			t.Fatal(err)
		}
	}
	reqs, err := s.PendingRequests(ctx)
	if err != nil || len(reqs) != 2 || reqs[0].Picture != "https://lh3.googleusercontent.com/pic" {
		t.Fatalf("pending = %+v %v", reqs, err)
	}
	p, err := s.Approve(ctx, "new@x.io")
	if err != nil || p.Email != "new@x.io" || p.Role != pibs.RolePib || p.Picture != "https://lh3.googleusercontent.com/pic" {
		t.Fatalf("approve: %+v %v", p, err)
	}
	if p, err := s.SetSprite(ctx, p.ID, "steven"); err != nil || p.Sprite != "steven" {
		t.Fatalf("set sprite: %+v %v", p, err)
	}
	if err := s.SetPicture(ctx, p.ID, "https://lh3.googleusercontent.com/pic2"); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.ByID(ctx, p.ID); got.Picture != "https://lh3.googleusercontent.com/pic2" {
		t.Fatalf("picture = %q", got.Picture)
	}
	if err := s.Deny(ctx, "no@x.io"); err != nil {
		t.Fatal(err)
	}
	if err := s.RequestAccess(ctx, "no@x.io", "N", ""); err != nil { // denied stays denied, silently
		t.Fatal(err)
	}
	if reqs, _ := s.PendingRequests(ctx); len(reqs) != 0 {
		t.Fatalf("still pending: %+v", reqs)
	}
	if _, err := s.Approve(ctx, "ghost@x.io"); !errors.Is(err, pibs.ErrNotFound) {
		t.Fatalf("approve unknown: %v", err)
	}
}

func TestImportV2(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	a, _ := s.Ensure(ctx, "a@x.io", "a")
	b, _ := s.Ensure(ctx, "b@x.io", "b")
	matched, skipped, err := s.ImportV2(ctx, strings.NewReader(
		"email,trainer_score\n A@x.io ,120\nb@x.io,80\nnobody@x.io,5\nbad\n"))
	if err != nil || matched != 2 || skipped != 3 { // the header, nobody, bad
		t.Fatalf("import = %d matched, %d skipped, %v", matched, skipped, err)
	}
	if got, _ := s.V2Scores(ctx); len(got) != 2 || got[a.ID] != 120 || got[b.ID] != 80 {
		t.Fatalf("scores = %v", got)
	}
	if _, _, err := s.ImportV2(ctx, strings.NewReader("a@x.io,130\n")); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.V2Scores(ctx); got[a.ID] != 130 {
		t.Fatalf("again = %v", got)
	}
}

func TestHandles(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	made := map[string]string{}
	for email, name := range map[string]string{
		"a@x.io": "Ana López", "b@x.io": "ana maría", "c@x.io": "Tomás Sirio", "d@x.io": "Ñ", "e@x.io": "Team Rocket",
		"f@x.io": "Maximiliano-Augustus Long",
	} {
		p, err := s.Ensure(ctx, email, name)
		if err != nil {
			t.Fatal(err)
		}
		made[email] = p.Handle
	}
	if made["a@x.io"] == made["b@x.io"] || !strings.EqualFold(made["a@x.io"][:3], "ana") || !strings.EqualFold(made["b@x.io"][:3], "ana") {
		t.Fatalf("clash not numbered: %v", made)
	}
	for email, want := range map[string]string{"c@x.io": "Toms", "d@x.io": "Pib", "e@x.io": "Team2", "f@x.io": "MaximilianoAug"} {
		if made[email] != want {
			t.Errorf("%s: handle %q, want %q", email, made[email], want)
		}
	}
	if again, _ := s.Ensure(ctx, "a@x.io", "Ana López"); again.Handle != made["a@x.io"] {
		t.Fatalf("signing in again changed the handle: %q", again.Handle)
	}

	a, _ := s.ByEmail(ctx, "a@x.io")
	for _, bad := range []string{"x", "has space", "seventeen_chars_x", "ALL", "team", "jö"} {
		if _, err := s.SetHandle(ctx, a.ID, bad); !errors.Is(err, pibs.ErrBadHandle) {
			t.Errorf("SetHandle(%q) = %v", bad, err)
		}
	}
	if _, err := s.SetHandle(ctx, a.ID, strings.ToUpper(made["b@x.io"])); !errors.Is(err, pibs.ErrHandleTaken) {
		t.Fatalf("taken, other case: %v", err)
	}
	if p, err := s.SetHandle(ctx, a.ID, "JO_99"); err != nil || p.Handle != "JO_99" {
		t.Fatalf("set: %+v %v", p, err)
	}
	all, err := s.All(ctx)
	byHandle := func(a, b pibs.Pib) int { return strings.Compare(strings.ToLower(a.Handle), strings.ToLower(b.Handle)) }
	if err != nil || len(all) != 6 || !slices.IsSortedFunc(all, byHandle) {
		t.Fatalf("all: %+v %v", all, err)
	}
}

func TestMute(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	a, _ := s.Ensure(ctx, "a@x.io", "A")
	if a.Muted(time.Now()) {
		t.Fatal("new Pib muted")
	}
	p, err := s.Mute(ctx, 0, a.ID, time.Hour)
	if err != nil || !p.Muted(time.Now()) || p.Muted(time.Now().Add(61*time.Minute)) {
		t.Fatalf("mute 1h: %+v %v", p, err)
	}
	if p, _ := s.Mute(ctx, 0, a.ID, 0); p.Muted(time.Now()) || p.MutedUntil != nil {
		t.Fatalf("unmute: %+v", p)
	}
	if _, err := s.Mute(ctx, 0, 999, time.Hour); !errors.Is(err, pibs.ErrNotFound) {
		t.Fatalf("unknown: %v", err)
	}
}

func TestEmailAlerts(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	a, _ := s.Ensure(ctx, "a@x.io", "A")
	b, _ := s.Ensure(ctx, "b@x.io", "B")
	if a.EmailAlerts {
		t.Fatal("email alerts on by default")
	}
	if err := s.SetEmailAlerts(ctx, a.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := s.SetEmailAlerts(ctx, 999, true); !errors.Is(err, pibs.ErrNotFound) {
		t.Fatalf("unknown pib: %v", err)
	}
	if p, _ := s.ByID(ctx, a.ID); !p.EmailAlerts {
		t.Fatal("not stored")
	}
	m, err := s.Mailable(ctx)
	if err != nil || len(m) != 1 || m[a.ID] != "a@x.io" {
		t.Fatalf("mailable = %v %v", m, err)
	}
	if err := s.SetEmailAlerts(ctx, a.ID, false); err != nil {
		t.Fatal(err)
	}
	if m, _ := s.Mailable(ctx); len(m) != 0 {
		t.Fatalf("after off: %v (b %d never opted in)", m, b.ID)
	}
}

func TestMode(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	s := pibs.New(db)
	a, _ := s.Ensure(ctx, "a@x.io", "A")
	if a.Mode != "" {
		t.Fatalf("new pib mode = %q", a.Mode)
	}
	// Any first pick, then only down: nuzlocke, experienced (again is fine), rookie.
	for _, m := range []string{"nuzlocke", "experienced", "experienced", "rookie"} {
		p, err := s.SetMode(ctx, a.ID, m)
		if err != nil || p.Mode != m {
			t.Fatalf("set %s = %q %v", m, p.Mode, err)
		}
	}
	for _, m := range []string{"experienced", "nuzlocke"} {
		if _, err := s.SetMode(ctx, a.ID, m); !errors.Is(err, pibs.ErrModeUp) {
			t.Fatalf("rookie up to %s: %v", m, err)
		}
	}
	if _, err := s.SetMode(ctx, a.ID, "pro"); !errors.Is(err, pibs.ErrBadMode) {
		t.Fatalf("bad mode: %v", err)
	}
	if _, err := s.SetMode(ctx, 999, "rookie"); !errors.Is(err, pibs.ErrNotFound) {
		t.Fatalf("unknown pib: %v", err)
	}
	if p, _ := s.ByID(ctx, a.ID); p.Mode != "rookie" {
		t.Fatalf("stored = %q", p.Mode)
	}
	// The game's own changes (ev:game): a Rookie Champion becomes Experienced, a game over clears it.
	game := func(kind string) pibs.Pib {
		t.Helper()
		if err := events.Do(ctx, db, nil, pibs.Apply, events.Event{Kind: kind, Pib: a.ID, Data: []byte("{}")}); err != nil {
			t.Fatal(err)
		}
		p, _ := s.ByID(ctx, a.ID)
		return p
	}
	if p := game("cleared"); p.Mode != "experienced" {
		t.Fatalf("rookie after the game clear = %q", p.Mode)
	}
	if p := game("game_over"); p.Mode != "" {
		t.Fatalf("after a game over = %q", p.Mode)
	}
	if p, err := s.SetMode(ctx, a.ID, "nuzlocke"); err != nil || p.Mode != "nuzlocke" {
		t.Fatalf("pick after a game over = %q %v", p.Mode, err)
	}
}

// TestRates: turf and Points rates by mode, and after the game clear by the mode it was cleared in.
func TestRates(t *testing.T) {
	for _, c := range []struct {
		mode, cleared string
		turf, points  float64
	}{
		{"", "", 1, 1}, {"rookie", "", 0.75, 1}, {"experienced", "", 1, 1}, {"nuzlocke", "", 1.6, 1.6},
		{"nuzlocke", "nuzlocke", 1.6, 1}, {"experienced", "experienced", 1.2, 1}, {"experienced", "rookie", 1, 1},
		{"rookie", "experienced", 1.2, 1}, // stepped down after the clear: the clear's mode counts
	} {
		if tr, pt := pibs.Rate(c.mode, c.cleared), pibs.PointsRate(c.mode, c.cleared); tr != c.turf || pt != c.points {
			t.Errorf("%q cleared %q: turf %v points %v, want %v %v", c.mode, c.cleared, tr, pt, c.turf, c.points)
		}
	}
}

func TestAdvice(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	a, _ := s.Ensure(ctx, "a@x.io", "A")
	if !a.Advice {
		t.Fatal("advice is on by default")
	}
	p, err := s.SetAdvice(ctx, a.ID, false)
	if err != nil || p.Advice {
		t.Fatalf("off = %+v %v", p, err)
	}
	if p, _ := s.ByID(ctx, a.ID); p.Advice {
		t.Fatal("stored on")
	}
	if _, err := s.SetAdvice(ctx, 999, true); !errors.Is(err, pibs.ErrNotFound) {
		t.Fatalf("unknown pib: %v", err)
	}
}

func TestV2Tier(t *testing.T) {
	for score, want := range map[int]string{1000: "Pokémon Master S+", 920: "Pokémon Master S+", 919: "Mt. Silver Legend S",
		600: "Champion A", 599: "Elite Four B", 100: "Bug Catcher E", 99: "Youngster F", 0: "Youngster F", -5: "Youngster F"} {
		if title, grade := pibs.V2Tier(score); title+" "+grade != want {
			t.Errorf("V2Tier(%d) = %s %s, want %s", score, title, grade, want)
		}
	}
}

func TestToured(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	s := pibs.New(db)
	a, _ := s.Ensure(ctx, "a@x.io", "A")
	var kinds []string
	s.Player = func(ctx context.Context, e events.Event) error {
		kinds = append(kinds, e.Kind)
		return events.Do(ctx, db, nil, pibs.Apply, e)
	}
	if a.Toured {
		t.Fatal("a new Pib has toured")
	}
	for range 2 { // done, then Show again and done again: one event
		if p, err := s.Toured(ctx, a.ID); err != nil || !p.Toured {
			t.Fatalf("toured = %v %v", p.Toured, err)
		}
	}
	if !slices.Equal(kinds, []string{"toured"}) {
		t.Fatalf("events %v: want one toured", kinds)
	}
	if _, err := s.Toured(ctx, 999); !errors.Is(err, pibs.ErrNotFound) {
		t.Fatalf("unknown pib: %v", err)
	}
}
