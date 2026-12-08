package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

func TestArchive(t *testing.T) {
	dir := t.TempDir()
	write := func(rel string) {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(rel), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("saves/7/3.sav")                                  // archived run 3 of Pib 7
	write("states/7/3/100.state")                           //
	write("states/7/3/200.state")                           //
	write("saves/7/9.sav")                                  // the kept run
	write("states/7/9/300.state")                           //
	write("archive/states/7/3/50.state")                    // moved at an earlier start
	old := []runs.Run{{ID: 3, PibID: 7}, {ID: 4, PibID: 7}} // run 4 has no files
	for range 2 {                                           // again: nothing left to move, no error
		if err := archive(dir, old); err != nil {
			t.Fatal(err)
		}
	}
	for at, was := range map[string]string{ // where each file is now: what it was written as
		"archive/saves/7/3.sav": "saves/7/3.sav", "archive/states/7/3/100.state": "states/7/3/100.state",
		"archive/states/7/3/200.state": "states/7/3/200.state", "archive/states/7/3/50.state": "archive/states/7/3/50.state",
		"saves/7/9.sav": "saves/7/9.sav", "states/7/9/300.state": "states/7/9/300.state",
	} {
		if b, err := os.ReadFile(filepath.Join(dir, at)); err != nil || string(b) != was {
			t.Errorf("%s: %q %v", at, b, err)
		}
	}
	for _, rel := range []string{"saves/7/3.sav", "states/7/3"} {
		if _, err := os.Stat(filepath.Join(dir, rel)); !os.IsNotExist(err) {
			t.Errorf("%s still there: %v", rel, err)
		}
	}
}
