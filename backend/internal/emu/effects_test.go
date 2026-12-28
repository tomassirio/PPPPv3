package emu

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// The watcher hears a real cartridge: presses in the menus of a new game, and Birch's cries.
func TestEffectsROMs(t *testing.T) {
	dir := os.Getenv("PPPP_TEST_ROMS")
	paths, _ := filepath.Glob(filepath.Join(dir, "*.gba"))
	if dir == "" || len(paths) == 0 {
		t.Skip("PPPP_TEST_ROMS has no .gba files")
	}
	for _, path := range paths {
		rom, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		info, ok := gen3.Identify(rom)
		if !ok {
			continue
		}
		t.Run(string(info.Game), func(t *testing.T) {
			t.Parallel()
			d, ok := gen3.FindSoundDriver(rom)
			if !ok {
				t.Fatal("FindSoundDriver failed")
			}
			core, err := New(rom, "")
			if err != nil {
				t.Fatal(err)
			}
			defer core.Close()
			e, buf := gen3.NewEffects(rom, d), make([]int16, 2048)
			songs, cries := map[uint16]int{}, map[uint16]int{}
			for f := range 60 * 90 {
				core.SetKeys(0)
				if f%40 < 4 {
					core.SetKeys(1) // A
				}
				core.RunFrame()
				core.Audio(buf)
				for _, x := range e.Step(core.Peek) {
					switch {
					case x.State != gen3.EffectStarted:
					case x.Cry:
						cries[x.ID]++
					default:
						songs[x.ID]++
					}
				}
			}
			t.Logf("songs %v, cries %v", songs, cries)
			if songs[5] == 0 { // SE_SELECT
				t.Error("no press was heard")
			}
			if len(cries) == 0 {
				t.Error("no cry was heard")
			}

			for _, id := range []uint16{5, 80} {
				wav, meta, err := RenderSong(rom, d, id)
				if err != nil || wavRMS(wav) < 50 {
					t.Errorf("effect %d: %v, RMS %.0f", id, err, wavRMS(wav))
				}
				t.Logf("effect %d: %.2fs, %+v, RMS %.0f", id, float64(len(wav)-68)/2/SampleRate, meta, wavRMS(wav))
			}
			for _, id := range d.EffectSongs()[len(d.EffectSongs())-60:] { // a fanfare is heard to its end
				if id != 367 && id != 368 {
					continue
				}
				_, meta, err := RenderSong(rom, d, id)
				if err != nil || meta.Loops || meta.LoopEndSeconds() < 1 {
					t.Errorf("fanfare %d: %v, %+v", id, err, meta)
				}
				t.Logf("fanfare %d: %.2fs", id, meta.LoopEndSeconds())
			}
		})
	}
}
