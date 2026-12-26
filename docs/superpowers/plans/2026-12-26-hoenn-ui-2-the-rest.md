# Hoenn UI 2: the rest of the canvas. Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The whole app looks like the canvas: the sidebar, the menu, a place behind every screen, and each screen's own piece.

**Architecture:** One shared stylesheet (`poster.css`) restyles the panels, headers and tabs every screen already has, so pages change little. The layout picks the screen's zone (`ground` in `place.ts`), draws it, and turns the look on. Each task's code is a patch next to this plan.

**Tech Stack:** SvelteKit 3, Svelte 5, CSS. No new dependency. No backend change.

Spec: `docs/superpowers/specs/2026-12-26-hoenn-ui-design.md`. Canvas: https://claude.ai/artifact/VkGP9t6UsxGPzoBuzdNQrZ (boards `Desktop` and `Main`).

## What the canvas has and step 1 did not

| Canvas | Task |
|---|---|
| Sidebar: big slanted names on torn black | 1 |
| War bar over everything, edge to edge | 1 |
| Phone menu with the host | 1 |
| A place behind every screen; poster titles, slanted tabs, slabs | 1 |
| Team: list of zones with the first one cream, and a big host on desktop | 2 |
| Turf: big numbers, a torn panel always under the map, "Route 113 flips!" on the map | 2 |
| Scores on phones: podium blocks, your row in cream | 3 |
| Nuzlocke on phones: gravestones, party, where you stand, coloured counts | 3 |
| Dex: big count, grass tiles with their number, entry sliding up | 3 |
| Slabs round the gamepad | 4 |

