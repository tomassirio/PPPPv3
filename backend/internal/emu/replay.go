package emu

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/color/palette"
	"image/gif"
	"sync"
)

const (
	ReplayFrames = 75 // 5 s at 15 fps
	ReplayEvery  = 4  // keep every 4th frame of the GBA's ~60 a second
	frameBytes   = Width * Height * 2
	gifDelay     = 7 // 1/100 s per kept frame: 15 fps is 6.67, so 5.25 s for 75
)

// Ring is the last ReplayFrames kept frames, RGB555 little-endian (as the Encoder's), in one buffer
// allocated once: ReplayFrames × 76.8 KB ≈ 5.8 MB per console.
//
// ponytail: 5.8 MB per console, always; drop to 3 s or 10 fps if a node runs out.
type Ring struct {
	buf  []byte
	next int // where the next frame goes
	n    int // frames held, up to ReplayFrames
}

func NewRing() *Ring { return &Ring{buf: make([]byte, ReplayFrames*frameBytes)} }

// Add keeps px (mGBA's XBGR8888) as the newest frame, over the oldest once full.
func (r *Ring) Add(px []uint32) {
	f := r.buf[r.next*frameBytes : (r.next+1)*frameBytes]
	for i, p := range px[:Width*Height] {
		binary.LittleEndian.PutUint16(f[2*i:], uint16(p&0xff>>3|(p>>8&0xff>>3)<<5|(p>>16&0xff>>3)<<10))
	}
	r.next = (r.next + 1) % ReplayFrames
	r.n = min(r.n+1, ReplayFrames)
}

// frame is the i-th held frame, oldest first.
func (r *Ring) frame(i int) []byte {
	j := (r.next - r.n + i + ReplayFrames) % ReplayFrames
	return r.buf[j*frameBytes : (j+1)*frameBytes]
}

var (
	lutOnce sync.Once
	lut     []uint8 // RGB555 → index in palette.Plan9
)

// plan9 maps every RGB555 colour to its nearest Plan 9 colour once (32768 lookups), so a frame costs
// one table read a pixel instead of a 256-colour search.
func plan9() []uint8 {
	lutOnce.Do(func() {
		lut = make([]uint8, 1<<15)
		for c := range lut {
			r, g, b := uint8(c&31)<<3, uint8(c>>5&31)<<3, uint8(c>>10&31)<<3
			lut[c] = uint8(color.Palette(palette.Plan9).Index(color.RGBA{r | r>>5, g | g>>5, b | b>>5, 255}))
		}
	})
	return lut
}

// GIF is the held frames as a GIF played once, 240x160 on the Plan 9 palette. After the first, each
// frame is only the rectangle that changed, drawn over the one before; a frame with no change
// lengthens the one before it. nil when no frame is held.
func (r *Ring) GIF() ([]byte, error) {
	if r.n == 0 {
		return nil, nil
	}
	lut := plan9()
	g := &gif.GIF{LoopCount: -1, Config: image.Config{ColorModel: color.Palette(palette.Plan9), Width: Width, Height: Height}}
	var prev []byte
	for i := range r.n {
		f := r.frame(i)
		box := image.Rect(0, 0, Width, Height)
		if prev != nil {
			box = changed(prev, f)
			if box.Empty() {
				g.Delay[len(g.Delay)-1] += gifDelay
				continue
			}
		}
		img := image.NewPaletted(box, palette.Plan9)
		for y := box.Min.Y; y < box.Max.Y; y++ {
			row := img.Pix[(y-box.Min.Y)*img.Stride:]
			for x := box.Min.X; x < box.Max.X; x++ {
				row[x-box.Min.X] = lut[binary.LittleEndian.Uint16(f[2*(y*Width+x):])&0x7fff]
			}
		}
		g.Image = append(g.Image, img)
		g.Delay = append(g.Delay, gifDelay)
		g.Disposal = append(g.Disposal, gif.DisposalNone)
		prev = f
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, g); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// changed is the smallest rectangle holding every pixel that differs between two frames.
func changed(a, b []byte) image.Rectangle {
	var box image.Rectangle
	for y := range Height {
		row := y * Width * 2
		if bytes.Equal(a[row:row+Width*2], b[row:row+Width*2]) {
			continue
		}
		x0, x1 := 0, Width
		for x0 < Width && a[row+2*x0] == b[row+2*x0] && a[row+2*x0+1] == b[row+2*x0+1] {
			x0++
		}
		for x1 > x0 && a[row+2*x1-2] == b[row+2*x1-2] && a[row+2*x1-1] == b[row+2*x1-1] {
			x1--
		}
		box = box.Union(image.Rect(x0, y, x1, y+1))
	}
	return box
}

// maxReplay bounds a GIF: a bigger one is not sent (the stain gets no replay). The brain's link reads
// messages up to fleet's limit, above this.
const maxReplay = 4 << 20
