# Nuzlocke rules for Never Taxi

Never Taxi (mode `nuzlocke`) today only changes rates (turf and Points ×1.6). This makes the game
enforce the Nuzlocke rules. Builds on play modes (`2026-12-11-rookie-mode-design.md`) and the
battle reading of battle advice (`2026-12-12-battle-advice-design.md`).

## Decisions (user, 2026-12-13)

- The game enforces the rules. No penalties, no strikes: the brain and a patched game make breaking
  them impossible.
- Core rules: a fainted Pokémon is dead; only the first wild encounter of an area may be caught; every
  Pokémon must be nicknamed.
- Dupe clause and shiny clause apply.
- Whole party dead but living Pokémon in the PC: play goes on with those.
- No living Pokémon anywhere: game over. The run ends, the player starts over and may pick any mode.
- Nicknames: after a catch the "Give a nickname?" question is skipped; the naming screen opens with
  the title "Name your POKéMON!" and END does nothing while the name is empty or the species name.
- Gift and static Pokémon (starter, Castform, Beldum, fossils, Wynaut egg, legendaries) are allowed:
  they do not use an area's encounter. They must be nicknamed and the death rule applies.
- A Never Taxi game starts after the mode is chosen, so there is nothing from before to grandfather.
- No refunds: Points and turf earned before a death or a game over are kept.
- Game clear (added 2026-12-13): entering the Hall of Fame ends the Nuzlocke rules for that run; see
  "Game clear" below.

## Rules, exactly

1. **Death.** A party Pokémon seen at 0 HP is dead (keyed by personality value + OT id). As soon as the
   player is free on the overworld (the gift delivery condition), the brain removes it from the party
   (shifting the rest up, count − 1). Dead Pokémon found later in the PC boxes are removed too.
2. **Areas.** An area is the region-map section (the `where` zone / map section). The first wild
   battle in an area, ending any way (catch, flee, faint, run), uses the area's encounter: record the
   species. Trainer battles never count.
   Only once the run has had a Poké Ball (added 2026-12-13): before, a wild battle uses nothing,
   and the Here line says "No Poké Balls yet: this one doesn't count" (status `noballs`). Any ball
   item (ids 1–12) with a quantity in the bag's ball pocket (`Snapshot.Balls`: SaveBlock1
   bagPocket_PokeBalls, 16 slots after the key items, R/S 0x600, Emerald 0x650 with quantities XORed
   with the key's low half) counts. Having had one is stored for the run (`nuzlocke_balls`): running
   out later frees nothing. Catches need balls anyway, so the illegal-catch rule is unchanged.
3. **Dupe clause.** A first encounter whose evolution family the run has already caught (dead ones
   included) does not use the area; the next new family does.
