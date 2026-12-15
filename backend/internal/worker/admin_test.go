package worker

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// The admin's .sav download reads the run's battery save; none before the game's first save.
func TestSav(t *testing.T) {
	dir := t.TempDir()
	f := New(dir, "")
	if _, err := f.Sav(7, 3); !errors.Is(err, ErrNoSnapshot) {
		t.Fatalf("no save yet: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "saves", "7"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "saves", "7", "3.sav"), []byte("SAV"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := f.Sav(7, 3)
	if err != nil || string(s.Data) != "SAV" || s.Time.IsZero() {
		t.Fatalf("sav %+v %v", s, err)
	}
	if err := f.Save(7); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("save, not running: %v", err)
	}
	if i := Info(); i.Cores < 1 || i.Name != host {
		t.Fatalf("info %+v", i)
	}
}
