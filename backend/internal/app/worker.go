package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/config"
	"github.com/tomassirio/PPPPv3/backend/internal/worker"
)

// RunWorker runs consoles for the brain at PPPP_BRAIN_URL until ctx ends, then parks them.
func RunWorker(ctx context.Context, cfg config.Config) error {
	if cfg.WorkerSecret == "" {
		return errors.New("PPPP_WORKER_SECRET must not be empty")
	}
	srv := &http.Server{Addr: cfg.Addr, Handler: workerRoutes(), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			slog.Error("worker http", "err", err)
		}
	}()
	defer srv.Close()
	return work(ctx, cfg, cfg.WorkerSecret)
}

// work links a fleet of consoles (`self console` processes) to the brain until ctx ends.
func work(ctx context.Context, cfg config.Config, secret string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	f := worker.New(cfg.DataDir, self)
	f.Weather = cfg.TurfWeather // off: the consoles only tint
	prometheus.MustRegister(f.Collectors()...)
	f.Link(ctx, cfg.BrainURL+workerLink, secret)
	return nil
}
