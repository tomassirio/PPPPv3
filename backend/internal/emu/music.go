package emu

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/fnv"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// MusicSampleRate is the output rate of RenderSong WAVs (native mGBA 32768 Hz, matching 1x live
// gameplay bit-for-bit with full PSG high-frequency bandwidth).
const MusicSampleRate = SampleRate

// MusicMeta describes a rendered song's loop points (stored inside the WAV's custom "pppp" chunk).
type MusicMeta struct {
	LoopStart  uint32 // sample index at SampleRate where the loop begins
	LoopEnd    uint32 // sample index at SampleRate where the loop ends (<= total samples)
	SampleRate uint32 // Hz (MusicSampleRate = 32768)
	Loops      bool   // false for one-shot fanfares / jingles
}

// LoopStartSeconds returns LoopStart in seconds for Web Audio's AudioBufferSourceNode.loopStart.
func (m MusicMeta) LoopStartSeconds() float64 {
	if m.SampleRate == 0 {
		return 0
	}
	return float64(m.LoopStart) / float64(m.SampleRate)
}

// LoopEndSeconds returns LoopEnd in seconds for Web Audio's AudioBufferSourceNode.loopEnd.
func (m MusicMeta) LoopEndSeconds() float64 {
	if m.SampleRate == 0 {
		return 0
	}
	return float64(m.LoopEnd) / float64(m.SampleRate)
}

const (
	// Free ROM address used inside the temporary in-memory ROM copy for the ~128-byte ARM sound stub.
	// Sits below gen3's freeHMDitto (0x08FBFB40) in unused 0xFF space.
	musicStubAddr = 0x08FBF800

	musicMaxFrames    = 60 * 180 // 3 minutes hard cap
	musicMinLoopSamps = SampleRate * 4
	musicTailFrames   = 30      // 0.5 s decay tail for one-shot fanfares
	effectMaxFrames   = 60 * 20 // an effect that has not ended or come round by then loops whole
)

// RenderSong boots a minimal headless GBA sound-driver stub on a copy of rom, plays songID through
// the ROM's own m4a engine inside mGBA, detects exact loop points (or song end for fanfares), and
// returns a standard 16-bit mono WAV containing an embedded "pppp" loop-metadata chunk.
func RenderSong(rom []byte, d *gen3.SoundDriver, songID uint16) ([]byte, MusicMeta, error) {
	if d == nil || !d.ValidSong(songID) {
		return nil, MusicMeta{}, fmt.Errorf("emu: invalid song id %d", songID)
	}
	stubOff := int(musicStubAddr - 0x08000000)
	if len(rom) < stubOff+0x100 {
		return nil, MusicMeta{}, errors.New("emu: ROM too short for music stub")
	}

	patched := make([]byte, len(rom))
	copy(patched, rom)
	writeMusicStub(patched, stubOff, d, songID)

	core, err := New(patched, "")
	if err != nil {
		return nil, MusicMeta{}, err
	}
	defer core.Close()

	// Pre-allocate ~60 s of mono samples (grows automatically for longer tracks).
	samples := make([]int16, 0, SampleRate*60)
	buf := make([]int16, 2048)

	// Track state deduplication for exact seamless loop detection.
	seen := make(map[uint64]uint32, 4096)
	var prevHash uint64
	var meta MusicMeta
	meta.SampleRate = MusicSampleRate
	player, effect := d.Player(songID)
	trackBytes := uint32(player.TrackCount) * gen3.MPlayTrackSize
	maxFrames := musicMaxFrames
	if effect {
		maxFrames = effectMaxFrames
	}

	finish := func(raw []int16, loops bool, loopStart, loopEnd uint32) ([]byte, MusicMeta, error) {
		if effect { // it answers a press: without the silence while the driver started
			lead := 0
			for lead < len(raw) && lead < int(loopEnd) && raw[lead] == raw[0] {
				lead++
			}
			if loops {
				lead = min(lead, int(loopStart))
			}
			raw, loopStart, loopEnd = raw[lead:], loopStart-min(loopStart, uint32(lead)), loopEnd-uint32(lead)
		}
		meta.Loops = loops
		meta.LoopStart = loopStart
		meta.LoopEnd = min(loopEnd, uint32(len(raw)))
		return encodeMusicWAV(raw, meta), meta, nil
	}

	stoppedAt := -1
	for f := 0; f < maxFrames; f++ {
		core.RunFrame()
		got := core.Audio(buf)
		curSample := uint32(len(samples))
		samples = append(samples, got...)

		// Skip initial 2 frames while m4aSoundInit & m4aSongNumStart start up.
		if f < 2 {
			continue
		}

		// If we already saw the song stop (one-shot fanfare), record a short decay tail and finish.
		if stoppedAt >= 0 {
			if f-stoppedAt >= musicTailFrames {
				return finish(samples, false, 0, uint32(len(samples)))
			}
			continue
		}

		info := core.Peek(player.Info, 8)
		status := binary.LittleEndian.Uint32(info[4:8])
		if f > 10 && status&0xFFFF == 0 {
			stoppedAt = f
			continue
		}

		// Snapshot all its active tracks' (flags, wait, repN, patternLevel, patternStack[3], cmdPtr).
		tracks := core.Peek(player.Tracks, trackBytes)
		h := hashBGMTracks(tracks, int(player.TrackCount))
		if h == 0 || h == prevHash {
			continue
		}
		prevHash = h

		if startSample, ok := seen[h]; ok && curSample-startSample >= musicMinLoopSamps {
			// Exact loop detected: [0..startSample) is the intro, [startSample..curSample) is one full loop.
			return finish(samples[:curSample], true, startSample, curSample)
		}
		if _, exists := seen[h]; !exists {
			seen[h] = curSample
		}
	}

	// Fallback if a track exceeds maxFrames without repeating: loop the whole recording.
	return finish(samples, true, 0, uint32(len(samples)))
}

