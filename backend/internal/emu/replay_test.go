package emu

import (
	"bytes"
	"image/gif"
	"runtime"
	"testing"
	"time"
)

// solid is a frame of one XBGR8888 colour with a 16x16 square of another at (x, 8).
func solid(bg, fg uint32, x int) []uint32 {
	px := make([]uint32, Width*Height)
	for i := range px {
		px[i] = bg
	}
	for y := 8; y < 24; y++ {
		for i := x; i < x+16; i++ {
			px[y*Width+i] = fg
		}
	}
	return px
}

func TestRing(t *testing.T) {
	r := NewRing()
	if b, err := r.GIF(); b != nil || err != nil {
		t.Fatalf("empty ring: %d bytes, %v", len(b), err)
	}
	// 100 frames: the square walks right 2 px a frame; frames 40-49 stand still.
	for i := range 100 {
		x := min(i, 40) + max(i-49, 0)
		r.Add(solid(0x00ff0000, 0x000000ff, 2*x)) // blue background, a red square
	}
	if r.n != ReplayFrames {
		t.Fatalf("holds %d frames", r.n)
	}
	// The oldest held is frame 25: the square at 2*25.
	if got := r.frame(0)[2*(8*Width+50):][:2]; !bytes.Equal(got, []byte{31, 0}) {
		t.Fatalf("oldest frame's square: %v", got)
	}
	b, err := r.GIF()
	if err != nil {
		t.Fatal(err)
	}
	g, err := gif.DecodeAll(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if g.Config.Width != Width || g.Config.Height != Height || g.LoopCount != -1 {
		t.Fatalf("gif %dx%d loop %d", g.Config.Width, g.Config.Height, g.LoopCount)
	}
	total := 0
	for _, d := range g.Delay {
		total += d
	}
	// Frames 25-99: 75 held; frames 41-49 repeat 40, so 66 are drawn and the time is all there.
	if len(g.Image) != 66 || total != ReplayFrames*gifDelay {
		t.Fatalf("%d frames over %d cs", len(g.Image), total)
	}
	if g.Image[0].Bounds() != g.Image[0].Rect || g.Image[0].Bounds().Dx() != Width || g.Image[1].Bounds().Dy() != 16 {
		t.Fatalf("first frame %v, second %v", g.Image[0].Bounds(), g.Image[1].Bounds())
	}
}

// TestRingMemory measures what a console pays for replays: the ring, always; a GIF, at a blackout.
func TestRingMemory(t *testing.T) {
	var a, b runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&a)
	r := NewRing()
	runtime.ReadMemStats(&b)
	ring := b.TotalAlloc - a.TotalAlloc
	frames := make([][]uint32, 8)
	for i := range frames {
		frames[i] = solid(uint32(i)*0x00102030, 0x00ffffff, 8*i)
	}
	if n := testing.AllocsPerRun(10, func() { r.Add(frames[0]) }); n != 0 {
		t.Fatalf("Add allocates %v times", n)
	}
	for i := range ReplayFrames {
		r.Add(frames[i%len(frames)])
	}
	plan9() // built once per process: 32 KB
	runtime.GC()
	runtime.ReadMemStats(&a)
	start := time.Now()
	out, err := r.GIF()
	took := time.Since(start)
	runtime.ReadMemStats(&b)
	if err != nil {
		t.Fatal(err)
	}
	enc := b.TotalAlloc - a.TotalAlloc
	t.Logf("ring %.2f MB; one GIF: %.2f MB allocated, %d KB out, %v (worst case: every frame whole)", float64(ring)/1e6, float64(enc)/1e6, len(out)/1000, took)
	if ring < ReplayFrames*frameBytes || ring > ReplayFrames*frameBytes+64<<10 {
		t.Fatalf("ring allocated %d bytes, want %d", ring, ReplayFrames*frameBytes)
	}
	if enc > 12<<20 {
		t.Fatalf("a GIF allocates %d bytes", enc)
	}
}

// TestReplayGIF records a real game's opening (title, intro) as a blackout would, and checks the GIF:
// size and time on this machine are logged for the Pi budget.
func TestReplayGIF(t *testing.T) {
	for name, rom := range testROMs(t) {
		t.Run(name, func(t *testing.T) {
			k, err := New(rom, "")
			if err != nil {
				t.Fatal(err)
			}
			defer k.Close()
			r := NewRing()
			for f := range 1200 {
				k.RunFrame()
				if f%ReplayEvery == 0 {
					r.Add(k.Pixels())
				}
			}
			start := time.Now()
			b, err := r.GIF()
			if err != nil {
				t.Fatal(err)
			}
			took := time.Since(start)
			g, err := gif.DecodeAll(bytes.NewReader(b))
			if err != nil {
				t.Fatal(err)
			}
			if g.Config.Width != Width || g.Config.Height != Height || len(g.Image) == 0 {
				t.Fatalf("gif %dx%d, %d frames", g.Config.Width, g.Config.Height, len(g.Image))
			}
			t.Logf("%d frames drawn, %d KB, encoded in %v", len(g.Image), len(b)/1000, took)
			if len(b) > maxReplay {
				t.Fatalf("GIF of %d bytes: over the %d a Replay may carry", len(b), maxReplay)
			}
		})
	}
}
