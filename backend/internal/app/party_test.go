package app

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/fleet"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

func TestPartyCards(t *testing.T) {
	for _, c := range []struct {
		name         string
		run, console error
		code         int
	}{
		{"yours", nil, nil, http.StatusOK},
		{"no run", runs.ErrNoRun, nil, http.StatusNotFound},
		{"not running", nil, fleet.ErrNotRunning, http.StatusNotFound},
		{"no worker", nil, fleet.ErrNoWorker, http.StatusServiceUnavailable},
		{"broken", nil, errors.New("boom"), http.StatusInternalServerError},
	} {
		h := partyCards(func(context.Context) int64 { return 7 },
			func(_ context.Context, pib int64) (int64, error) { return pib + 1, c.run },
			func(pib int64) ([]gen3.BattleMon, error) {
				if pib != 7 {
					t.Errorf("%s: asked for pib %d", c.name, pib)
				}
				return []gen3.BattleMon{{Species: 1, PID: 99, Info: gen3.FoeInfo{Level: 5}}}, c.console
			},
			func(_ context.Context, cart int64) (gen3.Names, bool) {
				return gen3.Names{Species: []string{"", "Bulbasaur"}}, cart == 8
			},
			func(context.Context, uint16) string { return "B" })
		w := httptest.NewRecorder()
		h(w, httptest.NewRequest("GET", "/api/v1/party", nil))
		if w.Code != c.code {
			t.Errorf("%s: %d %s", c.name, w.Code, w.Body)
		}
		if b := w.Body.String(); c.code == http.StatusOK && !(strings.Contains(b, `"name":"Bulbasaur"`) && strings.Contains(b, `"tier":"B"`) && strings.Contains(b, `"personality":99`) && strings.Contains(b, `"friendship":0`)) {
			t.Errorf("card = %s", b)
		}
	}
}
