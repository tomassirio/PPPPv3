package emu

/*
#cgo CFLAGS: -I${SRCDIR}/../../.mgba/include
#include <stdlib.h>
#include <string.h>
#include <mgba/core/core.h>
#include <mgba/core/timing.h>
#include <mgba/gba/interface.h>
#include <mgba/internal/gba/gba.h>
#include <mgba/internal/gba/io.h>
#include <mgba/internal/gba/sio.h>

struct pppp_cable {
	struct GBASIODriver d;
	struct GBA* gba;
	struct mTimingEvent sliceEv;
	int slot;
	int players;
	bool stalled;
	bool sliceHit;
	uint16_t pendingSend;
};

static void pppp_slice_cb(struct mTiming* timing, void* context, uint32_t cyclesLate) {
	(void)timing;
	(void)cyclesLate;
	struct pppp_cable* c = (struct pppp_cable*)context;
	c->sliceHit = true;
	c->gba->earlyExit = true;
}

static bool pppp_cable_init(struct GBASIODriver* d) {
	(void)d;
	return true;
}

static bool pppp_cable_load(struct GBASIODriver* d) {
	struct pppp_cable* c = (struct pppp_cable*)d;
	struct GBA* gba = c->gba;
	uint16_t v = gba->sio.siocnt;
	v = GBASIOMultiplayerSetId(v, c->slot);
	v = GBASIOMultiplayerSetReady(v, 1);
	v = GBASIOMultiplayerSetSlave(v, c->slot != 0 ? 1 : 0);
	v = GBASIOMultiplayerClearError(v);
	gba->sio.siocnt = v;
	gba->memory.io[REG_SIOCNT >> 1] = v;
	return true;
}

static bool pppp_cable_unload(struct GBASIODriver* d) {
	struct pppp_cable* c = (struct pppp_cable*)d;
	c->stalled = false;
	return true;
}

static uint16_t pppp_cable_write_reg(struct GBASIODriver* d, uint32_t address, uint16_t value) {
	struct pppp_cable* c = (struct pppp_cable*)d;
	struct GBA* gba = c->gba;
	if (address == REG_SIOCNT && gba->sio.mode == SIO_MULTI) {
		value = GBASIOMultiplayerSetId(value, c->slot);
		value = GBASIOMultiplayerSetReady(value, 1);
		value = GBASIOMultiplayerSetSlave(value, c->slot != 0 ? 1 : 0);
		value = GBASIOMultiplayerClearError(value);
		if (c->slot == 0) {
			if (GBASIOMultiplayerIsBusy(value) && !c->stalled) {
				c->pendingSend = gba->memory.io[REG_SIOMLT_SEND >> 1];
				c->stalled = true;
				gba->earlyExit = true;
			}
		} else {
			value = GBASIOMultiplayerClearBusy(value);
		}
	}
	return value;
}

static struct pppp_cable* pppp_cable_attach(struct mCore* core, int slot, int players) {
	struct pppp_cable* c = (struct pppp_cable*)calloc(1, sizeof(struct pppp_cable));
	if (!c) return NULL;
	struct GBA* gba = (struct GBA*)core->board;
	c->gba = gba;
	c->slot = slot;
	c->players = players;
	c->d.init = pppp_cable_init;
	c->d.load = pppp_cable_load;
	c->d.unload = pppp_cable_unload;
	c->d.writeRegister = pppp_cable_write_reg;
	c->sliceEv.name = "PPPP Cable Slice";
	c->sliceEv.callback = pppp_slice_cb;
	c->sliceEv.context = c;
	c->sliceEv.priority = 0x80;
	GBASIOSetDriver(&gba->sio, &c->d, SIO_MULTI);
	if (gba->sio.mode == SIO_MULTI) {
		pppp_cable_load(&c->d);
	}
	return c;
}

static void pppp_cable_detach(struct pppp_cable* c) {
	if (!c) return;
	mTimingDeschedule(&c->gba->timing, &c->sliceEv);
	GBASIOSetDriver(&c->gba->sio, NULL, SIO_MULTI);
	free(c);
}

// pppp_cable_step runs up to sliceCycles of the GBA CPU.
// Returns: 0 = slice ended mid-frame, 1 = master stalled on SIO transfer, 2 = frame finished.
static int pppp_cable_step(struct mCore* core, struct pppp_cable* c, int32_t sliceCycles) {
	if (c->stalled) return 1;
	struct GBA* gba = c->gba;
	uint32_t f0 = core->frameCounter(core);
	c->sliceHit = false;
	mTimingDeschedule(&gba->timing, &c->sliceEv);
	mTimingSchedule(&gba->timing, &c->sliceEv, sliceCycles);
	while (!c->sliceHit && !c->stalled && core->frameCounter(core) == f0) {
		gba->earlyExit = false;
		core->runLoop(core);
	}
	mTimingDeschedule(&gba->timing, &c->sliceEv);
	if (c->stalled) return 1;
	if (core->frameCounter(core) != f0) return 2;
	return 0;
}

static uint16_t pppp_cable_pending_send(struct pppp_cable* c) {
	return c->pendingSend;
}

static uint16_t pppp_cable_slave_send(struct pppp_cable* c) {
	if (c->gba->sio.mode != SIO_MULTI) return 0xFFFF;
	return c->gba->memory.io[REG_SIOMLT_SEND >> 1];
}

static void pppp_cable_complete(struct pppp_cable* c, uint16_t w0, uint16_t w1, uint16_t w2, uint16_t w3) {
	struct GBA* gba = c->gba;
	c->stalled = false;
	if (gba->sio.mode != SIO_MULTI) return;
	uint16_t words[4] = { w0, w1, w2, w3 };
	for (int i = c->players; i < 4; i++) words[i] = 0xFFFF;
	gba->memory.io[REG_SIOMULTI0 >> 1] = words[0];
	gba->memory.io[REG_SIOMULTI1 >> 1] = words[1];
	gba->memory.io[REG_SIOMULTI2 >> 1] = words[2];
	gba->memory.io[REG_SIOMULTI3 >> 1] = words[3];
	uint16_t cnt = gba->memory.io[REG_SIOCNT >> 1];
	cnt = GBASIOMultiplayerClearBusy(cnt);
	cnt = GBASIOMultiplayerSetId(cnt, c->slot);
	cnt = GBASIOMultiplayerSetReady(cnt, 1);
	cnt = GBASIOMultiplayerSetSlave(cnt, c->slot != 0 ? 1 : 0);
	gba->sio.siocnt = cnt;
	gba->memory.io[REG_SIOCNT >> 1] = cnt;
	if (GBASIOMultiplayerIsIrq(cnt)) {
		GBARaiseIRQ(gba, GBA_IRQ_SIO, 0);
	}
}
*/
import "C"

