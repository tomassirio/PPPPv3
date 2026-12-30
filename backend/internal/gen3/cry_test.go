package gen3

import (
	"encoding/binary"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestCryWAV(t *testing.T) {
	// a made-up cartridge: every cry one block, a sample of 10 and then steps of +1
	rom := make([]byte, 0x4000)
	const table, wave = 0x100, 0x3000
	for i := range CryCount {
		e := rom[table+i*cryEntrySize:]
		copy(e, cryHead)
		binary.LittleEndian.PutUint32(e[4:], romBase+wave)
		copy(e[8:], cryTail)
	}
	rom[wave] = 1
	binary.LittleEndian.PutUint32(rom[wave+4:], 10512*1024)
	binary.LittleEndian.PutUint32(rom[wave+12:], 50)
	rom[wave+16] = 10
	for i := 1; i < cryBlock; i++ {
		rom[wave+16+i] = 0x11
	}
	wav, ok := CryWAV(rom, CryGroudon)
	if !ok || len(wav) != 44+100 {
		t.Fatalf("CryWAV = %d bytes, %v", len(wav), ok)
	}
	for i := range 50 {
		if got := int16(binary.LittleEndian.Uint16(wav[44+2*i:])) >> 8; got != int16(10+i) {
			t.Fatalf("sample %d = %d, want %d", i, got, 10+i)
		}
	}
	if _, ok := CryWAV(make([]byte, 0x4000), CryGroudon); ok {
		t.Fatal("a cry out of an empty cartridge")
	}
}

func TestCryWAVROMs(t *testing.T) {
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
		if _, ok := Identify(rom); !ok {
			continue
		}
		for _, cry := range []int{CryGroudon, CryKyogre, CryRayquaza} {
			wav, ok := CryWAV(rom, cry)
			if !ok || len(wav) < 20000 || len(wav) > 60000 { // between one and three seconds
				t.Errorf("%s cry %d: %d bytes, %v", filepath.Base(path), cry, len(wav), ok)
			}
		}
		for dex, want := range map[uint16]int{25: 24, 252: 273, 382: CryKyogre, 383: CryGroudon, 384: CryRayquaza} {
			if cry, ok := CryOf(rom, dex); !ok || cry != want {
				t.Errorf("%s dex %d: cry %d %v, want %d", filepath.Base(path), dex, cry, ok, want)
			}
		}
		for dex := uint16(1); dex <= 386; dex++ {
			cry, ok := CryOf(rom, dex)
			if _, cut := CryWAV(rom, cry); !ok || !cut {
				t.Fatalf("%s dex %d: cry %d, %v", filepath.Base(path), dex, cry, ok)
			}
			if dex%50 != 0 { // cutting is slow: finding the table once in a while is enough
				dex += 48
			}
		}
		if img, ok := Emotes(rom); ok {
			if shots := os.Getenv("PPPP_SIGN_SHOTS"); shots != "" {
				f, _ := os.Create(filepath.Join(shots, "emotes.png"))
				_ = png.Encode(f, img)
				_ = f.Close()
			}
		}
	}
}
