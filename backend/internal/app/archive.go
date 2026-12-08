package app

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"

	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// archive moves every inactive run's save and states (the worker's saves/<pib>/<run>.sav and
// states/<pib>/<run>/) under dataDir/archive/, at the same paths: one run per Pib keeps one run's
// files in play and deletes nothing. The brain runs it at every start; a move that finds nothing
// does nothing. ponytail: a worker parking an old console during the rollout may write one last
// state after this; the next start moves it.
func archive(dataDir string, old []runs.Run) error {
	for _, r := range old {
		pib, run := strconv.FormatInt(r.PibID, 10), strconv.FormatInt(r.ID, 10)
		files := []string{filepath.Join("saves", pib, run+".sav")}
		states, _ := filepath.Glob(filepath.Join(dataDir, "states", pib, run, "*"))
		for _, p := range states {
			rel, err := filepath.Rel(dataDir, p)
			if err != nil {
				return err
			}
			files = append(files, rel)
		}
		for _, rel := range files {
			from, to := filepath.Join(dataDir, rel), filepath.Join(dataDir, "archive", rel)
			if _, err := os.Stat(from); errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
				return err
			}
			if err := os.Rename(from, to); err != nil {
				return err
			}
		}
		_ = os.Remove(filepath.Join(dataDir, "states", pib, run)) // empty now, or never there
	}
	return nil
}
