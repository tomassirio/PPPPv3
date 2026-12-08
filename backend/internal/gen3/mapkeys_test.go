package gen3

import (
	"strings"
	"testing"
)

func TestMapKey(t *testing.T) {
	for _, c := range []struct {
		g          Game
		group, num int8
		want       string
	}{
		{Ruby, 0, 16, "MAP_ROUTE101"},
		{Emerald, 0, 16, "MAP_ROUTE101"}, // the same map in both families: Pibs meet there
		{Sapphire, 0, 18, "MAP_ROUTE103"},
		{Emerald, 0, 18, "MAP_ROUTE103@E"}, // Emerald's Route 103 is another size
		{Ruby, 1, 0, "MAP_LITTLEROOT_TOWN_BRENDANS_HOUSE_1F"},
		{Emerald, 1, 0, "MAP_LITTLEROOT_TOWN_BRENDANS_HOUSE_1F"},
		{Ruby, 8, 1, "MAP_PETALBURG_CITY_GYM"},
		{Emerald, 8, 1, "MAP_PETALBURG_CITY_GYM@E"}, // the same size, a fifth of its tiles changed
		{Ruby, 0, 50, "MAP_UNDERWATER_ROUTE124"},    // R/S MAP_UNDERWATER1: Emerald renamed it
		{Emerald, 0, 50, "MAP_UNDERWATER_ROUTE124"},
		{Ruby, 26, 1, "MAP_SAFARI_ZONE_NORTH"}, // R/S NORTHEAST is Emerald's NORTH
		{Emerald, 26, 12, "MAP_SAFARI_ZONE_NORTHEAST"},
		{Ruby, 25, 28, ""},    // MAP_LINK_CONTEST_ROOM1
		{Ruby, 25, 25, ""},    // Trade Center: a link room
		{Emerald, 25, 60, ""}, // Union Room
		{Emerald, -1, 0, ""}, {Emerald, 0, -1, ""}, {Emerald, 34, 0, ""}, {Ruby, 0, 99, ""},
	} {
		if got := MapKey(c.g, c.group, c.num); got != c.want {
			t.Errorf("%s %d.%d = %q, want %q", c.g, c.group, c.num, got, c.want)
		}
	}
}

// The tables have the zone tables' shape (both come from map_groups.json), and an Emerald-only key
// is always a split of a key R/S has.
func TestMapKeyTables(t *testing.T) {
	for _, c := range []struct {
		keys, zones [][]string
	}{{rsMapKeys, rsZones}, {eMapKeys, eZones}} {
		if len(c.keys) != len(c.zones) {
			t.Fatalf("%d groups, zones have %d", len(c.keys), len(c.zones))
		}
		for g := range c.keys {
			if len(c.keys[g]) != len(c.zones[g]) {
				t.Fatalf("group %d: %d maps, zones have %d", g, len(c.keys[g]), len(c.zones[g]))
			}
		}
	}
	rs, split, links := map[string]bool{}, 0, 0
	for _, row := range rsMapKeys {
		for _, k := range row {
			rs[k] = true
		}
	}
	for _, row := range eMapKeys {
		for _, k := range row {
			switch {
			case k == "":
				links++
			case strings.HasSuffix(k, "@E"):
				split++
				if !rs[strings.TrimSuffix(k, "@E")] {
					t.Errorf("%s splits a map R/S does not have", k)
				}
			}
		}
	}
	if split != 47 || links != 5 {
		t.Fatalf("%d split maps, %d link rooms; the generator gave 47 and 5", split, links)
	}
}
