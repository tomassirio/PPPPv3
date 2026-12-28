# Cinder and Reef in motion (Build 1: the hosts). Implementation Plan

> Carried out on 2026-12-28 on `feat/hosts-in-motion`. The patches it applies are not committed (7 MB): the
> commits they became, and the review fixes after them, are the record.

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Cinder and Reef become the approved drawings, alive: five moods, idle life, lips that follow speech and song, everywhere they stand today.

**Architecture:** Frontend only. Scripts in `frontend/art/hosts` cut six drawings into parts, committed under `src/lib/hosts/art`. `motion.ts` (pure) works out where every vertex is, `gl.ts` paints it with WebGL2, `HostStage.svelte` runs the loop and falls back to a still. `HostFullBody` and `HostPortrait` keep their names and places and become thin. The choir says which mouth each sung note has.

**Tech Stack:** SvelteKit 3, Svelte 5, TypeScript, WebGL2. No new dependency. Python (numpy, OpenCV, Pillow, SciPy) only to redo the art, by hand.

Spec: `docs/superpowers/specs/2026-12-28-hosts-and-report-show-design.md`, Build 1. Look and motion: https://claude.ai/artifact/DHFWxkrCBgrP6TaHP1Z1pb (only its owner can open it). Build 2, the report show, gets its own plan after this one lands.

## The patches

