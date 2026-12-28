package gen3

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseSongScoreROMs(t *testing.T) {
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
		info, ok := Identify(rom)
		if !ok {
			continue
		}
		d, ok := FindSoundDriver(rom)
		if !ok {
			t.Fatalf("%s: FindSoundDriver failed", info.Game)
		}

		t.Run(string(info.Game)+"/littleroot", func(t *testing.T) {
			sc, err := ParseSongScore(rom, d, 351)
			if err != nil {
				t.Fatalf("ParseSongScore(351): %v", err)
			}
			if !sc.Loops {
				t.Fatalf("expected song 351 to loop, got %+v", sc)
			}
			if sc.LoopEnd <= sc.LoopStart || sc.LoopEnd < 10 {
				t.Fatalf("unexpected loop bounds: %.3f..%.3f", sc.LoopStart, sc.LoopEnd)
			}
			var lows, highs int
			var lowMax, highMin float64 = 0, 999
			for _, tr := range sc.Tracks {
				if len(tr.Notes) == 0 {
					t.Fatalf("empty track in score")
				}
				switch tr.Part {
				case "low":
					lows++
					if tr.AvgPitch > lowMax {
						lowMax = tr.AvgPitch
					}
				case "high":
					highs++
					if tr.AvgPitch < highMin {
						highMin = tr.AvgPitch
					}
				default:
					t.Fatalf("unexpected part %q", tr.Part)
				}
			}
			if lows == 0 || highs == 0 {
				t.Fatalf("want both low and high tracks, got lows=%d highs=%d", lows, highs)
			}
			if lowMax > highMin {
				t.Fatalf("low tracks should have <= avgPitch than high tracks: lowMax=%.1f highMin=%.1f", lowMax, highMin)
			}
			t.Logf("%s song 351: loops=%v %.2fs..%.2fs tracks=%d (low=%d max=%.1f, high=%d min=%.1f)",
				info.Game, sc.Loops, sc.LoopStart, sc.LoopEnd, len(sc.Tracks), lows, lowMax, highs, highMin)
		})

		t.Run(string(info.Game)+"/heal", func(t *testing.T) {
			sc, err := ParseSongScore(rom, d, 368)
			if err != nil {
				t.Fatalf("ParseSongScore(368): %v", err)
			}
			if sc.Loops {
				t.Fatalf("expected song 368 (MUS_HEAL) to be one-shot, got loops=true")
			}
			if len(sc.Tracks) < 2 {
				t.Fatalf("expected >= 2 vocal tracks for heal jingle, got %d", len(sc.Tracks))
			}
			t.Logf("%s song 368: loops=%v end=%.2fs tracks=%d", info.Game, sc.Loops, sc.LoopEnd, len(sc.Tracks))
		})

		t.Run(string(info.Game)+"/rustboro_400", func(t *testing.T) {
			sc, err := ParseSongScore(rom, d, 400)
			if err != nil {
				t.Fatalf("ParseSongScore(400): %v", err)
			}
			if len(sc.Tracks) < 2 {
				t.Fatalf("expected >= 2 vocal tracks for song 400, got %d", len(sc.Tracks))
			}
			t.Logf("%s song 400: loops=%v %.2fs..%.2fs tracks=%d", info.Game, sc.Loops, sc.LoopStart, sc.LoopEnd, len(sc.Tracks))
		})

		t.Run(string(info.Game)+"/allBGM", func(t *testing.T) {
			bgm := d.BGMSongs()
			if len(bgm) == 0 {
				t.Fatal("no BGM songs")
			}
			parsed := 0
			for _, id := range bgm {
				sc, err := ParseSongScore(rom, d, id)
				if err != nil {
					t.Errorf("song %d: %v", id, err)
					continue
				}
				if len(sc.Tracks) > 0 {
					parsed++
				}
			}
			if parsed < len(bgm)/2 {
				t.Fatalf("too few BGM songs had melodic tracks: %d/%d", parsed, len(bgm))
			}
			t.Logf("%s: parsed %d/%d BGM songs with melodic tracks", info.Game, parsed, len(bgm))
		})
	}
}
