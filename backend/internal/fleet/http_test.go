package fleet

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
	"github.com/tomassirio/PPPPv3/backend/internal/worker"
)

// setup serves /play and /worker for a fleet; workers are fakes driven by the test, no console runs.
func setup(t *testing.T) (*Fleet, string, Cart) {
	f := New()
	cart := Cart{RunID: 7, PibID: 3, Game: gen3.Emerald, ROM: []byte("rom"), SHA1: "sha"}
	h := Handlers{F: f, Secret: "s3cret", CartOf: func(context.Context) (Cart, error) { return cart, nil },
		MayWatch: func(_ context.Context, pib int64) (bool, bool, error) { return pib == 3 || pib == 5, pib == 5, nil }}
	mux := http.NewServeMux()
	mux.HandleFunc("/play", h.Play)
	mux.HandleFunc("GET /watch/{pib}", h.Watch)
	mux.HandleFunc("/worker", h.Worker)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return f, "ws" + strings.TrimPrefix(srv.URL, "http"), cart
}

func ctx(t *testing.T) context.Context {
	c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return c
}

// linkWorker connects a fake worker and waits until the fleet has n.
func linkWorker(t *testing.T, f *Fleet, url string, n int) *websocket.Conn {
	ws, _, err := websocket.Dial(ctx(t), url+"/worker", &websocket.DialOptions{HTTPHeader: http.Header{"Authorization": {"Bearer s3cret"}}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ws.CloseNow() })
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		f.mu.Lock()
		got := len(f.links)
		f.mu.Unlock()
		if got == n {
			return ws
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d links, want %d", got, n)
		}
	}
}

func expect(t *testing.T, ws *websocket.Conn, k wire.Kind) (int64, []byte) {
	t.Helper()
	_, b, err := ws.Read(ctx(t))
	if err != nil {
		t.Fatal(err)
	}
	got, pib, p, err := wire.Unpack(b)
	if err != nil || got != k {
		t.Fatalf("got %c (%v), want %c", got, err, k)
	}
	return pib, p
}

func send(t *testing.T, ws *websocket.Conn, k wire.Kind, pib int64, p []byte) {
	if err := ws.Write(ctx(t), websocket.MessageBinary, wire.Pack(k, pib, p)); err != nil {
		t.Fatal(err)
	}
}

func TestWorkerSecret(t *testing.T) {
	_, url, _ := setup(t)
	_, resp, err := websocket.Dial(ctx(t), url+"/worker", &websocket.DialOptions{HTTPHeader: http.Header{"Authorization": {"Bearer nope"}}})
	if err == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong secret: %v", err)
	}
}

// TestPlayUTCOffset: a real offset reaches the worker with the cart, anything else is not known.
func TestPlayUTCOffset(t *testing.T) {
	for q, want := range map[string]string{"?utc=-180": "-180", "?utc=0": "0", "?utc=840": "840", "": "nil", "?utc=x": "nil", "?utc=841": "nil", "?utc=-721": "nil"} {
		f, url, _ := setup(t)
		w := linkWorker(t, f, url, 1)
		w.SetReadLimit(1 << 20)
		p, _, err := websocket.Dial(ctx(t), url+"/play"+q, nil)
		if err != nil {
			t.Fatal(err)
		}
		_, payload := expect(t, w, wire.Watch)
		var c Cart
		if err := json.Unmarshal(payload, &c); err != nil {
			t.Fatal(err)
		}
		got := "nil"
		if c.UTCOffset != nil {
			got = strconv.Itoa(*c.UTCOffset)
		}
		if got != want {
			t.Errorf("%q: offset %s, want %s", q, got, want)
		}
		p.CloseNow()
	}
}

