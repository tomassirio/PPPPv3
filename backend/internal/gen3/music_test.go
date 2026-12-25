package gen3

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestFindSoundDriverROMs(t *testing.T) {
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
		t.Run(string(info.Game)+"/"+filepath.Base(path), func(t *testing.T) {
			d, ok := FindSoundDriver(rom)
			if !ok {
				t.Fatalf("FindSoundDriver failed on %s", info.Game)
			}
			if d.SongCount < 400 {
				t.Fatalf("SongCount = %d, want >= 400", d.SongCount)
			}
			if d.BGMTrackCount != 10 {
				t.Fatalf("BGMTrackCount = %d, want 10", d.BGMTrackCount)
			}
			// Song 350 is MUS_LITTLEROOT_TEST / MUS_GSC_ROUTE38 / early Hoenn BGM; check at least 100 BGM headers mapped.
			if len(d.byHeader) < 100 {
				t.Fatalf("mapped BGM headers = %d, want >= 100", len(d.byHeader))
			}
			// Verify ReadBGM round-trip with a synthetic peek.
			var sampleHdr uint32
			var sampleID uint16
			for hdr, id := range d.byHeader {
				sampleHdr, sampleID = hdr, id
				break
			}
			peek := func(status uint32) func(addr, n uint32) []byte {
				return func(addr, n uint32) []byte {
					if addr != d.BGMInfo || n != 8 {
						t.Fatalf("unexpected peek(0x%X, %d)", addr, n)
					}
					buf := make([]byte, 8)
					binary.LittleEndian.PutUint32(buf[0:4], sampleHdr)
					binary.LittleEndian.PutUint32(buf[4:8], status)
					return buf
				}
			}
			if got, on := d.ReadBGM(peek(0x0000000F)); !on || got != sampleID {
				t.Fatalf("ReadBGM(active) = (%d, %v), want (%d, true)", got, on, sampleID)
			}
			if _, on := d.ReadBGM(peek(0)); on {
				t.Fatalf("ReadBGM(stopped) should be false")
			}
			if _, on := d.ReadBGM(peek(MPlayStatusPause | 0x0F)); on {
				t.Fatalf("ReadBGM(paused) should be false")
			}
		})
	}
}
