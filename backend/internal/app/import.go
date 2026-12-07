package app

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/config"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/postgres"
	"github.com/tomassirio/PPPPv3/backend/migrations"
)

// ImportV2 loads PPPPv2's Trainer Scores ("email,trainer_score" lines) from the file named, or from
// stdin for "-" (kubectl exec -i ... -- /pppp3 import-v2 - < scores.csv).
func ImportV2(ctx context.Context, cfg config.Config, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: pppp3 import-v2 <file.csv|->")
	}
	in := io.Reader(os.Stdin)
	if args[0] != "-" {
		f, err := os.Open(args[0])
		if err != nil {
			return err
		}
		defer f.Close()
		in = f
	}
	db, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := postgres.Migrate(ctx, db, migrations.FS); err != nil {
		return err
	}
	matched, skipped, err := pibs.New(db).ImportV2(ctx, in)
	if err != nil {
		return err
	}
	slog.Info("v2 trainer scores imported", "matched", matched, "skipped", skipped)
	return nil
}
