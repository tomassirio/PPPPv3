package emu

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

// FramePeriod is the GBA's: 280896 cycles a frame at 2^24 Hz (59.7275 fps).
const FramePeriod = time.Second * 280896 / (1 << 24)

// Run is the console process: it boots from Boot, Path and State (empty = fresh), answers Ready,
// then plays one frame per FramePeriod, sending Video and Audio, until conn closes.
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

	enc := NewEncoder()
	audio := make([]int16, 2048)
	pcm := make([]byte, 0, 4096)
	key, paused := true, false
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
					core.SetKeys(binary.LittleEndian.Uint16(m.Payload))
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
					if err := wire.Write(w, wire.Peeked, core.Peek(addr, min(n, 1<<20))); err != nil {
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
			}
			continue
		case <-tick.C:
		}
		if paused {
			continue
		}
		core.RunFrame()
		if v := enc.Encode(core.Pixels(), key); v != nil {
			if err := wire.Write(w, wire.Video, v); err != nil {
				return err
			}
		}
		key = false
		pcm = pcm[:0]
		for _, s := range core.Audio(audio) {
			pcm = binary.LittleEndian.AppendUint16(pcm, uint16(s))
		}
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
