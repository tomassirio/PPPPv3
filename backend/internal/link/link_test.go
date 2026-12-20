package link

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

func TestFourPlayerRoomLifecycle(t *testing.T) {
	var started []int64
	var stopped uint64
	dug := make(chan string, 4)
	s := New(Deps{
		LinkStart: func(pibs []int64) (uint64, error) {
			started = append([]int64(nil), pibs...)
			return 42, nil
		},
		LinkStop: func(id uint64) { stopped = id },
		Dig: func(p int64, kind string) error {
			dug <- fmt.Sprintf("%d %s", p, kind)
			return nil
		},
		Handle: func(p int64) string { return "pib" },
		Side:   func(p int64) string { return "magma" },
	})

	room, err := s.CreateRoom(1, "multi", 4)
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	for _, p := range []int64{2, 3, 4} {
		if _, err := s.JoinRoom(p, room.ID); err != nil {
			t.Fatalf("JoinRoom %d: %v", p, err)
		}
	}
	if _, err := s.JoinRoom(5, room.ID); !errors.Is(err, ErrRoomFull) {
		t.Fatalf("5th player err = %v, want ErrRoomFull", err)
	}

	sess, err := s.StartRoom(1)
	if err != nil {
		t.Fatalf("StartRoom: %v", err)
	}
	if sess.ID != 42 || len(started) != 4 {
		t.Fatalf("session = %+v started = %v", sess, started)
	}
	var digs []string
	for range 4 {
		digs = append(digs, <-dug)
	}
	slices.Sort(digs)
	if strings.Join(digs, ",") != "1 multi,2 multi,3 multi,4 multi" {
		t.Fatalf("dug %v: every member goes to the multi counter", digs)
	}

	s.Unplug(3)
	if stopped != 42 {
		t.Fatalf("stopped = %d, want 42", stopped)
	}
	if st := s.State(1); st.Session != nil {
		t.Fatalf("session still active after unplug: %+v", st.Session)
	}
}

func TestMapInvasionGuardsAndAccept(t *testing.T) {
	spots := map[int64]Spot{
		1: {Map: "route_110", X: 10, Y: 5, Handle: "CAMI", Side: "aqua", Game: gen3.Emerald},
		2: {Map: "route_110", X: 11, Y: 5, Handle: "MATEO", Side: "magma", Game: gen3.Ruby},
		3: {Map: "rustboro_gym", X: 4, Y: 4, Handle: "TITO", Side: "magma", Game: gen3.Ruby},
		4: {Map: "route_110", X: 10, Y: 6, Handle: "SOFI", Side: "aqua", Game: gen3.Sapphire},
	}
	var battled [][2]int64
	nextMode := "ai"
	s := New(Deps{
		Standing: func(p int64) (Spot, bool) { sp, ok := spots[p]; return sp, ok },
		StartInvasion: func(invader, target int64, _, _, _, _ string) (string, error) {
			battled = append(battled, [2]int64{invader, target})
			return nextMode, nil
		},
		Handle: func(p int64) string { return spots[p].Handle },
		Side:   func(p int64) string { return spots[p].Side },
	})

	// Safe zone rejected
	spots[1] = Spot{Map: "rustboro_gym", X: 4, Y: 5, Handle: "CAMI", Side: "aqua"}
	if _, err := s.Invade(1, 3, "battle"); !errors.Is(err, ErrSafeZone) {
		t.Fatalf("gym invasion err = %v, want ErrSafeZone", err)
	}

	// Different map rejected
	spots[1] = Spot{Map: "route_110", X: 10, Y: 5, Handle: "CAMI", Side: "aqua"}
	if _, err := s.Invade(1, 3, "battle"); !errors.Is(err, ErrDifferentMap) {
		t.Fatalf("diff map err = %v, want ErrDifferentMap", err)
	}

	// Same team rejected
	if _, err := s.Invade(1, 4, "battle"); !errors.Is(err, ErrSameSide) {
		t.Fatalf("same side err = %v, want ErrSameSide", err)
	}

	// Distance > 1 rejected
	spots[1] = Spot{Map: "route_110", X: 10, Y: 7, Handle: "CAMI", Side: "aqua"}
	if _, err := s.Invade(1, 2, "battle"); !errors.Is(err, ErrTooFar) {
		t.Fatalf("too far err = %v, want ErrTooFar", err)
	}

	// Busy/not standing rejected
	spots[1] = Spot{Map: "route_110", X: 10, Y: 5, Handle: "CAMI", Side: "aqua"}
	if _, err := s.Invade(1, 999, "battle"); !errors.Is(err, ErrNotStanding) {
		t.Fatalf("busy target err = %v, want ErrNotStanding", err)
	}

	// AI ghost fallback does NOT trigger the 1-hour cooldown
	invAI, err := s.Invade(1, 2, "battle")
	if err != nil || invAI.Mode != "ai" {
		t.Fatalf("AI Invade = %+v, %v", invAI, err)
	}

	// Live PvP succeeds immediately after AI ghost and starts the 1-hour cooldown
	nextMode = "pvp"
	inv, err := s.Invade(1, 2, "battle")
	if err != nil {
		t.Fatalf("PvP Invade: %v", err)
	}
	if inv.Status != "active" || inv.Mode != "pvp" || inv.Map != "route_110" || len(battled) != 2 {
		t.Fatalf("inv = %+v battled = %v", inv, battled)
	}

	// 1-hour cooldown prevents immediate re-invasion in either direction after live PvP
	if _, err := s.Invade(1, 2, "battle"); !errors.Is(err, ErrCooldown) {
		t.Fatalf("re-invade target err = %v, want ErrCooldown", err)
	}
	if _, err := s.Invade(2, 1, "battle"); !errors.Is(err, ErrCooldown) {
		t.Fatalf("re-invade invader err = %v, want ErrCooldown", err)
	}
	if s.CooldownUntil(2).IsZero() || s.CooldownUntil(1).IsZero() {
		t.Fatalf("expected non-zero cooldown for both participants")
	}

	var resets []int64
	s.deps.Broadcast = func(v any) {
		if m, ok := v.(map[string]any); ok && m["t"] == "cooldown_reset" {
			if p, ok := m["pib"].(int64); ok {
				resets = append(resets, p)
			}
		}
	}

	// Admin reset clears cooldown for one or all Pibs and broadcasts to all clients
	s.ResetCooldown(2)
	if !s.CooldownUntil(2).IsZero() || s.CooldownUntil(1).IsZero() {
		t.Fatalf("expected only pib 2 cooldown cleared")
	}
	s.ResetCooldown(0)
	if !s.CooldownUntil(1).IsZero() {
		t.Fatalf("expected all cooldowns cleared")
	}
	if len(resets) != 2 || resets[0] != 2 || resets[1] != 0 {
		t.Fatalf("cooldown_reset broadcasts = %v, want [2 0]", resets)
	}
}

