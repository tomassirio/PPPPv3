package gen3

import (
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"math"
	"sort"
)

// SongScore is a compact polyphonic note transcription of a Gen 3 m4a BGM song, split into
// Reef's lower tracks ("low") and Cinder's higher tracks ("high") for Web Audio vocal synthesis.
type SongScore struct {
	Loops     bool         `json:"loops"`
	LoopStart float64      `json:"loopStart"` // seconds
	LoopEnd   float64      `json:"loopEnd"`   // seconds (total length if !Loops)
	Beat      float64      `json:"beat"`      // seconds, at the tempo it keeps longest
	Tracks    []ScoreTrack `json:"tracks"`
}

// PositionMap maps live m4a gMPlayTrack_BGM IWRAM snapshots back to the exact playback offset in ms.
type PositionMap struct {
	exact  map[uint64]uint32 // includes wait
	coarse map[uint64]uint32 // omits wait (fallback if queried between tick boundaries)
}

// Lookup returns the playback offset in milliseconds matching a live peek of gMPlayTrack_BGM.
func (pm *PositionMap) Lookup(tracks []byte, count int) (uint32, bool) {
	if pm == nil {
		return 0, false
	}
	if h := hashIWRAMTracks(tracks, count, true); h != 0 {
		if ms, ok := pm.exact[h]; ok {
			return ms, true
		}
	}
	if h := hashIWRAMTracks(tracks, count, false); h != 0 {
		if ms, ok := pm.coarse[h]; ok {
			return ms, true
		}
	}
	return 0, false
}

// ScoreTrack is one melodic track from a Gen 3 song, assigned to either "low" (Reef) or "high" (Cinder).
type ScoreTrack struct {
	Part     string      `json:"part"` // "low" (Reef) or "high" (Cinder)
	AvgPitch float64     `json:"avgPitch"`
	Notes    []ScoreNote `json:"notes"`
}

// ScoreNote is a single pitched note in seconds (rounded to 1 ms).
type ScoreNote struct {
	Start float64 `json:"t"` // start time in seconds
	Dur   float64 `json:"d"` // duration in seconds
	Key   uint8   `json:"k"` // MIDI key (0..127)
	Vel   uint8   `json:"v"` // effective velocity (1..127)
}

// gClockTable from Nintendo's m4a sound driver (49 entries for W00..W96 and N01..N96).
var m4aClockTable = [49]int{
	0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15,
	16, 17, 18, 19, 20, 21, 22, 23, 24, 28, 30, 32, 36, 40, 42, 44,
	48, 52, 54, 56, 60, 64, 66, 68, 72, 76, 78, 80, 84, 88, 90, 92,
	96,
}

const (
	gbaFrameHz       = float64(1<<24) / 280896.0 // 59.7275 Hz
	scoreMaxSeconds  = 180.0
	scoreMinLoopSec  = 4.0
	scoreMaxCmdTick  = 256
	scoreMaxTicksCap = 30000
)

type openTie struct {
	key     uint8
	vel     uint8
	start   float64
	noteIdx int
}

type simTrack struct {
	origIdx      int
	active       bool
	cmdPtr       uint32
	wait         int
	repN         uint8
	patternLevel uint8
	patternStack [3]uint32
	runningCmd   uint8
	lastKey      uint8
	lastVel      uint8
	keyShift     int8
	voice        uint8
	vol          uint8
	ties         []openTie
	notes        []ScoreNote
}

// ParseSongScore decodes songID's m4a sequence bytecode straight from rom into polyphonic melodic
// tracks with exact loop bounds, filtering out percussion/drums and splitting tracks between
// Reef ("low") and Cinder ("high").
func ParseSongScore(rom []byte, d *SoundDriver, songID uint16) (*SongScore, error) {
	sc, _, err := parseSong(rom, d, songID, false)
	return sc, err
}

// BuildPositionMap builds a lookup table mapping live gMPlayTrack_BGM IWRAM track states to exact
// playback offsets in milliseconds for songID.
func BuildPositionMap(rom []byte, d *SoundDriver, songID uint16) (*PositionMap, error) {
	_, pm, err := parseSong(rom, d, songID, true)
	return pm, err
}

