package wire

import (
	"encoding/binary"
	"fmt"
)

// LinkOp identifies a GBA SIO_MULTI network cable message inside a wire.LinkMsg payload.
type LinkOp uint8

const (
	LinkMasterStart LinkOp = 1 // master console → brain: words[0] = master SIOMLT_SEND
	LinkSlaveReq    LinkOp = 2 // brain → slave console: master started transfer seq
	LinkSlaveReply  LinkOp = 3 // slave console → brain: words[slot] = slave SIOMLT_SEND
	LinkDone        LinkOp = 4 // brain → all consoles: words[0..3] complete transfer seq
	LinkFrame       LinkOp = 5 // master console → brain → slaves: master completed a frame (1:1 lockstep)
)

// LinkPacket is the fixed 21-byte payload of wire.LinkMsg.
type LinkPacket struct {
	Op      LinkOp
	Session uint64
	Seq     uint32
	Words   [4]uint16
}

// PackLinkPlug encodes a wire.LinkPlug payload (10 bytes).
func PackLinkPlug(session uint64, slot, players uint8) []byte {
	b := make([]byte, 10)
	binary.LittleEndian.PutUint64(b[0:8], session)
	b[8] = slot
	b[9] = players
	return b
}

// UnpackLinkPlug decodes a wire.LinkPlug payload.
func UnpackLinkPlug(b []byte) (session uint64, slot, players uint8, err error) {
	if len(b) != 10 {
		return 0, 0, 0, fmt.Errorf("wire: link plug of %d bytes", len(b))
	}
	return binary.LittleEndian.Uint64(b[0:8]), b[8], b[9], nil
}

// PackLinkMsg encodes a LinkPacket into 21 bytes.
func PackLinkMsg(p LinkPacket) []byte {
	b := make([]byte, 21)
	b[0] = byte(p.Op)
	binary.LittleEndian.PutUint64(b[1:9], p.Session)
	binary.LittleEndian.PutUint32(b[9:13], p.Seq)
	for i := 0; i < 4; i++ {
		binary.LittleEndian.PutUint16(b[13+i*2:], p.Words[i])
	}
	return b
}

// UnpackLinkMsg decodes a 21-byte wire.LinkMsg payload.
func UnpackLinkMsg(b []byte) (LinkPacket, error) {
	if len(b) != 21 {
		return LinkPacket{}, fmt.Errorf("wire: link msg of %d bytes", len(b))
	}
	var p LinkPacket
	p.Op = LinkOp(b[0])
	p.Session = binary.LittleEndian.Uint64(b[1:9])
	p.Seq = binary.LittleEndian.Uint32(b[9:13])
	for i := 0; i < 4; i++ {
		p.Words[i] = binary.LittleEndian.Uint16(b[13+i*2:])
	}
	return p, nil
}