func TestPlay(t *testing.T) {
	f, url, cart := setup(t)
	progress := make(chan bool, 1)
	f.OnProgress = func(run int64, _ gen3.Snapshot, _ []gen3.Event, active bool) {
		if run == 7 {
			progress <- active
		}
	}
	w := linkWorker(t, f, url, 1)
	w.SetReadLimit(1 << 20)

	p, _, err := websocket.Dial(ctx(t), url+"/play", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer p.CloseNow()
	pib, payload := expect(t, w, wire.Watch)
	var got Cart
	if err := json.Unmarshal(payload, &got); err != nil || pib != cart.PibID || string(got.ROM) != "rom" || got.Game != gen3.Emerald {
		t.Fatalf("watch %d %+v %v", pib, got, err)
	}

	send(t, w, wire.Video, cart.PibID, []byte("frame"))
	if _, b, err := p.Read(ctx(t)); err != nil || string(b) != "Vframe" {
		t.Fatalf("player got %q %v", b, err)
	}
	send(t, w, wire.Restarting, cart.PibID, nil)
	if _, b, err := p.Read(ctx(t)); err != nil || string(b) != `{"status":"restarting"}` {
		t.Fatalf("player got %q %v", b, err)
	}
	f.Notify(cart.PibID, "+2.3 Route 110")
	if _, b, err := p.Read(ctx(t)); err != nil || string(b) != `{"toast":"+2.3 Route 110"}` {
		t.Fatalf("player got %q %v", b, err)
	}
	f.Notify(99, "nobody") // no console: nothing, no panic
	if err := p.Write(ctx(t), websocket.MessageText, []byte(`{"b":"start","d":true}`)); err != nil {
		t.Fatal(err)
	}
	if _, b := expect(t, w, wire.Press); string(b) != "\x01start" {
		t.Fatalf("press %q", b)
	}

	v, err := f.Watch(cart) // a second viewer: a key frame, no second boot
	if err != nil {
		t.Fatal(err)
	}
	expect(t, w, wire.KeyFrame)
	v.Close()
	p.Close(websocket.StatusNormalClosure, "")
	expect(t, w, wire.Unwatch) // the last one left

	pr, _ := json.Marshal(map[string]any{"Run": 7, "Active": true})
	send(t, w, wire.Progress, 0, pr)
	select {
	case active := <-progress:
		if !active {
			t.Fatal("active lost on the way")
		}
	case <-ctx(t).Done():
		t.Fatal("no progress")
	}
	v, _ = f.Watch(cart)
	if m := <-v.C; m.Kind != wire.Toast {
		t.Fatalf("got %c, want the look of the zone the last progress was in", m.Kind)
	}
	expect(t, w, wire.Watch)

	send(t, w, wire.Dropped, cart.PibID, nil)
	if _, ok := <-v.C; ok {
		t.Fatal("viewer kept after Dropped")
	}
	expect(t, w, wire.Unwatch) // a no-op for the worker, kept simple
	v, _ = f.Watch(cart)
	expect(t, w, wire.Watch) // the next viewer boots or rejoins it
	if m := <-v.C; m.Kind != wire.Toast {
		t.Fatalf("got %c, want the look of the zone the last progress was in", m.Kind)
	}
	w.CloseNow() // worker lost
	if _, ok := <-v.C; ok {
		t.Fatal("viewer kept after its worker went")
	}
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if _, err := f.Watch(cart); errors.Is(err, ErrNoWorker) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("placed with no worker")
		}
	}
}

func TestPlacement(t *testing.T) {
	f, url, cart := setup(t)
	a := linkWorker(t, f, url, 1)
	b := linkWorker(t, f, url, 2)
	for pib := range int64(4) {
		cart.PibID = pib
		if _, err := f.Watch(cart); err != nil {
			t.Fatal(err)
		}
	}
	got := map[int64]bool{}
	for range 2 {
		for _, w := range []*websocket.Conn{a, b} {
			pib, _ := expect(t, w, wire.Watch)
			got[pib] = true
		}
	}
	if len(got) != 4 {
		t.Fatalf("placed %v: want 2 a worker", got)
	}
}

