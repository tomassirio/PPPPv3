# Cinder and Reef in motion, and the reports as a show

Cinder and Reef are stiff SVG puppets, and every report is the same panel with small portraits. The hosts become the
user's own anime drawings, cut into layers and animated; the reports become one full-screen show with the hosts large.

Approved prototype, the reference for look and motion: https://claude.ai/artifact/DHFWxkrCBgrP6TaHP1Z1pb
(tabs Hosts and Reports). Where this text and the prototype disagree, this text wins.

Two builds, one PR each: **1. the hosts**, everywhere they appear today; **2. the report show**, on top of them.
Frontend only: no brain, event or table changes.

## Kept

- The words: `reportScript.ts`, the order in `report.ts` `lines()`, the day picking the variant.
- The five moods and `moodOf`: happy, hyped, smug, salty, shocked.
- The voices (`voice.ts`), the mute, the fanfares, the claim and its errors, the pack pick, `demo` for the admin.
- The toasts keep their layout. They only get the new faces.
- `Pad.svelte`.

## Build 1: the hosts

### Art

- `frontend/art/hosts/`: the six source drawings, cut out of their backgrounds, and the scripts (`cut.py`, `touch.py`,
  `facepaint.py`, `pack.py`), tidied, their paths relative, with a short README. Run by hand, never in CI: the
  output is committed.
- Output in `frontend/src/lib/hosts/art/`: WebP layers per host and mood, face patches (closed, mid, open, o, half
  blink, blink), and `rig.json` (layers with position, order, joint and kind; neck, hip and feet points).
  Imported through Vite, so names are hashed and cached for good.
- Weight: about 1.8 MB for both hosts in all moods. A host loads its current mood first, the other four when idle.
- Also exported: per host and mood, one full-body still and one bust still.

**First task of the build:** bring the drawings and scripts into the repo. They live in temporary folders now.

### Engine: `frontend/src/lib/hosts/`

| File | Does | Depends on |
| --- | --- | --- |
| `motion.ts` | Pure: springs, mood changes, idle life, foot tap, lip shapes, loose parts. No DOM | nothing |
| `gl.ts` | Meshes, textures, deform, outline, shadow, accent strokes; draws hosts to one canvas | `motion.ts` |
| `HostStage.svelte` | One canvas, its host, mood and lips. Build 2 puts the second host on it | both |

- WebGL2, no library. One canvas per `HostStage`; in Build 2 both hosts share one.
- **Motion rules**, each learnt from a fault in the prototype:
  - The body moves as one: every layer uses the same field. Only loose parts (hair, bangs, hems, tails, pendant) bend.
  - A loose layer holds only itself: a bang carries no shirt, zipper or jacket, and what is behind it is painted in.
  - Head, leg and shoe are rigid. The foot tap turns the shoe at the ankle. Planted feet do not slide.
  - A mood change is anticipation, swap, overshoot, settle. The same mood twice is a nod, not a hop.
