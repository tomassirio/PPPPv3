package nuzlocke

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// Far is how far an ended run got, for the Game over screen.
type Far struct {
	Badges      int `json:"badges"`
	DexOwned    int `json:"dexOwned"`
	PlaySeconds int `json:"playSeconds"`
}

// Handlers serve the Nuzlocke panel, the Game over screen and the Graveyard. URLs and guards are in
// app/routes.go. ModeOf is the signed-in Pib's mode. Far gives an ended run's progress (feed,
// through app); OnName hears a typed name, so app writes it at once instead of at the next report.
// World is a cartridge's World, for the map of areas.
type Handlers struct {
	World  func(ctx context.Context, cart int64) (World, bool)
	S      *Service
	Runs   *runs.Service
	PibOf  func(context.Context) int64
	ModeOf func(context.Context) string
	Far    func(ctx context.Context, run int64) (Far, error)
	OnName func(pib, run int64)
}

// View is GET /api/v1/nuzlocke: the Pib's run (its endedAt set on a game over), the area status,
// the Pokémon without a name, the Graveyard, for an ended run how far it got, every area and its
// encounter (Map), and the living Pokémon by place (known after a report since the brain started).
type View struct {
	Run     runs.Run  `json:"run"`
	Status  Status    `json:"status"`
	Unnamed []Unnamed `json:"unnamed"`
	Graves  []Grave   `json:"graves"`
	Far     *Far      `json:"far,omitempty"`
	Areas   []AreaRow `json:"areas"`
	Alive   *Alive    `json:"alive,omitempty"`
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
	v := View{Run: run, Unnamed: []Unnamed{}, Areas: []AreaRow{}}
	last, ok := h.S.Last(run.ID)
	if ok && run.Active {
		v.Status, v.Unnamed = last.Status, append(v.Unnamed, last.Unnamed...)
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

// Name takes {"key": {"personality", "otid"}, "name": "Pip"}: 204, then the name goes into the game;
// 409 when the Pib is not Never Taxi or the run is past the Hall of Fame.
func (h Handlers) Name(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Key  gen3.Key `json:"key"`
		Name string   `json:"name"`
	}
	if err := web.Decode(r, &in); err != nil {
		web.Error(w, http.StatusBadRequest, ErrBadName.Error())
		return
	}
	ctx := r.Context()
	pib := h.PibOf(ctx)
	run, err := h.Runs.Current(ctx, pib)
	if err != nil {
		fail(w, err)
		return
	}
	if h.ModeOf(ctx) != "nuzlocke" || run.ClearedAt != nil {
		fail(w, ErrNoMon)
		return
	}
	if err := h.S.Name(run.ID, in.Key, in.Name); err != nil {
		fail(w, err)
		return
	}
	if h.OnName != nil {
		h.OnName(pib, run.ID)
	}
	w.WriteHeader(http.StatusNoContent)
}

func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrBadName), errors.Is(err, ErrSameName):
		web.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNoMon), errors.Is(err, runs.ErrNoRun):
		web.Error(w, http.StatusConflict, err.Error())
	default:
		slog.Error("nuzlocke", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
	}
}
