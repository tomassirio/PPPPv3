package worker

import (
	"bytes"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// PartySnapshot is a live party read from a running console's RAM (used for map invasions).
type PartySnapshot struct {
	Party    []gen3.Mon              `json:"party"`
	Gender   uint8                   `json:"gender"`
	Identity gen3.LinkPlayerIdentity `json:"identity"`
}

// InvasionSpec is the opponent data injected into a console's Secret Base slot to launch an
// immediate overworld battle.
type InvasionSpec struct {
	FoeName      string     `json:"foeName"`
	FoeGender    uint8      `json:"foeGender"`
	FoeTrainerID uint16     `json:"foeTrainerId"`
	FoeParty     []gen3.Mon `json:"foeParty"`
}

// LiveParty reads pib's current overworld party from RAM while holding the console between frames.
func (f *Fleet) LiveParty(pib int64) (PartySnapshot, error) {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return PartySnapshot{}, ErrNotRunning
	}
	r, known := gen3.Identify(c.cart.ROM)
	if !known {
		return PartySnapshot{}, ErrNotNow
	}
	var out PartySnapshot
	err := ErrNotNow
	c.hold(func() {
		party, ok := gen3.ReadLiveParty(r.Game, c.peek)
		if !ok {
			return
		}
		var gender uint8
		if w, wok := gen3.ReadWhere(r, c.peek); wok {
			gender = w.Gender
		}
		id, _ := gen3.ReadLinkPlayerIdentity(r.Game, c.peek)
		out = PartySnapshot{Party: party, Gender: gender, Identity: id}
		err = nil
	})
	return out, err
}

// PartyDetails reads pib's party from RAM with everything its stat card shows (gen3.ReadPartyDetails).
func (f *Fleet) PartyDetails(pib int64) ([]gen3.BattleMon, error) {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return nil, ErrNotRunning
	}
	r, known := gen3.Identify(c.cart.ROM)
	if !known {
		return nil, ErrNotNow
	}
	var out []gen3.BattleMon
	err := ErrNotNow
	c.hold(func() {
		if mons, ok := gen3.ReadPartyDetails(r, c.cart.ROM, c.peek); ok {
			out, err = mons, nil
		}
	})
	return out, err
}

// InjectInvasion writes an opponent's Secret Base record + 28-byte RAM script and activates
// sGlobalScriptContext so pib's console immediately starts a trainer battle on the next frame.
func (f *Fleet) InjectInvasion(pib int64, spec InvasionSpec) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return ErrNotRunning
	}
	r, known := gen3.Identify(c.cart.ROM)
	if !known {
		return ErrNotNow
	}
	err := ErrNotNow
	c.hold(func() {
		w, ok := gen3.ReadWhere(r, c.peek)
		if !ok || !w.OW || !w.Free {
			return
		}
		ws, ok := gen3.InvasionBattleWrites(r.Game, c.peek, spec.FoeName, spec.FoeGender, spec.FoeTrainerID, spec.FoeParty)
		if !ok {
			return
		}
		c.poke(ws)
		if !bytes.Equal(c.peek(ws[0].Addr, uint32(len(ws[0].Data))), ws[0].Data) {
			return
		}
		err = nil
	})
	return err
}

// InjectPvPBattle transitions pib's idle overworld console directly into a real 2-player
// BATTLE_TYPE_LINK PvP battle (CB2_InitBattle) over its active SIO_MULTI link cable.
func (f *Fleet) InjectPvPBattle(pib int64, localSlot uint16, foeSprite string, players []gen3.LinkPlayerIdentity) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return ErrNotRunning
	}
	r, known := gen3.Identify(c.cart.ROM)
	if !known {
		return ErrNotNow
	}
	err := ErrNotNow
	c.hold(func() {
		w, ok := gen3.ReadWhere(r, c.peek)
		if !ok || !w.OW || !w.Free {
			return
		}
		ws, ok := gen3.PvPBattleWrites(r.Game, c.peek, localSlot, players...)
		if !ok {
			return
		}
		if oppWrites := gen3.PvPOpponentSpriteWrites(r, foeSprite); len(oppWrites) > 0 {
			ws = append(oppWrites, ws...)
		}
		c.poke(ws)
		last := ws[len(ws)-1]
		if !bytes.Equal(c.peek(last.Addr, uint32(len(last.Data))), last.Data) {
			return
		}
		err = nil
	})
	if err == nil {
		go c.healAfterBattle(r, time.Second, 20*time.Minute)
	}
	return err
}

// healAfterBattle heals the party (gen3.HealWrites) once the battle just launched is over and the
// player stands free on the overworld again, as an AI invasion's script does: a live PvP battle
// returns through CB2_ReturnToField and gives nothing back, so its fainted would stay at 0 HP.
// It looks every `every` and gives up after `within` (a console parked or stopped meanwhile).
func (c *console) healAfterBattle(r gen3.ROM, every, within time.Duration) {
	tick := time.NewTicker(every)
	defer tick.Stop()
	give := time.After(within)
	fought, healed := false, false
	for !healed {
		select {
		case <-c.stop:
			return
		case <-give:
			return
		case <-tick.C:
		}
		// Peeks between frames, unpaused (as watchWhere): a hold every second stalled one end of the
		// live link battle and both games fell to "Communication error".
		w, ok := gen3.ReadWhere(r, c.peek)
		switch {
		case !ok:
		case !w.OW:
			fought = true
		case fought && w.Free:
			c.hold(func() {
				if w, ok := gen3.ReadWhere(r, c.peek); ok && w.Free {
					if ws, ok := gen3.HealWrites(r.Game, c.peek); ok {
						c.poke(ws)
						healed = true
					}
				}
			})
		}
	}
}
