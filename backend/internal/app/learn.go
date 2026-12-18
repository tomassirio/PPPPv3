package app

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/guide"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

var learnOff = guide.LearnCard{T: "learn", Cursor: -1}

// learnLive tracks each Pib's active Move Learning card: when a watched console's move-learning
// state changes, it pushes {"t":"learn", ...} to the Pib's tabs and caches it for /ws/live hello
// so a tab opened mid-prompt shows the card at once. run == 0 with !ml.On clears any shown card
// for pib (console reset or worker disconnect).
func learnLive(runOf func(context.Context, int64) (runs.Run, error), names func(context.Context, int64) (gen3.Names, bool),
	send func(int64, any)) (hook func(context.Context, int64, int64, gen3.MoveLearn), up func(int64) []any) {
	type shown struct {
		run  int64
		ml   gen3.MoveLearn
		card guide.LearnCard
	}
	var mu sync.Mutex
	last := map[int64]shown{}
	cartsByRun := map[int64]int64{}

	up = func(pib int64) []any {
		mu.Lock()
		defer mu.Unlock()
		if s, ok := last[pib]; ok && s.card.On {
			return []any{s.card}
		}
		return nil
	}

	hook = func(ctx context.Context, pib, run int64, ml gen3.MoveLearn) {
		mu.Lock()
		prev, has := last[pib]
		mu.Unlock()

		down := func() {
			if has {
				mu.Lock()
				delete(last, pib)
				mu.Unlock()
				send(pib, learnOff)
			}
		}

		if !ml.On {
			if run == 0 || !has || prev.run == run {
				down()
			}
			return
		}
		if has && prev.run == run && prev.ml == ml {
			return
		}

		cartID, ok := cartsByRun[run]
		if !ok {
			r, err := runOf(ctx, run)
			if err != nil {
				slog.Error("learn card: run", "run", run, "err", err)
				return
			}
			if !r.Active {
				down()
				return
			}
			cartID = r.CartridgeID
			cartsByRun[run] = cartID
		}
		n, ok := names(ctx, cartID)
		if !ok {
			return
		}
		card := guide.BuildMoveLearn(ml, n)
		if !card.On {
			down()
			return
		}
		mu.Lock()
		last[pib] = shown{run: run, ml: ml, card: card}
		mu.Unlock()
		send(pib, card)
	}
	return hook, up
}

// learnQueue runs hook off fleet's WebSocket read loop so DB/cartridge lookups never stall a worker link.
func learnQueue(ctx context.Context, hook func(context.Context, int64, int64, gen3.MoveLearn)) func(int64, int64, gen3.MoveLearn) {
	type msg struct {
		pib, run int64
		ml       gen3.MoveLearn
	}
	q := make(chan msg, 128)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case m := <-q:
				wctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				hook(wctx, m.pib, m.run, m.ml)
				cancel()
			}
		}
	}()
	return func(pib, run int64, ml gen3.MoveLearn) {
		select {
		case q <- msg{pib, run, ml}:
		default:
			slog.Warn("learn queue full: update dropped", "pib", pib, "run", run)
		}
	}
}
