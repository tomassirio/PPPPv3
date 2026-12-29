package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

// Progress is what a Progress message carries: the payload of Fleet.OnProgress.
type Progress struct {
	Run      int64
	Snapshot gen3.Snapshot
	Events   []gen3.Event
	Active   bool
}

// Where is a Where message's payload: the run's player position (Fleet.OnWhere).
type Where struct {
	Run int64
	gen3.Where
}

// Learn is a Learn message's payload: the run's live move-learning screen (Fleet.OnLearn).
type Learn struct {
	Run int64
	gen3.MoveLearn
}

// AdminAsk is an Admin message's payload, AdminAnswer an Answer's (Err: the error's text).
type AdminAsk struct {
	Op           string // list, info, restart, reset, snapshots, restore, end, close, save, sav, recart, gift, mon, vet, dex, party, invade, pvp, nuzlocke, block, dig, switch
	Cart         *Cart  // recart
	Run, Stamp   int64
	Item, Qty    uint16                    // gift
	Species      uint16                    // mon: National Dex number
	Level        uint8                     // mon
	Gone         []gen3.Key                // nuzlocke
	Used         []uint8                   // block: region map sections whose encounter is used
	Allow        uint32                    // block: the area encounter's personality
	Kind         string                    // dig: trade, battle, multi or mix
	Sprites      []string                  // dig: every player's sprite, in the cable's slot order
	Invasion     *InvasionSpec             // invade
	PvPPlayers   []gen3.LinkPlayerIdentity // pvp
	PvPSlot      uint16                    // pvp: 0 = invader/master, 1 = target/slave
	PvPFoeSprite string                    // pvp: opponent's custom sprite id (empty = default Brendan/May)
	Vet          *gen3.Foreign             // vet: a veteran's Pokémon
	PID          uint32                    // switch: the personality of who goes out
	Seen, Caught []byte                    // dex: a veteran Pokédex, bit n-1 = National Dex n
}
type AdminAnswer struct {
	Err  string
	Data json.RawMessage
}

func (f *Fleet) admin(pib int64, a AdminAsk) AdminAnswer {
	var data any
	var err error
	switch a.Op {
	case "list":
		data = f.List()
	case "restart":
		err = f.Restart(pib)
	case "reset":
		err = f.Reset(pib)
	case "snapshots":
		data = f.Snapshots(pib, a.Run)
	case "restore":
		err = f.Restore(pib, a.Run, a.Stamp)
	case "end":
		f.End(pib, "You switched cartridge")
	case "close":
		f.End(pib, "An admin closed your Game Boy: play again to pick up where you were")
	case "save":
		err = f.Save(pib)
	case "sav":
		data, err = f.Sav(pib, a.Run)
	case "info":
		data = Info()
	case "recart":
		if a.Cart == nil || a.Cart.PibID != pib {
			err = fmt.Errorf("missing cart")
		} else {
			err = f.Recart(*a.Cart)
		}
	case "gift":
		err = f.Gift(pib, a.Item, a.Qty)
	case "mon":
		err = f.GiftMon(pib, a.Species, a.Level)
	case "hmditto":
		err = f.GiftHMDitto(pib)
	case "vet":
		if a.Vet == nil {
			err = fmt.Errorf("missing pokémon")
		} else {
			err = f.GiftVet(pib, *a.Vet)
		}
	case "dex":
		err = f.GiftDex(pib, a.Seen, a.Caught)
	case "party":
		data, err = f.LiveParty(pib)
	case "details":
		data, err = f.PartyDetails(pib)
	case "nuzlocke":
		data, err = f.Nuzlocke(pib, a.Gone)
	case "block":
		err = f.CatchBlock(pib, a.Used, a.Allow)
	case "invade":
		if a.Invasion == nil {
			err = fmt.Errorf("missing invasion spec")
		} else {
			err = f.InjectInvasion(pib, *a.Invasion)
		}
	case "dig":
		err = f.Dig(pib, a.Kind, a.Sprites)
	case "switch":
		err = f.Switch(pib, a.PID)
	case "pvp":
		err = f.InjectPvPBattle(pib, a.PvPSlot, a.PvPFoeSprite, a.PvPPlayers)
	default:
		err = fmt.Errorf("unknown admin op %q", a.Op)
	}
	var ans AdminAnswer
	if err != nil {
		ans.Err = err.Error()
	}
	ans.Data, _ = json.Marshal(data)
	return ans
}

