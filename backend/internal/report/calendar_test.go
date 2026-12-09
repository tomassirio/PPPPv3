package report

import (
	"slices"
	"testing"
)

func TestPlan(t *testing.T) {
	if p := plan(planWeeks, planSeed); !slices.Equal(p, calendar) || len(p) != 210 {
		t.Fatal("the plan is not the same twice")
	}
	if slices.Equal(plan(planWeeks, 7), calendar) {
		t.Fatal("the seed changes nothing")
	}
	in := func(g Grant, pool []Grant) bool {
		return slices.ContainsFunc(pool, func(p Grant) bool {
			return p.Qty == g.Qty && (p.Item == g.Item || p.Item == stone && slices.Contains(stones, g.Item))
		})
	}
	if calendar[0] != grant(pokeBall, 5) {
		t.Errorf("day 1 = %+v, want the welcome's 5 Poké Balls", calendar[0])
	}
	for w := 1; w <= planWeeks; w++ {
		days := calendar[(w-1)*7 : w*7]
		for i, g := range days[:5] {
			if !in(g, common[phase(w, 3, 8)]) || slices.Contains(days[:i], g) {
				t.Errorf("week %d day %d = %+v: not a new one from its common pool", w, i+1, g)
			}
		}
		if w >= 3 && (!in(days[5], rare[phase(w, 8, 1<<30)]) || days[5].Item == days[4].Item) {
			t.Errorf("week %d day 6 = %+v", w, days[5])
		}
		i := w - 1
		if w > len(weekly) {
			i = 4 + (w-len(weekly)-1)%8
		}
		if !in(days[6], weekly[i:i+1]) {
			t.Errorf("week %d day 7 = %+v, want %+v", w, days[6], weekly[i])
		}
		for _, g := range days {
			if g.Name == "" || g.Qty < 1 {
				t.Errorf("week %d: %+v has no name", w, g)
			}
		}
	}
	if calendar[5] != grant(greatBall, 5) || calendar[12] != grant(ultraBall, 5) {
		t.Errorf("day 6 of weeks 1 and 2 = %+v, %+v", calendar[5], calendar[12])
	}
}

func TestRewardOf(t *testing.T) {
	if g, b := rewardOf(1, 1); g != calendar[0] || b != nil {
		t.Errorf("day 1 = %+v %+v", g, b)
	}
	if _, b := rewardOf(9, 7); b == nil || *b != Bonus {
		t.Errorf("a 7-tick streak: no bonus")
	}
	if _, b := rewardOf(14, 6); b != nil {
		t.Errorf("day 14 on a 6-tick streak: bonus %+v", b)
	}
	// Past the plan: weeks 5–12 again.
	if g, _ := rewardOf(211, 1); g != calendar[28] {
		t.Errorf("day 211 = %+v, want week 5's day 1 %+v", g, calendar[28])
	}
	if g, _ := rewardOf(211+56, 1); g != calendar[28] {
		t.Errorf("day 267 = %+v, want week 5's day 1 again", g)
	}
}
