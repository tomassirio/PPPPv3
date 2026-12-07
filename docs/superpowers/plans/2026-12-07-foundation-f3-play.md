# Foundation F3: Play — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A Pib with a run opens `/play` and plays their own Ruby, Sapphire or Emerald in the
browser (video, audio, keyboard, on-screen pad, gamepad). The game survives a console crash and a
brain restart.

**Architecture:** `emu` wraps a statically linked libmgba (cgo) and runs the console loop: one OS
process (`pppp3 console`) per Pib, talking `wire` frames over a socketpair on fd 3. `fleet` (in the
brain for now) starts and supervises those processes, fans video and audio out to the Pib's
WebSockets, forwards input, writes states (on stop, every 5 minutes, 36 kept) and restarts a
crashed console from its newest state. The frontend decodes delta-deflated frames onto a canvas.

**Tech Stack:** libmgba 0.10.5 (C, static, GBA core only), cgo, `github.com/coder/websocket`,
Go `compress/flate`; browser `DecompressionStream('deflate-raw')`, AudioWorklet, Gamepad API.

Spec: `docs/superpowers/specs/2026-12-07-foundation-design.md` (Console process, Streams,
Lifecycle, Files, Errors). Previous: F2 (cartridges and runs).

## Global Constraints

- Everything in F1/F2's Global Constraints still holds. URLs only in `app/routes.go` and
  `frontend/src/lib/api.ts`.
- `emu` imports only `wire`; `wire` imports nothing internal (arch_test enforces).
- One OS process per console. A console exits when its socket closes.
- Files: `/data/saves/<pib>/<run>.sav` (written by mGBA itself as the game saves),
  `/data/states/<pib>/<run>/<unix-ts>.state`, every state written to a temp file and renamed.
  A `.state` starts with the 40-byte hex sha1 of the patched ROM; a mismatch is refused and the
  next older state is tried (v2 `loadStateIfCurrent` lesson).
- Video: 240×160, RGB555 little-endian (2 bytes a pixel). A frame message is the XOR against the
  previous frame, raw-deflated; a key frame is XOR against black. Unchanged frames are not sent.
- Audio: s16le mono at 32768 Hz, one message per frame.
- Input: the browser sends button down/up; the brain keeps the held mask and sends the console the
  whole mask, so a lost message never leaves a key stuck down past the next press.
- Deliberate deviation, marked `ponytail:` in the code: consoles run as children of the brain pod.
  Worker pods, placement and the stream proxy come in F3b, when one Pi runs out of CPU.

## Spike gate (before Task 1)

libmgba has never been built in this repo. Task 1 builds it and boots Emerald for 600 frames; if the
GBA core API below differs from 0.10.5's headers, fix the plan's `emu` code before going further.

## File map

```
backend/third_party/mgba.sh            builds libmgba.a into backend/.mgba (gitignored), pinned tag + sha256
backend/internal/wire/wire.go          message types, Write, Read
backend/internal/emu/core.go           cgo: Core (Load, LoadSave, RunFrame, Pixels, Audio, SetKeys, State, LoadState)
backend/internal/emu/console.go        Run(conn): the paced frame loop, encoder, input
backend/internal/emu/encode.go         RGB555 conversion, XOR delta, flate
backend/internal/fleet/fleet.go        Fleet: per-Pib console, start/stop, crash restart, states, snapshots
backend/internal/fleet/http.go         Handlers.Play (the /ws/play socket)
backend/cmd/pppp3/main.go              + console subcommand
backend/internal/app/brain.go, routes.go
backend/Dockerfile                     native arm64 build stage with cgo + musl static
.github/workflows/ci.yml               libmgba cached in test; backend image built on ubuntu-24.04-arm
frontend/src/lib/api.ts                + playSocket()
frontend/src/lib/screen.ts             frame decoder (+ a vitest)
frontend/src/lib/audio.ts, audio-worklet.js
frontend/src/routes/play/+page.svelte
```

---

### Task 1: libmgba static build + `emu.Core`

**Files:** Create `backend/third_party/mgba.sh`, `backend/internal/emu/core.go`, `core_test.go`;
`.gitignore` + `backend/.mgba/`.

