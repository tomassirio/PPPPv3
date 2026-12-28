package gen3

import (
	"bytes"
	"encoding/binary"
	"maps"
	"slices"
)

// SoundDriver holds the ROM and IWRAM addresses of Nintendo's m4a (MP2K) sound engine found inside
// a Gen 3 cartridge, plus the reverse map from SongHeader pointer to song ID.
type SoundDriver struct {
	SoundVSync    uint32 // Thumb ROM address of m4aSoundVSync
	SoundInit     uint32 // Thumb ROM address of m4aSoundInit
	SoundMain     uint32 // Thumb ROM address of m4aSoundMain
	SongNumStart  uint32 // Thumb ROM address of m4aSongNumStart
	MPlayTable    uint32 // ROM address of gMPlayTable
	SongTable     uint32 // ROM address of gSongTable
	BGMInfo       uint32 // IWRAM address of gMPlayInfo_BGM (gMPlayTable[0].info)
	BGMTracks     uint32 // IWRAM address of gMPlayTrack_BGM (gMPlayTable[0].tracks)
	BGMTrackCount uint8  // number of BGM tracks (10 on R/S/E)
	SongCount     uint16 // number of valid entries in gSongTable

	byHeader map[uint32]uint16
	valid    []bool
	bgmIDs   []uint16
	players  [4]MusicPlayer    // gMPlayTable: the music, then the three the effects and fanfares play on
	playerOf []uint8           // per song: its index in players
	effects  map[uint32]uint16 // song ID by header, for the songs of the last three
}

// MusicPlayerTrack layout in m4a_internal.h (sizeof == 0x50).
const (
	MPlayTrackSize        = 0x50
	MPlayTrackFlagsOffset = 0x00 // bit 7 (0x80) = MPT_FLG_EXIST
	MPlayTrackCmdPtrOff   = 0x44 // u8 *cmdPtr (4-byte ROM pointer)
	MPlayStatusPause      = 1 << 31
)

// MusicPlayer is one of the engine's players: its MusicPlayerInfo and tracks in IWRAM.
type MusicPlayer struct {
	Info, Tracks uint32
	TrackCount   uint8
}

var (
	// m4aSongNumStart Thumb prologue: push {lr}; lsl r0, r0, #16; ldr r2, [pc,#28]; ldr r1, [pc,#32]; lsr r0, r0, #13; add r0, r0, r2
	sigSongNumStart = []byte{0x00, 0xB5, 0x00, 0x04, 0x07, 0x4A, 0x08, 0x49, 0x40, 0x0B, 0x40, 0x18}
	// Fixed deltas from m4aSongNumStart inside Nintendo's m4a.o (identical across R/S/E revisions).
	sigSoundVSync = []byte{0xAA, 0x48, 0x00, 0x68, 0xAA, 0x4A, 0x03, 0x68}
	sigSoundInit  = []byte{0x70, 0xB5, 0x1F, 0x48, 0x02, 0x21, 0x49, 0x42}
	sigSoundMain  = []byte{0x00, 0xB5, 0xFE, 0xF7, 0x99, 0xFF, 0x01, 0xBC, 0x00, 0x47}
)