func TestObserveWhereAwardsInvasionWinner(t *testing.T) {
	spots := map[int64]Spot{
		1: {Map: "route_110", Group: 0, Num: 25, X: 10, Y: 5, Handle: "CAMI", Side: "aqua", Game: gen3.Emerald},
		2: {Map: "route_110", Group: 0, Num: 25, X: 10, Y: 6, Handle: "TOMAS", Side: "magma", Game: gen3.Emerald},
	}
	var winners []int64
	var unplugged []int64
	s := New(Deps{
		Standing:      func(p int64) (Spot, bool) { sp, ok := spots[p]; return sp, ok },
		StartInvasion: func(invader, target int64, _, _, _, _ string) (string, error) { return "pvp", nil },
		LinkStopPib:   func(pib int64) { unplugged = append(unplugged, pib) },
		AwardInvasion: func(winnerPib int64, _ gen3.Game, _, _ int8, _ Invasion) {
			winners = append(winners, winnerPib)
		},
	})
	if s.Battling(1) {
		t.Fatal("battling before the invasion")
	}
	if _, err := s.Invade(1, 2, "battle"); err != nil {
		t.Fatalf("Invade: %v", err)
	}
	if !s.Battling(1) || !s.Battling(2) || s.Battling(3) {
		t.Fatal("not battling during the invasion")
	}
	// Still in overworld: stale battleOutcome ignored
	s.ObserveWhere(1, true, gen3.BattleOutcomeWon)
	if len(winners) != 0 || len(unplugged) != 0 {
		t.Fatalf("awarded/unplugged before battle started: winners=%v unplugged=%v", winners, unplugged)
	}
	// Entered battle, then pib 1 lost -> pib 2 wins (settled once, still linked until overworld)
	s.ObserveWhere(1, false, 0)
	s.ObserveWhere(1, false, gen3.BattleOutcomeLost)
	s.ObserveWhere(2, false, gen3.BattleOutcomeWon)
	if len(winners) != 1 || winners[0] != 2 || len(unplugged) != 0 {
		t.Fatalf("winners = %v, unplugged = %v, want [2] and []", winners, unplugged)
	}
	// Winner (pib 2) has no cooldown; loser (pib 1) stays on the 1-hour cooldown
	if !s.CooldownUntil(2).IsZero() {
		t.Fatalf("expected winner pib 2 cooldown cleared")
	}
	if s.CooldownUntil(1).IsZero() {
		t.Fatalf("expected loser pib 1 to remain on cooldown")
	}
	// Returning to overworld unplugs the virtual link cable so 4x works again
	s.ObserveWhere(1, true, gen3.BattleOutcomeLost)
	if len(unplugged) != 1 || unplugged[0] != 1 {
		t.Fatalf("unplugged = %v, want [1]", unplugged)
	}
	if s.Battling(1) || s.Battling(2) {
		t.Fatal("still battling after the invasion")
	}
	// A battle whose end is never seen stops counting after battleCap.
	s.ResetCooldown(0)
	if _, err := s.Invade(1, 2, "battle"); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	s.now = func() time.Time { return now.Add(battleCap + time.Minute) }
	if s.Battling(1) {
		t.Fatal("battling forever")
	}
}