func parseSong(rom []byte, d *SoundDriver, songID uint16, buildPos bool) (*SongScore, *PositionMap, error) {
	if d == nil || !d.ValidSong(songID) {
		return nil, nil, fmt.Errorf("gen3: invalid song id %d", songID)
	}
	stOff := int(d.SongTable - romBase)
	entryOff := stOff + int(songID)*8
	if entryOff+8 > len(rom) {
		return nil, nil, fmt.Errorf("gen3: song table out of range for %d", songID)
	}
	hdrAddr := binary.LittleEndian.Uint32(rom[entryOff : entryOff+4])
	hdrOff, ok := romOff(rom, hdrAddr, 8)
	if !ok {
		return nil, nil, fmt.Errorf("gen3: invalid song header 0x%08x", hdrAddr)
	}

	trackCount := int(rom[hdrOff])
	if trackCount == 0 || trackCount > 16 {
		return nil, nil, fmt.Errorf("gen3: invalid track count %d", trackCount)
	}
	if hdrOff+8+trackCount*4 > len(rom) {
		return nil, nil, fmt.Errorf("gen3: truncated song header for %d", songID)
	}
	tonePtr := binary.LittleEndian.Uint32(rom[hdrOff+4 : hdrOff+8])
	var posMap *PositionMap
	if buildPos {
		posMap = &PositionMap{
			exact:  make(map[uint64]uint32, 4096),
			coarse: make(map[uint64]uint32, 2048),
		}
	}

	tracks := make([]simTrack, trackCount)
	for i := 0; i < trackCount; i++ {
		ptr := binary.LittleEndian.Uint32(rom[hdrOff+8+i*4 : hdrOff+12+i*4])
		_, valid := romOff(rom, ptr, 1)
		tracks[i] = simTrack{
			origIdx: i,
			active:  valid,
			cmdPtr:  ptr,
			lastKey: 60,
			lastVel: 100,
			vol:     100,
		}
	}

	tempoD := 150 // default m4a tempo = 150 BPM
	curTime := 0.0
	kept := map[int]float64{} // seconds at each tempo
	seen := make(map[uint64]float64, 4096)
	var prevHash uint64
	loops := false
	loopStart := 0.0
	loopEnd := 0.0

	closeTies := func(tr *simTrack, at float64) {
		for _, tie := range tr.ties {
			if tie.noteIdx >= 0 && tie.noteIdx < len(tr.notes) {
				dur := at - tie.start
				if dur < 0.02 {
					dur = 0.02
				}
				tr.notes[tie.noteIdx].Dur = roundMs(dur)
			}
		}
		tr.ties = tr.ties[:0]
	}

	readU8 := func(tr *simTrack) (byte, bool) {
		off, ok := romOff(rom, tr.cmdPtr, 1)
		if !ok {
			return 0, false
		}
		tr.cmdPtr++
		return rom[off], true
	}
	peekU8 := func(tr *simTrack) (byte, bool) {
		off, ok := romOff(rom, tr.cmdPtr, 1)
		if !ok {
			return 0, false
		}
		return rom[off], true
	}
	readU32 := func(tr *simTrack) (uint32, bool) {
		off, ok := romOff(rom, tr.cmdPtr, 4)
		if !ok {
			return 0, false
		}
		tr.cmdPtr += 4
		return binary.LittleEndian.Uint32(rom[off : off+4]), true
	}

	for tick := 0; tick < scoreMaxTicksCap && curTime < scoreMaxSeconds; tick++ {
		anyActive := false
		for i := range tracks {
			tr := &tracks[i]
			if !tr.active {
				continue
			}
			anyActive = true
			if tr.wait > 0 {
				tr.wait--
				continue
			}

			for steps := 0; steps < scoreMaxCmdTick && tr.active; steps++ {
				b, ok := readU8(tr)
				if !ok {
					tr.active = false
					closeTies(tr, curTime)
					break
				}

				// Wait commands W00..W96 (0x80..0xB0)
				if b >= 0x80 && b <= 0xB0 {
					w := m4aClockTable[b-0x80]
					if w > 0 {
						tr.wait = w - 1 // this tick consumes 1 tick of the wait
						break
					}
					continue
				}

				// Running status: data byte < 0x80 reuses runningCmd (0xBD..0xFF) with b as its first arg.
				cmd := b
				hasFirstArg := false
				var firstArg byte
				if b < 0x80 {
					if tr.runningCmd < 0xBD {
						tr.active = false
						closeTies(tr, curTime)
						break
					}
					cmd = tr.runningCmd
					hasFirstArg = true
					firstArg = b
				} else if b >= 0xBD {
					tr.runningCmd = b
				}

				readArgU8 := func() (byte, bool) {
					if hasFirstArg {
						hasFirstArg = false
						return firstArg, true
					}
					return readU8(tr)
				}

				switch {
				case cmd == 0xB1: // FINE
					tr.active = false
					closeTies(tr, curTime)
				case cmd == 0xB2: // GOTO addr
					addr, ok := readU32(tr)
					if !ok {
						tr.active = false
						closeTies(tr, curTime)
						break
					}
					tr.cmdPtr = addr
				case cmd == 0xB3: // PATT addr
					addr, ok := readU32(tr)
					if !ok {
						tr.active = false
						closeTies(tr, curTime)
						break
					}
					if int(tr.patternLevel) < len(tr.patternStack) {
						tr.patternStack[tr.patternLevel] = tr.cmdPtr
						tr.patternLevel++
						tr.cmdPtr = addr
					}
				case cmd == 0xB4: // PEND
					if tr.patternLevel > 0 {
						tr.patternLevel--
						tr.cmdPtr = tr.patternStack[tr.patternLevel]
					}
				case cmd == 0xB5: // REPT count, addr
					count, ok1 := readU8(tr)
					addr, ok2 := readU32(tr)
					if !ok1 || !ok2 {
						tr.active = false
						closeTies(tr, curTime)
						break
					}
					tr.repN++
					if count == 0 || tr.repN < count {
						tr.cmdPtr = addr
					} else {
						tr.repN = 0
					}
				case cmd == 0xB9: // MEMACC op, addr, data [, targetAddr]
					op, ok := readU8(tr)
					if !ok {
						tr.active = false
						break
					}
					skip := uint32(2)
					if op >= 6 {
						skip = 6
					}
					tr.cmdPtr += skip
				case cmd == 0xBA: // PRIO
					_, _ = readU8(tr)
				case cmd == 0xBB: // TEMPO (global)
					t, ok := readU8(tr)
					if ok && t > 0 {
						tempoD = int(t) * 2
					}
				case cmd == 0xBC: // KEYSH
					ks, ok := readU8(tr)
					if ok {
						tr.keyShift = int8(ks)
					}
				case cmd == 0xBD: // VOICE (supports running status)
					v, ok := readArgU8()
					if ok {
						tr.voice = v
					}
				case cmd == 0xBE: // VOL (supports running status)
					v, ok := readArgU8()
					if ok {
						tr.vol = v & 0x7F
					}
				case cmd == 0xBF, cmd == 0xC0, cmd == 0xC1, cmd == 0xC2, cmd == 0xC3, cmd == 0xC4, cmd == 0xC5, cmd == 0xC8:
					// PAN, BEND, BENDR, LFOS, LFODL, MOD, MODT, TUNE (all support running status)
					_, _ = readArgU8()
				case cmd == 0xC6, cmd == 0xC7, cmd == 0xC9, cmd == 0xCA, cmd == 0xCB, cmd == 0xCC:
					// ply_null (no args)
				case cmd == 0xCD: // XCMD subcmd, arg (supports running status)
					_, _ = readArgU8()
					_, _ = readU8(tr)
				case cmd == 0xCE: // EOT [key]
					if hasFirstArg {
						tr.lastKey = firstArg
					} else if nxt, ok := peekU8(tr); ok && nxt < 0x80 {
						tr.cmdPtr++
						tr.lastKey = nxt
					}
					targetKey := clampMIDI(int(tr.lastKey) + int(tr.keyShift))
					closed := false
					for j := len(tr.ties) - 1; j >= 0; j-- {
						if tr.ties[j].key == targetKey {
							tie := tr.ties[j]
							if tie.noteIdx >= 0 && tie.noteIdx < len(tr.notes) {
								tr.notes[tie.noteIdx].Dur = roundMs(math.Max(0.02, curTime-tie.start))
							}
							tr.ties = append(tr.ties[:j], tr.ties[j+1:]...)
							closed = true
							break
						}
					}
					if !closed && len(tr.ties) > 0 {
						j := len(tr.ties) - 1
						tie := tr.ties[j]
						if tie.noteIdx >= 0 && tie.noteIdx < len(tr.notes) {
							tr.notes[tie.noteIdx].Dur = roundMs(math.Max(0.02, curTime-tie.start))
						}
						tr.ties = tr.ties[:j]
					}
				case cmd == 0xCF || cmd >= 0xD0: // TIE or N01..N96
					if hasFirstArg {
						tr.lastKey = firstArg
					} else if nxt, ok := peekU8(tr); ok && nxt < 0x80 {
						tr.cmdPtr++
						tr.lastKey = nxt
					}
					if nxt, ok := peekU8(tr); ok && nxt < 0x80 {
						tr.cmdPtr++
						tr.lastVel = nxt
					}
					extraGate := 0
					if cmd >= 0xD0 {
						if nxt, ok := peekU8(tr); ok && nxt < 0x80 {
							tr.cmdPtr++
							extraGate = int(nxt)
						}
					}

					rawKey := tr.lastKey
					if !isPercussionVoice(rom, tonePtr, tr.voice, rawKey) && tr.lastVel > 0 && tr.vol > 0 {
						effVel := (int(tr.lastVel) * int(tr.vol)) / 127
						if effVel < 12 {
							// Skip whisper-quiet GBA reverb/echo ghost notes and silent swell starters.
							break
						}
						midiKey := clampMIDI(int(rawKey) + int(tr.keyShift))
						v := uint8(effVel)
						if cmd == 0xCF {
							idx := len(tr.notes)
							tr.notes = append(tr.notes, ScoreNote{
								Start: roundMs(curTime),
								Dur:   0.25,
								Key:   midiKey,
								Vel:   v,
							})
							tr.ties = append(tr.ties, openTie{
								key:     midiKey,
								vel:     v,
								start:   curTime,
								noteIdx: idx,
							})
						} else {
							durTicks := m4aClockTable[cmd-0xCF] + extraGate
							tickSec := 150.0 / (float64(tempoD) * gbaFrameHz)
							durSec := float64(durTicks) * tickSec
							if durSec < 0.02 {
								durSec = 0.02
							}
							tr.notes = append(tr.notes, ScoreNote{
								Start: roundMs(curTime),
								Dur:   roundMs(durSec),
								Key:   midiKey,
								Vel:   v,
							})
						}
					}
				default:
					tr.active = false
					closeTies(tr, curTime)
				}
			}
		}

		if !anyActive {
			loopEnd = curTime
			break
		}

		if posMap != nil {
			ms := uint32(math.Round(curTime * 1000))
			if he := hashSimPos(tracks, true); he != 0 {
				if _, exists := posMap.exact[he]; !exists {
					posMap.exact[he] = ms
				}
			}
			if hc := hashSimPos(tracks, false); hc != 0 {
				if _, exists := posMap.coarse[hc]; !exists {
					posMap.coarse[hc] = ms
				}
			}
		}

		// Advance clock by 1 tick.
		tick := 150.0 / (float64(tempoD) * gbaFrameHz)
		curTime += tick
		kept[tempoD] += tick

		// Detect exact loop repeat across all active tracks.
		h := hashSimTracks(tracks)
		if h != 0 && h != prevHash {
			prevHash = h
			if start, ok := seen[h]; ok && curTime-start >= scoreMinLoopSec {
				loops = true
				loopStart = start
				loopEnd = curTime
				break
			}
			if _, exists := seen[h]; !exists {
				seen[h] = curTime
			}
		}
	}

	tempo := 150
	for t, sec := range kept {
		if sec > kept[tempo] || sec == kept[tempo] && t < tempo {
			tempo = t
		}
	}

	if loopEnd == 0 {
		loopEnd = curTime
		if curTime >= scoreMaxSeconds {
			loops = true
			loopStart = 0
		}
	}

	// Close any remaining tied notes and clamp all notes to loopEnd.
	var melodic []ScoreTrack
	for i := range tracks {
		tr := &tracks[i]
		closeTies(tr, loopEnd)
		filtered := tr.notes[:0]
		var sumPitchDur, sumDur float64
		for _, n := range tr.notes {
			if n.Start >= loopEnd-0.005 {
				continue
			}
			if n.Start+n.Dur > loopEnd {
				n.Dur = roundMs(math.Max(0.02, loopEnd-n.Start))
			}
			filtered = append(filtered, n)
			sumPitchDur += float64(n.Key) * n.Dur
			sumDur += n.Dur
		}
		if len(filtered) == 0 || sumDur <= 0 {
			continue
		}
		melodic = append(melodic, ScoreTrack{
			AvgPitch: math.Round((sumPitchDur/sumDur)*10) / 10,
			Notes:    filtered,
		})
	}

	assignVocalParts(melodic)
	if len(melodic) == 1 {
		// Single-track melody: let Reef sing the lower register and Cinder the higher register.
		dup := ScoreTrack{
			Part:     "high",
			AvgPitch: melodic[0].AvgPitch,
			Notes:    append([]ScoreNote(nil), melodic[0].Notes...),
		}
		melodic[0].Part = "low"
		melodic = append(melodic, dup)
	}

	if buildPos {
		return nil, posMap, nil
	}
	return &SongScore{
		Loops:     loops,
		LoopStart: roundMs(loopStart),
		LoopEnd:   roundMs(loopEnd),
		Beat:      roundMs(60 / float64(tempo)),
		Tracks:    melodic,
	}, nil, nil
}