// FindSoundDriver locates the m4a sound driver and song table in rom. Works across all Ruby,
// Sapphire and Emerald revisions without hardcoded per-revision offsets.
func FindSoundDriver(rom []byte) (*SoundDriver, bool) {
	off := bytes.Index(rom, sigSongNumStart)
	if off < 0x720 || off+44 > len(rom) {
		return nil, false
	}
	vsyncOff := off - 0x720
	initOff := off - 0x0C0
	mainOff := off - 0x00C
	if !bytes.Equal(rom[vsyncOff:vsyncOff+len(sigSoundVSync)], sigSoundVSync) ||
		!bytes.Equal(rom[initOff:initOff+len(sigSoundInit)], sigSoundInit) ||
		!bytes.Equal(rom[mainOff:mainOff+len(sigSoundMain)], sigSoundMain) {
		return nil, false
	}

	mplayTable := binary.LittleEndian.Uint32(rom[off+36:])
	songTable := binary.LittleEndian.Uint32(rom[off+40:])
	romEnd := romBase + uint32(len(rom))
	if mplayTable < romBase || mplayTable+12 > romEnd || songTable < romBase || songTable+8 > romEnd {
		return nil, false
	}

	mtOff := mplayTable - romBase
	bgmInfo := binary.LittleEndian.Uint32(rom[mtOff:])
	bgmTracks := binary.LittleEndian.Uint32(rom[mtOff+4:])
	bgmCount := rom[mtOff+8]
	if bgmInfo < 0x03000000 || bgmInfo >= 0x03008000 || bgmTracks < 0x03000000 || bgmTracks >= 0x03008000 || bgmCount == 0 || bgmCount > 16 {
		return nil, false
	}

	d := &SoundDriver{
		SoundVSync:    romBase + uint32(vsyncOff),
		SoundInit:     romBase + uint32(initOff),
		SoundMain:     romBase + uint32(mainOff),
		SongNumStart:  romBase + uint32(off),
		MPlayTable:    mplayTable,
		SongTable:     songTable,
		BGMInfo:       bgmInfo,
		BGMTracks:     bgmTracks,
		BGMTrackCount: bgmCount,
		byHeader:      make(map[uint32]uint16, 256),
		effects:       make(map[uint32]uint16, 512),
	}
	for i := range d.players {
		if e := int(mtOff) + i*12; e+12 <= len(rom) {
			d.players[i] = MusicPlayer{binary.LittleEndian.Uint32(rom[e:]), binary.LittleEndian.Uint32(rom[e+4:]), min(rom[e+8], 16)}
		}
	}

	stOff := int(songTable - romBase)
	for id := 0; stOff+id*8+8 <= len(rom) && id < 2048; id++ {
		hdr := binary.LittleEndian.Uint32(rom[stOff+id*8:])
		ms := binary.LittleEndian.Uint16(rom[stOff+id*8+4:])
		me := binary.LittleEndian.Uint16(rom[stOff+id*8+6:])
		if hdr < romBase || hdr+8 > romEnd || hdr&3 != 0 || ms >= 4 || me >= 4 {
			break
		}
		tracks := rom[hdr-romBase]
		ok := id > 0 && tracks > 0 && tracks <= 16
		d.valid = append(d.valid, ok)
		d.playerOf = append(d.playerOf, uint8(ms))
		if ok && ms != 0 {
			if _, exists := d.effects[hdr]; !exists {
				d.effects[hdr] = uint16(id)
			}
		}
		if ok && ms == 0 {
			if _, exists := d.byHeader[hdr]; !exists {
				d.byHeader[hdr] = uint16(id)
				d.bgmIDs = append(d.bgmIDs, uint16(id))
			}
		}
	}
	d.SongCount = uint16(len(d.valid))
	if d.SongCount == 0 {
		return nil, false
	}
	return d, true
}

// ValidSong reports whether id is a playable non-empty song in gSongTable.
func (d *SoundDriver) ValidSong(id uint16) bool {
	return d != nil && int(id) < len(d.valid) && d.valid[id]
}

// BGMSongs returns all unique BGM (music player 0) song IDs in gSongTable, in table order.
func (d *SoundDriver) BGMSongs() []uint16 {
	if d == nil {
		return nil
	}
	out := make([]uint16, len(d.bgmIDs))
	copy(out, d.bgmIDs)
	return out
}

// EffectSongs returns the unique song IDs of the sound effects and fanfares, in table order.
func (d *SoundDriver) EffectSongs() []uint16 {
	if d == nil {
		return nil
	}
	return slices.Sorted(maps.Values(d.effects))
}

// Player is the player a valid song plays on; effect: not the music's.
func (d *SoundDriver) Player(id uint16) (p MusicPlayer, effect bool) {
	return d.players[d.playerOf[id]], d.playerOf[id] != 0
}

// SongID maps a gMPlayInfo_BGM.songHeader ROM pointer back to its song ID.
func (d *SoundDriver) SongID(header uint32) (uint16, bool) {
	if d == nil {
		return 0, false
	}
	id, ok := d.byHeader[header]
	return id, ok
}

// ReadBGM peeks gMPlayInfo_BGM from a running console and returns the active BGM song ID.
// Returns (0, false) when BGM is stopped, paused, or silent/unknown.
func (d *SoundDriver) ReadBGM(peek func(addr, n uint32) []byte) (songID uint16, playing bool) {
	if d == nil {
		return 0, false
	}
	b := peek(d.BGMInfo, 8)
	if len(b) < 8 {
		return 0, false
	}
	hdr := binary.LittleEndian.Uint32(b[0:4])
	status := binary.LittleEndian.Uint32(b[4:8])
	if status&MPlayStatusPause != 0 || status&0xFFFF == 0 {
		return 0, false
	}
	id, ok := d.byHeader[hdr]
	if !ok {
		return 0, false
	}
	return id, true
}