The code is written and lives beside this plan, one patch per task, in `2026-12-28-hosts-in-motion/`. Each applies with `git am` on `main` at `9772101` (#136, the menu's duet), in order, and brings its own tests and commit message. Read a patch before you apply it. If `main` has moved and one does not apply, `git am --abort`, make the change by hand from the patch, and commit it with the patch's message.

**Do not commit the patches.** The first is 7 MB of pictures that Task 1 commits anyway.

## What was checked on 2026-12-28, in a throwaway clone

- Every task on its own: type check 0 errors 0 warnings. After the last: 253 tests pass, the build passes.
- `run.sh` rebuilds, pixel for pixel, the parts the approved prototype uses.
- Headless Chrome, muted: all five moods of both hosts at four sizes (`seen-moods.webp`); 25 quick remounts of six canvases; a lost context comes back; without WebGL2 the stills show; reduced motion.
- The sign-in screen from the production build at 1440x900 (`seen-signin.webp`), 390x844 and 844x390: no sideways scroll, first paint as fast as before.

**Not seen by anyone:** the hosts inside the menu, start, team, settings, rules, tour, toasts and reports (these need a signed-in player); the lips against a real song; a real phone; Safari and Firefox; how smooth it is outside a headless browser. Task 7 is for these.

## Where the code differs from the prototype, on purpose

- Speech arrives as the text typed so far (`said`); the prototype typed its own lines. Without `said` the mouth babbles: the finale does this until Build 2.
- One host per canvas. Two hosts on one canvas come with Build 2, which is what needs them.
- The dimming of the host who listens stays in the callers' CSS.

## Global Constraints

- No new runtime dependency. The art scripts never run in CI: their output is committed.
- `Pad.svelte` is not touched. No helper or tip text. No restriction nobody asked for.
- The body moves as one field; only loose parts (hair, bangs, hems, tails, pendant) bend. Heads and shoes are rigid, planted feet do not slide. The same mood twice is a nod, not a hop.
- Reduced motion: poses change at once, no idle life, breeze, hops or tap; the mouth still moves.
- No WebGL2, a lost context or art that fails to load: the still for the mood. Never an empty space.
- Page heights come from CSS (`100dvh`), never from JS. Canvas scale is capped at 2.
- Test browsers run with `--mute-audio`. Leave the user's own brain on `:8080` and Vite on `:5173` alone; a test brain sets `PPPP_BRAIN_URL` to itself.
- Stage files by name. Never commit `openrouter-auth.mjs`, `.openidea/`, `ppppv3-trailer.mp4`, `frontend/static/_canvas.html`, the patches, ROMs, saves or secrets.
- `main` is protected. Commit on the branch; **do not push and do not open a PR** until the user says so.

## File map

| File | Responsibility | Task |
| --- | --- | --- |
| `frontend/art/hosts/` | Drawings, `cut.py`, `touch.py`, `facepaint.py`, `pack.py`, `run.sh`, README | 1 |
| `frontend/src/lib/hosts/art/` | 113 parts and patches, 20 stills, `rig.json` (1.8 MB, generated) | 1 |
| `frontend/src/lib/hosts/motion.ts` | Springs, mood changes, idle, lips, how parts bend. Pure | 2 |
| `frontend/src/lib/hosts/still.ts` | The art's hashed URLs, the stills | 3 |
| `frontend/src/lib/hosts/gl.ts` | Textures, meshes, edge, shadow, accents | 3 |
| `frontend/src/lib/hosts/HostStage.svelte` | Canvas, loop, loading, fallback | 3 |
| `frontend/src/lib/choir.ts`, `music.svelte.ts` | The mouth of the note in the air | 4 |
| `frontend/src/lib/HostFullBody.svelte` and its callers | Stage plus floating notes | 5 |
| `frontend/src/lib/HostPortrait.svelte` and its callers | Bust still, nod, pop | 6 |

## Before Task 1

- [ ] `git fetch origin && git switch -c feat/hosts-in-motion origin/main`
- [ ] `cd frontend && npm ci && npm run check && npm test`: 0 errors, 245 tests pass. If not, stop and say so.

In every task `P=docs/superpowers/plans/2026-12-28-hosts-in-motion`, commands start at the repo root.

---

### Task 1: The drawings and their parts

**Files:**
- Create: `frontend/art/hosts/*`, `frontend/src/lib/hosts/art/*`
- Test: `frontend/src/lib/hosts/rig.test.ts`

**Interfaces:**
- Produces: `rig.json`: `{ box: { w, h, foot, pad }, poses: { '<host>-<mood>': { neck, hip, feet, eyes, rest, layers, face } } }`; `still-<host>-<mood>.webp`, `bust-<host>-<mood>.webp`.

- [ ] **Step 1:** `git am $P/0001-*.patch`
- [ ] **Step 2:** `cd frontend && node --test src/lib/hosts/rig.test.ts`. Expected: 1 pass. Rename one file in `art/`, run it again, expect a failure that names the file; rename it back.
- [ ] **Step 3:** `git status --short` shows no `work/` or `.venv/` from `art/hosts`.
- [ ] **Step 4 (only when a script or drawing changes):** `frontend/art/hosts/run.sh`, a minute or two. Expected: `134 files, 1806 KB`, and `git status` clean if nothing changed.

### Task 2: How they move

**Files:**
- Create: `frontend/src/lib/hosts/motion.ts`
- Test: `frontend/src/lib/hosts/motion.test.ts`

**Interfaces:**
- Consumes: `rig.json` (Task 1); `Host`, `Mood` from `report.ts`.
- Produces: `type Mouth = 'closed' | 'mid' | 'open' | 'o'`; `type Rig`; `build(pose: Pose): Body`; `class Motion(host, still?, rnd?)` with `bodies`, `mood`, `go(mood)`, `talk(on)`, `say(letter)`, `sing(mouth)`, `advance(seconds)`, `deform(): [x, y]`, `faceNow(): string[]`, `rest()`.

- [ ] **Step 1:** `git am $P/0002-*.patch`
- [ ] **Step 2:** `cd frontend && node --test src/lib/hosts/motion.test.ts`. Expected: 6 pass: lands and settles; same mood nods; last of two changes wins; reduced motion holds still; vowels open and stops close; feet and rigid parts hold.
- [ ] **Step 3:** See the tests bite: in `go()`, comment out the `if (mood === this.mood)` block; "a nod, not a hop" must fail. Put it back.

### Task 3: The stage

**Files:**
- Create: `frontend/src/lib/hosts/still.ts`, `gl.ts`, `HostStage.svelte`

**Interfaces:**
- Consumes: `Motion`, `build`, `Rig`, `Mouth` (Task 2); the art (Task 1).
- Produces: `still(host, mood, bust = false): string`; `<HostStage host mood? speaking? said? mouth? />` where `said` is the line typed so far and `mouth` is `() => Mouth`, passed only while singing.

- [ ] **Step 1:** `git am $P/0003-*.patch`
- [ ] **Step 2:** `cd frontend && npm run check`. Expected: 0 errors, 0 warnings. Nothing uses the stage yet; Task 5 shows it.

### Task 4: The mouth of a sung note

**Files:**
- Modify: `frontend/src/lib/choir.ts`, `frontend/src/lib/music.svelte.ts`
- Test: `frontend/src/lib/choir.test.ts`

**Interfaces:**
- Consumes: `Mouth` (Task 2).
- Produces: `mouthAt(notes, now): Mouth`; `MenuChoir.mouthOf(host)`; `music.mouthOf(host: Host): Mouth`.

- [ ] **Step 1:** `git am $P/0004-*.patch`. It changes no sound: `playVocalNote` also writes down when each lead note starts and ends, and the mouth for its vowel.
- [ ] **Step 2:** `cd frontend && npm run check && node --test src/lib/choir.test.ts`. Expected: all pass, with "mouthAt opens for the note in the air, closes between notes and forgets the past".

### Task 5: Full body, everywhere

**Files:**
- Modify: `frontend/src/lib/HostFullBody.svelte` (rewritten), `FrontLine.svelte`, `RulesStory.svelte`, `Report.svelte`, `whatsnew.ts`; `frontend/src/routes/+layout.svelte`, `start/+page.svelte`, `settings/+page.svelte`, `team/+page.svelte`

**Interfaces:**
- Consumes: `HostStage` (Task 3), `music.mouthOf` (Task 4).
- Produces: `<HostFullBody host mood? speaking? said? singing? singLevel? />`. `active` is gone.

- [ ] **Step 1:** `git am $P/0005-*.patch`. Set the date in `whatsnew.ts` to the day this ships.
- [ ] **Step 2:** `cd frontend && npm run check`: 0 errors. `grep -rn "<HostFullBody" src | grep " active"`: nothing.
- [ ] **Step 3:** Open the sign-in screen signed out (`npx vite dev --host 127.0.0.1 --port 5391`): it matches `seen-signin.webp`.

### Task 6: Portraits

**Files:**
- Modify: `frontend/src/lib/HostPortrait.svelte` (rewritten), `HostDialogue.svelte`, `HostCard.svelte`, `Tour.svelte`, `frontend/src/routes/turf/rules/+page.svelte`

**Interfaces:**
- Consumes: `still` (Task 3).
- Produces: `<HostPortrait host mood speaking />`. `active` is gone.

- [ ] **Step 1:** `git am $P/0006-*.patch`
- [ ] **Step 2:** `cd frontend && npm run check && npm test && npm run build`. Expected: 0 errors, 253 pass, built.
- [ ] **Step 3:** `grep -rl "data:image/webp" build/_app` finds nothing: no art inside the JS.

### Task 7: Look at all of it, signed in

An isolated brain (`PPPP_BRAIN_URL` at itself, its own port and database) with a dev sign-in, a Magma player and an Aqua player, each with a game running. Muted headless Chrome at 1440x900, 390x844 and 844x390.

- [ ] **Menu:** open it from a screen other than Play, so the duet sings. Cinder at the top, Reef at the bottom, clear of the links and the duet bar; mouth shut in the rests; the notes float. Then close and open it ten times: no error in the console. Position: `.menu-host` and `.high` in `+layout.svelte`. The new figures are slimmer than the old in the same box: widen `.menu-host` if they look small.
- [ ] **Phone menu:** the same, opened by tap and by drag, on both sides.
- [ ] **Start:** pick each side: the chosen host is hyped, the other is not.
- [ ] **Team** (the 90x98 box on a phone shows head and body, not only legs), **Settings**, **Rules** (lips follow the words; the plate under each host is not covered by shoes).
- [ ] **Portraits:** welcome, tour, a toast, `/turf/rules`. Faces are not cut by the frame.
- [ ] **Reports:** Admin → Previews, a daily and a finale to the end. Same layout as before, new faces.
- [ ] **Reduced motion** on the menu and rules: poses, no movement but the mouth.
- [ ] Fix what is wrong in the file that owns it, `npm run check && npm test`, commit as `Hosts: fit <screen>`.
- [ ] **Ask the user to try a real phone** (menu open, song playing, a few minutes): smooth, not hot, Safari included. Nobody else can check this.

### Task 8: Hand over

- [ ] `cd frontend && npm run check && npm test && npm run build`; `helm lint chart` is not needed, nothing there changed.
- [ ] Commit the spec and this plan, without the patches:

```bash
git add docs/superpowers/specs/2026-12-28-hosts-and-report-show-design.md docs/superpowers/plans/2026-12-28-hosts-in-motion.md docs/superpowers/plans/2026-12-28-hosts-in-motion/*.webp
git commit -m "Docs: hosts in motion, spec and plan

Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>"
```

- [ ] Tell the user what was seen, what was not, and ask before pushing or opening the PR.
