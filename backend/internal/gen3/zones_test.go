package gen3

import "testing"

func TestZones(t *testing.T) {
	if len(Zones) != 50 {
		t.Fatalf("%d zones", len(Zones))
	}
	sea, ids := 0, map[string]bool{}
	for _, z := range Zones {
		if z.Sea {
			sea++
		}
		ids[z.ID] = true
	}
	if sea != 20 {
		t.Fatalf("%d sea zones, want 20", sea)
	}
	for _, tab := range [][][]string{rsZones, eZones} {
		seen := map[string]bool{}
		for _, row := range tab {
			for _, id := range row {
				if id != "" && !ids[id] {
					t.Fatalf("table names unknown zone %q", id)
				}
				seen[id] = true
			}
		}
		for id := range ids {
			if !seen[id] {
				t.Fatalf("zone %q has no map", id)
			}
		}
	}
}

func TestZoneOf(t *testing.T) {
	for _, c := range []struct {
		g          Game
		group, num int8
		want       string
	}{
		{Ruby, 0, 9, "littleroot"},     // LittlerootTown
		{Emerald, 0, 16, "route-101"},  // Route101
		{Sapphire, 0, 50, "route-124"}, // Underwater1
		{Emerald, 0, 55, "route-105"},  // Underwater_Route105
		{Emerald, 1, 0, "littleroot"},  // a Littleroot house
		{Ruby, 24, 7, "dewford"},       // GraniteCave_1F
		{Emerald, 24, 11, "route-104"}, // PetalburgWoods
		{Emerald, 26, 0, "route-121"},  // SafariZone_Northwest
		{Emerald, 29, 0, "route-110"},  // Trick House
		{Emerald, 25, 0, ""},           // a secret base
	} {
		got, ok := ZoneOf(c.g, c.group, c.num)
		if got != c.want || ok != (c.want != "") {
			t.Errorf("%s %d.%d = %q %v, want %q", c.g, c.group, c.num, got, ok, c.want)
		}
	}
	for _, bad := range [][2]int8{{-1, 0}, {0, -1}, {34, 0}, {0, 57}} {
		if _, ok := ZoneOf(Emerald, bad[0], bad[1]); ok {
			t.Errorf("%v has a zone", bad)
		}
	}
}

func TestBadgeTown(t *testing.T) {
	if BadgeTown(1) != "rustboro" || BadgeTown(8) != "sootopolis" || BadgeTown(0) != "" || BadgeTown(9) != "" {
		t.Fatal("badge towns")
	}
}
