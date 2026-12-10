package report

import "math/rand/v2"

// Item ids from pret's include/constants/items.h: the same numbers in Ruby, Sapphire and Emerald.
const (
	masterBall   = 1 // a season's prize in a draw (4d), never in the calendar
	ultraBall    = 2
	greatBall    = 3
	pokeBall     = 4
	fullRestore  = 19
	hyperPotion  = 21
	superPotion  = 22
	revive       = 24
	maxRevive    = 25
	moomooMilk   = 29
	rareCandy    = 68
	ppUp         = 69
	ppMax        = 71
	maxRepel     = 84
	sunStone     = 93
	moonStone    = 94
	fireStone    = 95
	thunderStone = 96
	waterStone   = 97
	leafStone    = 98
	nugget       = 110
	sitrusBerry  = 142 // v2's Gold Berry: Gen 3 has none, the Sitrus Berry heals the same 30 HP
	amuletCoin   = 189
)

// ItemName is an item of the calendar by name ("Great Ball"); "" for any other id.
func ItemName(id uint16) string { return itemNames[id] }

var itemNames = map[uint16]string{masterBall: "Master Ball", ultraBall: "Ultra Ball", greatBall: "Great Ball", pokeBall: "Poké Ball",
	fullRestore: "Full Restore", hyperPotion: "Hyper Potion", superPotion: "Super Potion", revive: "Revive",
	maxRevive: "Max Revive", moomooMilk: "Moomoo Milk", rareCandy: "Rare Candy", ppUp: "PP Up", ppMax: "PP Max",
	maxRepel: "Max Repel", sunStone: "Sun Stone", moonStone: "Moon Stone", fireStone: "Fire Stone",
	thunderStone: "Thunderstone", waterStone: "Water Stone", leafStone: "Leaf Stone", nugget: "Nugget",
	sitrusBerry: "Sitrus Berry", amuletCoin: "Amulet Coin"}

// Grant is an item and how many of it.
type Grant struct {
	Item uint16 `json:"item"`
	Name string `json:"name"`
	Qty  int    `json:"qty"`
}

func grant(item uint16, qty int) Grant { return Grant{item, itemNames[item], qty} }

// stone stands for one of the six evolution stones in a pool: the plan draws which.
const stone = 0

var stones = []uint16{fireStone, waterStone, thunderStone, leafStone, moonStone, sunStone}

// The pools (v2's DailyRewards, its Pokémon left out): days 1–5 draw from common by phase (weeks
// 1–3, 4–8, 9 on), day 6 from rare by phase (weeks 3–8, 9 on) after Great Balls in week 1 and Ultra
// Balls in week 2, day 7 is weekly's entry for the week (13 of them; then weeks 5–12 again).
var (
	common = [][]Grant{
		{grant(superPotion, 3), grant(greatBall, 3), grant(maxRepel, 2), grant(revive, 1), grant(moomooMilk, 3), grant(pokeBall, 5)},
		{grant(greatBall, 5), grant(hyperPotion, 2), grant(revive, 2), grant(maxRepel, 3), grant(moomooMilk, 4), grant(ultraBall, 2), grant(sitrusBerry, 2)},
		{grant(ultraBall, 3), grant(hyperPotion, 3), grant(maxRevive, 1), grant(fullRestore, 1), grant(revive, 3), grant(maxRepel, 4), grant(sitrusBerry, 3)},
	}
	rare = [][]Grant{
		{grant(ultraBall, 5), grant(maxRevive, 2), grant(fullRestore, 2), grant(ppUp, 1), grant(rareCandy, 1), grant(nugget, 1)},
		{grant(ultraBall, 8), grant(maxRevive, 3), grant(fullRestore, 3), grant(ppUp, 2), grant(rareCandy, 2), grant(nugget, 2)},
	}
	weekly = []Grant{grant(rareCandy, 2), grant(stone, 1), grant(amuletCoin, 1), grant(ppUp, 2), grant(rareCandy, 3),
		grant(stone, 1), grant(nugget, 3), grant(ppUp, 3), grant(ppMax, 1), grant(stone, 1), grant(rareCandy, 3),
		grant(ppUp, 3), grant(rareCandy, 5)}
)

// Bonus is the streak bonus: every 7th tick claimed in a row.
var Bonus = grant(nugget, 1)

const (
	planWeeks = 30
	planSeed  = 2026
)

// calendar is the plan everyone shares: drawn once, with a fixed seed.
var calendar = plan(planWeeks, planSeed)

// plan draws weeks of rewards, one a day. Days 1–5 of a week are five different things from its
// common pool (day 1 of week 1 always 5 Poké Balls, the welcome); day 6 is the week's better one,
// never what day 5 was; day 7 the week's big one, a stone drawn here.
func plan(weeks int, seed uint64) []Grant {
	r := rand.New(rand.NewPCG(seed, seed))
	pick := func(g Grant) Grant {
		if g.Item == stone {
			return grant(stones[r.IntN(len(stones))], g.Qty)
		}
		return g
	}
	var out []Grant
	for w := 1; w <= weeks; w++ {
		bag := append([]Grant(nil), common[phase(w, 3, 8)]...)
		r.Shuffle(len(bag), func(i, j int) { bag[i], bag[j] = bag[j], bag[i] })
		if w == 1 { // the welcome: 5 Poké Balls first, then the rest of the pool
			for i, g := range bag {
				if g.Item == pokeBall {
					bag[0], bag[i] = bag[i], bag[0]
				}
			}
		}
		out = append(out, bag[:5]...)
		var six Grant
		switch w {
		case 1:
			six = grant(greatBall, 5)
		case 2:
			six = grant(ultraBall, 5)
		default:
			pool := rare[phase(w, 8, 1<<30)]
			six = pool[r.IntN(len(pool))]
			for six.Item == bag[4].Item {
				six = pool[r.IntN(len(pool))]
			}
		}
		out = append(out, six)
		i := w - 1
		if w > len(weekly) {
			i = 4 + (w-len(weekly)-1)%8
		}
		out = append(out, pick(weekly[i]))
	}
	return out
}

// phase is 0 up to week a, 1 up to week b, 2 after.
func phase(week, a, b int) int {
	switch {
	case week <= a:
		return 0
	case week <= b:
		return 1
	}
	return 2
}

// rewardOf is calendar day day's grant (from 1; past the plan, its weeks 5–12 again), and the streak
// bonus when streak, the ticks claimed in a row this one included, is a multiple of 7.
func rewardOf(day, streak int) (Grant, *Grant) {
	if n := len(calendar); day > n {
		day = 4*7 + (day-n-1)%(8*7) + 1
	}
	g := calendar[max(day, 1)-1]
	if streak > 0 && streak%7 == 0 {
		b := Bonus
		return g, &b
	}
	return g, nil
}
