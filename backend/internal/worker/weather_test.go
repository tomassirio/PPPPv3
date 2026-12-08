package worker

import (
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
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