// hashBGMTracks hashes the sequence cursor (cmdPtr + pattern call stack + wait/flags) of every
// active BGM track. Two frames hash equal iff every track is at the exact same point in the score.
func hashBGMTracks(tracks []byte, count int) uint64 {
	h := fnv.New64a()
	active := false
	for i := 0; i < count; i++ {
		off := i * gen3.MPlayTrackSize
		if off+gen3.MPlayTrackSize > len(tracks) {
			break
		}
		flags := tracks[off+gen3.MPlayTrackFlagsOffset]
		if flags&0x80 == 0 { // MPT_FLG_EXIST
			_, _ = h.Write([]byte{0})
			continue
		}
		active = true
		// flags(0x00), wait(0x01), repN(0x02), patternLevel(0x03)
		_, _ = h.Write(tracks[off : off+4])
		// patternStack[3] (0x38..0x43) + cmdPtr (0x44..0x47)
		_, _ = h.Write(tracks[off+0x38 : off+0x48])
	}
	if !active {
		return 0
	}
	return h.Sum64()
}

// writeMusicStub patches the ROM entry point at 0x08000000 to jump to a self-contained ARM stub
// at stubOff that initializes m4a, installs a VBlank ISR calling m4aSoundVSync, starts songID,
// and spins on VBlankIntrWait + m4aSoundMain.
func writeMusicStub(rom []byte, stubOff int, d *gen3.SoundDriver, songID uint16) {
	// Entry vector at 0x08000000: ARM B (stubAddr)
	// ARM B offset = (target - (pc + 8)) >> 2
	bOff := (stubOff - 8) >> 2
	binary.LittleEndian.PutUint32(rom[0:4], 0xEA000000|uint32(bOff&0x00FFFFFF))

	// Assemble ARM code at stubOff.
	var code []uint32
	emit := func(w uint32) int {
		idx := len(code)
		code = append(code, w)
		return idx
	}
	// Helper for `ldr rd, [pc, #imm]` where target word index is poolIdx (patched later).
	type fixup struct {
		insnIdx int
		rd      uint32
		poolIdx int
	}
	var fixups []fixup
	var pool []uint32
	addPool := func(v uint32) int {
		idx := len(pool)
		pool = append(pool, v)
		return idx
	}
	ldrPool := func(rd uint32, val uint32) {
		pi := addPool(val)
		ii := emit(0)
		fixups = append(fixups, fixup{ii, rd, pi})
	}

	// --- main entry ---
	// Set IRQ stack (0x03007FA0) and System stack (0x03007F00).
	emit(0xE321F0D2)        // msr cpsr_c, #0xD2 (IRQ mode, IRQ/FIQ disabled)
	ldrPool(13, 0x03007FA0) // ldr sp, =0x03007FA0
	emit(0xE321F0DF)        // msr cpsr_c, #0xDF (System mode, IRQ/FIQ disabled)
	ldrPool(13, 0x03007F00) // ldr sp, =0x03007F00

	// Call m4aSoundInit() (Thumb: addr | 1)
	ldrPool(0, d.SoundInit|1)
	emit(0xE1A0E00F) // mov lr, pc
	emit(0xE12FFF10) // bx r0

	// Match Gen 3's default in-game MONO mode (gSoundInfo.mode = 1, REG_SOUNDCNT_H = 0x3302) so
	// PSG channels 1-4 output on both L & R at full volume (1:1 PSG/DirectSound balance with live 1x).
	ldrPool(0, 0x03007FF0) // SOUND_INFO_PTR
	emit(0xE5900000)       // ldr r0, [r0]       (r0 = &gSoundInfo)
	emit(0xE3A01001)       // mov r1, #1
	emit(0xE5C01009)       // strb r1, [r0, #9]  (gSoundInfo.mode = 1)
	emit(0xE3A00301)       // mov r0, #0x04000000
	ldrPool(1, 0x3302)     // REG_SOUNDCNT_H = 0x3302 (DS A/B 50% L+R, PSG 100%)
	emit(0xE1C018B2)       // strh r1, [r0, #0x82]

	// Install VBlank ISR pointer at 0x03007FFC (patched once isrIdx is known).
	ldrPool(0, 0x03007FFC)
	isrPoolIdx := addPool(0) // placeholder for musicStubAddr + isrIdx*4
	isrLdrIdx := emit(0)
	fixups = append(fixups, fixup{isrLdrIdx, 1, isrPoolIdx})
	emit(0xE5801000) // str r1, [r0]

	// Enable VBlank IRQ in REG_DISPSTAT (0x04000004), REG_IE (0x04000200), REG_IME (0x04000208).
	emit(0xE3A00301) // mov r0, #0x04000000
	emit(0xE3A01008) // mov r1, #8
	emit(0xE1C010B4) // strh r1, [r0, #4]      (REG_DISPSTAT = 0x0008)
	emit(0xE3A01001) // mov r1, #1
	emit(0xE2802C02) // add r2, r0, #0x200     (r2 = 0x04000200)
	emit(0xE1C210B0) // strh r1, [r2, #0]      (REG_IE = 1)
	emit(0xE1C210B8) // strh r1, [r2, #8]      (REG_IME = 1)
	emit(0xE321F01F) // msr cpsr_c, #0x1F      (System mode, IRQs enabled)

	// Call m4aSongNumStart(songID) (Thumb: addr | 1)
	ldrPool(0, uint32(songID))
	ldrPool(1, d.SongNumStart|1)
	emit(0xE1A0E00F) // mov lr, pc
	emit(0xE12FFF11) // bx r1

	// Main loop: VBlankIntrWait(), then m4aSoundMain().
	loopIdx := emit(0xEF050000) // swi #0x050000 (VBlankIntrWait)
	ldrPool(0, d.SoundMain|1)
	emit(0xE1A0E00F) // mov lr, pc
	emit(0xE12FFF10) // bx r0
	// B loopIdx: offset = (loopIdx - (cur + 2))
	loopBack := (loopIdx - (len(code) + 2)) & 0x00FFFFFF
	emit(0xEA000000 | uint32(loopBack))

	// --- VBlank ISR (ARM, called by BIOS IRQ wrapper) ---
	isrIdx := len(code)
	pool[isrPoolIdx] = musicStubAddr + uint32(isrIdx*4)
	emit(0xE92D500F) // push {r0-r3, r12, lr}
	emit(0xE3A00301) // mov r0, #0x04000000
	emit(0xE2800C02) // add r0, r0, #0x200
	emit(0xE3A01001) // mov r1, #1
	emit(0xE1C010B2) // strh r1, [r0, #2]      (REG_IF = 1)
	ldrPool(2, 0x03007FF8)
	emit(0xE1D230B0) // ldrh r3, [r2]
	emit(0xE3833001) // orr r3, r3, #1
	emit(0xE1C230B0) // strh r3, [r2]          (BIOS INTR_CHECK |= 1)
	ldrPool(0, d.SoundVSync|1)
	emit(0xE1A0E00F) // mov lr, pc
	emit(0xE12FFF10) // bx r0
	emit(0xE8BD500F) // pop {r0-r3, r12, lr}
	emit(0xE12FFF1E) // bx lr

	// Append literal pool and resolve PC-relative loads.
	poolBase := len(code)
	code = append(code, pool...)
	for _, fx := range fixups {
		delta := (poolBase + fx.poolIdx - (fx.insnIdx + 2)) * 4
		code[fx.insnIdx] = 0xE59F0000 | (fx.rd << 12) | uint32(delta)
	}

	for i, w := range code {
		binary.LittleEndian.PutUint32(rom[stubOff+i*4:], w)
	}
}

