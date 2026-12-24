package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// progressReset is ev:game's Start over: an admin deleted a Pib's progress. On ev:game so that it comes
// after every report of the old run, live and on a replay. resetReaders are the ones that act on it.
const progressReset = "progress_reset"

var resetReaders = []string{"runs", "pibs", "score", "dex", "report", "mentor"}

// startOver serves POST /api/v1/admin/pibs/{pib}/start-over: the Pib's progress goes (each reader's part,
// docs/superpowers/specs/2026-12-24-admin-redesign-design.md), their console ends and their tabs go to
// pick a cartridge again. 204; 404 without a run.
type startOver struct {
	runs   *runs.Service
	log    *gameLog
	wait   func(ctx context.Context, reader, id string) error // until the reader applied ev:game's id
	forget func(run int64)                                    // the Nuzlocke rules' memory of the run
	send   func(pib int64, v any)
	end    func(pib int64) error
}

func (s startOver) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	pib, ok := pibParam(w, r)
	if !ok {
		return
	}
	// Once appended it happens: a request given up on must not leave the console running.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 20*time.Second)
	defer cancel()
	run, err := s.runs.Current(ctx, pib)
	if errors.Is(err, runs.ErrNoRun) {
		run, err = s.runs.Ended(ctx, pib) // on the Game over screen
	}
	if errors.Is(err, runs.ErrNoRun) {
		web.Error(w, http.StatusNotFound, "they have no game to start over")
		return
	}
	var id string
	if err == nil {
		id, err = s.log.startOver(ctx, time.Now(), pib, run.ID, pibOf(r.Context()))
	}
	if err != nil {
		slog.Error("start over", "pib", pib, "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	for _, reader := range resetReaders {
		if err := s.wait(ctx, reader, id); err != nil {
			slog.Warn("start over: not applied yet", "reader", reader, "pib", pib, "err", err)
		}
	}
	s.forget(run.ID)
	s.send(pib, map[string]string{"t": "startover"}) // before the console goes: /play leaves by itself
	if err := s.end(pib); err != nil {               // its reports are dropped anyway
		slog.Warn("start over: console not ended", "pib", pib, "err", err)
	}
	w.WriteHeader(http.StatusNoContent)
}
