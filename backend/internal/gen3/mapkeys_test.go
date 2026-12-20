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

func TestHeld(t *testing.T) {
	at := func(g Game, key string) (int8, int8) {
		tab := rsMapKeys
		if g == Emerald {
			tab = eMapKeys
		}
		for gr, maps := range tab {
			for n, k := range maps {
				if k == key {
					return int8(gr), int8(n)
				}
			}
		}
		t.Fatalf("%s: no %s", g, key)
		return 0, 0
	}
	for _, c := range []struct {
		g    Game
		key  string
		held bool
	}{
		{Emerald, "MAP_SLATEPORT_CITY_BATTLE_TENT_BATTLE_ROOM", true},
		{Emerald, "MAP_VERDANTURF_TOWN_BATTLE_TENT_LOBBY", true},
		{Emerald, "MAP_BATTLE_FRONTIER_BATTLE_FACTORY_PRE_BATTLE_ROOM", true},
		{Emerald, "MAP_BATTLE_FRONTIER_BATTLE_PYRAMID_FLOOR", true},
		{Ruby, "MAP_BATTLE_TOWER_CORRIDOR", true},
		{Emerald, "MAP_BATTLE_FRONTIER_OUTSIDE_EAST", false},
		{Emerald, "MAP_BATTLE_FRONTIER_LOUNGE1", false},
		{Ruby, "MAP_BATTLE_TOWER_OUTSIDE", false},
		{Emerald, "MAP_ROUTE101", false},
	} {
		gr, n := at(c.g, c.key)
		if Held(c.g, gr, n) != c.held {
			t.Errorf("%s %s: held %v", c.g, c.key, !c.held)
		}
	}
}

func TestNoLinkHere(t *testing.T) {
	find := func(g Game, key string) (int8, int8) {
		tab := rsMapKeys
		if g == Emerald {
			tab = eMapKeys
		}
		for gi, row := range tab {
			for ni, k := range row {
				if k == key {
					return int8(gi), int8(ni)
				}
			}
		}
		t.Fatalf("%s not in %s", key, g)
		return 0, 0
	}
	for _, c := range []struct {
		g    Game
		key  string
		want string
	}{
		{Emerald, "MAP_SAFARI_ZONE_NORTH", "the Safari Zone"},
		{Ruby, "MAP_SAFARI_ZONE_SOUTH", "the Safari Zone"},
		{Emerald, "MAP_BATTLE_PYRAMID_SQUARE01", "a Battle Frontier challenge"},
		{Emerald, "MAP_CONTEST_HALL_COOL", "a contest"},
		{Ruby, "MAP_ROUTE110_TRICK_HOUSE_PUZZLE1", "the Trick House"},
		{Emerald, "MAP_ROUTE110_TRICK_HOUSE_PUZZLE1@E", "the Trick House"},
		{Sapphire, "MAP_SECRET_BASE_TREE1", "a Secret Base"},
		{Ruby, "MAP_ROUTE110_TRICK_HOUSE_ENTRANCE", ""},
		{Ruby, "MAP_LILYCOVE_CITY_CONTEST_LOBBY", ""},
		{Ruby, "MAP_ROUTE104", ""},
	} {
		g, n := find(c.g, c.key)
		if got := NoLinkHere(c.g, g, n); got != c.want {
			t.Errorf("%s %s: %q, want %q", c.g, c.key, got, c.want)
		}
	}
}
