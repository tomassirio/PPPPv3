package worker

import (
	"bytes"
	"encoding/binary"
	"net"
	"slices"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

func TestTurfWant(t *testing.T) {
	const sunny, rain, drought, downpour = gen3.WeatherSunny, gen3.WeatherRain, gen3.WeatherDrought, 13
	r104 := func(w uint8) gen3.Snapshot { return gen3.Snapshot{MapGroup: 0, MapNum: 19, Weather: w} } // Ruby's Route104
	magma := map[string]string{"route-104": "magma"}
	ours := wrote{0, 19, drought}
	for _, c := range []struct {
		name  string
		s     gen3.Snapshot
		looks map[string]string
		mine  wrote
		want  uint8 // 0: no write
	}{
		{"held, the map's own sunny", r104(sunny), magma, wrote{}, drought},
		{"aqua, the map's own sunny", r104(sunny), map[string]string{"route-104": "aqua"}, wrote{}, rain},
		{"held, written already", r104(drought), magma, ours, 0},
		{"nobody's, ours: the map's own back", r104(drought), map[string]string{}, ours, sunny},
		{"flipped to aqua, ours", r104(drought), map[string]string{"route-104": "aqua"}, ours, rain},
		{"a warp put sunny back over ours", r104(sunny), magma, ours, drought},
		{"nobody's, sunny", r104(sunny), nil, wrote{}, 0},
		{"the game's own weather", r104(downpour), magma, wrote{}, 0},
		{"the game's own, same as ours elsewhere", r104(drought), map[string]string{"route-104": "aqua"}, wrote{0, 20, drought}, 0},
		{"the game's own, after ours here", r104(downpour), magma, ours, 0},
		{"story-weather zone", gen3.Snapshot{MapNum: 34, Weather: sunny}, map[string]string{"route-119": "aqua"}, wrote{}, 0},
		{"indoors", gen3.Snapshot{MapGroup: 1, Weather: sunny}, map[string]string{"littleroot": "aqua"}, wrote{}, 0},
	} {
		w, ok := turfWant(gen3.Ruby, c.s, c.looks, c.mine)
		if ok != (c.want != 0) || w != c.want {
			t.Errorf("%s: %d %v, want %d", c.name, w, ok, c.want)
		}
	}
}

// TestTurfWeatherHold checks the wire order of a write: a fake console on a pipe answers Peeks from
// Ruby memory standing on Route 104 under its own sunny, Magma holding it.
func TestTurfWeatherHold(t *testing.T) {
	const save1, save2 = 0x02025734, 0x02024EA4 // gen3's rsSave1, rsSave2
	for _, c := range []struct {
		name                      string
		pausedBefore, pauseDuring bool
		want                      []wire.Kind
	}{
		{"watched", false, false, []wire.Kind{wire.Pause, wire.Peek, wire.Peek, wire.Peek, wire.Peek, wire.Peek, wire.Peek, wire.Poke, wire.Resume}},
		{"lifecycle paused it meanwhile", false, true, []wire.Kind{wire.Pause, wire.Peek, wire.Peek, wire.Peek, wire.Peek, wire.Peek, wire.Peek, wire.Poke}},
		{"paused already", true, false, nil},
	} {
		// gen3's save1Len and save2Len: SaveBlock2's read overlaps SaveBlock1, so read tries SaveBlock1 first.
		b1, b2 := make([]byte, 0x1AA0), make([]byte, 0xD00)
		b1[5], b1[0x2E] = 19, gen3.WeatherSunny  // Route 104, its own weather
		copy(b2, []byte{0xC7, 0xBB, 0xD3, 0xFF}) // "MAY"
		read := func(addr, n uint32) []byte {
			for _, m := range []struct {
				base uint32
				b    []byte
			}{{save1, b1}, {save2, b2}} {
				if addr >= m.base && addr+n <= m.base+uint32(len(m.b)) {
					return m.b[addr-m.base : addr-m.base+n]
				}
			}
			return make([]byte, n)
		}
		ours, theirs := net.Pipe()
		con := &console{cart: Cart{Game: gen3.Ruby}, conn: ours, paused: c.pausedBefore, peeked: make(chan []byte, 1)}
		got := make(chan []wire.Kind)
		go func() { // the console: records kinds, answers Peeks, applies Pokes
			var ks []wire.Kind
			for {
				k, p, err := wire.Read(theirs)
				if err != nil {
					got <- ks
					return
				}
				ks = append(ks, k)
				switch k {
				case wire.Pause:
					if c.pauseDuring { // the lifecycle, while the hold reads
						con.mu.Lock()
						con.paused = true
						con.mu.Unlock()
					}
				case wire.Peek:
					con.peeked <- append(bytes.Clone(p), read(binary.LittleEndian.Uint32(p), binary.LittleEndian.Uint32(p[4:]))...)
				case wire.Poke:
					for ; len(p) >= 8; p = p[8+binary.LittleEndian.Uint32(p[4:]):] {
						n := binary.LittleEndian.Uint32(p[4:])
						copy(read(binary.LittleEndian.Uint32(p), n), p[8:8+n])
					}
				}
			}
		}()
		s, _ := gen3.Read(gen3.Ruby, read)
		mine := con.turfWeather(s, map[string]string{"route-104": "magma"}, wrote{})
		ours.Close()
		if ks := <-got; !slices.Equal(ks, c.want) {
			t.Errorf("%s: sent %q, want %q", c.name, ks, c.want)
		}
		if written := c.want != nil; written != (mine == wrote{0, 19, gen3.WeatherDrought}) || written != (b1[0x2E] == gen3.WeatherDrought) {
			t.Errorf("%s: wrote %+v, saved weather %d", c.name, mine, b1[0x2E])
		}
	}
}
