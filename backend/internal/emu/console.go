package emu

import (
	"bufio"
	"encoding/binary"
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
	enc := NewEncoder()
	audio := make([]int16, 2048)
	pcm := make([]byte, 0, 4096)
	key, paused, fast := true, false, false
	ring, frames := NewRing(), 0
	gifs := make(chan []byte, 1) // a Replay's GIF, built off the loop
	building := false            // the ring is frozen while a GIF is built from it
	tick := time.NewTicker(FramePeriod)
	defer tick.Stop()
	for {
		select {
		case m, ok := <-cmds:
			if !ok {
				return nil
			}
			switch m.Kind {
			case wire.Keys:
				if len(m.Payload) == 2 {
					var gba uint16
					gba, fast = split(binary.LittleEndian.Uint16(m.Payload))
					core.SetKeys(gba)
				}
			case wire.KeyFrame:
				key = true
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
			core.RunFrame()
			if frames++; frames%ReplayEvery == 0 && !building {
				ring.Add(core.Pixels())
			}
			pcm = pcm[:0]
			for _, s := range core.Audio(audio) {
				pcm = binary.LittleEndian.AppendUint16(pcm, uint16(s))
			}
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
		if err := w.Flush(); err != nil {
			if errors.Is(err, io.ErrClosedPipe) {
				return nil
			}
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