Not taken from the canvas: the party as Poké Balls on /play and scenery round the gamepad (the tray shows levels and HP, the casing fills the screen), its 4 tabs plus emblem (the real tabs stay), its drawn scenes (the game's own are used), and the phone's top bar as a full torn seam (the real one is laid out round the camera).

## What was checked on 2026-12-26

All four patches together: type check clean, 236 tests pass, build passes. Seen in a WebKit view with invented data and stand-in scenes: Team, Turf, Scores, Nuzlocke, Dex, Settings, the menu, /play; some of them in Light and in landscape.

The canvas has no desktop board but Team's, and none for Hall, Alerts, Settings, Trainer, Veterans, a zone's page, Team Watch or Rules: those get the shared look on the layout they have.

Not seen by anyone: Turf's Catch, Trainer and Ghost tiles on the cream panel, the pages with real scenes and sprites, the moves between them, Hall with content, Trainer, Veterans, a zone's page, Team Watch, the Rules page, a picked window frame, a real phone. Expect tuning there.

## Global Constraints

- 440 ms, `cubic-bezier(0.32, 0.02, 0.12, 1)` (`--go`) for whatever moves; nothing moves with reduced motion.
- `Pad.svelte` and `Casing.svelte` are not touched. No helper or tip text.
- `.content` must never become a stacking context (no `z-index`, `isolation` or `transform` on it): the pages' bottom sheets would end up under the tabs.
- The tour finds things by `.rail > a:not(.p3)[href]`, `header.win` and `main > header`: keep them.
- Never set `transform` beside `translate`, `rotate` or `scale` in one rule (`css.test.ts`).
- Never commit `openrouter-auth.mjs`, `.openidea/`, `ppppv3-trailer.mp4` or `frontend/static/_canvas.html`. Add files by name.
- `main` is protected: a PR with `test` green, opened only when the user says so.

## Seeing it

Run a brain and Vite beside the user's own, never on :8080 or :5173; an isolated brain needs `PPPP_BRAIN_URL` pointing at itself; headless Chrome gets `--mute-audio`. Look at 390x844, 844x390, 1100x700 and 1440x900, in Dark and Light, as Magma and as Aqua.

---

### Task 0: The branch

- [x] Ask the user whether step 1 (`feat/hoenn-move`) is merged. If it is: `git fetch origin && git switch -c feat/hoenn-rest origin/main`. If not: `git switch -c feat/hoenn-rest feat/hoenn-move`.

---

### Task 1: The shell: places, sidebar, menu

**Files:** create `frontend/src/poster.css`; modify `frontend/src/lib/place.ts` and its test, `frontend/src/lib/Seam.svelte`, `frontend/src/routes/+layout.svelte`, and the headers of `hall`, `alerts` and `settings`

- [x] **Step 1: Apply**

```bash
git apply --check docs/superpowers/plans/2026-12-26-hoenn-ui-2/1-shell.patch && git apply docs/superpowers/plans/2026-12-26-hoenn-ui-2/1-shell.patch
```

If it no longer applies because the files moved on, use `git apply --3way` and settle the conflicts by the patch's intent. Read the patch before going on: it is the code of this task.

- [x] **Step 2: Check**

Run: `cd frontend && (npm run check & npm test & npx vite build & wait)`
Expected: 0 errors, 0 warnings; 0 fail; built.

- [x] **Step 3: Look** (how: "Seeing it", below)

- Sidebar at 1440x900 and at 1280x700: every name fits, also with Veterans in a Nuzlocke run (ten names) as Settings is open; the avatar's menu opens beside the torn edge; the Alerts count shows.
- Below 1280 wide, and on /play: icons. Going to /play and back, the two rails swap without a jump.
- The war bar does not move between screens and lies over the rail; a gain and a loss still play on it.
- Phone menu: every name can be reached on a small phone (320x568) and with twelve names; the host covers no word; a tap beside it, Esc and a second tap on More close it.
- A long page (Alerts, Trainer) scrolls over a place that stands still. A bottom sheet still lies over the tabs.
- Without a cartridge a scene is a 404: the page must still read well on the plain ground.
- /start, /mode, /gameover and /admin look as before.
- The first day tour still points at the right things, on desktop and phone.
- Light: every text on a slab and on the place reads; the open tab can be told apart.

- [x] **Step 4: Fix what fails, check again, commit**

```bash
git add frontend/src/poster.css frontend/src/lib/place.ts frontend/src/lib/place.test.ts frontend/src/lib/Seam.svelte frontend/src/routes/+layout.svelte frontend/src/routes/hall/+page.svelte frontend/src/routes/alerts/+page.svelte frontend/src/routes/settings/+page.svelte docs/superpowers
git commit -m "The shell in the poster's look: sidebar, menu, a place behind every screen"
```

---

**Stop here and show the user** the sidebar, the menu and two screens. The rest builds on this look.

---

### Task 2: Team and Turf

**Files:** modify `frontend/src/routes/team/+page.svelte`, `frontend/src/routes/turf/+page.svelte`, `frontend/src/lib/TurfMap.svelte`, `frontend/src/lib/ZoneActs.svelte`

- [x] **Step 1: Apply**

```bash
git apply --check docs/superpowers/plans/2026-12-26-hoenn-ui-2/2-team-turf.patch && git apply docs/superpowers/plans/2026-12-26-hoenn-ui-2/2-team-turf.patch
```

If it no longer applies because the files moved on, use `git apply --3way` and settle the conflicts by the patch's intent. Read the patch before going on: it is the code of this task.

- [x] **Step 2: Check**

Run: `cd frontend && (npm run check & npm test & npx vite build & wait)`
Expected: 0 errors, 0 warnings; 0 fail; built.

- [x] **Step 3: Look** (how: "Seeing it", below)

- Team at 1151, 1440 and 1920 wide: one screen, the host clear of the clock, the list and the chat; with one or two zones the list still looks right. At 390: a long zone name and ×3 fit on their slab.
- Turf: the numbers fit at 390 and at 1151; the war moments still play on the header; its Catch, Trainer and Ghost tiles read on the cream panel.
- Turf on a phone: a tap on the map changes the panel under it; a tap in the list scrolls back up to the map. No sheet or scrim is left.
- With no flip, one and several: one tag at most, inside the map at every edge, also zoomed 2×, never catching a tap.

- [x] **Step 4: Fix what fails, check again, commit**

```bash
git add frontend/src/routes/team/+page.svelte frontend/src/routes/turf/+page.svelte frontend/src/lib/TurfMap.svelte frontend/src/lib/ZoneActs.svelte
git commit -m "Team and Turf like the canvas"
```

---

### Task 3: Scores, Nuzlocke and Dex

**Files:** modify `frontend/src/routes/scoreboard/+page.svelte`, `frontend/src/routes/nuzlocke/+page.svelte`, `frontend/src/routes/dex/+page.svelte`

- [x] **Step 1: Apply**

```bash
git apply --check docs/superpowers/plans/2026-12-26-hoenn-ui-2/3-scores-nuzlocke-dex.patch && git apply docs/superpowers/plans/2026-12-26-hoenn-ui-2/3-scores-nuzlocke-dex.patch
```

If it no longer applies because the files moved on, use `git apply --3way` and settle the conflicts by the patch's intent. Read the patch before going on: it is the code of this task.

- [x] **Step 2: Check**

Run: `cd frontend && (npm run check & npm test & npx vite build & wait)`
Expected: 0 errors, 0 warnings; 0 fail; built.

- [x] **Step 3: Look** (how: "Seeing it", below)

- Scores on a phone with one, two, three and eight trainers; your pinned row appears only when you are below the podium and off screen; Records and the week filter still work.
- Nuzlocke with no, one and three fallen; a long nickname does not break a stone. With an empty party, an egg and six Pokémon. The slab for where you stand is cream only while its catch is open; tapping a zone on the map changes it; the four counts still filter the map.
- Dex with real sprites: the sprite, the number and the tier's frame all read on the grass; the focus ring, the chosen tile's ring and the hover number show; the entry slides up and closes.

- [x] **Step 4: Fix what fails, check again, commit**

```bash
git add frontend/src/routes/scoreboard/+page.svelte frontend/src/routes/nuzlocke/+page.svelte frontend/src/routes/dex/+page.svelte
git commit -m "Scores, Nuzlocke and Dex like the canvas"
```

---

### Task 4: Round the gamepad

**Files:** modify `frontend/src/routes/play/+page.svelte`, `frontend/src/lib/ZoneStrip.svelte`

- [x] **Step 1: Apply**

```bash
git apply --check docs/superpowers/plans/2026-12-26-hoenn-ui-2/4-play.patch && git apply docs/superpowers/plans/2026-12-26-hoenn-ui-2/4-play.patch
```

If it no longer applies because the files moved on, use `git apply --3way` and settle the conflicts by the patch's intent. Read the patch before going on: it is the code of this task.

- [x] **Step 2: Check**

Run: `cd frontend && (npm run check & npm test & npx vite build & wait)`
Expected: 0 errors, 0 warnings; 0 fail; built.

- [x] **Step 3: Look** (how: "Seeing it", below)

- `git diff --stat` names neither `Pad.svelte` nor `Casing.svelte`.
- On a phone the pad has not moved by a pixel (compare screenshots before and after); the zone strip reads for Magma, Aqua, nobody and "Not a turf zone"; the strip's changes (enemy, move learning, linked) still look right next to it; Rookie's extra buttons fit.

- [x] **Step 4: Fix what fails, check again, commit**

```bash
git add frontend/src/routes/play/+page.svelte frontend/src/lib/ZoneStrip.svelte
git commit -m "Play: the poster's slabs round the handheld"
```

---

**State on 2026-12-26:** Tasks 0 to 4 are built, the shell is on `main` (#129), and Task 5 is done with invented data. The sidebar became a slide-out one (see the spec), so Task 1's sidebar checks no longer describe it. Tasks 6 and 7 are open.

---

### Task 5: The pages nobody has seen

- [x] **Step 1:** Open Hall with seasons, Trainer (own and another's), Veterans, a zone's page, Team Watch and Rules, in the four sizes and both themes. `poster.css` restyles their panels already. Look for text that lost its contrast, a panel that needs its own ground, and rounded leftovers.
- [x] **Step 2:** Settings, Look: pick a window frame. It must draw on the slabs, with its own corners, and never on a poster header.
- [x] **Step 3:** Fix in `poster.css` when more than one page has it, else in the page. Check, then commit by file name: `git commit -m "Poster look: the remaining pages"`.
- [x] **Step 4:** Delete the used patches and commit: `git rm -r docs/superpowers/plans/2026-12-26-hoenn-ui-2 && git commit -m "Drop the applied patches"`.

---

### Task 6: Nuzlocke, the map is the graveyard

**The idea.** The gravestones and the map are one thing. A small stone stands on the map where each Pokémon fell (a grave already has its place, so no backend change). At the map's foot lies the yard: a big stone for every one of them, latest first, to swipe through. Tap a stone in the yard and its stone on the map lights up; tap one on the map and the yard slides to it. One slab tells about whatever you picked: a grave, or an area. Several who fell in one place share a stone with their number on it.

**What goes:** the row of three stones in the header, and the Fallen tab (the yard has them all). **What stays:** the area colours, the counts that filter the map, the Areas and Squad tabs, the party strip (now under the yard), 2x zoom.

**Files:** modify `frontend/src/routes/nuzlocke/+page.svelte`, `frontend/src/lib/nuzlocke.ts` and `frontend/src/lib/nuzlocke.test.ts`

**Interfaces:** `stonesAt(graves: Grave[], rows: AreaRow[]): { x: number; y: number; graves: Grave[] }[]` in `nuzlocke.ts`: the stones in map cells, one a place; a place the map does not have gets none, and its Pokémon are in the yard only.

- [ ] **Step 1: Apply**

```bash
git apply --check docs/superpowers/plans/2026-12-26-hoenn-ui-2/6-nuzlocke-yard.patch && git apply docs/superpowers/plans/2026-12-26-hoenn-ui-2/6-nuzlocke-yard.patch
```

If the files moved on, use `git apply --3way` and settle conflicts by the patch's intent. Read the patch first: it is the code of this task.

- [ ] **Step 2: Check**

Run: `cd frontend && (npm run check & npm test & npx vite build & wait)`
Expected: 0 errors, 0 warnings; 237 pass, 0 fail; built.

- [ ] **Step 3: Look** (how: "Seeing it", above)

- With no graves there is no yard; with one, eight and thirty the yard scrolls sideways and the page does not.
- A stone where you stand: the You pin lies over it, so check that both can be told apart and the stone can still be tapped.
- Two stones next to each other on a phone: each can be tapped (use 2x zoom where they are too close), and the area under a stone can still be picked.
- Pokémon that fell in a cave, a gym or a place off the map: in the yard, and no stone in a wrong place.
- A picked stone, then a tap on an area, and the same area again: the slab follows each time.
- Phone in landscape: the yard is below the map, and the map still fits the screen.
- With reduced motion the yard jumps to the stone instead of sliding.
- Light, Dark, and with a window frame.

- [ ] **Step 4: Fix what fails, check again, commit**

```bash
git add frontend/src/routes/nuzlocke/+page.svelte frontend/src/lib/nuzlocke.ts frontend/src/lib/nuzlocke.test.ts
git commit -m "Nuzlocke: the map is the graveyard"
git rm -r docs/superpowers/plans/2026-12-26-hoenn-ui-2 && git commit -m "Drop the applied patch"
```

---

### Task 7: On the phone, then the PR

- [ ] **Step 1:** The user tries every screen on their phone, with real scenes and sprites: the moves, the menu, both themes.
- [ ] **Step 2:** Fix what they find. Only when they say so: push, and open the PR.
