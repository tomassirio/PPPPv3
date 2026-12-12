# Battle advice (roadmap 5, part 2)

During a battle a Rookie sees, beside the screen, how well each of their moves works against each
opponent, and in a wild battle whether the opponent is new for their Pokédex. Rookie only, with an
on/off switch (on by default). Builds on What now? (`2026-12-12-what-now-design.md`, PR #51).
Canvas `ModeRookieDesk`: "Water Gun vs Geodude: super effective ×4". RAM facts and sources:
`2026-12-12-battle-ram-notes.md` (pret symbol files; not yet read from a live mGBA).

Decided with the user 2026-12-12: move matchups plus "worth catching" (no switch advice, no "types
you have learned"); Rookie only; Rookies can turn it off; the brain works it out.

## Reading the battle (gen3)

`gen3.ReadBattle(g Game, read func(addr, n uint32) []byte) (Battle, bool)`, called by the worker with
the snapshot every second, put on `Snapshot.Battle`; `ok` false (in a battle, not at the choosing
point, or a short read) means the worker keeps the last one:

```go
type Battle struct {
	On     bool
	Wild   bool          // BATTLE_TYPE_TRAINER (0x08) clear
	Mons   []BattleMon   // battlers present: not absent, hp above 0
}
type BattleMon struct {
	Foe     bool         // gBattlerPositions[i] & 1
	Species uint16       // internal species id
	Types   [2]uint8     // type1, type2 (equal when single-typed)
	Moves   [4]uint16    // the player's battlers only; zeros for foes
}
```

| | R/S (every revision) | Emerald |
|---|---|---|
| gMain.inBattle (bit 0x02) | 0x03001BAD | 0x030026F9 |
| gBattleTypeFlags (u32) | 0x020239F8 | 0x02022FEC |
| gBattlersCount (u8) | 0x02024A68 | 0x0202406C |
| gBattlerPositions (u8[4]) | 0x02024A72 | 0x02024076 |
| gBattleMons (4 × 0x58) | 0x02024A80 | 0x02024084 |
| gAbsentBattlerFlags (u8) | 0x02024C0C | 0x02024210 |
| gBattleMainFunc (u32) | 0x030042D4 | 0x03005D04 |
| HandleTurnActionSelectionState | 0x08012324 | 0x0803BE74 |

BattlePokemon: species +0x00 (u16), moves +0x0C (4 × u16), type1 +0x21, type2 +0x22, hp +0x28 (u16).

- gBattleMons holds the previous battle's data while the transition plays. A battle's data counts as
  valid from the first read where `gBattleMainFunc == HandleTurnActionSelectionState | 1` (the
  player choosing an action) until `inBattle` clears; the worker keeps the last valid `Battle` in
  between (later turns re-read it at each choosing point, so a switch-in or a learned move shows).
- Safari battles (type bit 0x80): the player's battler is empty: Mons holds only the foe.
- Link battles (0x02) and special ones: `On` false (not the Rookie's to be advised on). Special:
  Wally's tutorial 0x200 in every revision; in Emerald also Battle Palace 1<<17, Pyramid 1<<21,
  in-game partner 1<<22, recorded 1<<24 (R/S's flag set ends at 1<<14, so those bits mean nothing
  there; checked against pret `include/constants/battle.h` of both repos).
- `gen3.Diff` emits no event for a battle (events are stored forever and count as "played"): the
  worker's `watchGame` reports progress whenever `Battle` changed, so advice goes out at once
  instead of within 30 s.

## Type chart (gen3)

`gen3.Effect(attack uint8, defend [2]uint8) float64`: the Gen 3 chart hardcoded (types 0–17, Mystery
9 never matches), the product over both defending types (type2 only when it differs). The Foresight
entries (Normal and Fighting vs Ghost) are ordinary ×0 entries here. ponytail: abilities
(Levitate, Wonder Guard, Flash Fire, Thick Fat …) and Hidden Power's type are ignored; add them when
a Rookie is misled by one.

## Advice (guide)

`guide.Advice(b gen3.Battle, owned [52]byte, n gen3.Names) BattleAdvice` (a plain func: it needs no
Guide state, and `Advice` cannot name both the func and the type), where `gen3.Names` is
`{Species []string; Moves []gen3.Move{Name; Type, Power}}` by internal id, read once per cartridge by
`gen3.ReadNames(rom)` (ROM columns gSpeciesNames, gMoveNames, gBattleMoves); the national dex number
comes from `gen3.NationalDex`.

```go
type BattleAdvice struct {
	T     string   `json:"t"`               // "battle"
	On    bool     `json:"on"`
	Mons  []Fight  `json:"mons,omitempty"`  // one per player battler (none in a Safari battle)
	Double bool    `json:"double,omitempty"` // more than one foe: rows name the foe
	Catch string   `json:"catch,omitempty"` // "" or the line
}
type Fight struct {
	Name  string   `json:"name"`
	Moves []Hit    `json:"moves"`
}
type Hit struct {
	Move  string   `json:"move"`
	Foe   string   `json:"foe"`
	Mult  float64  `json:"mult"`   // 0, 0.25, 0.5, 1, 2, 4; -1 for a move without power
	Label string   `json:"label"`  // "No effect", "Not very effective", "", "Super effective ×2", "Super effective ×4"
}
```

- Fixed-damage moves (power 1: Seismic Toss, Night Shade, Dragon Rage, OHKO) are neutral, no label,
  except ×0 ("No effect").
- Nothing to show (no player battler and no catch line, e.g. a Safari battle with an owned foe):
  `Advice` returns the off message.
- One `Hit` per (move, foe): a single battle has one foe, a double up to two.
- `Catch`: wild battle, one foe, its national dex number not owned →
  `New for your Pokédex: catch <Name>! Weaken it first, then throw a ball.`
- Off: `{"t":"battle","on":false}`.

## Brain

- The recorder hook (beside What now?, `app/advice.go`) on a snapshot whose `Battle` differs from
  the panel last sent to the run's Pib (kept in memory by Pib id, only while a panel is up): looks
  the run and the Pib up; only `mode == rookie` and `advice` on; computes `Advice` with the run's cartridge names;
  sends it on /ws/live (`hub.Send`). Off is sent whenever a Pib with a panel up reports no battle (the battle ended, or
  another run of theirs reported), so a panel never sticks. `last` is set only after a send, so
  turning advice on mid-battle shows at the next report. ponytail: a tab that connects mid-battle sees the panel from the next change; add it
  to the live hello if Rookies miss it.
- Names come from the cartridge the run plays (carts service, as dex and gifts read ROM columns).
- Migration `0026_pib_advice.sql`: `ALTER TABLE pibs ADD COLUMN IF NOT EXISTS advice boolean NOT
  NULL DEFAULT true;`. `pibs.Pib.Advice bool` (JSON `advice`), `PUT /api/v1/me/advice`
  `{"on": bool}` → 200 with the Pib. Turning it off mid-battle sends an off at once.

## Page

- `live.battle = $state<Advice | null>`, set on `t: 'battle'`, cleared on `on: false` and in `stop()`.
- `lib/BattleAdvice.svelte`: shown while `live.battle?.on`. Per player Pokémon its name, then each
  move as a row: move name, the foe (only in a double), the label as a coloured chip (super effective
  in the side colour, not very effective muted, no effect struck through, none for neutral; a
  powerless move shows "Status"). The catch line below in a highlighted box. A small "Turn off" button
  (calls the endpoint, clears the panel after it succeeds, else shows the error inline for 4 s;
  Settings turns it back on). Rows name the foe when the message says `double`.
- /play: desktop, a card at the top of the middle column, above What now?; phone portrait, the first
  row of the strip; phone landscape: hidden (no room beside the game, like What now?). Never over
  the game screen.
- Settings → Play mode: for Rookies a "Battle advice" checkbox bound to `advice`.

## Testing

- gen3: `ReadBattle` on synthetic memory for R/S and Emerald (wild single, trainer double, absent and
  fainted battlers skipped, stale data before the choosing point ignored, link battle off, safari);
  `Effect` table cases (Water vs Rock/Ground ×4, Electric vs Ground ×0, Normal vs Ghost ×0, Fire vs
  Water/Dragon ×0.25, neutral ×1); special battles are off; `Diff` emits no battle event.
- guide: `Advice` labels, the catch line (owned vs not, trainer battle, double), powerless moves.
- app: the hook sends only to a Rookie with advice on, sends off at the end; a run switch takes the
  other run's panel down; advice turned back on mid-battle shows.
- pibs: `SetAdvice` and the endpoint.
- Frontend: `npm run check`; the label/chip mapping as a pure function with a unit test.