func TestInvites(t *testing.T) {
	sent := map[int64][]map[string]any{}
	online := map[int64]bool{1: true, 2: true, 3: true}
	now := time.Unix(1_800_000_000, 0)
	s := New(Deps{
		Handle: func(p int64) string { return "pib" + strconv.FormatInt(p, 10) },
		Side:   func(p int64) string { return "aqua" },
		Online: func(p int64) bool { return online[p] },
		Send:   func(p int64, v any) { sent[p] = append(sent[p], v.(map[string]any)) },
	})
	s.now = func() time.Time { return now }

	if _, err := s.Invite(1, 2); !errors.Is(err, ErrNotInRoom) {
		t.Fatalf("invite without a room: %v", err)
	}
	room, _ := s.CreateRoom(1, "multi", 4)
	if _, err := s.Invite(1, 4); !errors.Is(err, ErrOffline) {
		t.Fatalf("offline: %v", err)
	}
	if _, err := s.Invite(1, 1); !errors.Is(err, ErrSelfTarget) {
		t.Fatalf("self: %v", err)
	}
	inv, err := s.Invite(1, 2)
	if err != nil || inv.Kind != "multi" || inv.FromHandle != "pib1" || inv.ToHandle != "pib2" || len(sent[2]) != 1 {
		t.Fatalf("invite = %+v, %v, sent %v", inv, err, sent[2])
	}
	if st := s.State(2); len(st.Invites) != 1 || st.Invites[0].ID != inv.ID {
		t.Fatalf("state invites = %+v", st.Invites)
	}
	if _, err := s.RespondInvite(3, inv.ID, true); !errors.Is(err, ErrInviteGone) {
		t.Fatalf("someone else's invite: %v", err)
	}
	r, err := s.RespondInvite(2, inv.ID, true)
	if err != nil || r == nil || len(r.Members) != 2 || r.ID != room.ID {
		t.Fatalf("accept = %+v, %v", r, err)
	}
	if last := sent[1][len(sent[1])-1]; last["t"] != "link_invite_reply" || last["accepted"] != true {
		t.Fatalf("reply to host = %v", last)
	}
	if _, err := s.Invite(1, 2); !errors.Is(err, ErrBusy) {
		t.Fatalf("invite a member: %v", err)
	}

	// A second member can invite too; an unanswered invite lapses after a minute.
	inv3, err := s.Invite(2, 3)
	if err != nil {
		t.Fatalf("member invites: %v", err)
	}
	now = now.Add(inviteTTL)
	if _, err := s.RespondInvite(3, inv3.ID, true); !errors.Is(err, ErrInviteGone) {
		t.Fatalf("expired: %v", err)
	}
	if st := s.State(3); len(st.Invites) != 0 {
		t.Fatalf("expired invite still listed: %+v", st.Invites)
	}

	// Declining tells the sender and joins nothing.
	inv3, _ = s.Invite(1, 3)
	if r, err := s.RespondInvite(3, inv3.ID, false); err != nil || r != nil {
		t.Fatalf("decline = %+v, %v", r, err)
	}
	if st := s.State(3); st.Room != nil {
		t.Fatalf("declined but in room %+v", st.Room)
	}
}

func TestLinkWaitsForFreePibs(t *testing.T) {
	free := map[int64]bool{1: true, 2: true}
	s := New(Deps{
		LinkStart: func(pibs []int64) (uint64, error) { return 7, nil },
		Handle:    func(p int64) string { return "pib" + strconv.FormatInt(p, 10) },
		Locate:    func(p int64) (Spot, bool, bool) { f, ok := free[p]; return Spot{}, f, ok },
	})
	room, _ := s.CreateRoom(1, "trade", 2)

	free[2] = false // in a battle
	if _, err := s.JoinRoom(2, room.ID); !errors.Is(err, ErrNotStanding) || err.Error() != "finish your battle, menu or dialogue first" {
		t.Fatalf("busy joiner: %v", err)
	}
	if _, err := s.JoinRoom(3, room.ID); !errors.Is(err, ErrNotStanding) {
		t.Fatalf("Game Boy off: %v", err)
	}
	free[2] = true
	if _, err := s.JoinRoom(2, room.ID); err != nil {
		t.Fatalf("free joiner: %v", err)
	}

	free[2] = false // a dialogue started while waiting
	if _, err := s.StartRoom(1); !errors.Is(err, ErrNotStanding) || err.Error() != "pib2 is in a battle, a menu or a dialogue" {
		t.Fatalf("plug with a busy member: %v", err)
	}
	if st := s.State(1); st.Room == nil || st.Session != nil {
		t.Fatalf("room should stay waiting: %+v", st)
	}
	free[2] = true
	if _, err := s.StartRoom(1); err != nil {
		t.Fatalf("plug: %v", err)
	}
}