// encodeMusicWAV encodes mono s16le samples as a standard WAV with a 16-byte "pppp" metadata chunk.
func encodeMusicWAV(samples []int16, meta MusicMeta) []byte {
	dataSize := len(samples) * 2
	// RIFF(12) + fmt (24) + pppp(24) + data(8 + dataSize)
	total := 12 + 24 + 24 + 8 + dataSize
	out := make([]byte, total)

	copy(out[0:4], "RIFF")
	binary.LittleEndian.PutUint32(out[4:8], uint32(total-8))
	copy(out[8:12], "WAVE")

	// fmt chunk (16 bytes PCM)
	copy(out[12:16], "fmt ")
	binary.LittleEndian.PutUint32(out[16:20], 16)
	binary.LittleEndian.PutUint16(out[20:22], 1) // PCM
	binary.LittleEndian.PutUint16(out[22:24], 1) // mono
	binary.LittleEndian.PutUint32(out[24:28], meta.SampleRate)
	binary.LittleEndian.PutUint32(out[28:32], meta.SampleRate*2) // byte rate
	binary.LittleEndian.PutUint16(out[32:34], 2)                 // block align
	binary.LittleEndian.PutUint16(out[34:36], 16)                // bits per sample

	// pppp metadata chunk (16 bytes)
	copy(out[36:40], "pppp")
	binary.LittleEndian.PutUint32(out[40:44], 16)
	binary.LittleEndian.PutUint32(out[44:48], meta.LoopStart)
	binary.LittleEndian.PutUint32(out[48:52], meta.LoopEnd)
	binary.LittleEndian.PutUint32(out[52:56], meta.SampleRate)
	var flags uint32
	if meta.Loops {
		flags = 1
	}
	binary.LittleEndian.PutUint32(out[56:60], flags)

	// data chunk
	copy(out[60:64], "data")
	binary.LittleEndian.PutUint32(out[64:68], uint32(dataSize))
	for i, s := range samples {
		binary.LittleEndian.PutUint16(out[68+i*2:], uint16(s))
	}
	return out
}

// ParseMusicMeta reads the embedded "pppp" loop metadata from a WAV produced by RenderSong.
func ParseMusicMeta(wav []byte) (MusicMeta, bool) {
	if len(wav) < 60 || !bytes.Equal(wav[0:4], []byte("RIFF")) || !bytes.Equal(wav[8:12], []byte("WAVE")) {
		return MusicMeta{}, false
	}
	if !bytes.Equal(wav[36:40], []byte("pppp")) || binary.LittleEndian.Uint32(wav[40:44]) < 16 {
		return MusicMeta{}, false
	}
	return MusicMeta{
		LoopStart:  binary.LittleEndian.Uint32(wav[44:48]),
		LoopEnd:    binary.LittleEndian.Uint32(wav[48:52]),
		SampleRate: binary.LittleEndian.Uint32(wav[52:56]),
		Loops:      binary.LittleEndian.Uint32(wav[56:60])&1 != 0,
	}, true
}
