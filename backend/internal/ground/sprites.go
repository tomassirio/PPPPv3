package ground

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image/png"
	"strconv"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// ErrNoSheet is Sheet's answer when no cartridge of that game is uploaded.
var ErrNoSheet = errors.New("no cartridge of that game yet")

// Sheet is the PNG of a game's player (gender 0 Brendan, 1 May): the 9 walking frames, 16x32 each,
// in a row (gen3.PlayerSheet), cut from the game's newest cartridge on first ask and kept in memory
// by cartridge sha1. Never written to disk: ROM-derived art stays out of files and the repo.
//
// ponytail: one lock over every sheet build: only a sheet's first ask loads a ROM.
func (s *Service) Sheet(ctx context.Context, g carts.Game, gender uint8) ([]byte, error) {
	c, err := s.carts.ForGame(ctx, g)
	if errors.Is(err, carts.ErrNotFound) {
		return nil, ErrNoSheet
	}
	if err != nil {
		return nil, err
	}
	key := c.SHA1 + "/" + strconv.Itoa(int(gender))
	s.smu.Lock()
	defer s.smu.Unlock()
	if b, ok := s.sheets[key]; ok {
		return b, nil
	}
	rom, err := s.carts.Load(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	img, ok := gen3.PlayerSheet(rom, gender)
	if !ok {
		return nil, fmt.Errorf("cartridge %d: gen3 has no sprite table for it", c.ID)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	s.sheets[key] = buf.Bytes()
	return buf.Bytes(), nil
}
