package gen3

import "strconv"

// Zone is a place the sides fight over: a town or a route.
type Zone struct {
	ID   string // "littleroot", "route-101", ...
	Name string
	Sea  bool // Aqua's home ground (×1.3); the rest is Magma's (×1.15)
}

// Zones are all 50, towns first, then Routes 101–134.
var Zones = func() []Zone {
	z := []Zone{
		{"littleroot", "Littleroot Town", false}, {"oldale", "Oldale Town", false},
		{"petalburg", "Petalburg City", false}, {"rustboro", "Rustboro City", false},
		{"dewford", "Dewford Town", false}, {"slateport", "Slateport City", false},
		{"mauville", "Mauville City", false}, {"verdanturf", "Verdanturf Town", false},
		{"fallarbor", "Fallarbor Town", false}, {"lavaridge", "Lavaridge Town", false},
		{"fortree", "Fortree City", false}, {"lilycove", "Lilycove City", false},
		{"mossdeep", "Mossdeep City", true}, {"sootopolis", "Sootopolis City", true},
		{"pacifidlog", "Pacifidlog Town", true}, {"ever-grande", "Ever Grande City", false},
	}
	for r := 101; r <= 134; r++ {
		sea := r >= 105 && r <= 109 || r == 122 || r >= 124
		z = append(z, Zone{"route-" + strconv.Itoa(r), "Route " + strconv.Itoa(r), sea})
	}
	return z
}()

// ZoneOf is the zone a map belongs to: indoor maps and caves count for the town or route they are
// entered from. ok is false for maps that earn nothing (secret bases, link rooms, Battle Frontier...).
func ZoneOf(g Game, group, num int8) (string, bool) {
	tab := rsZones
	if g == Emerald {
		tab = eZones
	}
	if group < 0 || int(group) >= len(tab) || num < 0 || int(num) >= len(tab[group]) {
		return "", false
	}
	id := tab[group][num]
	return id, id != ""
}

// Outdoors says whether the map is a town or a route itself, not a place entered from one.
func Outdoors(group, num int8) bool { return group == 0 && num >= 0 && int(num) < len(Zones) }

// BadgeTown is the town of badge n's gym (1–8), the same in all three games; "" otherwise.
func BadgeTown(badge int) string {
	towns := []string{"rustboro", "dewford", "mauville", "lavaridge", "petalburg", "fortree", "mossdeep", "sootopolis"}
	if badge < 1 || badge > len(towns) {
		return ""
	}
	return towns[badge-1]
}

