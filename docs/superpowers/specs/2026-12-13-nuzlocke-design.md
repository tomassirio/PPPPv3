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
   - Gift/static detection: the met location / origin fields (pret `metLocation`, egg flag, fateful
     encounter / met-level conventions) or catching outside a wild battle — whatever is reliable,
     documented in code.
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

## Site

- /play (Never Taxi): the current area's status beside the screen: "First encounter available",
  "Used: Wurmple", "Shiny: catch it, it's free".
- Graveyard (trainer page tab and /play side panel): nickname, species, level, area, time of death.
- Game over screen as above; mode picker afterwards (all three modes).
- Toasts: "NAME fainted and is gone", illegal catch, "Your party is gone: N Pokémon came from the PC".

## Storage

- Postgres (lose it and it hurts): `nuzlocke_areas (run, area, species, shiny, at)`,
  `nuzlocke_dead (run, personality, otid, nickname, species, level, area, at)`, families caught
  (derivable from the run's catches; store if simpler).
- Removals and refills are pending actions retried until they land, like gifts.

## Testing

- gen3: party removal and PC-to-party writes on real save states (`PPPP_TEST_ROMS`), read back.
- rules: death detection from snapshots, area first encounter with dupe and shiny clauses, illegal
  catch detection, gifts exempt, party wipe, game over.
- patch: on each of the three ROMs, boot, apply, verify the patched bytes; an emulator test that
  reaches the naming screen if a fixture save allows it, otherwise byte-level checks only (say so).
