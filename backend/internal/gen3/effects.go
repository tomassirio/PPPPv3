package gen3

import "encoding/binary"

// What a SoundEffect says of a sound.
const (
	EffectStopped = 0
	EffectStarted = 1
	EffectOn      = 2 // already sounding when the watch began
)

// SoundEffect is a sound effect, a fanfare (ID: the song) or a cry (ID: as CryWAV takes it) that began or ended.
type SoundEffect struct {
	ID    uint16
	Cry   bool
	State byte
}

// The sound engine's structs (m4a_internal.h).
const (
	soundInfoPtr     = 0x03007FF0
	soundInfoPlayers = 0x24 // SoundInfo.musicPlayerHead
	mplayStatus      = 0x04
	mplayPriority    = 0x09
	mplayClock       = 0x0C // ticks since the song started: smaller than before, it started again
	mplayTone        = 0x30 // the voices: for a cry, its entry of the cry table
	mplayNext        = 0x3C
	mplaySize        = 0x40
	cryPlayers       = 2
	cryAmbient       = 1 // the priority of a wild Pokémon's now and then on a route; every other cry has 10
)

// Effects watches the engine's players between frames: every one but the music's.
//
// The wild Pokémon a route lets out every 20 to 60 seconds are left out: the game plays them far off and at half
// volume, and in fast mode they come four times as often.
//
// ponytail: a cry is known by its wave alone, so a fainting or a bent cry sounds as the plain one.
type Effects struct {
	rom    []byte
	driver *SoundDriver
	waves  map[uint32]uint16 // cry by its WaveData
	watch  []watched
}

type watched struct {
	info    uint32
	cry     bool
	seen    bool
	what    uint32 // the song's header, or the cry's voice
	clock   uint32
	playing bool
}

// NewEffects watches a cartridge's effects; nil without a sound driver.
func NewEffects(rom []byte, d *SoundDriver) *Effects {
	if d == nil {
		return nil
	}
	e := &Effects{rom: rom, driver: d, waves: make(map[uint32]uint16, CryCount)}
	if table, ok := cryTable(rom); ok {
		for i := range CryCount {
			w := binary.LittleEndian.Uint32(rom[table+i*cryEntrySize+4:])
			if _, twice := e.waves[w]; !twice {
				e.waves[w] = uint16(i)
			}
		}
	}
	for _, p := range d.players[1:] {
		if inIWRAM(p.Info) {
			e.watch = append(e.watch, watched{info: p.Info})
		}
	}
	return e
}

func inIWRAM(addr uint32) bool { return addr >= 0x03000000 && addr <= 0x03008000-mplaySize }

// Restart forgets what sounded: the next Step says what is on.
func (e *Effects) Restart() {
	if e == nil {
		return
	}
	for i := range e.watch {
		e.watch[i].seen = false
	}
}

// Step says what began or ended since the last one. Call it after every frame.
func (e *Effects) Step(peek func(addr, n uint32) []byte) []SoundEffect {
	if e == nil {
		return nil
	}
	e.findCryPlayers(peek)
	var out []SoundEffect
	for i := range e.watch {
		p := &e.watch[i]
		b := peek(p.info, mplaySize)
		if len(b) < mplaySize {
			continue
		}
		le := binary.LittleEndian
		was := *p
		status := le.Uint32(b[mplayStatus:])
		p.seen, p.clock = true, le.Uint32(b[mplayClock:])
		p.playing = status&MPlayStatusPause == 0 && status&0xFFFF != 0
		p.what = le.Uint32(b)
		if p.cry {
			p.what = le.Uint32(b[mplayTone:])
		}
		id, ok := e.id(p)
		if !ok || p.cry && b[mplayPriority] == cryAmbient {
			continue
		}
		switch {
		case !was.seen:
			if p.playing {
				out = append(out, SoundEffect{id, p.cry, EffectOn})
			}
		case p.what != was.what || p.clock < was.clock:
			if old, ok := e.id(&was); ok && was.playing && old != id {
				out = append(out, SoundEffect{old, p.cry, EffectStopped})
			}
			out = append(out, SoundEffect{id, p.cry, EffectStarted})
		case was.playing && !p.playing:
			out = append(out, SoundEffect{id, p.cry, EffectStopped})
		}
	}
	return out
}

func (e *Effects) id(p *watched) (uint16, bool) {
	if !p.cry {
		id, ok := e.driver.effects[p.what]
		return id, ok
	}
	at := int64(p.what) - romBase
	if at < 0 || at+cryEntrySize > int64(len(e.rom)) {
		return 0, false
	}
	id, ok := e.waves[binary.LittleEndian.Uint32(e.rom[at+4:])]
	return id, ok
}

// findCryPlayers walks the engine's list of open players for the two that gMPlayTable does not have.
func (e *Effects) findCryPlayers(peek func(addr, n uint32) []byte) {
	if len(e.watch) > 0 && e.watch[len(e.watch)-1].cry {
		return
	}
	word := func(addr uint32) uint32 {
		if b := peek(addr, 4); len(b) == 4 {
			return binary.LittleEndian.Uint32(b)
		}
		return 0
	}
	info := word(soundInfoPtr)
	if !inIWRAM(info) {
		return // the game has not started its sound yet
	}
	var cries []watched
	at := word(info + soundInfoPlayers)
	for range len(e.driver.players) + cryPlayers {
		if !inIWRAM(at) {
			break
		}
		known := false
		for _, p := range e.driver.players {
			known = known || p.Info == at
		}
		if !known {
			cries = append(cries, watched{info: at, cry: true, seen: true})
		}
		at = word(at + mplayNext)
	}
	if len(cries) == cryPlayers {
		e.watch = append(e.watch, cries...)
	}
}
