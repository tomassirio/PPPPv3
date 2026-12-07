// Package wire is the language between the brain and a console process: kind-tagged,
// length-prefixed messages over one socket.
package wire

import (
	"encoding/binary"
	"fmt"
	"io"
)

type Kind byte

const (
	Boot      Kind = 'B' // brain → console: the patched ROM; then Path, then State (empty: start fresh)
	Path      Kind = 'P' // brain → console: where the .sav lives (mGBA writes it as the game saves)
	State     Kind = 'S' // brain → console: the state to boot from; console → brain: the asked state
	SaveState Kind = 's' // brain → console: answer with a State
	Keys      Kind = 'K' // brain → console: the held buttons, 2 bytes little-endian (GBA key bits)
	KeyFrame  Kind = 'k' // brain → console: encode the next frame against black
	Ready     Kind = 'R' // console → brain: booted, frames follow
	Video     Kind = 'V' // console → brain: an encoded frame
	Audio     Kind = 'A' // console → brain: s16le mono samples
)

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
