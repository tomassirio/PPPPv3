package fleet

import (
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

func TestFleetLinkHubFourWorkers(t *testing.T) {
	f := New()
	pibs := []int64{10, 20, 30, 40}
	workers := make([]*link, 4)

	// Place each of the 4 consoles on its own separate worker pod.
	for i, pib := range pibs {
		l := &link{out: make(chan []byte, 32), kill: func() {}}
		workers[i] = l
		f.links[l] = true
		v := &Viewer{ch: make(chan wire.Msg, 1)}
		f.consoles[pib] = &console{
			pib:      pib,
			l:        l,
			viewers:  map[*Viewer]bool{v: true},
			watchers: map[*Viewer]bool{},
		}
	}

	sessID, err := f.LinkStart(pibs)
	if err != nil {
		t.Fatalf("LinkStart: %v", err)
	}

	// Each worker should receive LinkPlug with its player's slot (0..3) and players=4.
	for i, l := range workers {
		raw := <-l.out
		k, pib, p, err := wire.Unpack(raw)
		if err != nil || k != wire.LinkPlug || pib != pibs[i] {
			t.Fatalf("worker %d plug: k=%c pib=%d err=%v", i, k, pib, err)
		}
		gotSess, slot, players, err := wire.UnpackLinkPlug(p)
		if err != nil || gotSess != sessID || int(slot) != i || players != 4 {
			t.Fatalf("worker %d plug payload: sess=%d slot=%d players=%d err=%v", i, gotSess, slot, players, err)
		}
	}

	// Master (slot 0 on worker 0) initiates transfer seq=1 with 0x8FFF.
	f.handleLinkMsg(pibs[0], wire.PackLinkMsg(wire.LinkPacket{
		Op:      wire.LinkMasterStart,
		Session: sessID,
		Seq:     1,
		Words:   [4]uint16{0x8FFF, 0xFFFF, 0xFFFF, 0xFFFF},
	}))

	// Slaves 1..3 (on workers 1..3) each receive LinkSlaveReq and reply with their words.
	slaveWords := [4]uint16{0x8FFF, 0xB9A0, 0xB9A1, 0xB9A2}
	for i := 1; i < 4; i++ {
		raw := <-workers[i].out
		k, pib, p, err := wire.Unpack(raw)
		if err != nil || k != wire.LinkMsg || pib != pibs[i] {
			t.Fatalf("slave %d req: k=%c pib=%d err=%v", i, k, pib, err)
		}
		pkt, err := wire.UnpackLinkMsg(p)
		if err != nil || pkt.Op != wire.LinkSlaveReq || pkt.Seq != 1 {
			t.Fatalf("slave %d req pkt: %+v err=%v", i, pkt, err)
		}
		var repWords [4]uint16
		repWords[i] = slaveWords[i]
		f.handleLinkMsg(pibs[i], wire.PackLinkMsg(wire.LinkPacket{
			Op:      wire.LinkSlaveReply,
			Session: sessID,
			Seq:     1,
			Words:   repWords,
		}))
	}

	// All 4 workers should now receive LinkDone with all 4 words!
	for i := 0; i < 4; i++ {
		raw := <-workers[i].out
		k, pib, p, err := wire.Unpack(raw)
		if err != nil || k != wire.LinkMsg || pib != pibs[i] {
			t.Fatalf("player %d done: k=%c pib=%d err=%v", i, k, pib, err)
		}
		pkt, err := wire.UnpackLinkMsg(p)
		if err != nil || pkt.Op != wire.LinkDone || pkt.Seq != 1 || pkt.Words != slaveWords {
			t.Fatalf("player %d done pkt: %+v want words %#x err=%v", i, pkt, slaveWords, err)
		}
	}

	// Unplugging one player unplugs all 4 workers.
	f.LinkStopPib(pibs[2])
	for i := 0; i < 4; i++ {
		raw := <-workers[i].out
		k, pib, _, err := wire.Unpack(raw)
		if err != nil || k != wire.LinkUnplug || pib != pibs[i] {
			t.Fatalf("player %d unplug: k=%c pib=%d err=%v", i, k, pib, err)
		}
	}
}