// assignVocalParts sorts melodic tracks from lowest to highest average pitch and assigns the
// lower tracks to Reef ("low") and the upper tracks to Cinder ("high").
func assignVocalParts(tracks []ScoreTrack) {
	if len(tracks) == 0 {
		return
	}
	if len(tracks) == 1 {
		tracks[0].Part = "low"
		return
	}
	sort.SliceStable(tracks, func(i, j int) bool {
		return tracks[i].AvgPitch < tracks[j].AvgPitch
	})
	// Split near the pitch/count midpoint, guaranteeing at least one track for each host.
	split := len(tracks) / 2
	for i := range tracks {
		if i < split {
			tracks[i].Part = "low"
		} else {
			tracks[i].Part = "high"
		}
	}
}

// isPercussionVoice reports whether (voice, key) in the song's ToneData voicegroup is a drum kit,
// PSG noise channel, or fixed-frequency percussion sample rather than a pitched melodic voice.
func isPercussionVoice(rom []byte, tonePtr uint32, voice uint8, key uint8) bool {
	off, ok := romOff(rom, tonePtr+uint32(voice)*12, 12)
	if !ok {
		return false
	}
	typ := rom[off]
	switch {
	case typ == 0x80: // multi-sample rhythm/drum kit
		return true
	case typ&0x07 == 4: // PSG Channel 4 noise
		return true
	case typ&0x08 != 0: // TONEDATA_FIX fixed-frequency DirectSound (percussion / hits)
		return true
	case typ == 0x40: // keysplit instrument: inspect the sub-tone for this key
		subTonePtr := binary.LittleEndian.Uint32(rom[off+4 : off+8])
		splitPtr := binary.LittleEndian.Uint32(rom[off+8 : off+12])
		spOff, ok1 := romOff(rom, splitPtr+uint32(key), 1)
		if !ok1 {
			return false
		}
		subIdx := rom[spOff]
		subOff, ok2 := romOff(rom, subTonePtr+uint32(subIdx)*12, 12)
		if !ok2 {
			return false
		}
		st := rom[subOff]
		return st == 0x80 || st&0x07 == 4 || st&0x08 != 0
	default:
		return false
	}
}