// Generated from pret's data/maps/map_groups.json (pokeruby, pokeemerald): [group][num] → zone.
var rsZones = [][]string{
	{"petalburg", "slateport", "mauville", "rustboro", "fortree", "lilycove", "mossdeep", "sootopolis", "ever-grande", "littleroot", "oldale", "dewford", "lavaridge", "fallarbor", "verdanturf", "pacifidlog", "route-101", "route-102", "route-103", "route-104", "route-105", "route-106", "route-107", "route-108", "route-109", "route-110", "route-111", "route-112", "route-113", "route-114", "route-115", "route-116", "route-117", "route-118", "route-119", "route-120", "route-121", "route-122", "route-123", "route-124", "route-125", "route-126", "route-127", "route-128", "route-129", "route-130", "route-131", "route-132", "route-133", "route-134", "route-124", "route-126", "route-127", "route-128"},
	{"littleroot", "littleroot", "littleroot", "littleroot", "littleroot"},
	{"oldale", "oldale", "oldale", "oldale", "oldale"},
	{"dewford", "dewford", "dewford", "dewford", "dewford", "dewford"},
	{"lavaridge", "lavaridge", "lavaridge", "lavaridge", "lavaridge", "lavaridge", "lavaridge"},
	{"fallarbor", "fallarbor", "fallarbor", "fallarbor", "fallarbor", "fallarbor", "fallarbor"},
	{"verdanturf", "verdanturf", "verdanturf", "verdanturf", "verdanturf", "verdanturf", "verdanturf", "verdanturf"},
	{"pacifidlog", "pacifidlog", "pacifidlog", "pacifidlog", "pacifidlog", "pacifidlog", "pacifidlog"},
	{"petalburg", "petalburg", "petalburg", "petalburg", "petalburg", "petalburg", "petalburg"},
	{"slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport"},
	{"mauville", "mauville", "mauville", "mauville", "mauville", "mauville", "mauville", "mauville"},
	{"rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro"},
	{"fortree", "fortree", "fortree", "fortree", "fortree", "fortree", "fortree", "fortree", "fortree", "fortree"},
	{"lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove"},
	{"mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep"},
	{"sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis"},
	{"ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande"},
	{"route-104", "route-104"},
	{"route-111", "route-111"},
	{"route-112", "route-112"},
	{"route-114", "route-114", "route-114"},
	{"route-116"},
	{"route-117"},
	{"route-121"},
	{"route-114", "route-114", "route-114", "route-114", "route-116", "sootopolis", "route-111", "dewford", "dewford", "dewford", "dewford", "route-104", "route-112", "route-112", "route-112", "route-122", "route-122", "route-122", "route-122", "route-122", "route-122", "route-122", "route-122", "lilycove", "lilycove", "lilycove", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "ever-grande", "ever-grande", "ever-grande", "route-125", "route-125", "route-125", "route-125", "route-125", "route-125", "route-110", "route-110", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-105", "route-120", "route-134", "route-134", "route-134", "route-134", "route-120", "route-112", "route-112", "route-112", "route-131", "route-131", "route-131", "route-131", "route-131", "route-131", "route-125", "route-131", "route-131"},
	{"", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "littleroot", "", "", ""},
	{"route-121", "route-121", "route-121", "route-121", "", "", "", "", "", "", "", "route-121"},
	{"route-104", "route-104"},
	{"route-109"},
	{"route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110"},
	{"route-113"},
	{"route-123"},
	{"route-119", "route-119", "route-119"},
	{"route-124"},
}

var eZones = [][]string{
	{"petalburg", "slateport", "mauville", "rustboro", "fortree", "lilycove", "mossdeep", "sootopolis", "ever-grande", "littleroot", "oldale", "dewford", "lavaridge", "fallarbor", "verdanturf", "pacifidlog", "route-101", "route-102", "route-103", "route-104", "route-105", "route-106", "route-107", "route-108", "route-109", "route-110", "route-111", "route-112", "route-113", "route-114", "route-115", "route-116", "route-117", "route-118", "route-119", "route-120", "route-121", "route-122", "route-123", "route-124", "route-125", "route-126", "route-127", "route-128", "route-129", "route-130", "route-131", "route-132", "route-133", "route-134", "route-124", "route-126", "route-127", "route-128", "route-129", "route-105", "route-125"},
	{"littleroot", "littleroot", "littleroot", "littleroot", "littleroot"},
	{"oldale", "oldale", "oldale", "oldale", "oldale"},
	{"dewford", "dewford", "dewford", "dewford", "dewford", "dewford"},
	{"lavaridge", "lavaridge", "lavaridge", "lavaridge", "lavaridge", "lavaridge", "lavaridge"},
	{"fallarbor", "fallarbor", "fallarbor", "fallarbor", "fallarbor", "fallarbor", "fallarbor", "fallarbor"},
	{"verdanturf", "verdanturf", "verdanturf", "verdanturf", "verdanturf", "verdanturf", "verdanturf", "verdanturf", "verdanturf"},
	{"pacifidlog", "pacifidlog", "pacifidlog", "pacifidlog", "pacifidlog", "pacifidlog", "pacifidlog"},
	{"petalburg", "petalburg", "petalburg", "petalburg", "petalburg", "petalburg", "petalburg"},
	{"slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport"},
	{"mauville", "mauville", "mauville", "mauville", "mauville", "mauville", "mauville", "mauville"},
	{"rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro"},
	{"fortree", "fortree", "fortree", "fortree", "fortree", "fortree", "fortree", "fortree", "fortree", "fortree"},
	{"lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove"},
	{"mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep"},
	{"sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis"},
	{"ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande"},
	{"route-104", "route-104"},
	{"route-111", "route-111"},
	{"route-112", "route-112"},
	{"route-114", "route-114", "route-114"},
	{"route-116"},
	{"route-117"},
	{"route-121"},
	{"route-114", "route-114", "route-114", "route-114", "route-116", "sootopolis", "route-111", "dewford", "dewford", "dewford", "dewford", "route-104", "route-112", "route-112", "route-112", "route-122", "route-122", "route-122", "route-122", "route-122", "route-122", "route-122", "route-122", "lilycove", "lilycove", "lilycove", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "sootopolis", "sootopolis", "", "", "", "sootopolis", "ever-grande", "ever-grande", "ever-grande", "route-125", "route-125", "route-125", "route-125", "route-125", "route-125", "route-110", "route-110", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-105", "route-120", "route-134", "route-134", "route-134", "route-134", "route-120", "", "", "", "route-131", "route-131", "route-131", "route-131", "route-131", "route-131", "route-125", "route-131", "route-131", "route-112", "route-112", "route-112", "route-112", "route-112", "route-112", "route-112", "route-112", "route-111", "route-111", "route-111", "route-111", "route-114", "", "", "", "", "", "", "", "", "route-114"},
	{"", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "littleroot", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", ""},
	{"route-121", "route-121", "route-121", "route-121", "", "", "", "", "", "", "", "route-121", "route-121", "route-121", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", ""},
	{"route-104", "route-104"},
	{"route-109"},
	{"route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110"},
	{"route-113"},
	{"route-123"},
	{"route-119", "route-119", "route-119"},
	{"route-124"},
}
