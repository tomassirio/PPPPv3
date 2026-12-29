package gen3

import (
	"encoding/binary"
	"slices"
	"testing"
)

func TestEffectsStep(t *testing.T) {
	const info, song, loop = 0x03001000, 0x08000100, 0x08000200
	d := &SoundDriver{effects: map[uint32]uint16{song: 5, loop: 80}}
	d.players[1].Info = info
	e := NewEffects(make([]byte, 0x4000), d)
	mem := make([]byte, mplaySize)
	set := func(header, status, clock uint32) {
		binary.LittleEndian.PutUint32(mem, header)
		binary.LittleEndian.PutUint32(mem[mplayStatus:], status)
		binary.LittleEndian.PutUint32(mem[mplayClock:], clock)
	}
	peek := func(addr, n uint32) []byte {
		if addr == info {
			return slices.Clone(mem[:n])
		}
		return make([]byte, n)
	}
	for i, s := range []struct {
		header, status, clock uint32
		want                  []SoundEffect
	}{
		{loop, 1, 90, []SoundEffect{{80, false, EffectOn}}}, // rain, as fast mode begins
		{loop, 1, 91, nil},
		{song, 1, 1, []SoundEffect{{80, false, EffectStopped}, {5, false, EffectStarted}}},
		{song, 1, 9, nil},
		{song, 1, 2, []SoundEffect{{5, false, EffectStarted}}}, // again, before it ended
		{song, 0, 9, []SoundEffect{{5, false, EffectStopped}}},
		{song, 0, 9, nil},
		{song, 0, 3, []SoundEffect{{5, false, EffectStarted}}}, // began and ended between two looks
		{loop, 1, 1, []SoundEffect{{80, false, EffectStarted}}},
		{loop, 1 | MPlayStatusPause, 2, []SoundEffect{{80, false, EffectStopped}}},
	} {
		set(s.header, s.status, s.clock)
		if got := e.Step(peek); !slices.Equal(got, s.want) {
			t.Fatalf("step %d = %v, want %v", i, got, s.want)
		}
	}
	e.Restart()
	set(loop, 1, 50)
	if got := e.Step(peek); !slices.Equal(got, []SoundEffect{{80, false, EffectOn}}) {
		t.Fatalf("after Restart = %v", got)
	}
}

// A route's wild Pokémon, far off now and then, stay out of it; any other cry is heard.
func TestEffectsAmbientCry(t *testing.T) {
	const info, wave = 0x03001000, 0x08000900
	rom := make([]byte, 0x4000)
	binary.LittleEndian.PutUint32(rom[0x104:], wave)
	e := &Effects{rom: rom, driver: &SoundDriver{}, waves: map[uint32]uint16{wave: 7}, watch: []watched{{info: info, cry: true, seen: true}}}
	for _, c := range []struct {
		priority byte
		want     []SoundEffect
	}{{cryAmbient, nil}, {10, []SoundEffect{{7, true, EffectStarted}}}} {
		mem := make([]byte, mplaySize)
		mem[mplayStatus], mem[mplayPriority] = 1, c.priority
		binary.LittleEndian.PutUint32(mem[mplayTone:], romBase+0x100)
		e.watch[0].what, e.watch[0].playing = 0, false
		if got := e.Step(func(uint32, uint32) []byte { return mem }); !slices.Equal(got, c.want) {
			t.Errorf("priority %d: %v, want %v", c.priority, got, c.want)
		}
	}
}