func hashSimPos(tracks []simTrack, includeWait bool) uint64 {
	h := fnv.New64a()
	var buf [20]byte
	active := false
	for i := range tracks {
		tr := &tracks[i]
		if !tr.active {
			continue
		}
		active = true
		buf[0] = byte(i)
		if includeWait {
			buf[1] = byte(tr.wait + 1)
		} else {
			buf[1] = 0
		}
		buf[2] = tr.repN
		lvl := tr.patternLevel
		if lvl > 3 {
			lvl = 3
		}
		buf[3] = lvl
		binary.LittleEndian.PutUint32(buf[4:8], tr.cmdPtr)
		n := 8
		for p := uint8(0); p < lvl; p++ {
			binary.LittleEndian.PutUint32(buf[n:n+4], tr.patternStack[p])
			n += 4
		}
		_, _ = h.Write(buf[:n])
	}
	if !active {
		return 0
	}
	return h.Sum64()
}

func hashIWRAMTracks(tracks []byte, count int, includeWait bool) uint64 {
	h := fnv.New64a()
	var buf [20]byte
	active := false
	for i := 0; i < count; i++ {
		off := i * MPlayTrackSize
		if off+MPlayTrackSize > len(tracks) {
			break
		}
		flags := tracks[off+MPlayTrackFlagsOffset]
		if flags&0x80 == 0 {
			continue
		}
		active = true
		buf[0] = byte(i)
		if includeWait {
			buf[1] = tracks[off+1]
		} else {
			buf[1] = 0
		}
		buf[2] = tracks[off+3] // repN (0x03)
		lvl := tracks[off+2]   // patternLevel (0x02)
		if lvl > 3 {
			lvl = 3
		}
		buf[3] = lvl
		// cmdPtr (0x40..0x43) and patternStack[0..lvl-1] (0x44..0x4F)
		copy(buf[4:8], tracks[off+0x40:off+0x44])
		n := 8
		for p := uint8(0); p < lvl; p++ {
			so := off + 0x44 + int(p)*4
			copy(buf[n:n+4], tracks[so:so+4])
			n += 4
		}
		_, _ = h.Write(buf[:n])
	}
	if !active {
		return 0
	}
	return h.Sum64()
}

