package nuzlocke

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// Far is how far an ended run got, for the Game over screen.
type Far struct {
	Badges      int `json:"badges"`
	DexOwned    int `json:"dexOwned"`
	PlaySeconds int `json:"playSeconds"`
}

// Handlers serve the Nuzlocke page, the /play panel, the Game over screen and the Graveyard. URLs and
// guards are in app/routes.go. Far gives an ended run's progress (feed, through app); World is a
// cartridge's World, for the map of areas. Where is the map of the run's latest stored report (feed,
// through app): the pin when this brain has no report of the run yet (a restart, /play closed).
type Handlers struct {
	S     *Service
	Runs  *runs.Service
	PibOf func(context.Context) int64
	Far   func(ctx context.Context, run int64) (Far, error)
	World func(ctx context.Context, cart int64) (World, bool)
	Where func(ctx context.Context, run int64) (group, num int8, ok bool)
}

// View is GET /api/v1/nuzlocke: the Pib's run (its endedAt set on a game over), the area status,
// the Graveyard, for an ended run how far it got, every area and its
// encounter (Map), and the living Pokémon by place (known after a report since the brain started).
type View struct {
	Run    runs.Run  `json:"run"`
	Status Status    `json:"status"`
	Graves []Grave   `json:"graves"`
	Far    *Far      `json:"far,omitempty"`
	Areas  []AreaRow `json:"areas"`
	Alive  *Alive    `json:"alive,omitempty"`
}

// Alive counts a run's living Pokémon by place.
type Alive struct {
	Party   int `json:"party"`
	PC      int `json:"pc"`
	Daycare int `json:"daycare"`
}

func (h Handlers) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	pib := h.PibOf(ctx)
	run, err := h.Runs.Current(ctx, pib)
	if errors.Is(err, runs.ErrNoRun) {
		run, err = h.Runs.Ended(ctx, pib)
	}
	if errors.Is(err, runs.ErrNoRun) {
		web.Error(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	v := View{Run: run, Areas: []AreaRow{}}
	last, ok := h.S.Last(run.ID)
	if ok && run.Active {
		v.Status = last.Status
		v.Alive = &Alive{}
		for _, m := range last.Mons {
			switch m.Where {
			case "party":
				v.Alive.Party++
			case "pc":
				v.Alive.PC++
			default:
				v.Alive.Daycare++
			}
		}
	}
	if v.Graves, err = h.S.Graveyard(ctx, run.ID); err != nil {
		fail(w, err)
		return
	}
	if world, ok := h.World(ctx, run.CartridgeID); ok {
		areas, err := h.S.Areas(ctx, run.ID)
		if err != nil {
			fail(w, err)
			return
		}
		v.Areas = Map(world, areas, v.Graves, last.Mons)
		if run.Active && v.Status.Here == nil {
			if g, n, ok := h.Where(ctx, run.ID); ok {
				v.Status.Here = Here(world, g, n)
			}
		}
	}
	if run.EndedAt != nil && h.Far != nil {
		f, err := h.Far(ctx, run.ID)
		if err != nil {
			fail(w, err)
			return
		}
		v.Far = &f
	}
	web.JSON(w, http.StatusOK, v)
}

// Graveyard is GET /api/v1/trainers/{pib}/graveyard: the Pib's current run's fainted Pokémon (their
// ended run's after a game over); [] for none.
func (h Handlers) Graveyard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	pib, err := strconv.ParseInt(r.PathValue("pib"), 10, 64)
	if err != nil {
		web.Error(w, http.StatusBadRequest, "bad pib")
		return
	}
	run, err := h.Runs.Current(ctx, pib)
	if errors.Is(err, runs.ErrNoRun) {
		run, err = h.Runs.Ended(ctx, pib)
	}
	if errors.Is(err, runs.ErrNoRun) {
		web.JSON(w, http.StatusOK, []Grave{})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	g, err := h.S.Graveyard(ctx, run.ID)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, g)
}

func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, runs.ErrNoRun):
		web.Error(w, http.StatusConflict, err.Error())
	default:
		slog.Error("nuzlocke", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
	}
}
