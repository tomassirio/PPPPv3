package carts

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

// fakeROM makes a tiny "ROM" and registers its sha1 as a known revision of game.
func fakeROM(t *testing.T, game Game) []byte {
	rom := []byte("rom of " + string(game) + " " + t.Name())
	sum := sha1.Sum(rom)
	Known[hex.EncodeToString(sum[:])] = Revision{Game: game, Name: "test"}
	return rom
}

func TestUploadKnownAndUnknown(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	s, err := New(testkit.Postgres(t), dir)
	if err != nil {
		t.Fatal(err)
	}
	rom := fakeROM(t, GameEmerald)
	c, err := s.Upload(ctx, rom)
	if err != nil || c.Game != GameEmerald {
		t.Fatalf("upload: %+v %v", c, err)
	}
	if again, err := s.Upload(ctx, rom); err != nil || again.ID != c.ID {
		t.Fatalf("re-upload: %+v %v", again, err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "roms", c.SHA1+".gba")); !bytes.Equal(b, rom) {
		t.Fatal("file not stored")
	}
	if _, err := s.Upload(ctx, []byte("homebrew")); !errors.Is(err, ErrUnsupported) || !strings.Contains(err.Error(), "sha1") {
		t.Fatalf("unknown rom: %v", err)
	}
	if g, _ := s.Games(ctx); len(g) != 1 || g[0] != GameEmerald {
		t.Fatalf("games = %v", g)
	}
	if l, _ := s.List(ctx); len(l) != 1 || l[0].SHA1 != c.SHA1 {
		t.Fatalf("list = %v", l)
	}
	if _, err := s.ForGame(ctx, GameRuby); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ruby: %v", err)
	}
}

func TestLoadAppliesMatchingPatchesAndChecksFile(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	s, err := New(testkit.Postgres(t), dir)
	if err != nil {
		t.Fatal(err)
	}
	rom := fakeROM(t, GameRuby)
	c, _ := s.Upload(ctx, rom)
	Patches = []Patch{
		{Name: "fits", SHA1: c.SHA1, Bytes: []BytePatch{{Offset: 0, Old: rom[:3], New: []byte("ROM")}}},
		{Name: "other rom", SHA1: "0000", Bytes: []BytePatch{{Offset: 0, Old: []byte{1}, New: []byte{2}}}},
	}
	t.Cleanup(func() { Patches = nil })
	out, err := s.Load(ctx, c.ID)
	if err != nil || string(out[:3]) != "ROM" {
		t.Fatalf("load = %q %v", out, err)
	}
	_ = os.WriteFile(filepath.Join(dir, "roms", c.SHA1+".gba"), []byte("tampered"), 0o644)
	if _, err := s.Load(ctx, c.ID); err == nil {
		t.Fatal("tampered file loaded")
	}
}

func TestNewRefusesUnwritableDir(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "roms"), nil, 0o644) // a file where the folder should be
	if _, err := New(nil, dir); err == nil {
		t.Fatal("unwritable data dir accepted")
	}
}
