package alerts_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/alerts"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

// setup gives a service on a fresh database with a fixed clock (move it with *now), its pibs, and
// what it pushed live.
func setup(t *testing.T) (*alerts.Service, *pibs.Service, *time.Time, *[]string) {
	db := testkit.Postgres(t)
	ps := pibs.New(db)
	var pushed []string
	s := alerts.New(db, ps, func(pib int64, v any) {
		b, _ := json.Marshal(v)
		pushed = append(pushed, string(b))
	})
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	return s, ps, &now, &pushed
}

func TestAlerts(t *testing.T) {
	ctx := context.Background()
	s, ps, now, pushed := setup(t)
	ana, _ := ps.Ensure(ctx, "ana@x.io", "Ana")
	bo, _ := ps.Ensure(ctx, "bo@x.io", "Bo")

	dm, err := s.Add(ctx, ana.ID, alerts.DM, "BO: rematch at 9?", "7")
	if err != nil {
		t.Fatal(err)
	}
	if len(*pushed) != 1 || !strings.Contains((*pushed)[0], `"t":"alert"`) || !strings.Contains((*pushed)[0], `"kind":"dm"`) ||
		!strings.Contains((*pushed)[0], `"text":"BO: rematch at 9?"`) {
		t.Fatalf("pushed = %q", *pushed)
	}
	flip, _ := s.Add(ctx, ana.ID, alerts.Flip, "Aqua took Route 104", "route-104")
	s.Add(ctx, bo.ID, alerts.Mention, "ANA mentioned you in Team", "8")

	p, err := s.List(ctx, ana.ID, 0)
	if err != nil || p.Unread != 2 || len(p.Alerts) != 2 || p.Alerts[0].ID != flip.ID || p.Alerts[1].Ref != "7" || p.Alerts[0].Read {
		t.Fatalf("list = %+v %v", p, err)
	}
	if p, _ := s.List(ctx, ana.ID, flip.ID); len(p.Alerts) != 1 || p.Alerts[0].ID != dm.ID {
		t.Fatalf("before = %+v", p)
	}
	if err := s.Read(ctx, ana.ID, dm.ID); err != nil {
		t.Fatal(err)
	}
	if p, _ := s.List(ctx, ana.ID, 0); p.Unread != 1 || !p.Alerts[1].Read || p.Alerts[0].Read {
		t.Fatalf("after reading the dm = %+v", p)
	}
	if err := s.Read(ctx, bo.ID, flip.ID); err != nil { // bo's own only
		t.Fatal(err)
	}
	if p, _ := s.List(ctx, ana.ID, 0); p.Unread != 1 {
		t.Fatalf("bo read ana's: %+v", p)
	}

	// Retention: older than 30 days goes.
	s.Retention = 30 * 24 * time.Hour
	*now = now.Add(30*24*time.Hour + time.Second)
	recent, _ := s.Add(ctx, ana.ID, alerts.Stain, "LU reacted 😢 where you blacked out", "s1")
	if err := s.Prune(ctx); err != nil {
		t.Fatal(err)
	}
	if p, _ := s.List(ctx, ana.ID, 0); len(p.Alerts) != 1 || p.Alerts[0].ID != recent.ID {
		t.Fatalf("after prune = %+v", p)
	}
}

