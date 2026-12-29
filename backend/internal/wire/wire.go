// Package wire is the language between the brain, its workers and their console processes:
// kind-tagged, length-prefixed messages over a console's socket, and the same kinds wrapped with a
// Pib (Pack) on a worker's link to the brain, one WebSocket message each.
package wire

import (
	"encoding/binary"
	"fmt"
	"io"
)

type Kind byte

const (
	Boot       Kind = 'B' // brain → console: the patched ROM; then Path, then State (empty: start fresh)
	Path       Kind = 'P' // brain → console: where the .sav lives (mGBA writes it as the game saves)
	State      Kind = 'S' // brain → console: the state to boot from; console → brain: the asked state
	SaveState  Kind = 's' // brain → console: answer with a State
	Keys       Kind = 'K' // brain → console: the held buttons, 2 bytes little-endian (GBA key bits)
	KeyFrame   Kind = 'k' // brain → console: encode the next frame against black
	Pause      Kind = 'p' // brain → console: stop running frames (commands still answered)
	Resume     Kind = 'r' // brain → console: run again
	Peek       Kind = 'Q' // brain → console: copy memory: address, length (two u32 LE)
	Peeked     Kind = 'q' // console → brain: that Peek's 8 bytes, then the bytes it asked for
	Poke       Kind = 'M' // worker → console: write memory: [address u32 LE][length u32 LE][bytes], repeated; applied between two frames, no answer
	Ready      Kind = 'R' // console → brain: booted, frames follow
	Video      Kind = 'V' // console → brain: an encoded frame
	Audio      Kind = 'A' // console → brain: s16le mono samples
	Music      Kind = 'u' // console → brain: active BGM song ID, u16 LE (0 = silent/stopped)
	Effect     Kind = 'e' // console → brain: a sound effect, fanfare or cry, in fast mode only: [0 stopped, 1 started, 2 on already][cry 0/1][id u16 LE]
	Replay     Kind = 'Y' // worker → console: answer with the last 5 s as a GIF; console → worker → brain: that GIF (empty: none)
	Still      Kind = 'I' // worker → console: answer with the screen as a PNG; console → worker → brain: that PNG (the watchers' offline tile)
	LinkPlug   Kind = 'C' // brain → worker → console: [sessionID u64 LE][slot u8][players u8] (10 B)
	LinkUnplug Kind = 'c' // brain → worker → console: detach network link cable (empty payload)
	LinkMsg    Kind = 'N' // bidirectional: [op u8][sessionID u64 LE][seq u32 LE][w0..w3 u16 LE] (21 B)
	UTCOffset  Kind = 'U' // worker → console: the player's minutes east of UTC, i16 LE (gen3.WallClock)
	Switch     Kind = 'j' // worker → console: send this Pokémon out (personality u32 LE) with the battle's own menus (gen3.Switcher); the player's keys wait
	Reset      Kind = 'O' // brain → worker → console: power-cycle GBA (c->reset), keeping .sav intact

	// Link only (brain ⇄ worker), next to KeyFrame, Video and Audio:
	Watch      Kind = 'W' // brain → worker: the cart (JSON, ROM included); the brain has a viewer
	Press      Kind = 'b' // brain → worker: [down 0/1][button name]
	Looks      Kind = 'L' // brain → worker → console: {"<zone>":"magma"|"aqua"} JSON (pib 0 on the link): held, not contested at the last tick
	Unwatch    Kind = 'w' // brain → worker: the brain's last viewer left
	Restarting Kind = '!' // worker → brain: the console crashed and comes back
	Toast      Kind = 't' // brain → play socket: {"toast":...} or {"zone","name","look"} JSON for the player; never on a link
	Dropped    Kind = 'D' // worker → brain: the worker stopped watching; payload: why, for the player (may be empty)
	Progress   Kind = 'g' // worker → brain: {run, snapshot, events} JSON, pib 0
	Where      Kind = 'X' // worker → brain: {Run, Where} JSON (worker.Where), pib: the console's; while watched
	Learn      Kind = 'l' // worker → brain: {Run, MoveLearn} JSON (worker.Learn), pib: the console's; while watched
	Admin      Kind = 'Z' // brain → worker: {op, run, stamp, item, qty, species, level} JSON (op: list, restart, snapshots, restore, end, gift, mon)
	Answer     Kind = 'z' // worker → brain: {err, data} JSON, to the last Admin
)

// Buttons are the GBA key bits Keys carries, by the names browsers send.
var Buttons = map[string]uint16{
	"a": 1 << 0, "b": 1 << 1, "select": 1 << 2, "start": 1 << 3,
	"right": 1 << 4, "left": 1 << 5, "up": 1 << 6, "down": 1 << 7, "r": 1 << 8, "l": 1 << 9,
	"fast": 1 << 15, // not a GBA key: the console strips it and runs FastFrames a tick
}

// Msg is one message, for code that passes them around.
type Msg struct {
	Kind    Kind
	Payload []byte
}

// maxLen is far above any message (a ROM is 32 MB at most): a bigger length means a broken stream.
const maxLen = 64 << 20

// Write sends one message: kind, 4-byte little-endian length, payload.
func Write(w io.Writer, k Kind, payload []byte) error {
	head := [5]byte{byte(k)}
	binary.LittleEndian.PutUint32(head[1:], uint32(len(payload)))
	if _, err := w.Write(head[:]); err != nil {
		return err
	}
	_, err := w.Write(payload)
	return err
}

// Read takes one message.
func Read(r io.Reader) (Kind, []byte, error) {
	var head [5]byte
	if _, err := io.ReadFull(r, head[:]); err != nil {
		return 0, nil, err
	}
	n := binary.LittleEndian.Uint32(head[1:])
	if n > maxLen {
		return 0, nil, fmt.Errorf("wire: message of %d bytes", n)
	}
	p := make([]byte, n)
	_, err := io.ReadFull(r, p)
	return Kind(head[0]), p, err
}

// Pack wraps a message for the link: kind, Pib (8 bytes little-endian), payload.
func Pack(k Kind, pib int64, payload []byte) []byte {
	return append(binary.LittleEndian.AppendUint64([]byte{byte(k)}, uint64(pib)), payload...)
}

// Unpack is Pack's inverse; the payload shares b.
func Unpack(b []byte) (Kind, int64, []byte, error) {
	if len(b) < 9 {
		return 0, 0, nil, fmt.Errorf("wire: link message of %d bytes", len(b))
	}
	return Kind(b[0]), int64(binary.LittleEndian.Uint64(b[1:9])), b[9:], nil
}
