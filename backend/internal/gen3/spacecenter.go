package gen3

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
)

// ErrNoSpaceCenterPatch: the cartridge is not Emerald (BPEE0).
var ErrNoSpaceCenterPatch = errors.New("no Space Center patch for this ROM revision")

// Emerald's Space Center 2F: the multi battle with Steven against Maxie (734) and Tabitha (514) ends
// through CB2_EndMultiPartnerBattle, which sets no trainer flag, so neither win reached turf or the
// achievements. The script after it sets FLAG_DEFEATED_MAGMA_SPACE_CENTER (0x75) and 0x3C7; those
// six bytes become a call to a script that sets both and the two trainer flags (0x500 + id).
const spaceCenterAt = 0x08224106

var (
	spaceCenterOrig = []byte{0x29, 0x75, 0x00, 0x29, 0xC7, 0x03} // setflag 0x75; setflag 0x3C7
	spaceCenterSub  = []byte{
		0x29, 0x75, 0x00, // setflag 0x75
		0x29, 0xC7, 0x03, // setflag 0x3C7
		0x29, 0xDE, 0x07, // setflag 0x500+734: Maxie
		0x29, 0x02, 0x07, // setflag 0x500+514: Tabitha
		0x03, // return
	}
)

// PatchSpaceCenter makes Emerald's Space Center multi battle count as beating Maxie and Tabitha.
func PatchSpaceCenter(rom []byte) error {
	if len(rom) < freeSpaceCenterEnd-romBase || fmt.Sprintf("%s%d", rom[0xAC:0xB0], rom[0xBC]) != "BPEE0" {
		return ErrNoSpaceCenterPatch
	}
	at := rom[spaceCenterAt-romBase:]
	if !bytes.Equal(at[:len(spaceCenterOrig)], spaceCenterOrig) {
		return fmt.Errorf("space center: script at 0x%08X is not the expected setflags", spaceCenterAt)
	}
	sub := rom[freeSpaceCenter-romBase : freeSpaceCenterEnd-romBase]
	if !bytes.Equal(sub[:len(spaceCenterSub)], bytes.Repeat([]byte{0xFF}, len(spaceCenterSub))) {
		return fmt.Errorf("space center: free space at 0x%08X is taken", freeSpaceCenter)
	}
	copy(sub, spaceCenterSub)
	at[0] = 0x04 // call
	binary.LittleEndian.PutUint32(at[1:], freeSpaceCenter)
	at[5] = 0x00 // nop
	return nil
}
