package ground_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

type pibKey struct{}

func TestNoteRoutes(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	var ana, jo int64
	for _, p := range []*int64{&ana, &jo} {
		if err := db.QueryRow(ctx, "INSERT INTO pibs (email, name) VALUES (gen_random_uuid() || '@x.io', 'x') RETURNING id").Scan(p); err != nil {
			t.Fatal(err)
		}
	}
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	g := ground.New(func(int64, any) {}, cs)
	h := ground.Handlers{S: g, N: ground.NewNotes(db, g, cs, 30, time.Hour),
		PibOf: func(ctx context.Context) int64 { return ctx.Value(pibKey{}).(int64) },
		Admin: func(context.Context) bool { return false }}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes/words", h.NoteWords)
	mux.HandleFunc("GET /notes/item/{file}", h.NoteItemIcon)
	mux.HandleFunc("POST /notes", h.LeaveNote)
	mux.HandleFunc("DELETE /notes/{id}", h.RemoveNote)
	mux.HandleFunc("POST /notes/{id}/good", h.GoodNote)
	do := func(pib int64, method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, r.WithContext(context.WithValue(r.Context(), pibKey{}, pib)))
		return rec
	}

	rec := do(ana, "GET", "/notes/words", "")
	var w ground.Words
	if rec.Code != http.StatusOK || json.NewDecoder(rec.Body).Decode(&w) != nil || len(w.Words["Things"]) != 45 {
		t.Fatalf("words: %d %+v", rec.Code, w)
	}
	note := `{"phrase": 8, "cat": "Things", "word": "rain", "scope": "public"}`
	for _, c := range []struct {
		pib    int64
		method string
		path   string
		body   string
		want   int
	}{
		{ana, "POST", "/notes", note, http.StatusConflict},                            // not standing anywhere
		{ana, "POST", "/notes", `{"phrase": 8, "words": "x"}`, http.StatusBadRequest}, // unknown field
		{ana, "POST", "/notes", `{"phrase": 8, "cat": "Things", "word": "lava", "scope": "public"}`, http.StatusBadRequest},
		{ana, "POST", "/notes/x/good", "", http.StatusNotFound},
		{ana, "DELETE", "/notes/99", "", http.StatusNotFound},
		{ana, "GET", "/notes/item/Master%20Ball.png", "", http.StatusNotFound}, // no cartridge: no icons
	} {
		if rec := do(c.pib, c.method, c.path, c.body); rec.Code != c.want {
			t.Errorf("%s %s %s: %d, want %d (%s)", c.method, c.path, c.body, rec.Code, c.want, rec.Body)
		}
	}

	g.Playing(ana, ground.Who{Handle: "ANA", Side: "magma", Game: gen3.Ruby})
	g.Move(ana, gen3.Where{Num: 16, X: 3, Y: 4, OW: true, Free: true})
	rec = do(ana, "POST", "/notes", note)
	var left ground.Note
	if rec.Code != http.StatusCreated || json.NewDecoder(rec.Body).Decode(&left) != nil || left.Text != "Praise rain!" {
		t.Fatalf("leave: %d %+v", rec.Code, left)
	}
	id := "/notes/" + strconv.FormatInt(left.ID, 10)
	for _, c := range []struct {
		pib    int64
		method string
		path   string
		want   int
	}{
		{ana, "POST", id + "/good", http.StatusForbidden}, // your own
		{jo, "POST", id + "/good", http.StatusNoContent},
		{jo, "DELETE", id, http.StatusForbidden}, // not yours, not an admin
		{ana, "DELETE", id, http.StatusNoContent},
	} {
		if rec := do(c.pib, c.method, c.path, ""); rec.Code != c.want {
			t.Errorf("%s %s: %d, want %d (%s)", c.method, c.path, rec.Code, c.want, rec.Body)
		}
	}
	if rec := do(ana, "POST", "/notes", note); rec.Code != http.StatusCreated {
		t.Fatalf("again after the remove: %d", rec.Code)
	}
	if rec := do(ana, "POST", "/notes", note); rec.Code != http.StatusConflict {
		t.Fatalf("a taken tile: %d", rec.Code)
	}

	// With ROMs: the lists come from the cartridges, Emerald's when there is one.
	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	if len(paths) == 0 {
		t.Skip("PPPP_TEST_ROMS has no .gba files: ROM words not checked")
	}
	emerald := false
	for _, p := range paths {
		rom, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		c, err := cs.Upload(ctx, rom)
		if errors.Is(err, carts.ErrUnsupported) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		emerald = emerald || c.Game == carts.GameEmerald
	}
	rec = do(ana, "GET", "/notes/words", "")
	w = ground.Words{}
	if rec.Code != http.StatusOK || json.NewDecoder(rec.Body).Decode(&w) != nil || len(w.Words["Pokémon"]) != 386 || len(w.Words["Moves"]) != 354 {
		t.Fatalf("ROM words: %d", rec.Code)
	}
	if emerald != slices.Contains(w.Words["Items"], "Magma Emblem") {
		t.Fatalf("Emerald uploaded %v, its items %v", emerald, w.Words["Items"])
	}
	if rec := do(ana, "POST", "/notes", `{"phrase": 0, "cat": "Pokémon", "word": "Kyogre", "conj": 8, "phrase2": 3, "cat2": "Moves", "word2": "Surf", "scope": "team"}`); rec.Code != http.StatusCreated ||
		!strings.Contains(rec.Body.String(), `"Kyogre ahead,\nTry Surf"`) {
		t.Fatalf("a ROM-word note: %d %s", rec.Code, rec.Body)
	}
}
