package gen3

import "encoding/binary"

// Weather ids, the same numbers in all three games (include/constants/weather.h).
const (
	WeatherSunny   uint8 = 2  // WEATHER_SUNNY: every town and route's own (data/maps/*/map.json)
	WeatherRain    uint8 = 3  // WEATHER_RAIN (Emerald), WEATHER_RAIN_LIGHT (R/S)
	WeatherDrought uint8 = 12 // WEATHER_DROUGHT: the harsh sun of Groudon's drought
)

const (
	rsWeather    = 0x0202F7E8 // gWeather: pokeruby*.sym and pokesapphire*.sym, every revision
	eWeather     = 0x02038454 // gWeather: pokeemerald.sym
	weatherSteps = 0x6CE      // struct Weather: u16 finishStep, u8 currWeather, u8 nextWeather
	savedWeather = 0x2E       // SaveBlock1.weather: the map's own, set at every map load
	outdoorMaps  = 50         // map group 0: towns and routes are maps 0–49 in all three games; 50+ underwater
)

// Write is bytes to put into the GBA's memory at Addr.
type Write struct {
	Addr uint32
	Data []byte
}

// TurfWeather is the weather a zone's look draws on map (group, num): Magma's drought, Aqua's rain,
// else the map's own (sunny). looks is zone id → "magma" or "aqua". ok is false where the game's own
// weather always stays: indoors, caves, underwater, maps of no zone, and story-weather zones.
func TurfWeather(g Game, group, num int8, looks map[string]string) (uint8, bool) {
	if group != 0 || num < 0 || num >= outdoorMaps {
		return 0, false
	}
	zone, ok := ZoneOf(g, group, num)
	if !ok || StoryWeather(zone) {
		return 0, false
	}
	switch looks[zone] {
	case "magma":
		return WeatherDrought, true
	case "aqua":
		return WeatherRain, true
	}
	return WeatherSunny, true
}

// StoryWeather is whether a zone's own town or route map changes its weather for the story (ash,
// sandstorm, rain, cycles): turf weather leaves those alone.
func StoryWeather(zone string) bool { return storyWeather[zone] }

// Generated from pret's data/maps (pokeruby, pokeemerald): see the turf weather plan's appendix.
var storyWeather = map[string]bool{"route-111": true, "route-113": true, "route-119": true, "route-120": true, "route-123": true, "sootopolis": true}

// SetWeather is the writes that make the game change its weather to w the way its own SetNextWeather
// does (nextWeather = w, finishStep = 0; the weather task does the rest), plus the saved weather,
// which the game redraws from after every battle and menu. Apply them together, between two frames.
// ok is false while the game is changing weather itself (currWeather != nextWeather: SetNextWeather
// would restart a weather half torn down, a write cannot) or when memory holds no game. A game
// already drawing w gets only the saved weather: restarting a settled weather would redraw it.
func SetWeather(g Game, read func(addr, n uint32) []byte, w uint8) ([]Write, bool) {
	save1, at := uint32(rsSave1), uint32(rsWeather)
	if g == Emerald {
		p := read(eSave1, 4)
		if len(p) != 4 {
			return nil, false
		}
		save1, at = binary.LittleEndian.Uint32(p), eWeather
		if !inEWRAM(save1, save1Len) {
			return nil, false
		}
	}
	d := read(at+weatherSteps, 4)
	if len(d) != 4 || d[2] != d[3] {
		return nil, false
	}
	saved := Write{save1 + savedWeather, []byte{w}}
	if d[2] == w {
		return []Write{saved}, true
	}
	return []Write{
		saved,
		{at + weatherSteps, []byte{0, 0}},  // finishStep
		{at + weatherSteps + 3, []byte{w}}, // nextWeather
	}, true
}
