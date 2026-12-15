package emu

/*
#cgo CFLAGS: -I${SRCDIR}/../../.mgba/include
#cgo LDFLAGS: ${SRCDIR}/../../.mgba/lib/libmgba.a -lm -lpthread
#include <fcntl.h>
#include <stdlib.h>
#include <mgba/core/core.h>
#include <mgba/core/blip_buf.h>
#include <mgba/core/log.h>
#include <mgba-util/vfs.h>

static void quiet(struct mLogger* l, int category, enum mLogLevel level, const char* format, va_list args) {}
static struct mLogger silent = { .log = quiet };

// cgo cannot call C function pointers: these call the core's methods.
static struct mCore* pppp_new(void* rom, size_t size, const char* save, color_t* px) {
	mLogSetDefaultLogger(&silent);
	struct mCore* c = mCoreCreate(mPLATFORM_GBA);
	if (!c || !c->init(c)) return NULL;
	mCoreInitConfig(c, NULL);
	c->setVideoBuffer(c, px, 240);
	c->setAudioBufferSize(c, 2048);
	blip_set_rates(c->getAudioChannel(c, 0), c->frequency(c), 32768);
	blip_set_rates(c->getAudioChannel(c, 1), c->frequency(c), 32768);
	if (!c->loadROM(c, VFileFromConstMemory(rom, size))) { c->deinit(c); return NULL; }
	if (save) {
		struct VFile* vf = VFileOpen(save, O_CREAT | O_RDWR);
		if (!vf || !c->loadSave(c, vf)) { c->deinit(c); return NULL; }
	}
	c->reset(c);
	return c;
}
static void pppp_frame(struct mCore* c) { c->runFrame(c); }
static void pppp_reset(struct mCore* c) { c->reset(c); }
static void pppp_keys(struct mCore* c, uint32_t k) { c->setKeys(c, k); }
static int pppp_audio(struct mCore* c, short* out, int max) {
	// Left channel as mono; the right one is read off and dropped so it never fills up.
	int n = blip_read_samples(c->getAudioChannel(c, 0), out, max, 0);
	static short drop[2048];
	blip_read_samples(c->getAudioChannel(c, 1), drop, max < 2048 ? max : 2048, 0);
	return n;
}
static size_t pppp_state_size(struct mCore* c) { return c->stateSize(c); }
static bool pppp_save_state(struct mCore* c, void* s) { return c->saveState(c, s); }
static bool pppp_load_state(struct mCore* c, const void* s) { return c->loadState(c, s); }
static void pppp_free(struct mCore* c) { c->deinit(c); }
static void pppp_peek(struct mCore* c, uint32_t addr, uint32_t n, uint8_t* out) {
	for (uint32_t i = 0; i < n; i++) out[i] = c->busRead8(c, addr + i);
}
static void pppp_poke(struct mCore* c, uint32_t addr, uint32_t n, const uint8_t* in) {
	uint32_t i = 0;
	for (; i < n; i++) {
		if (!((addr + i) & 1) && i + 1 < n) { // halfwords where it can: VRAM takes no byte writes
			c->busWrite16(c, addr + i, in[i] | (in[i + 1] << 8));
			i++;
		} else {
			c->busWrite8(c, addr + i, in[i]);
		}
	}
}
*/
import "C"

import (
	"errors"
	"fmt"
	"unsafe"
)

// GBA key bits, as SetKeys takes them.
const (
	KeyA = 1 << iota
	KeyB
	KeySelect
	KeyStart
	KeyRight
	KeyLeft
	KeyUp
	KeyDown
	KeyR
	KeyL
)

// SampleRate is the audio rate Audio gives, mono.
const SampleRate = 32768

// Core is one GBA. Not safe for concurrent use.
type Core struct {
	c      *C.struct_mCore
	rom    unsafe.Pointer // C copy of the ROM: mGBA reads it for as long as the core lives
	romLen int
	px     *C.color_t // C video buffer, Width*Height
	pixels []uint32
}

