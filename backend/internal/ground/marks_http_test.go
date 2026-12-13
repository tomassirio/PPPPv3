package ground_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestMarksHTTP(t *testing.T) {
	var shown ground.StainsHere
	g := ground.New(func(_ int64, v any) {
		if m, ok := v.(ground.StainsHere); ok {
			shown = m
		}
	}, nil)
	s, err := ground.NewMarks(g, testkit.Redis(t), t.TempDir(), ground.Limits{StainsFor: time.Hour, StainsPerPib: 10,
		FootprintsFor: time.Hour, StepsFor: time.Hour, StepsPerMap: 300, DarkFor: time.Hour, DarkEvery: 24 * time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	h := ground.Handlers{S: g, M: s,
		PibOf:  func(ctx context.Context) int64 { return ctx.Value(pibKey{}).(int64) },
		Admin:  func(ctx context.Context) bool { return ctx.Value(pibKey{}).(int64) == 9 },
		SideOf: func(_ context.Context, pib int64) string { return map[int64]string{1: "magma", 2: "aqua"}[pib] },
	}
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /stains/{id}/reaction", h.React)
	mux.HandleFunc("DELETE /stains/{id}/reaction", h.Unreact)
	mux.HandleFunc("DELETE /stains/{id}", h.RemoveStain)
	mux.HandleFunc("GET /stains/{id}/replay.gif", h.ReplayGIF)
	mux.HandleFunc("GET /footprints", h.Footprints)
	mux.HandleFunc("POST /me/dark", h.GoDark)
	do := func(pib int64, method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r = r.WithContext(context.WithValue(r.Context(), pibKey{}, pib))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, r)
		return rec
	}
	ctx := context.Background()
	g.Playing(1, ground.Who{Handle: "ANA", Side: "magma", Game: gen3.Ruby})
	if err := s.Stain(ctx, 1, gen3.Ruby, gen3.Event{Kind: "blackout", Data: map[string]any{"group": 0.0, "num": 16.0, "x": 5.0, "y": 7.0}}, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.Replay(ctx, 1, []byte("GIF89a")); err != nil {
		t.Fatal(err)
	}
	s.Enter(1, "MAP_ROUTE101") // what a Pib shown Route 101 gets
	id := shown.Stains[0].ID

	for _, c := range []struct {
		pib          int64
		method, path string
		body         string
		want         int
	}{
		{2, "PUT", "/stains/" + id + "/reaction", `{"face":"nope"}`, 400},
		{1, "PUT", "/stains/" + id + "/reaction", `{"face":"sad"}`, 403},
		{2, "PUT", "/stains/" + id + "/reaction", `{"face":"sad"}`, 204},
		{2, "DELETE", "/stains/" + id + "/reaction", ``, 204},
		{2, "PUT", "/stains/nope/reaction", `{"face":"sad"}`, 404},
		{2, "GET", "/stains/" + id + "/replay.gif", ``, 200},
		{2, "DELETE", "/stains/" + id, ``, 403},
		{9, "DELETE", "/stains/" + id, ``, 204},
		{2, "GET", "/stains/" + id + "/replay.gif", ``, 404},
		{2, "POST", "/me/dark", ``, 200},
		{2, "POST", "/me/dark", ``, 429},
	} {
		if rec := do(c.pib, c.method, c.path, c.body); rec.Code != c.want {
			t.Errorf("%d %s %s: %d %s, want %d", c.pib, c.method, c.path, rec.Code, rec.Body, c.want)
		} else if c.path == "/stains/"+id+"/replay.gif" && c.want == 200 && (rec.Header().Get("Content-Type") != "image/gif" || rec.Body.String() != "GIF89a") {
			t.Errorf("replay: %v %q", rec.Header(), rec.Body)
		}
	}

	if err := s.Seen(ctx, 1, "magma", "route-101"); err != nil {
		t.Fatal(err)
	}
	for pib, want := range map[int64]int{1: 0, 2: 1, 5: 0} { // Magma sees Aqua's; no run, nothing
		var got map[string]time.Time
		rec := do(pib, "GET", "/footprints", "")
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || len(got) != want {
			t.Errorf("Pib %d footprints: %s (%v), want %d", pib, rec.Body, err, want)
		}
	}
}
