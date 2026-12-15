package report

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"net/http"
	"slices"
	"strconv"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// Handlers serve the daily report. Their URLs and guards are in app/routes.go; PibOf gives the id
// of the Pib making the request; Dev (PPPP_DEV_TOOLS) lets ?day=N&streak=S preview a reward.
type Handlers struct {
	S     *Service
	PibOf func(context.Context) int64
	Dev   bool
}

// preview is ?day=N&streak=S under dev tools; nil otherwise, or without day.
func (h Handlers) preview(r *http.Request) *Preview {
	day, err := strconv.Atoi(r.URL.Query().Get("day"))
	if !h.Dev || err != nil {
		return nil
	}
	streak, _ := strconv.Atoi(r.URL.Query().Get("streak"))
	return &Preview{Day: day, Streak: streak}
}

// Report serves the latest tick's report for the Pib; 404 before the first tick or without a run.
func (h Handlers) Report(w http.ResponseWriter, r *http.Request) {
	rep, err := h.S.Report(r.Context(), h.PibOf(r.Context()), h.preview(r))
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, rep)
}

// Claim pays the latest tick's reward into the Pib's gifts: the Reward; 409 once claimed.
func (h Handlers) Claim(w http.ResponseWriter, r *http.Request) {
	rw, err := h.S.Claim(r.Context(), h.PibOf(r.Context()), h.preview(r))
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, rw)
}

// Pick takes the Pib's Grand Champion pack, {"pack": "birds"}: the Pack; 409 once picked, 404 without one.
func (h Handlers) Pick(w http.ResponseWriter, r *http.Request) {
	var body struct{ Pack string }
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		web.Error(w, http.StatusBadRequest, "want {\"pack\": id}")
		return
	}
	p, err := h.S.Pick(r.Context(), h.PibOf(r.Context()), body.Pack)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, p)
}

// Konami pays the Konami code's gift: 200 {"item", "qty", "name"}; 409 the second time, 404 without a run.
func (h Handlers) Konami(w http.ResponseWriter, r *http.Request) {
	g, err := h.S.Konami(r.Context(), h.PibOf(r.Context()))
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, g)
}

// Reset (dev tools) forgets the Pib's claim of the latest tick: the report plays again.
func (h Handlers) Reset(w http.ResponseWriter, r *http.Request) {
	if err := h.S.Reset(r.Context(), h.PibOf(r.Context())); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrBadPack), errors.Is(err, ErrBadGift):
		web.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrClaimed), errors.Is(err, ErrPicked), errors.Is(err, ErrKonami):
		web.Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, ErrNoTick), errors.Is(err, runs.ErrNoRun), errors.Is(err, ErrNoPack):
		web.Error(w, http.StatusNotFound, err.Error())
	default:
		slog.Error("report", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
	}
}

// Hall serves the Hall of Fame.
func (h Handlers) Hall(w http.ResponseWriter, r *http.Request) {
	hall, err := h.S.Hall(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, hall)
}

// Items serves what a Mystery Gift may be besides a Pokémon (admin).
func (h Handlers) Items(w http.ResponseWriter, r *http.Request) {
	web.JSON(w, http.StatusOK, MysteryItems())
}

// Mystery takes an admin's Mystery Gift, {"pib": n} or {"all": true} (every Pib with an active run),
// with {"item", "qty"} or {"species", "level"}: 200 {"sent": how many Pibs}; 400 a bad gift.
func (h Handlers) Mystery(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Pib                       int64
		All                       bool
		Item, Qty, Species, Level int
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || (in.Pib == 0) == !in.All {
		web.Error(w, http.StatusBadRequest, `want {"pib": n} or {"all": true}, and the gift`)
		return
	}
	to := []int64{in.Pib}
	if in.All {
		sides, err := h.S.runs.ActiveSides(r.Context())
		if err != nil {
			fail(w, err)
			return
		}
		to = slices.Sorted(maps.Keys(sides))
	} else if _, err := h.S.pibs.ByID(r.Context(), in.Pib); err != nil {
		web.Error(w, http.StatusNotFound, "no such Pib")
		return
	}
	if err := h.S.Mystery(r.Context(), h.PibOf(r.Context()), to, in.Item, in.Qty, in.Species, in.Level); err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, map[string]int{"sent": len(to)})
}
