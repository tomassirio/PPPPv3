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
     LEGENDARY 0x2000, REGI 0x4000, the same bits in both families). ponytail: scripted statics with
     no flag (Kecleon, the Voltorb and Electrode balls, Sudowoodo) count as the area's wild encounter.
   - A catch in an area with no recorded encounter (the brain missed the battle) becomes that area's
     encounter. Catching a dupe uses the area. One catch per area: a second one there is released.
   - Pokémon present at the first report after a brain start are known, not judged.
6. **Party wipe.** When the party holds no living Pokémon and the PC does, the brain moves up to 6
   living Pokémon from the PC into the party (first box order), on the next free moment.
7. **Game over.** No living Pokémon in party or PC (eggs do not count): the run ends with a reason
   `nuzlocke`. The player sees a Game over screen (their Graveyard, how far they got), then starts a
   new run on the same side with a fresh save and picks any mode. Points and turf stay in history.

## The patched game (nicknames)

When a `nuzlocke` Pib's console boots (and the run is not cleared: rules end at the Hall of Fame),
the brain patches the ROM copy it sends the console (`gen3.PatchNicknames`, from `cartOf`; files on
disk untouched, SHA1 still the unpatched ROM's, so states stay valid; nothing ROM-derived committed:
originals are checked by CRC-32, pointer symbols or all-0xFF). Addresses from the pret .sym files,
checked on Emerald, Ruby 1.2 and Sapphire 1.2 only; any other revision → no patch, logged once per
cartridge, and the fallback below.

- After a catch: no question and no yes/no. The script's `printstring STRINGID_GIVENICKNAMECAPTURED;
  waitstate` become four `waitstate`s, and `trygivecaughtmonnick` case 0 does what YES does
  (state 2, fade), so the naming screen follows "Gotcha!" (or the Pokédex page) directly.
- Gift prompts: every `msgbox <nickname text>, MSGBOX_YESNO` (Emerald 14 + Birch's starter, R/S
  3 + Birch's) becomes `setvar VAR_RESULT, YES`: no question, straight to the naming screen.
  Gifts with no prompt at all (R/S Castform) need the fallback.
- Naming screen (every Pokémon one, Name Rater too): title "Name your POKéMON!" (a string in the
  ROM's 0xFF tail at 0x08FFF800); END (A on OK) does nothing while the name is only spaces or
  equals the species' name: a routine in the same free space replaces `sKeyboardKeyHandlers[OK]`.
- Fallback (unknown ROM or a Pokémon found without a nickname): a required "Name your POKéMON" box
  beside the screen on /play; the brain writes the typed name (game charset, ≤ 10 chars) into the
  Pokémon's nickname field (outside the encrypted substructures, so no checksum change).
  Built (this branch): a Pokémon whose nickname equals its species name (case-blind) is unnamed;
  `POST /api/v1/nuzlocke/name` checks the name (letters, digits, space, `. , ' ! ? - / ♂ ♀`, not the
  species') and the brain writes it (`gen3.Nickname`) at every report until one shows it.
  ponytail: typed names wait in the brain's memory; a restart before the write asks again.
- When the patch applies: `worker.Cart.Nuzlocke` is true for a Pib in Never Taxi whose run is not
  cleared (set by the brain when the console boots). The patch must check it, so a Champion's game
  boots unpatched.

## Game clear (added 2026-12-13)

- Game clear = the Hall of Fame: `FLAG_SYS_GAME_CLEAR` (pret SYSTEM_FLAGS + 0x4; R/S 0x804,
  Emerald 0x864), already read as `Snapshot.GameClear`. The first report of an active run with it
  set records `runs.cleared_at` and `runs.cleared_mode` (the Pib's mode then; none counts as
  Experienced), once.
- Never Taxi: every rule stops (deaths, areas, releases, refills, game over, the nickname box, and
  the patch through `Cart.Nuzlocke`). Toast and alert: "You beat the Champion! The Nuzlocke rules are over."
- Rookie: becomes Experienced (Rookie features go with the mode). "You beat the Champion! You're
  Experienced now."
- Experienced: "You beat the Champion! Your turf counts ×1.2 from now on."
- Rates (`pibs.Rate(mode, cleared)`, `pibs.PointsRate(mode, cleared)`) follow the mode the game was
  cleared in, whatever the mode later: Never Taxi turf ×1.6, Points ×1; Experienced turf ×1.2,
  Points ×1; Rookie ×1, ×1. Not cleared: the mode's rates as before.
- Settings and /mode say it: "Champion: Nuzlocke rules are over. Turf ×1.6 · Points ×1",
  "Champion: Turf ×1.2 · Points ×1". The alert (kind `champion`) leads to Settings.

## Delivery

- Every report of a Never Taxi run runs `nuzlocke.Step`; what the game must lose (dead and released
  Pokémon still in the party or the boxes), the party refill and typed names go to the worker in one
  `nuzlocke` op (names, then `gen3.Tidy`), only while the player is free on the overworld; refused,
  it is tried again every 3 s, 10 times, then at the next report. Nothing is queued: each report
  works out again what is pending from the stored dead and the snapshot.
- Deaths are not counted in a link battle (`Battle.Link`) or for 30 s after one: the game gives the
  party back after a link battle (Cable Club, invasions).
- ponytail: Battle Tower and Frontier faints count as deaths.
- Snapshots now carry the PC boxes' Pokémon (`Snapshot.Boxes`) and each Pokémon's OT id, nickname,
  met location and met level.

## Site

- /play (Never Taxi): the current area's status beside the screen: "First encounter available",
  "Used: Wurmple", "Shiny: catch it, it's free"; also "This Wurmple is your encounter here" (the
  area's first wild battle is on), "A special Pokémon: catch it, it's free" (static) and "You
  already have Zigzagoon's family: this one doesn't count" (a dupe).
- Graveyard (trainer page tab and /play side panel): nickname, species, level, area, time of death.
- Game over screen as above (`/gameover`: Graveyard, badges, Pokédex caught, play time, Start over);
  mode picker afterwards (all three modes: the game over clears the mode). Start over is
  `POST /api/v1/run/again`: the same game and side, the newest cartridge, a fresh save (saves go by
  run id); the ended run is inactive and archived at the next brain start.
- Toasts: "NAME fainted and is gone", illegal catch, "Your party is gone: N Pokémon came from the PC".

## Storage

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
- patch: on each of the three ROMs, boot, apply, verify the patched bytes; an emulator test that
  reaches the naming screen if a fixture save allows it, otherwise byte-level checks only (say so).
