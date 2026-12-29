package emu

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

// FramePeriod is the GBA's: 280896 cycles a frame at 2^24 Hz (59.7275 fps).
const FramePeriod = time.Second * 280896 / (1 << 24)

// FastFrames is how many frames a tick runs in fast mode (the cap).
const FastFrames = 4

// LinkFastFrames is how many frames run per 60 Hz tick while linked over SIO_MULTI (2× speed).
// Master and Slaves stay in 1:1 frame lockstep and only emit video/audio on the final frame of each tick.
const LinkFastFrames = 2

const fastBit = 1 << 15

// split separates the GBA keys from the fast flag, so the game never sees bit 15.
func split(keys uint16) (gba uint16, fast bool) { return keys &^ fastBit, keys&fastBit != 0 }

// Run is the console process: it boots from Boot, Path and State (empty = fresh), answers Ready,
// then plays one frame per FramePeriod, sending Video and Audio, until conn closes. It keeps every
// ReplayEvery-th frame in a Ring and answers Replay with their GIF.
func Run(conn io.ReadWriteCloser) error {
	defer conn.Close()
	r := bufio.NewReader(conn)
	var boot [3][]byte
	for i, want := range []wire.Kind{wire.Boot, wire.Path, wire.State} {
		k, p, err := wire.Read(r)
		if err != nil {
			return fmt.Errorf("console boot: %w", err)
		}
		if k != want {
			return fmt.Errorf("console boot: got %c, want %c", k, want)
		}
		boot[i] = p
	}
	core, err := New(boot[0], string(boot[1]))
	if err != nil {
		return err
	}
	defer core.Close()
	if len(boot[2]) > 0 {
		if err := core.LoadState(boot[2]); err != nil {
			return err
		}
	}
	w := bufio.NewWriterSize(conn, 64<<10)
	if err := wire.Write(w, wire.Ready, nil); err != nil {
		return err
	}

	// The reader hands commands to the frame loop, which alone touches the core and the writer.
	cmds := make(chan wire.Msg, 16)
	go func() {
		defer close(cmds)
		for {
			k, p, err := wire.Read(r)
			if err != nil {
				return // socket closed: the brain is done with this console
			}
			cmds <- wire.Msg{Kind: k, Payload: p}
		}
	}()

	game, known := gen3.Identify(boot[0])
	sound, _ := gen3.FindSoundDriver(boot[0])
	effects := gen3.NewEffects(boot[0], sound)
	posMaps := make(map[uint16]*gen3.PositionMap)
	var lastSong uint16
	var songSent bool
	var songStartFrame int
	var songBaseMs uint32
	var looks map[string]string // the zones' looks (wire.Looks), for the turf tint and the zone sign
	var tint gen3.Tinter
	var sign gen3.Signer
	var battleTint gen3.BattleTinter
	var zone *time.Location // the player's (wire.UTCOffset), nil not known
	tinted := func() {      // after a frame, before the next: the turf tint (gen3.Tinter), the zone sign (gen3.Signer), the battle tint (gen3.BattleTinter) and an opening clock's time (gen3.WallClock)
		if known {
			writes := append(tint.Step(game, core.Peek, looks), sign.Step(game, core.Peek, looks)...)
			for _, x := range append(writes, battleTint.Step(game, core.Peek, looks)...) {
				core.Poke(x.Addr, x.Data)
			}
			if zone != nil {
				for _, x := range gen3.WallClock(game, core.Peek, time.Now().In(zone)) {
					core.Poke(x.Addr, x.Data)
				}
			}
		}
	}
	enc := NewEncoder()
	audio := make([]int16, 2048)
	pcm := make([]byte, 0, 4096)
	key, paused, fast := true, false, false
	ring, frames := NewRing(), 0
	gifs := make(chan []byte, 1) // a Replay's GIF, built off the loop
	building := false            // the ring is frozen while a GIF is built from it
	var held uint16              // the player's keys
	var switcher *gen3.Switcher  // has the keys while it runs
	var cable *Cable
	var linkSession uint64
	var linkSeq uint32
	var linkWaiting bool // master waiting for LinkDone, or slave waiting for LinkDone after LinkSlaveReply
	var slaveFrameEmitted bool
	var slaveLinkFrames int
	defer func() {
		if cable != nil {
			cable.Detach()
		}
	}()
	tick := time.NewTicker(FramePeriod)
	defer tick.Stop()
	emitFrame := func(cam []byte) error {
		if frames++; frames%ReplayEvery == 0 && !building {
			ring.Add(core.Pixels())
		}
		pcm = pcm[:0]
		for _, s := range core.Audio(audio) {
			pcm = binary.LittleEndian.AppendUint16(pcm, uint16(s))
		}
		if v := enc.Encode(core.Pixels(), cam, key); v != nil {
			if err := wire.Write(w, wire.Video, v); err != nil {
				return err
			}
		}
		key = false
		if err := wire.Write(w, wire.Audio, pcm); err != nil {
			return err
		}
		if sound != nil {
			songID, playing := sound.ReadBGM(core.Peek)
			if !playing {
				songID = 0
			}
			if !songSent || songID != lastSong {
				changed := songID != lastSong
				lastSong, songSent = songID, true
				var offsetMs uint32
				if songID > 0 {
					pm, ok := posMaps[songID]
					if !ok {
						pm, _ = gen3.BuildPositionMap(boot[0], sound, songID)
						posMaps[songID] = pm
					}
					trackBytes := uint32(sound.BGMTrackCount) * gen3.MPlayTrackSize
					if ms, found := pm.Lookup(core.Peek(sound.BGMTracks, trackBytes), int(sound.BGMTrackCount)); found {
						offsetMs = ms
						songBaseMs = ms
						songStartFrame = frames
					} else if changed {
						songBaseMs = 0
						songStartFrame = frames
					} else {
						elapsedMs := uint32(float64(frames-songStartFrame) * float64(FramePeriod) / float64(time.Millisecond))
						offsetMs = songBaseMs + elapsedMs
					}
				} else {
					songBaseMs = 0
					songStartFrame = frames
				}
				payload := make([]byte, 6)
				binary.LittleEndian.PutUint16(payload[0:2], songID)
				binary.LittleEndian.PutUint32(payload[2:6], offsetMs)
				if err := wire.Write(w, wire.Music, payload); err != nil {
					return err
				}
			}
		}
		if err := w.Flush(); err != nil {
			if errors.Is(err, io.ErrClosedPipe) {
				return nil
			}
			return err
		}
		return nil
	}
	finishFrame := func(cam []byte, emit bool) error {
		if emit {
			return emitFrame(cam)
		}
		if frames++; frames%ReplayEvery == 0 && !building {
			ring.Add(core.Pixels())
		}
		core.Audio(audio) // drain so audio cannot pile up on skipped frames
		return nil
	}
	handleCmd := func(m wire.Msg) error {
		switch m.Kind {
		case wire.Keys:
			if len(m.Payload) == 2 {
				var gba uint16
				was := fast
				gba, fast = split(binary.LittleEndian.Uint16(m.Payload))
				if fast && !was {
					effects.Restart()
				}
				if held = gba; switcher == nil {
					core.SetKeys(gba)
				}
			}
		case wire.KeyFrame:
			key = true
			effects.Restart()
			songSent = false // re-announce current BGM to newly attached viewers
		case wire.Looks:
			var l map[string]string
			if json.Unmarshal(m.Payload, &l) == nil {
				looks = l
			}
		case wire.UTCOffset:
			if len(m.Payload) == 2 {
				zone = time.FixedZone("", int(int16(binary.LittleEndian.Uint16(m.Payload)))*60)
			}
		case wire.Pause:
			paused = true
		case wire.Resume:
			paused = false
		case wire.Peek:
			if len(m.Payload) == 8 {
				addr, n := binary.LittleEndian.Uint32(m.Payload), binary.LittleEndian.Uint32(m.Payload[4:])
				if err := wire.Write(w, wire.Peeked, append(m.Payload[:8:8], core.Peek(addr, min(n, 1<<20))...)); err != nil {
					return err
				}
				if err := w.Flush(); err != nil {
					return err
				}
			}
		case wire.Poke:
			for p := m.Payload; len(p) >= 8; {
				addr, n := binary.LittleEndian.Uint32(p), binary.LittleEndian.Uint32(p[4:])
				if uint32(len(p)-8) < n {
					break // a broken message: the writes before it stand
				}
				core.Poke(addr, p[8:8+n])
				p = p[8+n:]
			}
		case wire.SaveState:
			if err := wire.Write(w, wire.State, core.State()); err != nil {
				return err
			}
			if err := w.Flush(); err != nil {
				return err
			}
		case wire.Still:
			b, err := Still(core.Pixels())
			if err != nil {
				b = nil
			}
			if err := wire.Write(w, wire.Still, b); err != nil {
				return err
			}
			if err := w.Flush(); err != nil {
				return err
			}
		case wire.Replay:
			if !building { // a second ask meanwhile gets the same answer
				building = true
				go func() {
					b, err := ring.GIF()
					if err != nil || len(b) > maxReplay {
						b = nil // no replay rather than a broken or oversized one
					}
					gifs <- b
				}()
			}
		case wire.Switch:
			if len(m.Payload) == 4 && known && cable == nil && switcher == nil {
				switcher = gen3.NewSwitcher(binary.LittleEndian.Uint32(m.Payload))
			}
		case wire.LinkPlug:
			switcher = nil
			core.SetKeys(held)
			sess, slot, players, err := wire.UnpackLinkPlug(m.Payload)
			if err == nil {
				if cable != nil {
					cable.Detach()
					cable = nil
				}
				if cb, err := core.AttachCable(int(slot), int(players)); err == nil {
					cable = cb
					fast = false
					linkSession = sess
					linkSeq = 0
					linkWaiting = false
					slaveFrameEmitted = false
					slaveLinkFrames = 0
				}
			}
		case wire.LinkUnplug:
			if cable != nil {
				if linkWaiting {
					cable.Complete([4]uint16{0xFFFF, 0xFFFF, 0xFFFF, 0xFFFF})
				}
				cable.Detach()
				cable = nil
			}
			linkSession = 0
			linkWaiting = false
			slaveLinkFrames = 0
			slaveFrameEmitted = false
		case wire.Reset:
			if cable != nil {
				if linkWaiting {
					cable.Complete([4]uint16{0xFFFF, 0xFFFF, 0xFFFF, 0xFFFF})
				}
				cable.Detach()
				cable = nil
			}
			linkSession = 0
			linkWaiting = false
			slaveFrameEmitted = false
			core.Reset()
			key = true
		case wire.LinkMsg:
			if cable == nil {
				return nil
			}
			pkt, err := wire.UnpackLinkMsg(m.Payload)
			if err != nil || pkt.Session != linkSession {
				return nil
			}
			switch pkt.Op {
			case wire.LinkSlaveReq:
				if cable.Slot() > 0 {
					var words [4]uint16
					words[cable.Slot()] = cable.SlaveSend()
					rep := wire.PackLinkMsg(wire.LinkPacket{
						Op:      wire.LinkSlaveReply,
						Session: linkSession,
						Seq:     pkt.Seq,
						Words:   words,
					})
					linkWaiting = true
					if err := wire.Write(w, wire.LinkMsg, rep); err != nil {
						return err
					}
					if err := w.Flush(); err != nil {
						return err
					}
				}
			case wire.LinkDone:
				cable.Complete(pkt.Words)
				linkWaiting = false
				if cable.Slot() > 0 && !paused {
					// Step the slave enough cycles (~16k, matching Master's Timer 3 SIO spacing)
					// to exit any VBlank/audio IRQ-disabled section and run SerialCB() so
					// REG_SIOMLT_SEND is updated before Master's next transfer arrives.
					for i := 0; i < 4; i++ {
						if cable.Step(DefaultSliceCycles) == CableFrame {
							slaveLinkFrames++
							if err := finishFrame(camera(core, game, known), slaveLinkFrames%LinkFastFrames == 0); err != nil {
								return err
							}
							slaveFrameEmitted = true
						}
					}
				}
			case wire.LinkFrame:
				if cable.Slot() > 0 && !paused {
					if slaveFrameEmitted {
						slaveFrameEmitted = false
					} else {
						cam := camera(core, game, known)
						for cable.Step(DefaultSliceCycles) != CableFrame {
						}
						slaveLinkFrames++
						if err := finishFrame(cam, slaveLinkFrames%LinkFastFrames == 0); err != nil {
							return err
						}
					}
				}
			}
		}
		return nil
	}
	for {
		select {
		case m, ok := <-cmds:
			if !ok {
				return nil
			}
			if err := handleCmd(m); err != nil {
				return err
			}
			continue
		case b := <-gifs:
			building = false
			if err := wire.Write(w, wire.Replay, b); err != nil {
				return err
			}
			if err := w.Flush(); err != nil {
				return err
			}
			continue
		case <-tick.C:
		}
		if paused {
			continue
		}
		if cable != nil {
			if cable.Slot() > 0 {
				// Slaves advance in 1:1 frame lockstep with Master via LinkDone + LinkFrame,
				// never on their own independent 60Hz ticker (which would drift and cause
				// stale REG_SIOMLT_SEND words / LINK_STAT_ERROR_CHECKSUM).
				continue
			}
			// Master: run LinkFastFrames per 60 Hz tick in cycle slices so SIO_MULTI transfers
			// complete mid-frame while all 2-4 consoles stay synchronized at 2x speed.
			cam := camera(core, game, known)
			linkedFrames := 0
			for !paused && cable != nil {
				for linkWaiting && cable != nil {
					m, ok := <-cmds
					if !ok {
						return nil
					}
					if err := handleCmd(m); err != nil {
						return err
					}
				}
				if cable == nil || paused {
					break
				}
				// Drain any pending commands (e.g. LinkSlaveReq, Keys, LinkUnplug) between slices.
			drain:
				for {
					select {
					case m, ok := <-cmds:
						if !ok {
							return nil
						}
						if err := handleCmd(m); err != nil {
							return err
						}
						if linkWaiting || cable == nil || paused {
							break drain
						}
					default:
						break drain
					}
				}
				if cable == nil || paused || linkWaiting {
					continue
				}
				switch cable.Step(DefaultSliceCycles) {
				case CableStalled:
					if cable.Slot() == 0 {
						linkSeq++
						pkt := wire.PackLinkMsg(wire.LinkPacket{
							Op:      wire.LinkMasterStart,
							Session: linkSession,
							Seq:     linkSeq,
							Words:   [4]uint16{cable.PendingSend(), 0xFFFF, 0xFFFF, 0xFFFF},
						})
						linkWaiting = true
						if err := wire.Write(w, wire.LinkMsg, pkt); err != nil {
							return err
						}
						if err := w.Flush(); err != nil {
							return err
						}
					}
				case CableFrame:
					linkedFrames++
					if err := finishFrame(cam, linkedFrames >= LinkFastFrames); err != nil {
						return err
					}
					pkt := wire.PackLinkMsg(wire.LinkPacket{
						Op:      wire.LinkFrame,
						Session: linkSession,
					})
					if err := wire.Write(w, wire.LinkMsg, pkt); err != nil {
						return err
					}
					if err := w.Flush(); err != nil {
						return err
					}
					if linkedFrames >= LinkFastFrames {
						goto nextTick
					}
					cam = camera(core, game, known)
				}
			}
		nextTick:
			continue
		}
		n := 1
		if fast {
			n = FastFrames
		}
		// Audio is drained every frame so it cannot pile up, but only the last frame's is sent.
		// ponytail: fast-forward audio is the last frame only (choppy); resample it if players mind.
		var cam []byte
		for i := 0; i < n; i++ {
			if i == n-1 { // the frame about to run shows the camera the last one left
				cam = camera(core, game, known)
			}
			if switcher != nil {
				keys, done := switcher.Step(game.Game, core.Peek)
				if done {
					switcher, keys = nil, held
				}
				core.SetKeys(keys)
			}
			core.RunFrame()
			tinted()
			if fast { // too quick to hear: the browser plays them at 1x instead
				for _, e := range effects.Step(core.Peek) {
					p := []byte{e.State, 0, byte(e.ID), byte(e.ID >> 8)}
					if e.Cry {
						p[1] = 1
					}
					if err := wire.Write(w, wire.Effect, p); err != nil {
						return err
					}
				}
			}
			if i < n-1 {
				if frames++; frames%ReplayEvery == 0 && !building {
					ring.Add(core.Pixels())
				}
				core.Audio(audio)
			}
		}
		if err := emitFrame(cam); err != nil {
			return err
		}
	}
}

// camera is the Video payload's camera (camBytes) as RAM holds it now: the overworld's next frame
// draws it. A game gen3 does not know has none.
//
// ponytail: four Peeks a frame (five on Emerald) on the Pi's console loop, cheap next to the encode; a cached
// SaveBlock1 pointer saves one if it ever shows.
func camera(core *Core, r gen3.ROM, known bool) []byte {
	if !known {
		return camBytes(gen3.Camera{}, false)
	}
	return camBytes(gen3.ReadCamera(r, core.Peek))
}
