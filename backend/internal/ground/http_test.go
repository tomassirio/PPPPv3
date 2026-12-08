package ground_test

import (
	"context"
	"errors"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestSprite(t *testing.T) {
	db := testkit.Postgres(t)
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /sprites/{game}/{sheet}", ground.Handlers{S: ground.New(func(int64, any) {}, cs)}.Sprite)
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}
	for _, path := range []string{"/sprites/emerald/may.png", "/sprites/emerald/bob.png", "/sprites/gold/may.png", "/sprites/ruby/brendan"} {
		if rec := get(path); rec.Code != http.StatusNotFound {
			t.Errorf("%s: %d, want 404", path, rec.Code)
		}
	}

	// With ROMs: both sheets of every game uploaded, cut in memory.
	dir := os.Getenv("PPPP_TEST_ROMS")
	paths, _ := filepath.Glob(filepath.Join(dir, "*.gba"))
	if dir == "" || len(paths) == 0 {
		t.Skip("PPPP_TEST_ROMS has no .gba files: sheets not checked")
	}
	games := map[carts.Game]bool{}
	for _, p := range paths {
		rom, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		c, err := cs.Upload(context.Background(), rom)
		if errors.Is(err, carts.ErrUnsupported) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		games[c.Game] = true
	}
	for g := range games {
		for _, sheet := range []string{"brendan.png", "may.png"} {
			rec := get("/sprites/" + string(g) + "/" + sheet)
			if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" || rec.Header().Get("Cache-Control") != "private, max-age=86400" {
				t.Fatalf("%s %s: %d %v", g, sheet, rec.Code, rec.Header())
			}
			img, err := png.Decode(rec.Body)
			if err != nil {
				t.Fatalf("%s %s: %v", g, sheet, err)
			}
			if img.Bounds().Dx() != 144 || img.Bounds().Dy() != 32 {
				t.Fatalf("%s %s: %v", g, sheet, img.Bounds())
			}
		}
	}
}