func TestPlayWithoutWorker(t *testing.T) {
	_, url, _ := setup(t)
	p, _, err := websocket.Dial(ctx(t), url+"/play", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer p.CloseNow()
	if _, _, err := p.Read(ctx(t)); websocket.CloseStatus(err) != websocket.StatusTryAgainLater {
		t.Fatalf("err = %v", err)
	}
}

func TestPlayWithoutRun(t *testing.T) {
	h := Handlers{F: New(), CartOf: func(context.Context) (Cart, error) { return Cart{}, ErrNoCart }}
	w := httptest.NewRecorder()
	h.Play(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 404 {
		t.Fatalf("code = %d", w.Code)
	}
}

// The whole chain: brain → worker → console process and back. Skips without a ROM.
func TestEndToEnd(t *testing.T) {
	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	if os.Getenv("PPPP_TEST_ROMS") == "" || len(paths) == 0 {
		t.Skip("PPPP_TEST_ROMS has no .gba files")
	}
	rom, err := os.ReadFile(paths[0])
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "pppp3")
	if out, err := exec.Command("go", "build", "-o", bin, "../../cmd/pppp3").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	f, url, _ := setup(t)
	data := t.TempDir()
	w := worker.New(data, bin)
	wctx, stop := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { w.Link(wctx, url+"/worker", "s3cret"); close(done) }()
	defer func() { stop(); <-done }()

	cart := Cart{RunID: 7, PibID: 3, ROM: rom, SHA1: "sha"}
	var v *Viewer
	for deadline := time.Now().Add(10 * time.Second); v == nil; time.Sleep(50 * time.Millisecond) {
		if v, err = f.Watch(cart); err != nil && time.Now().After(deadline) {
			t.Fatal(err)
		}
	}
	for kinds := map[wire.Kind]bool{}; !kinds[wire.Video] || !kinds[wire.Audio]; {
		select {
		case m, ok := <-v.C:
			if !ok {
				t.Fatal("viewer dropped")
			}
			kinds[m.Kind] = true
		case <-time.After(20 * time.Second):
			t.Fatal("no video and audio")
		}
	}

	// Admin over the link: list, then restore, which parks the console and tells the player why.
	if l := f.List(); len(l) != 1 || l[0].PibID != 3 || l[0].Viewers != 1 || l[0].State != "running" {
		t.Fatalf("list = %+v", l)
	}
	if err := f.Restore(3, 7, 1000); !errors.Is(err, ErrNoSnapshot) {
		t.Fatalf("restore of nothing: %v", err)
	}
	dir := filepath.Join(data, "states", "3", "7")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "1000.state"), []byte("sha-old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := f.Restore(3, 7, 1000); err != nil {
		t.Fatal(err)
	}
	for range v.C {
	}
	if v.reason != "Restored to an earlier save by an admin" {
		t.Fatalf("reason = %q", v.reason)
	}
	snaps, err := f.Snapshots(3, 7)
	if err != nil || len(snaps) != 3 { // the old one, the state it was in, the copy
		t.Fatalf("snapshots = %+v %v", snaps, err)
	}
	if l := f.List(); len(l) != 0 {
		t.Fatalf("still listed after restore: %+v", l)
	}
}

func TestAdmin(t *testing.T) {
	f, url, cart := setup(t)
	if err := f.Restart(3); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("restart of nothing: %v", err)
	}
	if _, err := f.Snapshots(3, 7); !errors.Is(err, ErrNoWorker) {
		t.Fatalf("snapshots without a worker: %v", err)
	}
	w := linkWorker(t, f, url, 1)
	answer := func(want string, ans string) {
		_, p := expect(t, w, wire.Admin)
		if !strings.Contains(string(p), `"Op":"`+want+`"`) {
			t.Fatalf("admin %s, want %s", p, want)
		}
		send(t, w, wire.Answer, 0, []byte(ans))
	}
	got := make(chan error, 1)
	go func() { _, err := f.Snapshots(3, 7); got <- err }()
	answer("snapshots", `{"Err":"no such snapshot"}`)
	if err := <-got; !errors.Is(err, ErrNoSnapshot) {
		t.Fatalf("err = %v", err)
	}

	v, _ := f.Watch(cart) // placed on w by the Snapshots above
	expect(t, w, wire.Watch)
	lists := make(chan []ConsoleInfo, 1)
	go func() { lists <- f.List() }()
	answer("list", `{"Data":[{"pibId":3,"state":"paused","viewers":0}]}`)
	if l := <-lists; len(l) != 1 || l[0].Viewers != 1 || l[0].State != "paused" {
		t.Fatalf("list = %+v", l)
	}
	send(t, w, wire.Dropped, 3, []byte("Restored to an earlier save by an admin"))
	for range v.C {
	}
	if v.reason != "Restored to an earlier save by an admin" {
		t.Fatalf("reason = %q", v.reason)
	}
}