import "fmt"

// CableStep is the outcome of one Cable.Step call.
type CableStep int

const (
	CableSlice   CableStep = 0 // ran one cycle slice, still mid-frame
	CableStalled CableStep = 1 // master initiated a multiplayer SIO transfer; call Complete when hub answers
	CableFrame   CableStep = 2 // a video frame completed
)

// DefaultSliceCycles is the default slice length while linked (~4,096 cycles = ~0.24 ms of GBA time,
// well below Pokémon Gen 3's 12,608-cycle Timer 3 SIO period so slaves always run SerialIntr between transfers).
const DefaultSliceCycles = 4096

// Cable is a custom GBA Multiplayer SIO driver attached to a Core for cross-pod 2–4 player linking.
// Slot 0 is Master (initiates transfers); slots 1..players-1 are Slaves.
type Cable struct {
	core    *Core
	c       *C.struct_pppp_cable
	slot    int
	players int
}

// AttachCable plugs a network link cable into k at slot (0..players-1) for a players-way (2..4) session.
// Detach the previous cable before attaching another.
func (k *Core) AttachCable(slot, players int) (*Cable, error) {
	if players < 2 || players > 4 {
		return nil, fmt.Errorf("emu: cable players %d out of range [2,4]", players)
	}
	if slot < 0 || slot >= players {
		return nil, fmt.Errorf("emu: cable slot %d out of range [0,%d)", slot, players)
	}
	c := C.pppp_cable_attach(k.c, C.int(slot), C.int(players))
	if c == nil {
		return nil, fmt.Errorf("emu: failed to attach cable")
	}
	return &Cable{core: k, c: c, slot: slot, players: players}, nil
}

// Slot returns this console's GBA multiplayer ID (0 = master, 1..3 = slave).
func (cb *Cable) Slot() int { return cb.slot }

// Players returns the number of linked consoles (2..4).
func (cb *Cable) Players() int { return cb.players }

// Step advances the core by at most sliceCycles cycles (or until VBlank or a master SIO transfer).
func (cb *Cable) Step(sliceCycles int32) CableStep {
	if sliceCycles <= 0 {
		sliceCycles = DefaultSliceCycles
	}
	return CableStep(C.pppp_cable_step(cb.core.c, cb.c, C.int32_t(sliceCycles)))
}

// PendingSend returns the 16-bit word Master wrote to REG_SIOMLT_SEND when it triggered a transfer.
func (cb *Cable) PendingSend() uint16 {
	return uint16(C.pppp_cable_pending_send(cb.c))
}

// SlaveSend snapshots a slave's current REG_SIOMLT_SEND (or 0xFFFF if not in SIO_MULTI mode).
func (cb *Cable) SlaveSend() uint16 {
	return uint16(C.pppp_cable_slave_send(cb.c))
}

// Complete delivers the 4-word transfer result to SIOMULTI0..3, clears Busy, and raises IRQ_SIO if enabled.
func (cb *Cable) Complete(words [4]uint16) {
	C.pppp_cable_complete(cb.c, C.uint16_t(words[0]), C.uint16_t(words[1]), C.uint16_t(words[2]), C.uint16_t(words[3]))
}

// Detach unplugs the cable and restores the core's unconnected SIO state.
func (cb *Cable) Detach() {
	if cb.c != nil {
		C.pppp_cable_detach(cb.c)
		cb.c = nil
	}
}
