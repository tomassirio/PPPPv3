package app

import (
	"context"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/guide"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

func TestLearnLive(t *testing.T) {
	names := gen3.Names{
		Species: make([]string, 300),
		Types:   make([][2]uint8, 300),
		Moves:   make([]gen3.Move, 360),
	}
	names.Species[283] = "Mudkip"
	names.Types[283] = [2]uint8{gen3.TypeWater, gen3.TypeWater}
	names.Moves[33] = gen3.Move{Name: "Tackle", Type: gen3.TypeNormal, Power: 35, Accuracy: 95, PP: 35}
	names.Moves[55] = gen3.Move{Name: "Water Gun", Type: gen3.TypeWater, Power: 40, Accuracy: 100, PP: 25}

	var sent []guide.LearnCard
	hook, up := learnLive(
		func(context.Context, int64) (runs.Run, error) {
			return runs.Run{ID: 10, PibID: 7, CartridgeID: 3, Active: true}, nil
		},
		func(context.Context, int64) (gen3.Names, bool) { return names, true },
		func(_ int64, v any) { sent = append(sent, v.(guide.LearnCard)) },
	)

	ctx := context.Background()
	// Off when nothing shown -> sends nothing
	hook(ctx, 7, 10, gen3.MoveLearn{})
	if len(sent) != 0 || len(up(7)) != 0 {
		t.Fatalf("initial off sent %+v", sent)
	}

	// Open asking prompt -> sends card and caches in up()
	ml := gen3.MoveLearn{
		On:      true,
		Phase:   "asking",
		NewMove: 55,
		Cursor:  -1,
		Mon:     gen3.LearnMon{Species: 283, Dex: 258, Level: 12, Moves: [4]uint16{33}},
	}
	hook(ctx, 7, 10, ml)
	if len(sent) != 1 || !sent[0].On || sent[0].Phase != "asking" || sent[0].NewMove.Name != "Water Gun" || !sent[0].NewMove.STAB {
		t.Fatalf("after open = %+v", sent)
	}
	if len(up(7)) != 1 {
		t.Fatalf("up(7) = %+v", up(7))
	}

	// Duplicate state -> no resend
	hook(ctx, 7, 10, ml)
	if len(sent) != 1 {
		t.Fatalf("duplicate sent %d times", len(sent))
	}

	// Transition to choosing & move cursor -> sends update
	ml.Phase, ml.Cursor = "choosing", 0
	hook(ctx, 7, 10, ml)
	if len(sent) != 2 || sent[1].Phase != "choosing" || sent[1].Cursor != 0 {
		t.Fatalf("after choosing = %+v", sent)
	}

	// Close -> sends learnOff and clears up()
	hook(ctx, 7, 10, gen3.MoveLearn{})
	if len(sent) != 3 || sent[2].On || len(up(7)) != 0 {
		t.Fatalf("after close = %+v, up=%+v", sent, up(7))
	}
}