// Link connects to the brain's worker socket at url and serves it until ctx ends; it sets
// OnProgress, OnWhere, OnReplay and OnStill, so call it before the first Watch. When the link goes, every console is parked (a
// state each) before it connects again: the brain places those Pibs anew, so none runs twice.
func (f *Fleet) Link(ctx context.Context, url, secret string) {
	var cur atomic.Pointer[websocket.Conn]
	f.OnProgress = func(run int64, s gen3.Snapshot, ev []gen3.Event, active bool) {
		ws := cur.Load()
		if ws == nil {
			return // between links: the next snapshot comes within progressEvery
		}
		p, _ := json.Marshal(Progress{run, s, ev, active})
		wctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		_ = ws.Write(wctx, websocket.MessageBinary, wire.Pack(wire.Progress, 0, p))
	}
	f.OnWhere = func(pib, run int64, w gen3.Where) {
		ws := cur.Load()
		if ws == nil {
			return // between links: the next read sends it again
		}
		p, _ := json.Marshal(Where{run, w})
		wctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		_ = ws.Write(wctx, websocket.MessageBinary, wire.Pack(wire.Where, pib, p))
	}
	f.OnLearn = func(pib, run int64, l gen3.MoveLearn) {
		ws := cur.Load()
		if ws == nil {
			return
		}
		p, _ := json.Marshal(Learn{run, l})
		wctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		_ = ws.Write(wctx, websocket.MessageBinary, wire.Pack(wire.Learn, pib, p))
	}
	f.OnStill = func(pib int64, png []byte) {
		ws := cur.Load()
		if ws == nil {
			return // between links: the brain keeps the one before
		}
		wctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		_ = ws.Write(wctx, websocket.MessageBinary, wire.Pack(wire.Still, pib, png))
	}
	f.OnReplay = func(pib int64, gif []byte) {
		ws := cur.Load()
		if ws == nil {
			return // between links: that replay is lost, the stain shows without one
		}
		wctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		_ = ws.Write(wctx, websocket.MessageBinary, wire.Pack(wire.Replay, pib, gif))
	}
	f.OnLinkMsg = func(pib int64, payload []byte) {
		ws := cur.Load()
		if ws == nil {
			return
		}
		wctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		_ = ws.Write(wctx, websocket.MessageBinary, wire.Pack(wire.LinkMsg, pib, payload))
	}
	for {
		err := f.serve(ctx, url, secret, &cur)
		stop, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		f.Stop(stop)
		cancel()
		if ctx.Err() != nil {
			return
		}
		slog.Warn("brain link lost: consoles parked", "err", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

// serve is one link: the brain's interest in a Pib is one local Viewer (Watch makes it, Unwatch
// closes it), whose messages go up as they are.
func (f *Fleet) serve(ctx context.Context, url, secret string, cur *atomic.Pointer[websocket.Conn]) error {
	ws, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: http.Header{"Authorization": {"Bearer " + secret}}})
	if err != nil {
		return err
	}
	defer ws.CloseNow()
	ws.SetReadLimit(64 << 20) // a Watch carries the ROM
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	cur.Store(ws)
	defer cur.Store(nil)
	slog.Info("brain link up", "url", url)

	var mu sync.Mutex
	watching := map[int64]*Viewer{} // by Pib
	defer func() {
		mu.Lock()
		defer mu.Unlock()
		for pib, v := range watching {
			delete(watching, pib)
			v.Close()
		}
	}()
	go func() { // a dead brain is noticed within 15 s, not at a TCP timeout
		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(10 * time.Second):
			}
			pctx, done := context.WithTimeout(ctx, 5*time.Second)
			err := ws.Ping(pctx)
			done()
			if err != nil {
				cancel()
				return
			}
		}
	}()
	pump := func(pib int64, v *Viewer) {
		for m := range v.C {
			if ws.Write(ctx, websocket.MessageBinary, wire.Pack(m.Kind, pib, m.Payload)) != nil {
				cancel()
			}
		}
		mu.Lock()
		ours := watching[pib] == v // closed by the fleet, not by Unwatch or the link's end
		if ours {
			delete(watching, pib)
		}
		mu.Unlock()
		if ours {
			_ = ws.Write(ctx, websocket.MessageBinary, wire.Pack(wire.Dropped, pib, []byte(v.reason)))
		}
	}

	for {
		_, b, err := ws.Read(ctx)
		if err != nil {
			return err
		}
		k, pib, p, err := wire.Unpack(b)
		if err != nil {
			return err
		}
		mu.Lock()
		v := watching[pib]
		switch k {
		case wire.Watch:
			var cart Cart
			if err := json.Unmarshal(p, &cart); err != nil {
				mu.Unlock()
				return fmt.Errorf("watch: %w", err)
			}
			if v != nil {
				delete(watching, pib)
				v.Close()
			}
			v = f.Watch(cart)
			watching[pib] = v
			go pump(pib, v)
		case wire.KeyFrame:
			if v != nil {
				v.KeyFrame()
			}
		case wire.Press:
			if v != nil && len(p) > 0 {
				v.Press(string(p[1:]), p[0] == 1)
			}
		case wire.Looks:
			var looks map[string]string
			if err := json.Unmarshal(p, &looks); err != nil {
				mu.Unlock()
				return fmt.Errorf("looks: %w", err)
			}
			f.SetLooks(looks)
		case wire.Admin:
			var a AdminAsk
			if err := json.Unmarshal(p, &a); err != nil {
				mu.Unlock()
				return fmt.Errorf("admin: %w", err)
			}
			go func() { // a Restore writes states: the link keeps going meanwhile
				b, _ := json.Marshal(f.admin(pib, a))
				_ = ws.Write(ctx, websocket.MessageBinary, wire.Pack(wire.Answer, pib, b))
			}()
		case wire.Unwatch:
			if v != nil {
				delete(watching, pib)
				v.Close()
			}
		case wire.LinkPlug, wire.LinkUnplug, wire.LinkMsg:
			f.SendLink(pib, k, p)
		case wire.Poke:
			f.SendPoke(pib, p)
		}
		mu.Unlock()
	}
}