`mgba.sh` downloads `https://github.com/mgba-emu/mgba/archive/refs/tags/0.10.5.tar.gz`, checks
sha256 `91d6fbd32abcbdf030d58d3f562de25ebbc9d56040d513ff8e5c19bee9dacf14`, and builds with
`-DBUILD_STATIC=ON -DBUILD_SHARED=OFF -DM_CORE_GB=OFF`, every frontend (`BUILD_QT/SDL/GL/GLES*`,
`BUILD_LIBRETRO`, `BUILD_PERF/TEST/SUITE/UPDATER/EXAMPLE`) and optional dependency (`USE_*`:
FFMPEG, ZLIB, MINIZIP, PNG, LIBZIP, SQLITE3, ELF, LZMA, EDITLINE, EPOXY, DEBUGGERS, GDB_STUB,
DISCORD_RPC, LUA, JSON_C; `ENABLE_SCRIPTING`) off, installing into `backend/.mgba`. It is a no-op
when `backend/.mgba/lib/libmgba.a` exists.

`core.go`:

```go
package emu

/*
#cgo CFLAGS: -I${SRCDIR}/../../.mgba/include -DM_CORE_GBA
#cgo LDFLAGS: ${SRCDIR}/../../.mgba/lib/libmgba.a -lm -lpthread
#include <stdlib.h>
#include <mgba/core/core.h>
#include <mgba/core/blip_buf.h>
#include <mgba/core/log.h>
#include <mgba-util/vfs.h>

static void quiet(struct mLogger* l, int c, enum mLogLevel lv, const char* f, va_list a) {}
static struct mLogger silent = { .log = quiet };
static void pppp_silence(void) { mLogSetDefaultLogger(&silent); }
// cgo cannot call C function pointers: one trampoline per core method used.
static bool c_init(struct mCore* c) { return c->init(c); }
...
*/
import "C"

const (Width = 240; Height = 160; SampleRate = 32768)

type Core struct { c *C.struct_mCore; pixels []uint32 /* C-allocated */; rom unsafe.Pointer }

func New(rom []byte) (*Core, error)      // mCoreCreate(mPLATFORM_GBA), init, mCoreInitConfig(nil),
                                         // video buffer 240x160 stride 240, audio buffer 1024,
                                         // blip_set_rates(ch0, frequency, 32768), loadROM(VFileFromConstMemory(copy in C memory)), reset
func (c *Core) LoadSave(path string) error // VFileOpen(path, O_CREAT|O_RDWR): mGBA writes it as the game saves
func (c *Core) RunFrame()
func (c *Core) Pixels() []uint32          // XBGR8888, valid until the next RunFrame
func (c *Core) Audio(buf []int16) []int16 // blip_read_samples from channel 0 (left = mono)
func (c *Core) SetKeys(mask uint16)       // GBA bits: A B Select Start Right Left Up Down R L
func (c *Core) State() []byte              // stateSize + saveState
func (c *Core) LoadState(b []byte) error   // loadState; error on a wrong size
func (c *Core) Close()
```

- [ ] **Step 1:** `backend/third_party/mgba.sh` → `backend/.mgba/lib/libmgba.a` exists.
- [ ] **Step 2: Failing test** `core_test.go`: for each `*.gba` in `$PPPP_TEST_ROMS` (skip if
  unset), `New`, run 600 frames with Start pressed at frame 300, assert `Pixels()` is not one colour
  and `Audio` returned samples; `State()` then `LoadState(state)` succeeds; a truncated state fails.
- [ ] **Step 3:** implement `core.go`. **Step 4:** `PPPP_TEST_ROMS=~/Downloads go test ./internal/emu/` → PASS.
- [ ] **Step 5:** commit `feat(emu): libmgba core through cgo`.

### Task 2: `wire` and the frame encoder

**Files:** Create `backend/internal/wire/wire.go`, `wire_test.go`, `backend/internal/emu/encode.go`, `encode_test.go`.