- Lips follow the typed letters where the caller passes them (`said`, from `typewriter`); elsewhere they babble.
- **Singing** (the menu's duet, #136): the mouth follows the lead notes `choir.ts` plays, by the vowel each note is sung
  with, and each new note lifts the body. The floating notes and their loudness stay. On the cartridge
  pick, where they sing the theme, each note they sing flies off them (`SungNotes`).
- The loop stops when the canvas is off screen, the tab is hidden or the component is gone; GPU resources are freed on
  unmount. Canvas scale is capped at 2.
- **Reduced motion:** poses change at once; no idle life, breeze, hops or tap. The mouth still moves.
- **No WebGL2, a lost context, or art that fails to load:** the full-body still for the mood. Never an empty space.

### Where they appear

- `HostFullBody.svelte` keeps `host`, `mood`, `speaking`, `singing` and `singLevel`, gains `said`, and becomes a thin
  `HostStage`. It stands where it stands today: menu, settings, start, front line, rules, the finale. `active`
  goes, here and in `HostPortrait`: it only lit the old drawings' extras.
- `HostPortrait.svelte` keeps `host`, `mood` and `speaking`, and shows the bust still, with a CSS nod while speaking and a pop on a mood
  change. `ponytail:` stills, since toasts and the tour draw many at 128 px or less; `HostStage` if they feel flat.
- The old SVG drawings go.

## Build 2: the report show

`Report.svelte` stops using `HostDialogue` and becomes a full-screen `<dialog>` over the page, `100dvh`.
`ReportGauge.svelte` goes if nothing else uses it.

### The screen

- **Ground:** Magma red and Aqua blue meet at a torn seam. The seam is data:
  - one host on stage: that host's colour fills the screen;
  - the war and the final count: the seam slides from the share before to the share after;
  - a season won: the winner's colour fills the screen;
  - a new season: cream, an empty map. Grand Champion: gold rays.
- **Hosts:** large and cropped by the edges. One host for your moments, both for the war. In a finale the winner is
  large and the loser small. Cinder is always left, Reef right.
- **One big thing per line** (table below), in the poster type (`--poster`), sized by its longest word so that any zone
  or player name fits.
- **Speech:** a slab at the bottom, typed out. It takes its final height before the first letter.
- **Name tag:** always the speaker's team colour, red for Cinder and blue for Reef, on every ground, with a cream edge.
- **Catchphrase:** Cinder says the first half and Reef the second; each half is in its speaker's colour, in the bubble
  and in the big words, which carry a cream outline and a black shadow. Two name tags side by side.
- **Controls:** tap anywhere, Next, or the right arrow: finish the line, then go on. Bars along the top show progress and
  jump to a line; the left arrow goes back. Skip and mute are always there, top right (the prototype lacks both).
  Escape closes, as today.
- **Phones** (stage narrower than 1.25 times its height): the big thing on top, hosts below, speech and full-width
  buttons at the bottom.
- No helper text.

### What each line shows

`report.ts` gives every `Said` a `view`: its kind and its data, from the report. `lines()` stays the only place that
decides what is said; the component only draws. `facts` goes once nothing reads it.

| Line | Screen | Hosts |
| --- | --- | --- |
| Your night | points; rank and its change; zone you helped take, or new title | yours |
| War, first line | zones held, side against side | both |
| War, answer | the same, plus the zones that changed hands, or the closest zone | both |
| Shout-out | first catch with its sprite, new trainers, or the night's best | that trainer's side |
| Today | zone sign with its split; Open map | yours |
| Reward | item icons, names, day; the streak bonus beside it | yours |
| Season opens | "Season 1" and its length, on cream | both |
| ×10 zones | "×10" and the zones | rival |
| Rival's answer, no ×10 zones | "Season 1" stays | both |
| Prize tease | silhouette and hint | yours |
| Season over | the final count | both |
| Best trainers | each side's, with points | both |
| Season won, and the answer | "Magma wins" | winner large |
| Season drawn, and the answer | "Dead even", 50 and 50 | both |
| Grand Champion | crown and side, on gold; "Magma & Aqua" when shared | winner large; both when shared |
| Prize, missed prizes | sprite and name | yours |
| Pack | the packs, picked here | yours |
| Farewell, no season after | "Hall of Fame awaits", on gold | both |
| Sign-off | the catchphrase; Claim | both |

- The pack is picked on its own line, not on the last one. Next is allowed without picking: the pack stays in the next
  report, as today.
- Claim stays on the last line, Try again after a failure, Done when already claimed.
- **Reports covered:** daily (Magma ahead, Aqua ahead, tie), kickoff, finale (Magma, Aqua, draw), Grand Champion (one
  side, shared). Each from either side's seat.

### Pictures, all from endpoints that exist

- Prizes, packs, silhouette: `reportSprite`. First catch: the dex sprite, since the species has been seen by then.
- Reward items: the note item icon, `/api/v1/notes/item/{name}.png`. It is 404 when the brain has no Emerald cartridge.
- Any picture that fails leaves the name alone, larger. Nothing waits for a picture.

### Accessibility

- The speech is one polite live region that gets the whole line once, not letter by letter.
- Focus starts on Next and stays inside the dialog. The canvas is hidden from screen readers.
- Reduced motion: no slams, confetti, counting or sliding seam; everything appears in place.

## Tests

- `motion.ts` (node): a spring settles; the same mood twice does not hop; reduced motion holds still; vowels open the
  mouth and pauses close it; planted feet stay, heads and shoes keep their shape.
- `choir.ts`: the mouth opens for the note in the air and closes between notes.
- `rig.json`: every host has all five moods, and every file it names exists.
- `report.test.ts`: every line in every scenario has a `view` with the data that view needs; the seam's before and
  after match the shares; the catchphrase's first half is Cinder's. The wording tests stay.
- `reportScenarios.ts` gains what it lacks: a tied night, new trainers, a new title, day 7's bonus, missed prizes, a
  shared Grand Champion. The admin's Previews then plays every report.
- By eye, desktop and phone: each scenario to its end, with sound, muted, with reduced motion and without WebGL; a real
  phone for smoothness. Test browsers run with `--mute-audio`.

## Out

- New lines, new reports, any change to rewards.
- (The turf's and the Nuzlocke's rules became lessons since, on `HostShow` too: `RulesLesson`, in named chapters, with a
  board between the hosts and a way back; the book in the corner of `/turf` and `/nuzlocke` opens them, `?rules`.)
- (The welcome and the season briefing became shows since: `HostScene` on `HostShow`. The tour's card took the show's look.) (The tier-up became one
  in this build: `HostShow` is the stage it shares with the report.)
- A sixth mood. Reef has crossed arms in both smug and salty; only the face tells them apart.

## Three dances (2026-12-29)

While they sing, Cinder and Reef dance to the song (`dance.ts` picks, `Motion.groove` moves), on its beat: the score
now carries `beat`, and the choir says where the song is.

- `sway`: towns, routes, everything calm. Weight from foot to foot, four beats.
- `bounce`: battles and the trainers who start one. Down on every beat, a hop to open the bar.
- `anthem`: title, victories, evolutions, waking legends, the Hall of Fame. One wide arc, arms up, a leap every four beats.

By song number; past 456 Emerald's numbers are its own. The theme's follows the mode: Rookie sways, Experienced is the
anthem, Nuzlocke bounces. Reduced motion does not dance.