func TestAdminErrors(t *testing.T) {
	h := AdminHandlers{F: New(), RunOf: func(context.Context, int64) (int64, error) { return 0, ErrNoCart }}
	for _, tc := range []struct {
		pib, stamp string
		f          http.HandlerFunc
		code       int
	}{
		{"x", "", h.Restart, 400},
		{"3", "", h.Restart, 404},
		{"3", "", h.Snapshots, 404},
		{"3", "nope", h.Restore, 400},
		{"3", "5", h.Restore, 404},
	} {
		r := httptest.NewRequest("POST", "/", nil)
		r.SetPathValue("pib", tc.pib)
		r.SetPathValue("stamp", tc.stamp)
		w := httptest.NewRecorder()
		tc.f(w, r)
		if w.Code != tc.code {
			t.Errorf("%+v: code = %d", tc, w.Code)
		}
	}
}

func TestEnd(t *testing.T) {
	f, url, cart := setup(t)
	if err := f.End(3); err != nil {
		t.Fatalf("end of nothing: %v", err)
	}
	w := linkWorker(t, f, url, 1)
	v, _ := f.Watch(cart)
	expect(t, w, wire.Watch)
	got := make(chan error, 1)
	go func() { got <- f.End(3) }()
	_, p := expect(t, w, wire.Admin)
	if !strings.Contains(string(p), `"Op":"end"`) {
		t.Fatalf("admin = %s", p)
	}
	send(t, w, wire.Answer, 0, []byte(`{}`))
	if err := <-got; err != nil {
		t.Fatal(err)
	}
	send(t, w, wire.Dropped, 3, []byte("You switched cartridge"))
	for range v.C {
	}
	if v.reason != "You switched cartridge" {
		t.Fatalf("reason = %q", v.reason)
	}
}

func TestLooks(t *testing.T) {
	f, url, _ := setup(t)
	f.SetLooks(map[string]string{"route-104": "magma"}) // before any worker: kept for the next one
	w := linkWorker(t, f, url, 1)
	w.SetReadLimit(1 << 20)
	if _, p := expect(t, w, wire.Looks); string(p) != `{"route-104":"magma"}` {
		t.Fatalf("looks %s", p)
	}
	play := func() *websocket.Conn {
		p, _, err := websocket.Dial(ctx(t), url+"/play", nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { p.CloseNow() })
		return p
	}
	read := func(p *websocket.Conn, want string) {
		t.Helper()
		if _, b, err := p.Read(ctx(t)); err != nil || string(b) != want {
			t.Fatalf("player got %q %v, want %s", b, err, want)
		}
	}
	progress := func(group, num int8) {
		pr, _ := json.Marshal(worker.Progress{Run: 7, Snapshot: gen3.Snapshot{MapGroup: group, MapNum: num}})
		send(t, w, wire.Progress, 0, pr)
	}
	p := play()
	expect(t, w, wire.Watch)

	progress(0, 19) // Emerald's Route104
	read(p, `{"zone":"route-104","name":"Route 104","look":"magma"}`)
	progress(0, 19) // the same: nothing (the next message proves it)
	progress(0, 20) // Route105: nobody's
	read(p, `{"zone":"route-105","name":"Route 105","look":null}`)

	f.SetLooks(map[string]string{"route-105": "aqua"}) // a tick flips it
	if _, l := expect(t, w, wire.Looks); string(l) != `{"route-105":"aqua"}` {
		t.Fatalf("looks %s", l)
	}
	read(p, `{"zone":"route-105","name":"Route 105","look":"aqua"}`)

	p2 := play() // a second play socket: the look at once
	expect(t, w, wire.KeyFrame)
	read(p2, `{"zone":"route-105","name":"Route 105","look":"aqua"}`)

	progress(34, 0) // no such map: no zone, no look
	read(p, `{"zone":"","name":"","look":null}`)
}

