package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync"

	"github.com/tomassirio/PPPPv3/backend/internal/fleet"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// hoverLive tells a Pib's tabs which of the party the cursor of a battle's party screen is on, when it
// moves: {"t": "hover", "personality": n}, 0 for none.
func hoverLive(send func(int64, any)) func(pib int64, pid uint32) {
	var mu sync.Mutex
	last := map[int64]uint32{}
	return func(pib int64, pid uint32) {
		mu.Lock()
		same := last[pib] == pid
		last[pib] = pid
		mu.Unlock()
		if !same {
			send(pib, map[string]any{"t": "hover", "personality": pid})
		}
	}
}

// sendOut takes {"personality": n}: that Pokémon of the caller's party goes out in the battle on their screen.
func sendOut(pibOf func(context.Context) int64, do func(pib int64, pid uint32) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			Personality uint32 `json:"personality"`
		}
		if err := web.Decode(r, &b); err != nil {
			web.Error(w, http.StatusBadRequest, `send {"personality": n}`)
			return
		}
		switch err := do(pibOf(r.Context()), b.Personality); {
		case err == nil:
			w.WriteHeader(http.StatusNoContent)
		case errors.Is(err, fleet.ErrNotRunning), errors.Is(err, fleet.ErrNotNow):
			web.Error(w, http.StatusConflict, "wait for your turn")
		default:
			slog.Error("send out", "err", err)
			web.Error(w, http.StatusInternalServerError, "something went wrong")
		}
	}
}