func TestDigest(t *testing.T) {
	ctx := context.Background()
	s, ps, now, _ := setup(t)
	type mail struct{ to, subject, body string }
	var sent []mail
	s.Send = func(to, subject, body string) error {
		sent = append(sent, mail{to, subject, body})
		return nil
	}
	s.Link = "https://pppp.test"
	ana, _ := ps.Ensure(ctx, "ana@x.io", "Ana")
	bo, _ := ps.Ensure(ctx, "bo@x.io", "Bo")
	cy, _ := ps.Ensure(ctx, "cy@x.io", "Cy") // never opts in
	for _, p := range []int64{ana.ID, bo.ID} {
		if err := ps.SetEmailAlerts(ctx, p, true); err != nil {
			t.Fatal(err)
		}
	}
	add := func(pib int64, text string) alerts.Alert {
		t.Helper()
		a, err := s.Add(ctx, pib, alerts.DM, text, "")
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	digest := func() {
		t.Helper()
		if err := s.Digest(ctx); err != nil {
			t.Fatal(err)
		}
	}
	add(ana.ID, "BO: "+strings.Repeat("a", 200))
	b := add(bo.ID, "Aqua took Route 104")
	add(cy.ID, "Magma lost Route 101")
	if _, err := s.Add(ctx, ana.ID, alerts.Help, "ROO needs help", "1"); err != nil { // never mailed
		t.Fatal(err)
	}

	digest() // all younger than 5 minutes
	if len(sent) != 0 {
		t.Fatalf("too soon: %+v", sent)
	}
	if err := s.Read(ctx, bo.ID, b.ID); err != nil { // read within 5 minutes: never mailed
		t.Fatal(err)
	}
	*now = now.Add(6 * time.Minute)
	digest()
	if len(sent) != 1 || sent[0].to != "ana@x.io" || sent[0].subject != "PPPPv3: 1 unread alert" {
		t.Fatalf("sent = %+v", sent)
	}
	if !strings.Contains(sent[0].body, "- BO: "+strings.Repeat("a", 135)+"…\n") || strings.Contains(sent[0].body, strings.Repeat("a", 137)) ||
		!strings.Contains(sent[0].body, "https://pppp.test/alerts") {
		t.Fatalf("body = %q", sent[0].body)
	}
	digest() // carried once
	if len(sent) != 1 {
		t.Fatalf("mailed twice: %+v", sent)
	}

	// Within PPPP_MAIL_EVERY of the last mail, new alerts wait.
	*now = now.Add(10 * time.Minute)
	add(ana.ID, "CAMI mentioned you in Team")
	add(ana.ID, "Aqua took Route 104")
	*now = now.Add(6 * time.Minute)
	digest()
	if len(sent) != 1 {
		t.Fatalf("inside the hour: %+v", sent)
	}
	*now = now.Add(time.Hour)
	digest()
	if len(sent) != 2 || sent[1].subject != "PPPPv3: 2 unread alerts" || !strings.Contains(sent[1].body, "- CAMI mentioned you in Team\n- Aqua took Route 104\n") {
		t.Fatalf("after the hour: %+v", sent[1:])
	}

	// A failed mail ends the round (one dial, not one per Pib) and is tried again at the next call.
	*now = now.Add(2 * time.Hour)
	add(ana.ID, "LU reacted where you blacked out")
	add(bo.ID, "LU reacted where you blacked out")
	*now = now.Add(6 * time.Minute)
	ok, tries := s.Send, 0
	s.Send = func(string, string, string) error { tries++; return errors.New("relay down") }
	digest()
	if tries != 1 {
		t.Fatalf("relay down: %d tries in one round", tries)
	}
	s.Send = ok
	digest()
	if len(sent) != 4 || !strings.Contains(sent[2].body, "LU reacted") || !strings.Contains(sent[3].body, "LU reacted") {
		t.Fatalf("retry: %+v", sent[2:])
	}
}

func TestHandlers(t *testing.T) {
	ctx := context.Background()
	s, ps, _, _ := setup(t)
	ana, _ := ps.Ensure(ctx, "ana@x.io", "Ana")
	a, _ := s.Add(ctx, ana.ID, alerts.Flip, "Aqua took Route 104", "route-104")
	h := alerts.Handlers{S: s, PibOf: func(context.Context) int64 { return ana.ID }}
	do := func(f http.HandlerFunc, method, target, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		f(rec, httptest.NewRequest(method, target, strings.NewReader(body)))
		return rec
	}
	if rec := do(h.List, "GET", "/alerts", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"unread":1`) ||
		!strings.Contains(rec.Body.String(), `"ref":"route-104"`) {
		t.Fatalf("list: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h.List, "GET", "/alerts?before=x", ""); rec.Code != 400 {
		t.Fatalf("bad before: %d", rec.Code)
	}
	if rec := do(h.List, "GET", "/alerts?before=1", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"alerts":[]`) {
		t.Fatalf("empty page: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h.Read, "POST", "/alerts/read", `{"to": 1}`); rec.Code != 400 {
		t.Fatalf("unknown field: %d", rec.Code)
	}
	if rec := do(h.Read, "POST", "/alerts/read", `{"upTo": `+itoa(a.ID)+`}`); rec.Code != 204 {
		t.Fatalf("read: %d %s", rec.Code, rec.Body)
	}
	if p, _ := s.List(ctx, ana.ID, 0); p.Unread != 0 {
		t.Fatalf("unread after read = %d", p.Unread)
	}
	if rec := do(h.EmailAlerts, "PUT", "/me/email-alerts", `{}`); rec.Code != 400 {
		t.Fatalf("no on: %d", rec.Code)
	}
	if rec := do(h.EmailAlerts, "PUT", "/me/email-alerts", `{"on": true}`); rec.Code != 204 {
		t.Fatalf("on: %d %s", rec.Code, rec.Body)
	}
	if p, _ := ps.ByID(ctx, ana.ID); !p.EmailAlerts {
		t.Fatal("email alerts not on")
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// A kind the Pib turned off in Settings is neither stored nor pushed; the others still are.
func TestAlertsOff(t *testing.T) {
	ctx := context.Background()
	s, ps, _, pushed := setup(t)
	ana, _ := ps.Ensure(ctx, "ana@x.io", "Ana")
	if _, err := ps.SetAlertsOff(ctx, ana.ID, []string{"flip"}); err != nil {
		t.Fatal(err)
	}
	if a, err := s.Add(ctx, ana.ID, alerts.Flip, "Aqua took Route 104", "route-104"); err != nil || a.ID != 0 {
		t.Fatalf("a quiet kind added %+v %v", a, err)
	}
	if _, err := s.Add(ctx, ana.ID, alerts.DM, "BO: hi", "dm:2"); err != nil {
		t.Fatal(err)
	}
	if p, _ := s.List(ctx, ana.ID, 0); len(p.Alerts) != 1 || p.Alerts[0].Kind != alerts.DM || len(*pushed) != 1 {
		t.Fatalf("list %+v, pushed %q", p, *pushed)
	}
}