// A Where reaches OnWhere only for a console placed on that link and playing that run.
func TestWhere(t *testing.T) {
	f, url, cart := setup(t)
	got := make(chan gen3.Where, 4)
	f.OnWhere = func(pib int64, w gen3.Where) {
		if pib == cart.PibID {
			got <- w
		}
	}
	w := linkWorker(t, f, url, 1)
	w.SetReadLimit(1 << 20)
	p, _, err := websocket.Dial(ctx(t), url+"/play", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer p.CloseNow()
	expect(t, w, wire.Watch)

	where := func(run int64, x int16) []byte {
		b, _ := json.Marshal(worker.Where{Run: run, Where: gen3.Where{X: x}})
		return b
	}
	send(t, w, wire.Where, cart.PibID, where(8, 1)) // another run's console: stale after a switch
	send(t, w, wire.Where, 99, where(7, 2))         // no console placed for this Pib
	send(t, w, wire.Where, cart.PibID, where(7, 3))
	select {
	case g := <-got:
		if g.X != 3 {
			t.Fatalf("got x %d, want 3: a stale Where went through", g.X)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no Where")
	}
}

// A Replay reaches OnReplay only for a console placed on that link, GIFs over the old 1 MB limit too.
func TestReplay(t *testing.T) {
	f, url, cart := setup(t)
	got := make(chan []byte, 2)
	f.OnReplay = func(pib int64, gif []byte) {
		if pib == cart.PibID {
			got <- gif
		}
	}
	w := linkWorker(t, f, url, 1)
	w.SetReadLimit(1 << 20)
	p, _, err := websocket.Dial(ctx(t), url+"/play", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer p.CloseNow()
	expect(t, w, wire.Watch)
	send(t, w, wire.Replay, 99, []byte("GIF89a")) // no console placed for this Pib
	big := make([]byte, 3<<20)
	copy(big, "GIF89a")
	send(t, w, wire.Replay, cart.PibID, big)
	select {
	case g := <-got:
		if len(g) != len(big) {
			t.Fatalf("got %d bytes", len(g))
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no Replay")
	}
}

// Watchers: refused unless MayWatch says so; never place, boot or keep a console; frames only, from
// a key frame on; input ignored; gone when the player goes; spies gone at EndSpies.
func TestWatch(t *testing.T) {
	f, url, cart := setup(t)
	stills := make(chan string, 1)
	f.OnStill = func(pib int64, png []byte) { stills <- fmt.Sprint(pib, string(png)) }
	w := linkWorker(t, f, url, 1)
	w.SetReadLimit(1 << 20)

	if _, resp, err := websocket.Dial(ctx(t), url+"/watch/4", nil); err == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("not yours: %v", err)
	}
	closed := func(ws *websocket.Conn, code websocket.StatusCode) {
		t.Helper()
		for {
			if _, _, err := ws.Read(ctx(t)); err != nil {
				if websocket.CloseStatus(err) != code {
					t.Fatalf("closed with %v, want %d", err, code)
				}
				return
			}
		}
	}
	dial := func(pib string) *websocket.Conn {
		t.Helper()
		ws, _, err := websocket.Dial(ctx(t), url+"/watch/"+pib, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { ws.CloseNow() })
		return ws
	}
	closed(dial("3"), StatusOffline) // nobody plays it: offline, and the worker hears nothing (the next message is the player's Watch)
	if f.Playing(3) {
		t.Fatal("playing with no player")
	}

	p, _, err := websocket.Dial(ctx(t), url+"/play", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer p.CloseNow()
	expect(t, w, wire.Watch)
	if !f.Playing(3) {
		t.Fatal("not playing with a player")
	}
	mate := dial("3")
	expect(t, w, wire.KeyFrame) // the watcher starts from a whole frame
	send(t, w, wire.Video, cart.PibID, []byte("\x00delta"))
	send(t, w, wire.Audio, cart.PibID, []byte("pcm"))
	send(t, w, wire.Video, cart.PibID, []byte("\x01key"))
	for _, want := range []string{"V\x00delta", "Apcm", "V\x01key"} {
		if _, b, err := p.Read(ctx(t)); err != nil || string(b) != want {
			t.Fatalf("player got %q %v, want %q", b, err, want)
		}
	}
	if _, b, err := mate.Read(ctx(t)); err != nil || string(b) != "V\x01key" {
		t.Fatalf("watcher got %q %v: want the key frame only", b, err)
	}
	if err := mate.Write(ctx(t), websocket.MessageText, []byte(`{"b":"start","d":true}`)); err != nil {
		t.Fatal(err)
	}

	cart.PibID = 5 // the spy's target, played on the same worker
	spyP, err := f.Watch(cart)
	if err != nil {
		t.Fatal(err)
	}
	expect(t, w, wire.Watch)
	spy := dial("5")
	expect(t, w, wire.KeyFrame) // no Press came before it: the watcher's input went nowhere
	f.EndSpies()
	closed(spy, StatusSpyOver)
	spyP.Close()
	expect(t, w, wire.Unwatch)

	send(t, w, wire.Still, 3, []byte("PNG"))
	if got := <-stills; got != "3PNG" {
		t.Fatalf("still %q", got)
	}
	p.Close(websocket.StatusNormalClosure, "")
	expect(t, w, wire.Unwatch) // watchers never kept it: the player was the last viewer
	closed(mate, StatusOffline)
}

// A watch socket carries the watched Pib's ground parts (Handlers.Ground) as JSON text beside the
// frames, asked with the spy flag MayWatch gave, and stops the subscription when it closes.
func TestWatchGround(t *testing.T) {
	f := New()
	cart := Cart{RunID: 7, PibID: 5, Game: gen3.Emerald, ROM: []byte("rom"), SHA1: "sha"}
	parts := make(chan any, 1)
	asked := make(chan string, 2)
	h := Handlers{F: f, Secret: "s3cret", CartOf: func(context.Context) (Cart, error) { return cart, nil },
		MayWatch: func(_ context.Context, pib int64) (bool, bool, error) { return true, true, nil },
		Ground: func(pib int64, spy bool) (<-chan any, func()) {
			asked <- fmt.Sprint("watch ", pib, spy)
			return parts, func() { asked <- "stop" }
		}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /watch/{pib}", h.Watch)
	mux.HandleFunc("/worker", h.Worker)
	srv := httptest.NewServer(mux)
	defer srv.Close()
	url := "ws" + strings.TrimPrefix(srv.URL, "http")
	w := linkWorker(t, f, url, 1)
	w.SetReadLimit(1 << 20)
	p, err := f.Watch(cart)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	expect(t, w, wire.Watch)
	ws, _, err := websocket.Dial(ctx(t), url+"/watch/5", nil)
	if err != nil {
		t.Fatal(err)
	}
	expect(t, w, wire.KeyFrame)
	if got := <-asked; got != "watch 5 true" {
		t.Fatalf("Ground asked %q", got)
	}
	parts <- map[string]any{"t": "here", "map": "MAP_ROUTE101"}
	if k, b, err := ws.Read(ctx(t)); err != nil || k != websocket.MessageText || string(b) != `{"map":"MAP_ROUTE101","t":"here"}` {
		t.Fatalf("part: %v %q %v", k, b, err)
	}
	send(t, w, wire.Video, cart.PibID, []byte("\x01key"))
	if k, b, err := ws.Read(ctx(t)); err != nil || k != websocket.MessageBinary || string(b) != "V\x01key" {
		t.Fatalf("frame: %v %q %v", k, b, err)
	}
	ws.Close(websocket.StatusNormalClosure, "")
	select {
	case got := <-asked:
		if got != "stop" {
			t.Fatalf("got %q", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the subscription never stopped")
	}
}
