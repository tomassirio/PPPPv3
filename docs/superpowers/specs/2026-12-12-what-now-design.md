# What now? (roadmap 5, part 1)

A beginner-sized answer to "where do I go?", worked out from the save. Rookies get it beside the
screen and it opens by itself when they have gone too long without progress; Experienced and Never
Taxi Pibs open it from the menu. Builds on play modes (`2026-12-11-rookie-mode-design.md`, PR #50).
Canvas: `ModeRookieDesk` ("? What now: walk north through Petalburg Woods").

Decided with the user 2026-12-12:

- Hand-written story steps (not badges only, not an LLM), main story to the first Hall of Fame, all
  three games. After that one closing line.
- The list is YAML.
- Rookie: a "?" always there, the panel opens by itself after `PPPP_WHATNOW_STUCK` (default `1h`)
  of play without a new step. Others: menu only, never by itself.
- Later, own specs: battle advice; Help me (a teammate watching a Rookie taps or draws lines the
  Rookie sees over the game).

## Steps

`backend/internal/guide/steps.yaml`, embedded. In story order; the current step is the first whose
`done` check is false. The list's last step is `champion` (the Hall of Fame). All done: the closing step `hall-of-fame`, "Hoenn is yours: legendaries, the
Battle Frontier in Emerald, or help your side's Rookies."

```yaml
- id: rustboro-gym
  done: { badges: 1 }
  say: Beat Roxanne at the Rustboro Gym. Rock types: bring Water or Grass.
- id: devon-goods
  only: rs                                   # optional: rs or e
  done: { flag: { rs: 0x0BA, e: 0x0C3 } }    # FLAG_..., the pret flags.h number per family
  say: Chase the Team {villain} grunt into Rusturf Tunnel and get the Devon Goods back.
  say_e: ...                                 # optional, replaces say in Emerald
```

A check has exactly one key:

| Key | True when |
|---|---|
| `badges: N` | at least N badges |
| `flag: {rs: n, e: n}` | that story flag is set (a family left out: false) |
| `var: {rs: [id, v], e: [id, v]}` | story var `id` (0x4000–0x40FF) is at least `v` |
| `map: {rs: [group, num], e: [group, num]}` | the player is on that map |
| `party: true` | at least one Pokémon |
| `all: [...]`, `any: [...]`, `not: check` | as named |

Text placeholders: `{villain}` (Magma in Ruby, Aqua in Sapphire), `{rival}` (May for Brendan,
Brendan for May). Emerald text is written out in `say_e`.

Loading checks every step: unique ids, exactly one key per check, known keys, `only` is rs or e, a
flag below 0x900, a var in 0x4000–0x40FF. A bad file stops the brain at start (`guide.New`
returns the error) and fails a unit test first.

## Backend

- **gen3**: `Snapshot` gains `Flags []byte` (SaveBlock1's whole flags bitfield, 0x120 bytes in
  R/S, 0x12C in Emerald) and `Vars []uint16` (the 256 story vars from VAR 0x4000; SaveBlock1
  `vars`, right after the flags). They ride the existing worker-to-brain progress message.
- **guide** (new; imports `platform/` and `gen3`):
  - `Parse(yaml) (*Guide, error)` checks a list; `New` parses the embedded one.
  - `(*Guide).Step(g gen3.Game, s gen3.Snapshot) (id, text string)`: the current step, text with
    placeholders filled.
  - `New(rdb, stuckFor) (*Guide, error)` keeps Redis; `(*Guide).Track(ctx, pib, run int64, id, text string, played time.Duration) (Now, bool, error)`:
    keeps, in Redis hash `whatnow:pib:<pib>`, the run, step id, text, the play time at which this
    step began, and whether stuck was last sent. A new run or a new step resets the start. Stuck =
    `played - start >= stuckFor`. The bool reports whether step or stuck changed since the last
    call (then the brain pushes). Redis loss only restarts the timer.
  - `Now{Step, Text string; Stuck bool}`, JSON `{"t":"whatnow","step","text","stuck"}`.
  - `(*Guide).Last(ctx, pib) (Now, bool, error)` for a new tab.
- **Play time** is the save's own clock (`PlayHours/Minutes/Seconds`): time parked or idle does not
  count.
- **app**: the snapshot recorder (`app/brain.go` `recorder`) gets a `whatnow` hook beside `marks`:
  looks the run up, skips an inactive run, computes the step, tracks it, and on a change sends the
  `whatnow` message to the Pib over `/ws/live` (`hub.Send`). `live.go` `hello` appends `Last` so a
  new tab gets the current step at once.
- **config**: `WhatNowStuck time.Duration // PPPP_WHATNOW_STUCK`, default `1h`, above 0.
  `chart/values.yaml` `brain.settings`: `PPPP_WHATNOW_STUCK: 1h`.
- Architecture: row `guide → platform/, gen3` in `docs/architecture.md` and `arch_test.go`.

Every mode gets the message; the page decides what to show.

## Frontend

- `api.ts`: `type WhatNow = { step: string; text: string; stuck: boolean }`.
- `live.svelte.ts`: `whatNow = $state<WhatNow | null>(null)`, set on `t: 'whatnow'`, cleared in
  `stop()`.
- `lib/whatnow.svelte.ts`: `guide = $state({ open: false, closed: '' })` shared by /play and the
  layout menus.
- `lib/WhatNow.svelte`: the panel. "What now?" heading, the step's text; when stuck, first "Been a
  while. Here's what's next:". A close button sets `closed` to the step id.
- /play:
  - Desktop: the panel is a card at the top of the middle column, shown while open.
  - Phone: a row near the top of the strip under the screen, shown while open.
  - Rookie: a "?" button (desktop in the bar under the screen, phone at the start of the strip)
    toggles it. When `stuck` turns true and `closed` is not this step, it opens by itself.
  - Experienced and Never Taxi: no "?" on /play; "What now?" in the avatar menu and the phone
    drawer (while /play is open, like Sound) opens it. Never opens by itself.
- Never over the game screen.

## Testing

- `guide`: the embedded file loads; bad files are refused (each rule); checks on made-up snapshots
  (badges, flag per family, var, map, party, all/any/not, `only`, `say_e`, placeholders); the first
  undone step wins; all done gives `hall-of-fame`.
- `Track` against the test Redis: same step keeps its start; new step or run resets; stuck flips at
  `stuckFor` of play time; change reported only on a change.
- `gen3`: `Flags` and `Vars` read at the right offsets (synthetic memory, like the existing reads).
- Frontend: `npm run check`; the auto-open rule as a pure function with a unit test.
- ponytail: no ROM-save test per step; the flag numbers come from pret, with each one's constant
  named in a comment.
