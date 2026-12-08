package gen3

import (
	"encoding/binary"
	"testing"
)

func TestTurfWeather(t *testing.T) {
	looks := map[string]string{"route-104": "magma", "route-103": "aqua", "route-119": "aqua", "littleroot": "magma"}
	for _, c := range []struct {
		g          Game
		group, num int8
		want       uint8
		ok         bool
	}{
		{Emerald, 0, 19, WeatherDrought, true}, // Route104
		{Ruby, 0, 18, WeatherRain, true},       // Route103
		{Emerald, 0, 16, WeatherSunny, true},   // Route101: nobody's, the map's own
		{Sapphire, 0, 34, 0, false},            // Route119: story weather
		{Emerald, 1, 0, 0, false},              // a Littleroot house: indoor
		{Emerald, 0, 55, 0, false},             // Underwater_Route105
		{Emerald, 24, 11, 0, false},            // PetalburgWoods: Route 104's, not outdoor
		{Emerald, 25, 0, 0, false},             // a secret base: no zone
		{Emerald, -1, 0, 0, false},
	} {
		w, ok := TurfWeather(c.g, c.group, c.num, looks)
		if w != c.want || ok != c.ok {
			t.Errorf("%s %d.%d = %d %v, want %d %v", c.g, c.group, c.num, w, ok, c.want, c.ok)
		}
	}
}

func TestStoryWeather(t *testing.T) {
	ids := map[string]bool{}
	for _, z := range Zones {
		ids[z.ID] = true
	}
	for id := range storyWeather {
		if !ids[id] {
			t.Errorf("story weather names unknown zone %q", id)
		}
	}
	if !StoryWeather("sootopolis") || !StoryWeather("route-113") || StoryWeather("route-104") || len(storyWeather) != 6 {
		t.Fatal("story weather list")
	}
}

func TestSetWeather(t *testing.T) {
	for _, g := range []Game{Ruby, Emerald} {
		m, b1, _ := game(g)
		at := uint32(rsWeather)
		if g == Emerald {
			at = eWeather
		}
		drawing := []byte{7, 0, WeatherSunny, WeatherSunny} // finishStep left over, curr, next
		m[at+weatherSteps] = drawing
		b1[savedWeather] = WeatherSunny

		ws, ok := SetWeather(g, m.read, WeatherRain)
		if !ok {
			t.Fatalf("%s: not ok", g)
		}
		for _, w := range ws {
			copy(m.read(w.Addr, uint32(len(w.Data))), w.Data) // mapped memory: writes through
		}
		if want := []byte{0, 0, WeatherSunny, WeatherRain}; string(drawing) != string(want) {
			t.Fatalf("%s: drawing state %v, want %v", g, drawing, want)
		}
		if s, _ := Read(g, m.read); s.Weather != WeatherRain {
			t.Fatalf("%s: saved weather %d", g, s.Weather)
		}

		drawing[0], drawing[2], drawing[3] = 7, WeatherRain, WeatherRain // drawn already: only the saved weather
		save1 := uint32(rsSave1)
		if g == Emerald {
			save1 = binary.LittleEndian.Uint32(m.read(eSave1, 4))
		}
		if ws, ok := SetWeather(g, m.read, WeatherRain); !ok || len(ws) != 1 || ws[0].Addr != save1+savedWeather || ws[0].Data[0] != WeatherRain {
			t.Fatalf("%s: settled rain: %+v %v", g, ws, ok)
		}

		drawing[2], drawing[3] = WeatherSunny, WeatherRain // the game is changing weather itself
		if _, ok := SetWeather(g, m.read, WeatherDrought); ok {
			t.Fatalf("%s: wrote while the game changes weather", g)
		}
	}
	if _, ok := SetWeather(Emerald, memory{}.read, WeatherRain); ok {
		t.Fatal("wrote with no SaveBlock1 pointer")
	}
}