4. **Shiny clause.** A shiny wild Pokémon may always be caught and never uses the area.
5. **Illegal catch.** A newly caught Pokémon (met location = an area whose encounter is already used
   by another species, not shiny, not a gift/static) is removed at the next free overworld moment;
   the player gets a toast: "You already had your Route 104 encounter (Wurmple). ZIGZAGOON was
   released."
   - Gift/static detection (built, `nuzlocke.Step`): a new Pokémon counts as a catch only when the
     last wild battle the brain saw was against its species. Then these are free too: eggs, met level
     0 (hatched), met location 0xFF (fateful: the season prizes), another trainer's OT id (in-game
     trades), shiny, and a static battle (gBattleTypeFlags ROAMER 0x400, KYOGRE_GROUDON 0x1000,
     LEGENDARY 0x2000, REGI 0x4000, the same bits in both families). Scripted statics with no flag
     (Kecleon, the Voltorb and Electrode balls, Sudowoodo; review fix) are static too: every scripted
     wild battle (`dowildbattle`, BattleSetup_StartScriptedWildBattle, and the legendaries') sets
     `gMain.savedCallback = CB2_EndScriptedWildBattle` (Emerald 0x080B0B6C; R/S 1.0 0x08081CEC,
     1.1/1.2 0x08081D0C), which `gen3.ReadBattle` reads, where a grass battle returns through
     CB2_EndWildBattle. So they never use the area and are never illegal.
   - Birch's first battle (BATTLE_TYPE_FIRST_BATTLE 0x10) is no wild battle: it never uses Route 101.
   - A catch in an area with no recorded encounter (the brain missed the battle) becomes that area's
     encounter. Catching a dupe uses the area. One catch per area: a second one there is released.
   - Pokémon present at the first report after a brain start are known, not judged.
6. **Party wipe.** When the party holds no living Pokémon and the PC does, the brain moves up to 6
   living Pokémon from the PC into the party (first box order), on the next free moment.
7. **Game over.** No living Pokémon in party, PC or Day Care (eggs do not count): the run ends with a reason
   `nuzlocke`. The player sees a Game over screen (their Graveyard, how far they got), then starts a
   new run on the same side with a fresh save and picks any mode. Points and turf stay in history.
8. **No party, no rules** (added 2026-12-13). A report with no party (Birch's intro and the truck
   before the starter; a saved game's title screen, whose save is loaded but whose party comes only at
   Continue) judges nothing: no death, catch, party wipe or game over. The game never runs on an empty
   party after the starter (`gen3.Tidy` refuses one).
9. **A new game** (added 2026-12-13). A report whose trainer (`gen3.Snapshot.OTID`: the trainer id
   and secret id, 0 until the intro ends) differs from the one the run's Nuzlocke has seen is a new
   game in the cartridge (no in-game save, a console restart, New Game): the run's Nuzlocke starts
   over with fresh rules (areas, Graveyard, the Poké Ball flag and the memory go; the catch block
   empties; the live `nuzlocke` message carries `newGame` and /nuzlocke reloads). Same run, same
   mode, rates and turf: a game over stays the only way to change the mode.

## The patched game (nicknames)

When a `nuzlocke` Pib's console boots (and the run is not cleared: rules end at the Hall of Fame),
the brain patches the ROM copy it sends the console (`gen3.PatchNicknames`, from `cartOf`; files on
disk untouched, SHA1 still the unpatched ROM's, so states stay valid; nothing ROM-derived committed:
originals are checked by CRC-32, pointer symbols or all-0xFF). Addresses from the pret .sym files,
checked on Emerald, Ruby 1.2 and Sapphire 1.2 only; any other revision → no patch, logged once per
cartridge, and the fallback below.

- After a catch: no question and no yes/no. The script's `printstring STRINGID_GIVENICKNAMECAPTURED;
  waitstate` (10 0D 01 3A) becomes `pause 0; waitstate` (39 00 00 3A): same length and the same
  instruction boundaries, so a save state taken inside it on either ROM resumes cleanly on the
  other. And `trygivecaughtmonnick` case 0 does what YES does
  (state 2, fade), so the naming screen follows "Gotcha!" (or the Pokédex page) directly.
- Gift prompts: every `msgbox <nickname text>, MSGBOX_YESNO` (Emerald 14 + Birch's starter, R/S
  3 + Birch's) becomes `setvar VAR_RESULT, YES`: no question, straight to the naming screen.
  Gifts with no prompt at all (R/S Castform) need the fallback.
- Naming screen (every Pokémon one, Name Rater too): title "Name your POKéMON!" (a string in the
  ROM's 0xFF tail at 0x08FFF800); END (A on OK) does nothing while the name is only spaces or
  equals the species' name, case-blind (a-z folded to A-Z before the compare, as the brain's check):
  a routine in the same free space replaces `sKeyboardKeyHandlers[OK]`.
- No fallback (user, 2026-12-13): the site's "Name your POKéMON" box, `POST /api/v1/nuzlocke/name`,
  the typed names and the nickname write (`gen3.Nickname`) are gone; the box showed for the starter
  while the game's own patched naming screen was open. Known gaps (ponytail in `cartOf`): an
  unpatched revision enforces no nicknames, and R/S Castform and hatched eggs have no prompt to
  patch, so they may keep their species' name.
- When the patch applies: `cartOf` patches only for a Never Taxi Pib whose run is not cleared, when
  the console boots. ponytail: a run cleared mid-session keeps the patch until the console restarts.

## The patched game (catch block, added 2026-12-13)

User report: on Route 101 the encounter was used (Wurmple), yet a ball caught a Poochyena, released
only afterwards. Now the game refuses the ball: "You already caught a POKéMON in this area!" in the
bag, the way it says "The BOX is full."; the ball stays, A goes back to the bag.

- ROM (`gen3.PatchCatchBlock`, from `cartOf` next to the nickname patch, same condition): every
  ball (items 1–12) has `gItems[i].battleUseFunc = ItemUseInBattle_PokeBall`; the twelve slots point
  at a Thumb routine at 0x08FFF900 (the 0xFF tail after the nickname patch; PR #58's sprites take
  0x08FFF000–0x08FFF7FF) that tail-calls the original unless: no trainer or static flag in
  gBattleTypeFlags (TRAINER|ROAMER|KYOGRE_GROUDON|LEGENDARY|REGI), gMain.savedCallback is not
  CB2_EndScriptedWildBattle (Kecleon, Voltorb balls, Sudowoodo, legendaries: the signal the rules
  use), the bit of gMapHeader.regionMapSectionId is set, gEnemyParty[0]'s personality is not the
  allowed one, and it is not shiny (personality vs otId). Then it runs the BOX-full branch with our
  string (Emerald `DisplayItemMessage(task, FONT_NORMAL, text, CloseItemMessage)`; R/S
  `Menu_EraseWindowRect(0,13,13,20)` and `DisplayItemMessageOnField(task, text,
  CleanUpItemMenuMessage, 1)`). Originals checked: ItemUseInBattle_PokeBall's CRC-32 (which pins the
  calls repeated), the twelve slots' pointer, free space all 0xFF. Emerald, Ruby 1.2, Sapphire 1.2.
- RAM (`gen3.CatchBlockRAM` 0x0203FE00, 36 bytes): 32 bytes, one bit per region map section, then the
  personality the block lets through. EWRAM past every game's last variable (pret .sym: Emerald ends
  at 0x0203CF64, R/S at 0x0203A3D5; R/S's gSharedMem is the first 0x20000): nothing in the game
  reads or writes it, no save holds it; a save state does (all of RAM). Zero at boot and after a soft
  reset: nothing blocked until it is written again.
- Who writes it: the brain sends `Result.Used` (the areas with a recorded encounter) and
  `Result.Allow` (the wild Pokémon whose battle is an area's encounter, `BattleMon.PID`, so its own
  ball is still thrown; the same species again after it got away too, as the rules allow) through
  the worker's `block` op when they change (`app.blocks`: one send per Pib at a time, the latest,
  a failed one again at the next report), zero when the rules stop. The play socket's cart carries
  the latest to a new placement (`Cart.Block`). The worker keeps it on the console and pokes it at
  every read (1 s), so a boot, a resumed state or a soft reset has it back within a second. A plain
  RAM write the game only reads at a ball's use: no hold, no free-overworld wait.
- Timing: the worker reads every second at the battle's choice and reports a battle change at once,
  so the area is used ~1–2 s into its first battle; the next battle there is a new personality and
  is blocked from its first turn. Residual: a first battle fled within a second of its menu is never
  seen (by the rules either); an unpatched revision, or the second before the block lands, falls back
  to the release after the catch (unchanged).
- Not covered: the Safari Zone's own BALL command (no bag; a Safari catch in a used area is
  released afterwards).
- After a Nuzlocke write the worker reports at its next read, and a report whose party differs from
  the last one sends the live `{"t": "party"}`: /play reloads its party card at once.

## Game clear (added 2026-12-13)

- Game clear = the Hall of Fame: `FLAG_SYS_GAME_CLEAR` (pret SYSTEM_FLAGS + 0x4; R/S 0x804,
  Emerald 0x864), already read as `Snapshot.GameClear`. The first report of an active run with it
  set records `runs.cleared_at` and `runs.cleared_mode` (the Pib's mode then; none counts as
  Experienced), once.
- Never Taxi: every rule stops (deaths, areas, releases, refills, game over; the
  patch at the next console boot). Toast and alert: "You beat the Champion! The Nuzlocke rules are over."
- Rookie: becomes Experienced (Rookie features go with the mode); a failed write is tried again at
  each report until it holds. "You beat the Champion! You're
  Experienced now."
- Experienced: "You beat the Champion! Your turf counts ×1.2 from now on."
- Rates (`pibs.Rate(mode, cleared)`, `pibs.PointsRate(mode, cleared)`) follow the mode the game was
  cleared in, whatever the mode later: Never Taxi turf ×1.6, Points ×1; Experienced turf ×1.2,
  Points ×1; Rookie ×1, ×1. Not cleared: the mode's rates as before.
- Settings and /mode say it: "Champion: Nuzlocke rules are over. Turf ×1.6 · Points ×1",
  "Champion: Turf ×1.2 · Points ×1". The alert (kind `champion`) leads to Settings.

## Delivery

- Every report of a Never Taxi run runs `nuzlocke.Step`; what the game must lose (dead and released
  Pokémon still in the party or the boxes) and the party refill go to the worker in one
  `nuzlocke` op (`gen3.Tidy`), only while the player is free on the overworld; refused,
  it is tried again every 3 s, 10 times, then at the next report. Nothing is queued: each report
  works out again what is pending from the stored dead and the snapshot.
- Faints in a battle that is not real are never deaths (review fix):
  - a link battle (`Battle.Link`) and 30 s after it, counted from the first report out of it;
  - an invasion or live PvP battle: `link.Service.Battling(pib)`, from Invade until the Pib is back on
    the overworld (ponytail: an end never seen stops counting 30 min after it began);
  - a Battle Tent or Frontier challenge, and R/S's Battle Tower (`gen3.Held`: their lobbies,
    corridors and battle rooms; the game puts the party back after). On those maps the rules only
    watch: rentals are not judged, named or removed, and there is no game over.
  A Pokémon seen at 0 HP then is spared until a report shows it with HP again (a real faint while
  spared is not caught: ponytail, it has to be healed first anyway).
- After a live PvP battle every party is healed (`gen3.HealWrites`, the game's HealPlayerParty, run by
  the worker once the battle is seen over and the player is free), as an AI invasion's script
  already does: before, a PvP battle returned through CB2_ReturnToField with its fainted at 0 HP.
- A game over's result is never delivered, and no write goes to a run no longer under the rules
  (mode changed, cleared); `gen3.Tidy` refuses to write a party with no living Pokémon
  (`ErrNoLiving`). A party Pokémon removed while holding mail frees its SaveBlock1 mail slot.
- A failed Postgres write reloads the stored rows at the next report but keeps the memory of the
  reports (known Pokémon, last foe, link window, spared), forgetting only that report's new Pokémon.
- Snapshots now carry the PC boxes' and the Day Care's Pokémon (`Snapshot.Boxes`, `Snapshot.Daycare`)
  and each Pokémon's OT id, nickname, met location and met level.

## Site

- /play (Never Taxi): the current area's status as one line under the zone title of the Here card
  (and in the Here row on phones), only while the rules are active: "First encounter available",
  "Encounter used: Wurmple" (also while the area's first wild battle is on), "Shiny: catch it, it's
  free", "A special Pokémon: catch it, it's free" (static), "Already have Zigzagoon's family: this
  one doesn't count" (a dupe). No panel beside the screen, no Graveyard on /play.
- Graveyard (trainer page tab and the /nuzlocke page): nickname, species, level, area, time of death.
- Game over screen as above (`/gameover`: Graveyard, badges, Pokédex caught, play time, Start over);
  mode picker afterwards (all three modes: the game over clears the mode). Start over is
  `POST /api/v1/run/again`: the same game and side, the newest cartridge, a fresh save (saves go by
  run id); the ended run is inactive and archived at the next brain start.
- Toasts: "NAME fainted and is gone", illegal catch, "Your party is gone: N Pokémon came from the PC".
- After a game over a Pib belongs on /gameover until Start over, on any page and after a reload
  (`belongs` in `modes.ts`: no mode, no active run, an ended one; the layout asks `GET
  /api/v1/run/ended` when the mode is empty and sends nowhere until it knows), never /mode first.
- The Game over sequence (added 2026-12-13): the live `gameover` on /play plays ~4.6 s over the
  screen (`GameOver.svelte`, CSS only): the last frame drains to grey and darkens, the screen shakes,
  GAME OVER drops in letter by letter in the pixel font, the fallen's nicknames pass, black; then
  /gameover, whose content fades in. Reduced motion: a fade to black. Other tabs fade straight to
  /gameover. The save: `runs.End` makes the run inactive; its files go to `<data>/archive` at the
  next brain start; Start over (`Again`) starts a fresh save (saves go by run id).

## The Nuzlocke page (added 2026-12-13)

- `/nuzlocke`, a rail and drawer entry for Never Taxi Pibs only (still there after the Hall of Fame,
  as history; a game over clears the mode and so the entry). Others: "Only for Never Taxi players."
- Header: "Rules active", the Champion line after the game clear, or Game over; counts: living in
  the party and the PC (+ Day Care) from the latest report since the brain started (hidden when
  unknown, e.g. after the clear), fainted, areas used of the areas with wild Pokémon, shinies.
- The map: the turf map's region picture and hoenn.ts grid. Towns and routes are their grid cells;
  caves, woods, the sea floor and the rest are dots at their `gRegionMapEntries` box (side by side
  when they share one). Caught (green), caught then fainted (red), got away (hatched grey), not met
  yet (outline), ★ a shiny caught there. Tap for the area's encounter (sprite, nickname); the list
  below is the same data for phones and screen readers. The area you are in starts selected.
- No outcome column: an area's encounter that is not caught (`caught_pid` null) got away. The
  Pokémon's nickname and shininess come from the latest report (`Result.Mons`), the fainted from the
  Graveyard.
- `GET /api/v1/nuzlocke` adds `areas` (`nuzlocke.Map`: `gen3.Areas.Wild`, the areas with wild
  Pokémon from the ROM's encounter headers, and the stored encounters) and `alive`.
- You are here (added 2026-12-13): a pulsing gold pin (the turf map's own pin colour) with "YOU"
  on the area you are in: its cell's centre, or its dot. From the live `nuzlocke` message's area
  (sent when the area status changes, so as you move), else the page's own status.
- The rules in plain words (with "Encounters count once you have Poké Balls."), the dupe and shiny clauses and what is free. No settings.

## Bloodstains (added 2026-12-13)

- A Never Taxi blackout is a party wipe: the stain says so. "NAME's party was wiped out here · 2 d
  ago", or "NAME's run ended here" when it was the game over; deep red, a pixel skull, and the fallen
  in a row (dex sprite, "† Nickname"). Reactions, Replay and Remove as before. On the screen the
  stain is a larger, darker pool with a skull (24 px over its tile) instead of the red splat.
- The join (`app.wipeOf`): the blackout report's party (eggs aside), by key (personality, OT id),
  against the run's Graveyard. Every one must be there, or it is a plain stain (rules off or
  cleared, a spared faint, a failed write). No time window: the party that blacked out is exactly
  the party that fell. The recorder runs the rules before marks so the report's own deaths are
  stored. Game over: the rules ended the run on that report (`runs.end_reason = 'nuzlocke'`).
- Stored in the stain's Redis JSON (`wipe: {over, fallen: [{nickname, species, level}]}`), sent as
  the live `ground` message's `wipe`; no migration (stains are Redis). Older stains have none.

## Storage

- Migration `0031_nuzlocke_trainer.sql`: `nuzlocke_trainer (run_id, otid)`, the trainer the run's
  Nuzlocke belongs to; filled for older runs from a caught encounter's `caught_otid`.
- Migration `0030_nuzlocke_balls.sql`: `nuzlocke_balls (run_id, at)`, the run's first Poké Ball.
- Migration `0029_nuzlocke.sql`. Postgres: `nuzlocke_areas (run_id, area, species, caught_pid,
  caught_otid, at)` (no shiny column: a shiny never uses an area), `nuzlocke_dead (run_id,
  personality, otid, cause fainted|released, nickname, species, species_name, level, area, at)`;
  `runs.ended_at, end_reason ('nuzlocke'), cleared_at, cleared_mode`; alert kind `champion`.
- Families caught are not stored: the dupe clause reads the Pokédex's caught flags of the report
  (dead ones stay caught there), with `gen3.Family` (first stages, generated once from the ROMs'
  gEvolutionTable).
- Removals and refills are worked out again at every report until they land (see Delivery).

## Testing

- gen3: party removal and PC-to-party writes on real save states (`PPPP_TEST_ROMS`), read back.
  Built: `emu.TestNuzlockeWrites` boots each of the three ROMs to a new game (no .sav), puts Mews
  into the PC (`gen3.BoxMon`), refills the empty party from the PC, renames one, removes one from
  the party and one from the boxes, and reads it all back after the game ran on. The moved
  Pokémon's stats are checked against the formula from the IVs read back, not against the game's
  own CalculateMonStats.
- rules: death detection from snapshots, area first encounter with dupe and shiny clauses, illegal
  catch detection, gifts exempt, party wipe, game over.
- catch block (built): `emu.TestCatchBlock` patches each of the three ROMs (both patches), reads every
  changed byte back, starts a new game, puts 5 Poké Balls in the bag, injects givemon,
  setwildbattle and dowildbattle, and from a state at the battle's first choice opens the bag and
  uses the ball under crafted RAM: area used → refused (5 balls left, the message, back in the bag
  with A); area free, the allowed personality, a shiny, a scripted battle → thrown.
  `gen3.TestCatchBlock` checks the routine's calls against the original's bl targets and pool;
  `nuzlocke.TestCatchBlock`, `app.TestCatchBlockHook`, `worker.TestCatchBlock` the rest.
- patch: on each of the three ROMs, boot, apply, verify the patched bytes; an emulator test that
  reaches the naming screen if a fixture save allows it, otherwise byte-level checks only (say so).