func hashSimTracks(tracks []simTrack) uint64 {
	h := fnv.New64a()
	var buf [24]byte
	active := false
	for i := range tracks {
		tr := &tracks[i]
		if !tr.active {
			_, _ = h.Write([]byte{0})
			continue
		}
		active = true
		buf[0] = 1
		buf[1] = byte(tr.wait)
		buf[2] = tr.repN
		buf[3] = tr.patternLevel
		binary.LittleEndian.PutUint32(buf[4:8], tr.patternStack[0])
		binary.LittleEndian.PutUint32(buf[8:12], tr.patternStack[1])
		binary.LittleEndian.PutUint32(buf[12:16], tr.patternStack[2])
		binary.LittleEndian.PutUint32(buf[16:20], tr.cmdPtr)
		_, _ = h.Write(buf[:20])
	}
	if !active {
		return 0
	}
	return h.Sum64()
}

func romOff(rom []byte, addr uint32, size int) (int, bool) {
	if addr < romBase {
		return 0, false
	}
	off := int(addr - romBase)
	if off < 0 || off+size > len(rom) {
		return 0, false
	}
	return off, true
}

func clampMIDI(k int) uint8 {
	if k < 0 {
		return 0
	}
	if k > 127 {
		return 127
	}
	return uint8(k)
}

func roundMs(sec float64) float64 {
	return math.Round(sec*1000) / 1000
}