```go
package wire
type Kind byte
const (
	Boot  Kind = 'B' // brain → console: ROM bytes; then a Path message for the .sav, then optional State
	Path  Kind = 'P'
	State Kind = 'S' // both ways: a state (brain → console: load it; console → brain: answer to SaveState)
	SaveState Kind = 's' // brain → console: send me a State
	Keys  Kind = 'K' // brain → console: 2-byte LE held mask
	KeyFrame Kind = 'k' // brain → console: next frame against black
	Video Kind = 'V' // console → brain: encoded frame (key frame flag in the first byte)
	Audio Kind = 'A' // console → brain: s16le samples
	Ready Kind = 'R' // console → brain: booted
)
func Write(w io.Writer, k Kind, payload []byte) error // 1 byte kind, 4 bytes LE length, payload
func Read(r io.Reader) (Kind, []byte, error)          // refuses lengths over 64 MB
```

`encode.go`: `type Encoder struct{ prev []byte; fw *flate.Writer; buf bytes.Buffer }`;
`Encode(px []uint32, key bool) ([]byte, bool)` converts to RGB555, XORs with `prev` (zeros when
`key`), returns `nil,false` when nothing changed and not `key`, else `[flag] + deflate(raw)` at
`flate.BestSpeed`. A `Decode` twin lives in the test only (the real decoder is the browser's).

- [ ] **Step 1: Failing tests:** wire round trip, oversized length refused; encoder: key frame →
  test decoder gives the frame; unchanged frame → nil; one changed pixel → output under 100 bytes.
- [ ] **Steps 2–4:** FAIL → implement → PASS. **Step 5:** commit `feat(wire,emu): messages and frame encoder`.

### Task 3: the console process

**Files:** Create `backend/internal/emu/console.go`, `console_test.go`; Modify `backend/cmd/pppp3/main.go`.

`func Run(conn io.ReadWriteCloser) error`: read `Boot`, `Path`, optional `State`; `New`, `LoadSave`,
`LoadState`; send `Ready`; then a reader goroutine (Keys, KeyFrame, SaveState → answers `State`,
EOF → return) and the frame loop paced by a `time.Ticker` at 59.7275 Hz (`time.Second*4389/262144`
≈ 16.743 ms): `SetKeys`, `RunFrame`, `Encode`, send `Video` (when not nil) and `Audio`. One mutex
around the core; writes to conn serialized. `pppp3 console` calls `emu.Run(os.NewFile(3, "wire"))`.

- [ ] **Step 1: Failing test** (skips without `PPPP_TEST_ROMS`): `net.Pipe`, boot Emerald, receive
  `Ready` and 120 Video/Audio messages, ask for a state, get one, close → `Run` returns nil.
- [ ] **Steps 2–4.** **Step 5:** commit `feat(emu): console process`.

### Task 4: `fleet` — supervisor, states, crash restart

**Files:** Create `backend/internal/fleet/fleet.go`, `fleet_test.go`.

```go
type Fleet struct { dataDir, self string; mu sync.Mutex; consoles map[int64]*console /* by Pib */ }
type Cart struct { RunID, PibID int64; ROM []byte; SHA1 string } // from runs + carts.Load, in app
func New(dataDir, self string) *Fleet                   // self = os.Executable()
func (f *Fleet) Watch(ctx, cart Cart) (*Viewer, error) // starts the console if needed; Viewer has C <-chan Msg, Press(btn, down), Close
func (f *Fleet) Stop(ctx) error                          // every console: SaveState → file, close socket
```

`console`: `syscall.Socketpair(AF_UNIX, SOCK_STREAM)`, `exec.Command(self, "console")` with
`ExtraFiles` = child end, boot with the newest valid state (sha1 header check, falling back to
older ones), then a read loop fanning `Video`/`Audio` to viewers (drop a viewer whose channel is
full: slow clients never stall the console). A new viewer triggers `KeyFrame`. Process exit not
asked for → `pppp_console_crashes_total`-to-be log line, every viewer gets `{"status":"restarting"}`,
start again after 1 s (5 crashes in a minute → stop and log). Every 5 minutes: `SaveState`, write
`states/<pib>/<run>/<ts>.state` (temp + rename), delete beyond the newest 36. Held mask per console
from `Press`. Last viewer leaving keeps it running (lifecycle is F5).

- [ ] **Step 1: Failing test** (skips without ROMs; builds `pppp3` into `t.TempDir()` with
  `go build` and uses it as `self`): watch → video arrives; `kill -9` the child → `restarting`, then
  video again; `Stop` writes a state whose first 40 bytes are the sha1; a state with another sha1 is
  skipped on the next boot.
- [ ] **Steps 2–4.** **Step 5:** commit `feat(fleet): console supervisor with states and crash restart`.

### Task 5: `/ws/play` and wiring

**Files:** Create `backend/internal/fleet/http.go`, `http_test.go`; Modify `routes.go`, `brain.go`,
`go.mod` (+ `github.com/coder/websocket`), `arch_test.go` (+ `{"internal/fleet", platform, wire}`).

`Handlers{F *Fleet; CartOf func(ctx) (Cart, error)}`; `Play` accepts the socket (`websocket.Accept`,
same-origin only), `Watch`, then writes `Video`/`Audio` as binary messages (`[kind byte] + payload`)
and status as text JSON; reads text `{"b":"a","d":true}` (buttons `a b select start right left up
down r l`). No run → 404 before the upgrade. `app`: `CartOf` = `runs.Current` + `carts.Load`;
route `signedIn("GET /ws/play", h.play.Play)`; on shutdown `fleet.Stop` before exit.

- [ ] **Step 1: Failing test:** with a fake `self` (a test binary helper that speaks wire and sends
  one Video then echoes Keys), `Play` over `httptest.Server` → first binary message starts with `V`;
  a press arrives at the fake console as a Keys mask.
- [ ] **Steps 2–4.** **Step 5:** commit `feat: /ws/play`.

### Task 6: build and deploy with cgo

**Files:** Modify `backend/Dockerfile`, `.github/workflows/ci.yml`, `chart/templates/brain.yaml`, `chart/values.yaml`.

- Dockerfile: `FROM golang:1.26-alpine` (native, no `--platform`), `apk add build-base cmake`,
  `third_party/mgba.sh`, `CGO_ENABLED=1 go build -ldflags "-linkmode external -extldflags -static ..."`;
  final stage stays `distroless/static-debian12:nonroot`.
- CI: test job caches `backend/.mgba` (key: hash of `mgba.sh`) and runs `mgba.sh` on a miss; the
  backend image builds on `runs-on: ubuntu-24.04-arm` (frontend stays on ubuntu-latest).
- Chart: brain resources become `requests: {cpu: 500m, memory: 256Mi}`, `limits: {cpu: "3",
  memory: 1Gi}` (≈ 8 consoles), `terminationGracePeriodSeconds: 30` for the final states.
- [ ] `helm lint chart`; `docker build backend` on the Mac (arm64 natively) → image runs `pppp3 version`.
- [ ] commit `build: libmgba in the backend image`.

### Task 7: the play page

**Files:** Modify `frontend/src/lib/api.ts` (+ `playSocket()` → `new WebSocket(<ws|wss>://host/ws/play)`);
Create `frontend/src/lib/screen.ts` (+ `screen.test.ts`, vitest), `audio.ts`, `static/audio-worklet.js`,
`frontend/src/routes/play/+page.svelte`; home links "Play" when there is a run.

- `screen.ts`: `class Screen { constructor(canvas); async frame(data: Uint8Array) }`: inflate with
  `DecompressionStream('deflate-raw')`, XOR into the kept RGB555 buffer (reset on the key flag),
  expand to RGBA in one `ImageData`, `putImageData`. Canvas CSS `image-rendering: pixelated`, scaled
  to fit `min(100vw, (100dvh - pad) * 1.5)`.
- `audio.ts`: an AudioContext at 32768 Hz (resumed on the first press), worklet with a ring
  buffer (~120 ms jitter, drops oldest on overflow).
- Input: keyboard (arrows, Z=A, X=B, Enter=Start, Backspace=Select, A=L, S=R), on-screen pad on
  touch screens (pointer events, 44px+ targets, multi-touch), Gamepad API polled each animation frame
  (standard mapping). Each change sends `{"b","d"}`.
- `{"status":"restarting"}` shows "Restarting…" over the canvas; socket close → "Reconnect" button.
- [ ] `npm run check && npm test && npm run build`; local run: play Emerald, save in game, kill the
  console process (`pkill -f "pppp3 console"`): "Restarting…", then back where the last state was.
- [ ] commit `feat(frontend): play page`; push; PR.

## Manual steps for the owner

1. Nothing new on the NAS: `saves/` and `states/` are created under `/data`.
2. Watch turing-05's CPU after deploy: the brain now carries every console (F3b moves them to workers).
