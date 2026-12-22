package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/tomassirio/PPPPv3/backend/internal/fleet"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/guide"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// partyCards serves the signed-in Pib's own party as stat cards, read from their running game when
// asked (nothing is stored); 404 when no game runs or it has no Pokémon yet.
func partyCards(pibOf func(context.Context) int64, cartOf func(context.Context, int64) (int64, error),
	details func(int64) ([]gen3.BattleMon, error), names func(context.Context, int64) (gen3.Names, bool),
	tier func(context.Context, uint16) string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		pib := pibOf(ctx)
		cart, err := cartOf(ctx, pib)
		var mons []gen3.BattleMon
		if err == nil {
			mons, err = details(pib)
		}
		switch {
		case errors.Is(err, runs.ErrNoRun), errors.Is(err, fleet.ErrNotRunning), errors.Is(err, fleet.ErrNotNow):
			web.Error(w, http.StatusNotFound, "your game is not running")
			return
		case errors.Is(err, fleet.ErrNoWorker):
			web.Error(w, http.StatusServiceUnavailable, err.Error())
			return
		case err != nil:
			slog.Error("party cards", "pib", pib, "err", err)
			web.Error(w, http.StatusInternalServerError, "something went wrong")
			return
		}
		n, ok := names(ctx, cart)
		if !ok {
			web.Error(w, http.StatusInternalServerError, "something went wrong")
			return
		}
		cards := guide.Own(mons, n)
		for i := range cards {
			cards[i].Tier = tier(ctx, uint16(cards[i].Dex))
		}
		web.JSON(w, http.StatusOK, cards)
	}
}