// New boots rom. With a save path, mGBA reads the battery save from it (creating it if missing)
// and writes it back as the game saves.
func New(rom []byte, save string) (*Core, error) {
	if len(rom) == 0 {
		return nil, errors.New("emu: empty ROM")
	}
	k := &Core{rom: C.CBytes(rom), romLen: len(rom)}
	var cs *C.char
	if save != "" {
		cs = C.CString(save)
		defer C.free(unsafe.Pointer(cs))
	}
	k.px = (*C.color_t)(C.calloc(Width*Height, C.size_t(unsafe.Sizeof(C.color_t(0)))))
	k.pixels = unsafe.Slice((*uint32)(unsafe.Pointer(k.px)), Width*Height)
	if k.c = C.pppp_new(k.rom, C.size_t(len(rom)), cs, k.px); k.c == nil {
		C.free(k.rom)
		C.free(unsafe.Pointer(k.px))
		return nil, fmt.Errorf("emu: mGBA refused the ROM or the save %q", save)
	}
	return k, nil
}

func (k *Core) RunFrame() { C.pppp_frame(k.c) }

// Reset power-cycles the GBA (back to title screen) while keeping the loaded .sav battery intact.
func (k *Core) Reset() { C.pppp_reset(k.c) }

// Pixels is the last frame, XBGR8888 (red in the low byte); valid until the next RunFrame.
func (k *Core) Pixels() []uint32 { return k.pixels }

func (k *Core) SetKeys(mask uint16) { C.pppp_keys(k.c, C.uint32_t(mask)) }

// Audio appends the samples made since the last call to buf[:0].
func (k *Core) Audio(buf []int16) []int16 {
	buf = buf[:cap(buf)]
	n := C.pppp_audio(k.c, (*C.short)(unsafe.Pointer(&buf[0])), C.int(len(buf)))
	return buf[:n]
}

// State is a savestate of this core.
func (k *Core) State() []byte {
	b := make([]byte, C.pppp_state_size(k.c))
	if !C.pppp_save_state(k.c, unsafe.Pointer(&b[0])) {
		return nil
	}
	return b
}

func (k *Core) LoadState(b []byte) error {
	if len(b) != int(C.pppp_state_size(k.c)) {
		return fmt.Errorf("emu: state of %d bytes, want %d", len(b), C.pppp_state_size(k.c))
	}
	if !C.pppp_load_state(k.c, unsafe.Pointer(&b[0])) {
		return errors.New("emu: mGBA refused the state")
	}
	return nil
}

// Peek copies n bytes of the GBA's memory map from addr, as the CPU sees it. Meant for RAM and ROM.
func (k *Core) Peek(addr, n uint32) []byte {
	b := make([]byte, n)
	if n > 0 {
		C.pppp_peek(k.c, C.uint32_t(addr), C.uint32_t(n), (*C.uint8_t)(unsafe.Pointer(&b[0])))
	}
	return b
}

// Poke writes b into the GBA's work RAM (EWRAM 0x02000000..+256 KiB, IWRAM 0x03000000..+32 KiB),
// BG VRAM (0x06000000..+64 KiB: the map name sign's pixels) or live ROM buffer
// (0x08000000..+romLen). Anything else is ignored so a wrong address can never reach the IO
// registers or the save chip. Even addresses go as halfwords: VRAM ignores byte writes' layout.
func (k *Core) Poke(addr uint32, b []byte) {
	if len(b) == 0 {
		return
	}
	end := uint64(addr) + uint64(len(b))
	inRange := func(base, size uint64) bool { return uint64(addr) >= base && end <= base+size }
	if inRange(0x02000000, 0x40000) || inRange(0x03000000, 0x8000) || inRange(0x06000000, 0x10000) {
		C.pppp_poke(k.c, C.uint32_t(addr), C.uint32_t(len(b)), (*C.uint8_t)(unsafe.Pointer(&b[0])))
	} else if inRange(0x08000000, uint64(k.romLen)) {
		copy(unsafe.Slice((*byte)(k.rom), k.romLen)[addr-0x08000000:], b)
	}
}

func (k *Core) Close() {
	C.pppp_free(k.c)
	C.free(unsafe.Pointer(k.px))
	C.free(k.rom)
}
