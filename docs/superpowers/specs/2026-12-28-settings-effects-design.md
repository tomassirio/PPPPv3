# Settings: effects, what is on screen, and three volumes

Design approved 2026-12-28; the CSS part changed while writing this (see "How Calm reaches the CSS").

All of it is this browser's (`Prefs`, `ppppv3:prefs:v1`): it suits a screen and a machine, not a Pib. No backend, no
migration. With the defaults nothing looks or sounds different from today.

## Effects (Look)

A picker of three, `prefs.effects`: `auto` (default), `calm`, `low` (shown as Low resources).

| | Auto | Calm | Low resources |
|---|---|---|---|
| Animations, transitions, parallax | as the device asks | off | off |
| Cinder and Reef in full | WebGL | WebGL, calm | the mood's still, no canvas |
| War bar ink | WebGL | WebGL, still | the plain `WarBar`, no canvas |
| Background blur | on | on | off |

"Off" means what `prefers-reduced-motion: reduce` means today. There is no "Full": a device that asks for less motion
gets it. The game's picture, speed and sound are the same in all three, and so is what the server sends.

### How Calm reaches the CSS

62 `@media (prefers-reduced-motion: reduce)` blocks already say, component by component, what calm looks like. Calm
turns those on, so there is one definition of it. A blanket rule that ends every animation will not do: animations are
timers here (an alert's 8 s fuse, a note's pill, a help mark), and `animationend` would drop them at once.

`lib/effects-css.ts` walks `document.styleSheets` and, in each `CSSMediaRule` (nested ones too), rewrites the
condition: `(prefers-reduced-motion: reduce)` to one always true, `(prefers-reduced-motion: no-preference)` to one
never true. It keeps the original text to put back for Auto. A route brings its own stylesheet, so a `MutationObserver`
on `<head>` does the new ones, on their `load`. Sheets of another origin (Google Fonts) refuse `cssRules`: skipped.
Tried in headless Chromium: the rewrite applies at once and reverses.

`TurfLesson`, `NuzlockeLesson` and `TierUp` have endless animations and no such block: they get one.

### How it reaches the JS

`lib/calm.svelte.ts` exports `effects.calm` and `effects.low`, reactive: calm is `calm`, `low`, or the device asking.
It replaces every `prefersReducedMotion.current` and `matchMedia('(prefers-reduced-motion: reduce)')`. Changing the
setting takes effect without a reload.

- `parallax` adds no listeners while calm, so a phone is not asked for its tilt.
- `HostStage` in low renders only its `<img>`: no canvas, no drawings fetched. `WarInk` in low starts as `plain`.
- `applyLook` sets `data-effects` on `<html>`. `[data-effects='low']` turns `backdrop-filter` off, except in
  `GameOver`, where the filter is the picture, not a blur.

## On screen

A new section after Look, six switches, all on: `prefs.overlays`, `{ ghosts, prints, stains, notes, borders, bubbles }`.
Labels: Players, Footprints, Bloodstains, Notes, Turf borders, Chat bubbles.

- Off is not mounted, on `/play` and on a watched screen.
- It hides drawings, for you only. Others still see you; the box still opens on a tile with a note or a stain; an enemy
  next to you still brings up the invade prompt; invasions happen as before.
- Chat bubbles stand over a player's tag. With Players off they are not shown, and their switch is disabled.
- Calls for help (`HelpMarks`) always show. Low resources does not touch these switches.

## Volumes (Sound)

Three sliders under the big one, each 0 to 100%, default 100%: `prefs.volumes`, `{ game, menus, voices }`. What is heard
is the master times its own; mute still silences all.

| | What |
|---|---|
| Game | the console's `Speaker` on `/play` |
| Menus | the theme, the songs sung in the menus, menu clicks, the cartridge pick's sounds, a show's song |
| Voices | Cinder and Reef speaking (`VoiceSynth`) |

- One function, `volumeOf(prefs, channel)`, does the maths; `console.svelte.ts`, `music.svelte.ts` and `voice.ts` call it.
- `VoiceSynth` reads its volume once, when made: it follows `pppp:audio-prefs` from now on, as the other two do.
- The voices switch stays (the mute button beside the hosts sets it) and still stops their singing too.
- `MusicButton` turning sound on also puts Menus back to 100% if it was 0, or the button would do nothing.

## Loading

`loadPrefs` checks each new field as it does the old: an unknown `effects` is `auto`, a missing or non-boolean overlay is
on, a volume that is not a number is 1 and the rest are clamped to 0..1.

## Tests

- Unit: old and broken prefs load; `volumeOf`; the condition rewrite, both ways; what makes `calm` and `low` true.
- A test lists the source files that use `prefers-reduced-motion` in JS: only `calm.svelte.ts` may.
- By eye, headless with `--mute-audio`, desktop and phone, in each mode: `/play`, `/scoreboard`, the daily report,
  Settings. Nothing stays invisible, an alert still lasts 8 s in Calm, and Low creates no WebGL context.

## Out

- "Full" motion over the device's own setting.
- Choosing Low by itself on a slow machine.
- Lighter video or fewer frames from the server.
- Fast speed, stick threshold, vibration, in-game weather and tints: possible later, each its own change.
