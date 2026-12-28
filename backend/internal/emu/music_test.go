package emu

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

func TestRenderSongROMs(t *testing.T) {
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
		d, ok := gen3.FindSoundDriver(rom)
		if !ok {
			t.Fatalf("%s: FindSoundDriver failed", info.Game)
		}
		// Song 351 is MUS_GSC_ROUTE38 / MUS_LITTLEROOT on R/S/E — a looping BGM track.
		// Song 368 is MUS_HEAL (Pokémon Center healing jingle) on R/S/E — a short one-shot fanfare.
		t.Run(string(info.Game)+"/loop", func(t *testing.T) {
			wav, meta, err := RenderSong(rom, d, 351)
			if err != nil {
				t.Fatalf("RenderSong(351): %v", err)
			}
			got, ok := ParseMusicMeta(wav)
			if !ok || got != meta {
				t.Fatalf("ParseMusicMeta = (%+v, %v), want (%+v, true)", got, ok, meta)
			}
			if !meta.Loops {
				t.Fatalf("expected song 351 to loop, got %+v", meta)
			}
			if meta.LoopEnd <= meta.LoopStart {
				t.Fatalf("invalid loop bounds: %+v", meta)
			}
			// Verify the audio is not silence (RMS > 100).
			rms := wavRMS(wav)
			if rms < 100 {
				t.Fatalf("rendered audio looks silent (RMS=%.1f)", rms)
			}
			t.Logf("%s song 351: %.2fs..%.2fs (loop=%v, size=%d KB, RMS=%.0f)",
				info.Game, meta.LoopStartSeconds(), meta.LoopEndSeconds(), meta.Loops, len(wav)/1024, rms)
		})
		t.Run(string(info.Game)+"/oneshot", func(t *testing.T) {
			wav, meta, err := RenderSong(rom, d, 368)
			if err != nil {
				t.Fatalf("RenderSong(368): %v", err)
			}
			if meta.Loops {
				t.Fatalf("expected song 368 (MUS_HEAL) to be one-shot, got %+v", meta)
			}
			if rms := wavRMS(wav); rms < 100 {
				t.Fatalf("rendered fanfare looks silent (RMS=%.1f)", rms)
			}
			t.Logf("%s song 368: %.2fs (loop=%v, size=%d KB)",
				info.Game, meta.LoopEndSeconds(), meta.Loops, len(wav)/1024)
		})
	}
}

func TestPositionMapROMs(t *testing.T) {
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
		d, ok := gen3.FindSoundDriver(rom)
		if !ok {
			t.Fatalf("%s: FindSoundDriver failed", info.Game)
		}
		t.Run(string(info.Game), func(t *testing.T) {
			pm, err := gen3.BuildPositionMap(rom, d, 351)
			if err != nil {
				t.Fatalf("BuildPositionMap: %v", err)
			}
			patched := make([]byte, len(rom))
			copy(patched, rom)
			writeMusicStub(patched, int(musicStubAddr-0x08000000), d, 351)
			core, err := New(patched, "")
			if err != nil {
				t.Fatal(err)
			}
			defer core.Close()

			const targetFrames = 600 // ~10.046s at 59.7275 Hz
			for f := 0; f < targetFrames; f++ {
				core.RunFrame()
			}
			trackBytes := uint32(d.BGMTrackCount) * gen3.MPlayTrackSize
			ms, ok := pm.Lookup(core.Peek(d.BGMTracks, trackBytes), int(d.BGMTrackCount))
			if !ok {
				t.Fatalf("%s: PositionMap.Lookup failed at frame %d", info.Game, targetFrames)
			}
			wantMs := float64(targetFrames) * 280896.0 / float64(1<<24) * 1000.0
			diff := math.Abs(float64(ms) - wantMs)
			if diff > 150 {
				t.Fatalf("%s: Lookup = %dms, want ~%.0fms (diff=%.0fms)", info.Game, ms, wantMs, diff)
			}
			t.Logf("%s: frame %d -> Lookup=%dms (expected ~%.0fms, diff=%.1fms)", info.Game, targetFrames, ms, wantMs, diff)
		})
	}
}

func wavRMS(wav []byte) float64 {
	if len(wav) <= 68 {
		return 0
	}
	data := wav[68:]
	n := len(data) / 2
	var sum float64
	for i := 0; i < n; i++ {
		s := float64(int16(binary.LittleEndian.Uint16(data[i*2:])))
		sum += s * s
	}
	return math.Sqrt(sum / float64(n))
}