func TestReadyOf(t *testing.T) {
	flags := make([]byte, 0x120)
	set := func(n int) { flags[n/8] |= 1 << (n % 8) }
	set(0x861) // Emerald FLAG_SYS_POKEDEX_GET
	set(0x818) // Ruby/Sapphire FLAG_VISITED_MAUVILLE_CITY: not Emerald's
	snap := gen3.Snapshot{Flags: flags, Party: []gen3.Mon{{HeldItem: itemEnigmaBerry}, {Egg: true}}}
	if r := ReadyOf(gen3.Emerald, snap); !r.Pokedex || r.Mauville || r.Party != 2 || !r.Enigma {
		t.Fatalf("emerald = %+v", r)
	}
	if r := ReadyOf(gen3.Ruby, snap); r.Pokedex || !r.Mauville {
		t.Fatalf("ruby = %+v", r)
	}
}

func TestCableClubRefusals(t *testing.T) {
	s := New(Deps{
		LinkStart: func(pibs []int64) (uint64, error) { return 9, nil },
		Handle:    func(p int64) string { return "pib" + strconv.FormatInt(p, 10) },
	})
	ok := Ready{Game: gen3.Emerald, Pokedex: true, Mauville: true, Party: 3}
	s.Observe(1, ok)

	s.Observe(2, Ready{Game: gen3.Emerald, Party: 3}) // no Pokédex yet
	if _, err := s.CreateRoom(2, "battle", 2); err == nil || err.Error() != "the Cable Club opens once you have the Pokédex" {
		t.Fatalf("no dex: %v", err)
	}
	s.Observe(2, Ready{Game: gen3.Ruby, Mauville: true, Party: 1}) // Ruby's Record Corner asks only Mauville
	if _, err := s.CreateRoom(2, "mix", 4); err != nil {
		t.Fatalf("ruby record corner: %v", err)
	}
	s.LeaveRoom(2)

	room, _ := s.CreateRoom(1, "trade", 2)
	s.Observe(2, Ready{Game: gen3.Ruby, Pokedex: true, Party: 1})
	if _, err := s.JoinRoom(2, room.ID); err == nil || err.Error() != "you need two Pokémon to trade" {
		t.Fatalf("one Pokémon: %v", err)
	}
	s.Observe(2, Ready{Game: gen3.Ruby, Pokedex: true, Party: 2})
	if _, err := s.JoinRoom(2, room.ID); err != nil {
		t.Fatalf("join: %v", err)
	}
	s.Observe(2, Ready{Game: gen3.Ruby, Pokedex: true, Party: 2, Enigma: true}) // picked one up while waiting
	if _, err := s.StartRoom(1); !errors.Is(err, ErrNotStanding) || err.Error() != "pib2 holds an Enigma Berry, which can't be traded" {
		t.Fatalf("plug with an Enigma Berry: %v", err)
	}
	s.LeaveRoom(2)
	s.LeaveRoom(1)

	multi, _ := s.CreateRoom(1, "multi", 4)
	if _, err := s.JoinRoom(2, multi.ID); err == nil || err.Error() != "Multi Battles need Pokémon Emerald" {
		t.Fatalf("ruby in a multi: %v", err)
	}
}

func TestInviteNeedsAReadyGame(t *testing.T) {
	s := New(Deps{Handle: func(p int64) string { return "pib" + strconv.FormatInt(p, 10) }, Side: func(int64) string { return "aqua" }})
	s.Observe(2, Ready{Game: gen3.Emerald, Party: 3})                // no Pokédex
	s.Observe(3, Ready{Game: gen3.Emerald, Pokedex: true, Party: 3}) // ready
	if _, err := s.CreateRoom(1, "trade", 2); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Invite(1, 2); !errors.Is(err, ErrNotStanding) || err.Error() != "pib2 doesn't have the Pokédex yet" {
		t.Fatalf("invite without a Pokédex: %v", err)
	}
	if _, err := s.Invite(1, 3); err != nil {
		t.Fatalf("invite a ready Pib: %v", err)
	}
	if u := s.State(1).Unready; len(u) != 1 || u[2] != "doesn't have the Pokédex yet" {
		t.Fatalf("unready = %v", u)
	}
}
