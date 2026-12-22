# PPPPv3 Social (3) — design

Date: 2026-12-08. Status: the user's decisions folded in, awaiting spec review.

Roadmap item 3, "Social": chat, DMs, mentions, the alerts bell, bubbles over the game, ghosts of the
other Pibs, notes on the ground, bloodstains and footprints. The design canvas (boards ChatPhone,
NotifyDesk, NotifyPhone, PlayGround, PlayDesk) is the look; where it disagrees, the decisions below
win. v2 (PPPPv2 `CLAUDE.md`, `NoteService`, `NoteComposer.svelte`, `Ghosts`) is the precedent for
chat, ghosts, notes, bloodstains, mail and its ConfigMap of settings.

## Decisions

- **Everyone can talk to everyone.** Four channels: `team` (your side, the default), `all`,
  `dm` (any two Pibs, across sides too) and `say` (nearby: everyone on your map, both sides).
- **Other Pibs are ghosts, as in v2.** Every Pib on your map is drawn over your screen as their
  game's player sprite (Brendan or May), in their game's palette, translucent, with a name tag.
  Lines from them (`say`, `team`, `all` you can read) show as a bubble over their ghost; DMs and
  mentions show as an edge bubble with the name. Everything also lands in the chat panel.
- **Mentions:** `@handle`, `@team`, `@all`, open to every Pib (`@all` rate-limited).
- **Alerts bell** on every page: DMs, mentions, "your zone was lost", reactions to your stains.
- **Email alerts:** opt-in per Pib, a digest of unread alerts, through Brevo's SMTP relay as v2
  does, from `pppp-v3@tomassir.io`.
- **History is kept**, retention is a setting. Every tunable comes from the chart.
- **Emoji are allowed** in chat. Notes have no free text.
- **Notes on the ground** come back from v2 as templates: a phrase and a word from fixed lists,
  optionally two parts joined by a conjunction (Dark Souls). Public (both sides read them: the place
  to mislead) or team-only. Allowed anywhere you stand free, gyms and the League included. Others
  rate a note "Good".
- **Bloodstains** mark where a Pib blacked out, with a replay of the last 5 s; others react with
  v2's six faces.
- **Footprints:** in the game, the tiles other Pibs walked show prints in **their side's colour**
  (Magma red, Aqua blue), shaped by how they moved (walking, running, a bike, a Mach Bike sprint, an
  Acro Bike jump), fading out over 1 h; the turf map also shows where the enemy has been
  recently. A Pib may **go dark** for an hour, once every 24 hours: no footprints (in the game or on
  the turf map), everything else as usual.
- **Moderation:** admins delete any line, note or stain and mute a Pib; a Pib deletes their own. No
  editing: delete and send again.
- **Storage rule** as always: lose it and it hurts → Postgres; rebuildable → Redis; files for GIFs.

## Scope

In: the four channels with history; handles; mentions; ghosts, bubbles and edge bubbles on `/play`;
the alerts bell and the email digest; notes with the composer; bloodstains with replays and
reactions; footprints and going dark; mute and delete; the chart settings; one site-wide live
socket.

Out (later): map pings; tick results in the bell; quiet hours and phone buzz (canvas NotifyDesk);
reactions to chat lines and notes; the bloodstain's foe line (needs Gen 3 battle reads);
`/dance`-style commands; message editing; blocking a Pib; side switching (on hold). God messages
and prayers are not in v3: the buddy system (canvas BuddyDesk, BuddyPhone) replaces them and is its
own roadmap item.

## Where a Pib is

Ghosts, `say`, notes, stains and footprints all need each Pib's map and tile.

**Gen 3 keeps the player's tile in `SaveBlock1.pos`**, a `Coords16` (two `s16`, x then y) at offset
`0x00`, right before `location` (`0x04`, which `gen3.Read` already uses for map group and number):

- pokeemerald `include/global.h`: `struct SaveBlock1 { /*0x00*/ struct Coords16 pos; /*0x04*/
  struct WarpData location; ...}`; pokeruby `include/global.h` line 668, the same layout at the fixed
  `0x02025734`.
- It follows the player: pokeemerald `src/fieldmap.c` `CameraMove` adds each step to
  `gSaveBlock1Ptr->pos` (`SetPositionFromConnection` moves it across map seams), and
  `src/overworld.c` `InitObjectEventsLocal` spawns the player avatar at `GetCameraFocusCoords`,
  which is `pos + MAP_OFFSET`. pokeruby `src/fieldmap.c` `CameraMove` does the same on `gSaveBlock1`.
- So `pos` is the player's tile in map coordinates (no `MAP_OFFSET`), in the first 4 bytes of the
  SaveBlock1 copy `gen3.Read` already makes. Battles leave it alone (a blackout reads where the
  battle was). Ceiling: in a scripted camera pan (cutscenes) `pos` is the camera, not the player;
  the ghost drifts for those seconds.

**In the overworld, and free.** Two more reads, from pret's `.sym` files (symbols branch) like the
RAM addresses in `gen3.go`:

- `ow`: `gMain.callback2` (offset 4) is `CB2_Overworld` (Thumb, so the address + 1). False in a
  battle, the bag, the party screen, the PC. Emerald `gMain` `0x030022C0`, `CB2_Overworld`
  `0x08085E5C`; Ruby 1.0 `gMain` `0x03001770`, `CB2_Overworld` `0x080543A4`. The ROM address
  differs per revision: a table by revision, keyed by the GBA header (`gen3.Identify`; `Cart.SHA1` is the patched ROM's), filled from `pokeruby_rev1.sym`,
  `pokesapphire*.sym` and so on.
- `free`: `ow` and `sLockFieldControls == 0` (no script, text box or start menu). Emerald
  `0x03000F2C`, Ruby `0x030006A4`.

**Gender.** `SaveBlock2.playerGender` (offset `0x08`, 0 Brendan, 1 May) joins `gen3.Snapshot` as
`Gender`, from the SaveBlock2 copy `Read` already makes. It picks the ghost's sprite.

**Same map across games.** Ruby/Sapphire and Emerald number indoor maps differently, so maps are
compared by a **map key**: the pret constant (`MAP_ROUTE101`). `gen3.MapKey(game, group, num)` is
generated next to the zone tables from both projects' `map_groups.json`; a map whose layout differs
between the families (`layouts.json`) gets the key `MAP_X@E` for Emerald, so tiles never mix. A map
with no key, and the link rooms (Cable Club colosseums, trade center, record corner, Emerald's Union
Room), have no ghosts, notes or stains.

**The stream.** While the console has a viewer, the worker reads SaveBlock1's first 8 bytes (`pos`,
map group and number), `gMain.callback2`, `sLockFieldControls` and the first 12 bytes of
`gPlayerAvatar` every 250 ms (four peeks; Emerald's SaveBlock1 through `gSaveBlock1Ptr`), and sends a
new link message `Where` `{run, map, x, y, ow, free, gait}` when it changed, and every 10 s anyway. A Pib without a viewer sends
nothing and drops off the map after 30 s. The brain keeps the latest `Where` per Pib in memory (one
brain; a restart costs 10 s of ghosts) and pushes to every Pib on that map the full list of who is
there (a map holds a handful of Pibs; diffing is not worth it). A ghost may lag about 0.5 s behind;
accepted.

## Ghosts

**Why not in the game.** Gen 3 has no overworld multiplayer. Its link play happens only in link
rooms: the Cable Club (up to 4 GBAs, all three games) and the Union Room (wireless, up to 5,
Emerald only). Putting Pibs inside the game as NPCs is capped by the 16 object-event slots
(`gObjectEvents[16]`), minus the map's own NPCs, and by the OAM and sprite-palette budgets: a busy
town has room for a few, not for everyone. So, as in v2: **a browser overlay fed by `/ws/live`**.
Nothing is written to any game; a ghost cannot be bumped into or talked to.

**The art comes from the cart ROM, in the brain.** The brain already holds every uploaded
cartridge (`carts.Load`). `gen3.PlayerSheet(rom, gender)` cuts the walking frames and the
palette out of the ROM:

| | Emerald | Ruby 1.0 |
| --- | --- | --- |
| Brendan frames | `gObjectEventPic_BrendanNormal` `0x084975F8` | `gObjectEventPic_BrendanNormal` `0x0830FD48` |
| Brendan palette | `gObjectEventPal_Brendan` `0x084987F8` | `gObjectEventPalette8` `0x08310F48` |
| May frames | `gObjectEventPic_MayNormal` `0x084A3078` | `gObjectEventPic_MayNormal` `0x0831A5A8` |
| May palette | `gObjectEventPal_May` `0x084A4278` | `gObjectEventPalette17` `0x0831B7A8` |

The other revisions come from their `.sym` files into the same per-revision table. Frames are
uncompressed 4bpp, 16x32 px (2x4 tiles of 8x8, row-major), 256 bytes each; the first 9 are the
walking set in both families: face down, up, left, then two walk frames each for down, up, left.
Right is left mirrored, as the game does. The palette is 16 BGR555 colours; colour 0 is
transparent.

**Served.** `GET /api/v1/sprites/{game}/{gender}.png` (signed in): a 144x32 PNG (the 9 frames in a
row) drawn with `image/png`, built on first ask from that game's cartridge and kept in memory per
sha1 (six sheets at most). `Cache-Control: private, max-age=86400`. `404` when no cartridge of that
game is uploaded. The sheet is never written to disk and never committed; tests build it from
`PPPP_TEST_ROMS` and skip without.

**Drawn** on `/play`, in the overlay, in GBA pixels (the overlay is 240x160, percent-placed, scaled
in CSS):

- **The sprite:** 16x32, its feet on its 16x16 tile (top = tile top − 16), one frame by
  `background-position`, `image-rendering: pixelated`, `opacity: 0.75` (v2 used 192/256). Ruby
  Pibs look like Ruby's Brendan, Emerald Pibs like Emerald's: each in their own game's palette.
- **Facing and walking** come from the tile changes: the last step's direction faces it, a tween of
  ~200 ms between tiles alternates the two walk frames, still is the standing frame. `ponytail:`
  turning in place, biking and surfing show as walking; read the player object's facing and
  graphics id if it bothers anyone.
- **Name tag:** above the head, centred, 9 px tall: the handle in `--font-label` at 7 px, 2 px side
  padding, background `--magma-deep` / `--aqua-deep` at 0.85, text `--magma-tint` / `--aqua-tint`,
  1 px border `--magma` / `--aqua` (the ghost's side).
- **Off screen** within 20 tiles: pinned to the edge with a 6 px arrow in the side colour and the
  tag (v2's radar).
- **Your own overlay hides** while `ow` is false (a battle, a menu screen); ghosts of Pibs in a
  battle stay on the tile they stand on.

## Chat

| Channel | Who reads it | History |
| --- | --- | --- |
| `team` | Pibs whose active run is on that side | kept |
| `all` | everyone | kept |
| `dm` | the two Pibs | kept |
| `say` | Pibs on the sender's map key at that moment | stored for moderation, never replayed: you heard it or you didn't |

- **Text:** 1 to `PPPP_CHAT_MAX_LEN` runes (300), UTF-8, emoji fine, control characters stripped.
  The client turns `/all …`, `/say …` and `/dm @handle …` into the channel; the server only takes
  `{ch, to, text}`.
- **Handles:** mentions need a unique, spaceless name. `pibs.handle`: `[A-Za-z0-9_]{2,16}`, unique
  case-insensitively, made from the Google first name at sign-up (a digit appended on clashes),
  backfilled the same way. A Pib changes it in Settings (`PUT /api/v1/me/handle`, same rules).
  `team` and `all` are reserved. Shown uppercase like the canvas (`@JO`).
- **Mentions** are parsed on the server. A mention alerts only Pibs who receive the line: `@all` in
  the team channel reaches the team, `@JOSE` (Magma) in Aqua's team channel alerts nobody, `@x` in
  `say` alerts x only if x is on the map. Any Pib may use `@team` and `@all`, at most once per
  `PPPP_MASS_MENTION_EVERY` (10 m); past that the line is sent without the pings.
- **Rate limit:** one line per Pib per `PPPP_CHAT_EVERY` (1 s), Redis `SET NX PX`.
- **Delete:** own lines, or any line by an admin: soft delete (`deleted_at`, `deleted_by`), gone
  from reads, pushed live as `del`. The row stays until retention.
- **Mute:** admins mute a Pib for 10 m, 1 h or 1 d (presets, as in v2; `pibs.muted_until`). A muted
  Pib reads everything and plays on; sending lines and leaving notes answer `403 muted until …`.
- **Retention:** an hourly job hard-deletes lines older than `PPPP_CHAT_RETENTION` (180 d; 0 =
  forever).

**Bubbles (frontend, `/play`).** A line from a Pib with a ghost: a bubble over their name tag, one
per Pib, the newest replaces, ~5 s. A DM or a mention: an edge bubble with the name, two at most,
8 s, newest on top (canvas NotifyDesk).

## Alerts

| Kind | To | Text |
| --- | --- | --- |
| `dm` | the receiver | "ANA: rematch at 9?" |
| `mention` | each Pib the mention reaches | "CAMI mentioned you in Team" |
| `flip` | every Pib whose active run is on the side that held the zone | "Aqua took Route 104", "Route 104 is contested" |
| `stain` | the stain's owner, first reaction per Pib | "LU reacted 😢 where you blacked out" |

- Stored in Postgres with `read_at`; the bell shows the unread count, the list marks all read up to
  an id. Pushed live; the site shows the same two-bubble stack as the edge bubbles (canvas).
- `flip` needs the tick to say which zones changed holder: `turf` gains an `OnFlip(zone, from, to)`
  hook called after its transaction commits, for every zone whose holder was a side and is now
  another side or nobody. `app` asks `runs.OnSide(from)` for the Pibs and adds one alert each. Not
  narrowed to Pibs who earned points there.
- Retention: `PPPP_ALERTS_RETENTION` (30 d), same hourly job.

## Email

As v2 (`Mailer`, chart `mail`), in Go's stdlib:

- **Relay:** Brevo, `smtp-relay.brevo.com:587`, STARTTLS required, `net/smtp` with `PlainAuth`. The
  login is the Brevo account v2 uses (`a39a49001@smtp-brevo.com`, not a secret, in `values.yaml`).
  From `PPPPv3 <pppp-v3@tomassir.io>`; tomassir.io is already a verified domain in Brevo.
- **Password:** env `PPPP_MAIL_PASSWORD` (a Brevo SMTP key), in `ppppv3-backend-env`. The user adds
  it to turing-pi-server's sops; Claude never handles it.
- **Off:** `PPPP_MAIL_ENABLED=false` logs each mail instead of sending (local runs, tests,
  `values-local.yaml`).
- **Start check:** with mail on, the brain dials, STARTTLS, authenticates and quits (10 s
  deadline on the connection, since `net/smtp` has none). It logs `SMTP host:port as user:
  connected`, or a clear error ("for Brevo the password is an SMTP key, not the account
  password"); an empty password logs a warning. Start-up never stops for mail.
- **Digest:** `pibs.email_alerts` (off by default, a toggle in Settings). Every minute, for each
  opted-in Pib with unread alerts older than 5 minutes that no email carried yet, and no email in
  the last `PPPP_MAIL_EVERY` (1 h), send one plain-text email listing them (DM text cut to 140
  runes) with a link to `PPPP_PUBLIC_URL`, then stamp `alerts.emailed_at`. Reading the alert within
  5 minutes means no email. CR/LF stripped from anything in headers. A failure is logged and
  retried next minute; `pppp_emails_total{result}`.

## Notes

**What a note says.** A phrase with one word, as in v2 and Dark Souls; optionally a second phrase
and word joined by a conjunction. No free text: nothing to moderate. `____` is the word.

Phrases (17):

```
____ ahead              No ____ ahead           Beware of ____
Try ____                Need ____               Could this be ____?
If only I had ____...   Visions of ____...      Praise ____!
Time for ____           Weakness: ____          Didn't expect ____...
Trust ____              Don't trust ____        Hold out for ____
For ____!               ____ was here
```

Conjunctions (9): `and then`, `but`, `therefore`, `or`, `in short`, `by the way`, `so to speak`,
`all the more`, `,`.

Words, in four categories:

- **Pokémon:** the 386 species names from the ROM (`gSpeciesNames`, 11 bytes each), in National
  Dex order (the species-to-dex table, `sSpeciesToNationalPokedexNum` in Emerald,
  `gSpeciesToNationalPokedexNum` in Ruby; the 25 `?` slots skipped).
- **Items:** every item name from the ROM (`gItems`, 44-byte entries, name first, 14 bytes), the
  `????????` placeholders skipped.
- **Moves:** the 354 move names from the ROM (`gMoveNames`, 13 bytes each).
- **Things (45):**

```
Team Magma        Team Aqua         the turf          a held zone       a contested zone
the daily tick    the weaker side   the enemy         an ally           a defector
a spy             an ambush         a trap            a lie             the truth
a hidden item     a shortcut        a dead end        tall grass        a cave
the sea           surfing           diving            rain              harsh sun
a sandstorm       falling ash       fog               a Secret Base     Berries
a Contest         the Gym Leader    the Elite Four    the rival         a strong foe
a shiny           a legend          treasure          healing           running away
revenge           victory           despair           good luck         AAAA
```

ROM names are decoded with `gen3`'s charmap and title-cased (`BULBASAUR` → `Bulbasaur`,
`POKé BALL` → `Poké Ball`; a word with a digit stays as is: `TM01`). The lists come from one
cartridge, Emerald's when uploaded (its items are a superset), cached in memory; Emerald
addresses: `gSpeciesNames` `0x083185C8`, `gMoveNames` `0x0831977C`, `gItems` `0x085839A0`,
the dex table `0x0831DC82`; Ruby 1.0: `0x081F716C`, `0x081F8320`, `0x083C5564`, `gSpeciesToNationalPokedexNum` `0x081FC516`. No
cartridge yet: the composer says "no words yet" and the brain asks again next time.

**Rendering.** One line: the phrase with the word. Two parts: the first line, then the conjunction
and the second phrase, whose own first letter is lowercased unless it starts with the word
("Beware of Team Aqua / but praise rain!", "Team Magma ahead / therefore try diving"). The `,`
conjunction ends the first line with a comma and starts the second as written. The server renders
the text once and stores it; the lists can change without breaking old notes.

**Leaving one.** `POST /api/v1/notes {phrase, cat, word, conj?, phrase2?, cat2?, word2?, scope}`
checks every index and word against the lists and leaves the note on the tile the brain last saw
you on, free (your `Where` from the last 5 s with `free`; never a client position, so no remote
notes). `scope` is `public` (both sides) or `team` (your side, at the time of writing). One public
note per tile, one team note per side per tile (`409` otherwise); a Pib's `PPPP_NOTES_PER_PIB`
newest (30) are kept, older ones go; `PPPP_NOTES_RETENTION` (60 d). The author or an admin removes.
Others mark one "Good" once, not their own (canvas: "12 Pibs found it good"). Muted Pibs can't
leave notes.

## Bloodstains

- **The mark.** `gen3.Diff`'s `blackout` event gains `x`, `y` and the map (from the same read, so
  where the battle was). The recorder hands it to `ground`, which stores the stain in Redis:
  `stains:<map>` (sorted set by time, member the stain JSON `{id, pib, handle, x, y}`), trimmed to
  `PPPP_STAINS_RETENTION` (7 d) and `PPPP_STAINS_PER_PIB` (10). Losing Redis loses them; the
  `game_events` row keeps the record (rebuilding is not built). Everyone sees every stain.
- **The replay** (v2's `Replays`, simpler): the console process keeps its last 5 s of frames at
  15 fps (every 4th frame) in a ring, RGB555 (75 x 76.8 KB ≈ 5.8 MB per console; `ponytail:`
  memory per console, drop to 3 s or 10 fps if a node runs out). On a blackout the worker sends the
  console `Replay`; the console answers `Replay` with a GIF (`image/gif`, 240x160, frames drawn
  onto `palette.Plan9`, played once) and the worker forwards it to the brain (the link wraps the
  Pib). `ground` attaches it to that Pib's newest stain from the last 30 s and writes
  `<PPPP_DATA_DIR>/replays/<stain id>.gif`; the hourly job deletes GIFs older than the stain
  retention, and removing a stain deletes its GIF. No GIF (no viewer, a crash): the stain has no
  Replay.
- **Reactions:** v2's six faces (`like`, `love`, `haha`, `wow`, `sad`, `angry`; v2's PNGs from
  `frontend/src/lib/assets/reactions/`, not ROM art). Others pick one per stain, again takes it
  back, never on your own. Redis hash `stain:react:<id>` (pib → face), gone with the stain. The
  owner sees the counts and gets a `stain` alert for each Pib's first reaction.
- The owner or an admin removes a stain.

Notes and stains for your map arrive on the live socket when you enter it and when one is added,
removed, rated or reacted to there.

## On the screen

All in GBA pixels on the 240x160 overlay; everything sits on 16x16 tiles. Layers, bottom up:
stains, notes, ghosts, tags and bubbles, the box. Motion stops with `prefers-reduced-motion`.

| Sprite | Size | Look |
| --- | --- | --- |
| Note glow | 16x16 on its tile | radial gradient, a 6 px core fading out to the tile edge; public notes `--contested`, team notes `--magma` / `--aqua`; pulses opacity 0.5 ↔ 0.9 over 2 s |
| Stain mark | 16x16 on its tile, centred 12x8 splat | `--alert` at 0.8, a 1 px `--magma-shade` rim; no motion |
| Ghost | 16x32, feet on its tile | the ROM sheet frame, opacity 0.75, as in Ghosts |
| Name tag | 9 px tall over the head | as in Ghosts |
| Footprints | 16x16 on its tile, turned the way the Pib moved; the mark depends on the gait (below) | the walker's side colour (`--magma` / `--aqua`), opacity from 0.6 when fresh to 0.1 at the end of the window (1 h); under stains; no motion |

**Prints by gait** (drawn as small CSS/SVG shapes, not ROM art):

| Gait | Mark on the tile |
| --- | --- |
| `walk` | two 4x6 shoe prints side by side |
| `run` | two shoe prints, staggered and 2 px longer, with a 1 px dust dash behind each |
| `bike` (Mach or Acro, normal speed) | one 2 px tyre line through the tile |
| `mach` (Mach Bike at top speed) | a tyre line plus two thin speed streaks, the track 1 px wider |
| `jump` (Acro Bike hop, side jump or turn jump) | a 6x6 ring where the wheels landed, no line into the tile |
| `surf`, `dive` | no print |

**In the game,** prints sit on tiles (see Footprints and going dark); your own are not drawn.
**On `/turf`,** footprints are zones: the turf map draws two small prints (12x12 CSS px) at the zone
in the other side's colour (`--magma` / `--aqua`), opacity from 1.0 when just seen to 0.2 at the
end of the window, with "seen 2 h ago".

**The box.** Standing free on a tile with a note or stain opens a box over the bottom 48 px of the
screen, in the app's window style (`.win`), one entry per thing on the tile (public note, team note,
stain; three at most):

- **Note:** the text on its one or two lines; "— JO · 2 h ago · 12 found it good"; **Good** (not
  your own, once; then "You found it good"), **Remove** (author or admin).
- **Stain:** "JO blacked out here · 2 h ago"; the six faces with counts (yours lit), **Replay**
  (when it has a GIF), **Remove** (admins only: a Pib cannot remove their own). Stepping on a stain plays the replay once by
  itself: centred, red-tinted in CSS, rising out of and dissolving into a red haze (v2).
- **Input:** the game keeps its keys while the box shows. `R` (keyboard S, gamepad RB; R does
  nothing in Hoenn's overworld) moves focus into the box: arrows pick, A presses, B or R gives the
  keys back to the game. Mouse and touch tap the buttons directly. The box shows "R: choose".
  Walking off the tile closes it.

## The composer

**Opening.** Holding A ~0.7 s while `free` and standing still (no direction held) opens the
composer, as in v2. The A press still reaches the game; if it talked to someone, `free` goes false
and nothing opens. On open the client releases A to the game and stops sending game keys until it
closes. The game runs on; a Pib standing still meets nothing.

**Flow.** A panel over the game, the app's window style, one list at a time, with a preview line
always on top:

1. **Phrase:** the 17 phrases.
2. **Category:** Pokémon, Items, Moves, Things.
3. **Word:** the category's list with a type-ahead field (substring, case- and accent-blind).
4. **More?** `Done` first, then the 9 conjunctions. `Done` goes to 8.
5. **Second phrase**, 6. **category**, 7. **word**, as 1 to 3.
8. **Preview:** the note as it will read, the scope (**Public** by default, or **Team**), then
   **Leave** or **Back**.

Leaving shows "Note left" and the glow appears under you. A `409` (tile taken, moved away) shows
its message on the preview.

| | Keyboard | Gamepad | Touch |
| --- | --- | --- | --- |
| Move | arrows | d-pad, left stick | scroll |
| Choose | Enter or Z | A | tap |
| Back (closes at step 1) | Esc or X | B | the back arrow, top left |
| Page | PgUp / PgDn | L / R (8 lines) | scroll |
| Type-ahead | letters go to the field on word steps (so Z and X type there; Enter and Esc still work) | L / R jump to the next initial letter | the field, with the phone's keyboard |
| Scope (step 8) | left / right | left / right | tap |
| Close | Esc at step 1 | B at step 1, or Start | the X |

## Footprints and going dark

> Going dark was removed on 2026-12-22: everyone leaves footprints.

- The recorder already gets each active report (`active`: a key in the last 5 minutes, every 30 s).
  For each, unless the Pib is dark, `ground` marks the zone (`gen3.ZoneOf`) for the Pib's side:
  Redis sorted set `foot:<side>`, member zone, score last seen.
- `GET /api/v1/footprints` (the turf map) gives the **other** side's zones seen within `PPPP_FOOTPRINTS_WINDOW`
  (6 h) with "last seen". Your own side's are not shown.
- **Prints in the game.** `ground.Move` (positions, plan 1) records a print each time a Pib who is
  not dark steps onto a new tile in the overworld: Redis sorted set `steps:<MapKey>`, member
  `x,y,side,dir,gait,pib`, score the time; one per Pib and tile (a later step replaces it), trimmed to
  `PPPP_STEPS_WINDOW` (1 h) and to the newest `PPPP_FOOTPRINTS_PER_MAP` (300). `dir` is the step's direction
  (from the previous tile), `gait` comes with the `Where` (below). Gaits by `gPlayerAvatar`
  (`flags`, `acroBikeState`, `bikeSpeed`; offsets and values from pret's `PlayerAvatar` and
  `PLAYER_AVATAR_FLAG_*`, to be checked on both families): `SURFING`/`UNDERWATER` → none; `ACRO_BIKE`
  with `acroBikeState` a hop or jump → `jump`; `MACH_BIKE` with `bikeSpeed` at its top → `mach`;
  either bike → `bike`; `DASH` → `run`; else `walk`. A 250 ms read misses tiles at bike speed: when
  the new tile is further than one step away in a straight line, the tiles between get the same gait
  (`ponytail:` straight-line fill, a turn between reads leaves a gap). `here` and every map change send the map's prints in the window, minus
  the viewer's own; new prints on your map arrive on `/ws/live` as `{"t":"step",...}`, batched
  once a second. Both sides' prints are drawn, each in its own side's colour, so a Pib reads who
  passed by colour. `ponytail:` one Redis write per step per active Pib; batch per second if the Pi
  feels it.
- `POST /api/v1/me/dark` hides you from footprints only, for `PPPP_DARK_FOR` (1 h): Redis
  `dark:<pib>` with that TTL; at most once per `PPPP_DARK_EVERY` (24 h), `429` with when. Points,
  ghosts and `say` are unaffected.

## Settings

All tunables are flat `PPPP_*` variables read once in `platform/config`, as today. Instead of
growing `brain.yaml`'s `env` list, the chart gains a ConfigMap `<release>-brain-config` rendered
from `values.yaml` `brain.settings` (a map of `PPPP_*` to values) and loaded with
`envFrom: configMapRef` (v2 had `ppppv2-backend-config`); a checksum annotation restarts the brain
on a change. Secrets stay in `ppppv3-backend-env` (sops in turing-pi-server), already `envFrom`.

| Variable | Default | Where |
| --- | --- | --- |
| `PPPP_CHAT_MAX_LEN` | 300 | ConfigMap |
| `PPPP_CHAT_EVERY` | 1s | ConfigMap |
| `PPPP_MASS_MENTION_EVERY` | 10m | ConfigMap |
| `PPPP_CHAT_RETENTION` | 4320h (180 d; 0 = forever) | ConfigMap |
| `PPPP_ALERTS_RETENTION` | 720h | ConfigMap |
| `PPPP_NOTES_PER_PIB`, `PPPP_NOTES_RETENTION` | 30, 1440h | ConfigMap |
| `PPPP_STAINS_RETENTION`, `PPPP_STAINS_PER_PIB` | 168h, 10 | ConfigMap |
| `PPPP_FOOTPRINTS_WINDOW` | 6h | ConfigMap |
| `PPPP_STEPS_WINDOW` | 1h | ConfigMap |
| `PPPP_FOOTPRINTS_PER_MAP` | 300 | ConfigMap |
| `PPPP_DARK_FOR`, `PPPP_DARK_EVERY` | 1h, 24h | ConfigMap |
| `PPPP_MAIL_ENABLED` | false in Go and `values-local.yaml`; true in `values.yaml` | ConfigMap |
| `PPPP_MAIL_HOST`, `PPPP_MAIL_PORT` | `smtp-relay.brevo.com`, 587 | ConfigMap |
| `PPPP_MAIL_USERNAME` | `a39a49001@smtp-brevo.com` | ConfigMap |
| `PPPP_MAIL_FROM` | `PPPPv3 <pppp-v3@tomassir.io>` | ConfigMap |
| `PPPP_MAIL_EVERY` | 1h | ConfigMap |
| `PPPP_MAIL_PASSWORD` | — | Secret (sops, the user) |

Durations use Go's `time.ParseDuration`. Links in mail use the existing `PPPP_PUBLIC_URL`. The
browser gets the limits it needs (chat length) in the live socket's `hello`.

## Data (one migration per plan, numbers at merge)

| Table / column | What |
| --- | --- |
| `pibs.handle` | text, unique on `lower(handle)` |
| `pibs.muted_until` | timestamptz, nullable |
| `pibs.email_alerts` | bool, default false |
| `messages` | id, pib, ch (`team`/`all`/`dm`/`say`), side (team), to_pib (dm), map (say), text, at, deleted_at, deleted_by; indexes per channel by id |
| `alerts` | id, pib, kind (`dm`/`mention`/`flip`/`stain`), text, ref (message id, zone or stain id), at, read_at, emailed_at |
| `notes` | id, pib, map, x, y, scope (`public`/`team`), side, text (rendered), at; unique (map, x, y) where public, (map, x, y, side) where team |
| `note_goods` | note, pib, primary key both |

Redis (all rebuildable or ephemeral): `rl:chat:<pib>`, `rl:mass:<pib>`, `stains:<map>`,
`stain:react:<id>`, `foot:<side>`, `dark:<pib>`, `dark:cool:<pib>`. Positions, sprite sheets and
word lists live in the brain's memory. Replay GIFs are files.

## Modules

| Package | Owns | May import |
| --- | --- | --- |
| `platform/live` (new) | `/ws/live`: a Pib's open sockets, `Send(pib, v)`; out only, no game words | `platform` |
| `chat` (new) | channels, lines, mentions, delete, retention job, HTTP | `platform`, `pibs`, `runs` |
| `alerts` (new) | alerts, the bell API, the mailer and the digest | `platform`, `pibs` |
| `ground` (new) | positions and ghosts, sprite sheets, notes and word lists, stains, replays, reactions, footprints, going dark, HTTP | `platform`, `gen3`, `runs`, `pibs`, `carts` |

Changes elsewhere:

- **gen3:** `Snapshot.X, Y` (`pos`) and `Gender`; `MapKey` tables; `blackout` carries map, x, y;
  the `Where` read (`ow`, `free`); a ROM table per revision (sprite and palette, names, `CB2_Overworld`)
  with `PlayerSheet` and `Words`. Pure functions on bytes, still importing nothing.
- **wire:** `Where` (`'X'`, worker → brain, JSON); `Replay` (`'Y'`, worker → console: answer with
  the GIF; console → worker → brain: the GIF). **emu:** the frame ring and the GIF. **worker:** the
  250 ms read while watched; asks for a replay on a blackout. **fleet:** `OnWhere` and `OnReplay`
  hooks, like `OnProgress`.
- **turf:** `OnFlip` hook after the tick commits. **runs:** `OnSide(side)`, the Pibs whose active
  run is on it.
- **pibs:** handle (generate, change), mute, email opt-in.
- **app:** wires the hooks (as the recorder does today): `chat` lines → `live.Send` and
  mentions/DMs → `alerts.Add` → `live.Send`; `turf.OnFlip` → `runs.OnSide` → `alerts`;
  `fleet.OnWhere` → `ground.Move`; `fleet.OnReplay` → `ground.Replay`; the recorder's blackouts →
  `ground.Stain`, active reports → `ground.Seen`; stain reactions → `alerts`. Routes below.
- **arch_test.go:** rows for `chat`, `alerts`, `ground`, `platform/live`.
- **frontend:** chat panel (tabs Team / Everyone / DMs, `@` autocomplete), the overlay on `/play`
  (ghosts, notes, stains, the box), the composer, the bell in the top bar, footprints on `/turf`,
  Settings (handle, email, Go dark), admin mute; one `live.svelte.ts` holding the socket; the six
  face PNGs copied from v2.

`fleet.Notify` toasts stay on the play socket; moving them to `/ws/live` is a later cleanup.

## HTTP and WebSocket

```
GET    /ws/live                               signed in; out only, text JSON {"t": ...}
GET    /api/v1/chat?ch=team|all|dm&with=&before=   50 lines, newest first (no `say`)
GET    /api/v1/chat/dms                       conversations: other Pib, last line, unread
POST   /api/v1/chat                           {ch, to, text} → 201 the line
DELETE /api/v1/chat/{id}                      own line, or admin
GET    /api/v1/people                         [{pib, handle, name, side, online}] for @ and DMs
PUT    /api/v1/me/handle                      {handle}
GET    /api/v1/alerts?before=                 newest first, with unread count
POST   /api/v1/alerts/read                    {upTo}
PUT    /api/v1/me/email-alerts                {on}
POST   /api/v1/me/dark                        → {until}
GET    /api/v1/sprites/{game}/{gender}.png    the ghost sheet (game ruby|sapphire|emerald, gender brendan|may)
GET    /api/v1/notes/words                    {phrases, conjunctions, words: {Pokémon, Items, Moves, Things}}
POST   /api/v1/notes                          {phrase, cat, word, conj?, phrase2?, cat2?, word2?, scope} → 201
DELETE /api/v1/notes/{id}                     author or admin
POST   /api/v1/notes/{id}/good                not your own, once
PUT    /api/v1/stains/{id}/reaction           {face}; DELETE takes it back
DELETE /api/v1/stains/{id}                    owner or admin
GET    /api/v1/stains/{id}/replay.gif
GET    /api/v1/footprints                     {zone: lastSeen} of the other side
POST   /api/v1/admin/pibs/{pib}/mute          admin; {for: "10m"|"1h"|"24h"}, "0" unmutes
```

`/ws/live` messages out:

| `t` | Body |
| --- | --- |
| `hello` | me (handle, side, muted_until, dark_until), limits, unread alerts |
| `line` | id, ch, from {pib, handle, side}, to, text, mentions, at |
| `del` | id |
| `alert` | id, kind, text, ref, at |
| `here` | map, you {x, y, ow, free}, pibs [{pib, handle, side, game, gender, x, y}] |
| `ground` | map, notes [{id, x, y, scope, handle, text, goods, good, mine}], stains [{id, x, y, handle, at, replay, reactions, mine_face, mine}] |

Sending stays on HTTP (CSRF, status codes); the socket only listens, so it has no input to parse.
It checks the session and Origin like `/ws/play`. One brain: the hub is in memory (`ponytail:`
Redis pub/sub when there are two brains).

## Errors

| Case | Answer |
| --- | --- |
| Empty, too long, unknown channel, unknown DM target, a phrase or word not in the lists | `400` |
| Handle taken or malformed | `409` / `400` |
| Muted | `403` with the end time |
| Too fast; going dark again too soon | `429` with when |
| Reading another side's team; deleting someone else's line, note or stain; Good or a face on your own | `403` |
| Note while not free or with no recent position (not playing, a map with no key, a link room) | `409 "stand somewhere first"` |
| Note on a taken tile | `409` |
| No cartridge for a sprite sheet; no replay | `404` |
| Mail relay down or refusing | logged, retried next minute, metric; the bell is unaffected |
| Brain restart | live sockets reconnect (client backoff) and get `hello`; ghosts return within 10 s |
| Worker link lost | that worker's Pibs drop off maps after 30 s |

## Testing

- **gen3:** `pos`, `Gender`, `ow` and `free` against committed RAM dumps for R/S and Emerald;
  `MapKey` covers every map of both families and the `@E` split; `blackout` carries the tile. With
  `PPPP_TEST_ROMS`: `PlayerSheet` gives 9 non-empty frames and a palette per game and gender;
  `Words` gives 386 species ("Bulbasaur" first, "Deoxys" last), 354 moves, no `????????` item.
- **emu:** the ring keeps 75 frames; the GIF decodes with `image/gif` to 240x160.
- **chat** (testcontainers): channel read rules (DM pair, `say` not listed), mention reach
  (team-only, `say` on map, mass-mention limit), handle change, rate limit, mute, delete, retention.
- **alerts:** add/read/unread count; digest picks only opted-in, unread, older than 5 min, once per
  window (fake clock, fake sender); mail off logs only.
- **ground:** ghosts per map key, the 30 s drop, note rendering (one and two parts, the
  lowercasing rule, `,`), list checks, tile rules and per-Pib cap, Good once, stain trim, replay
  attach and delete, reactions (not own, take back), footprints skip dark Pibs, dark cooldown.
- **turf:** `OnFlip` fires once per lost zone, not on a re-run tick; `runs.OnSide`.
- **frontend** (`node --test`): command parsing (`/all`, `/say`, `/dm @x`), mention highlighting,
  ghost placement from `(dx, dy)`, facing from steps and edge pinning, the composer's step machine
  (back, done, type-ahead filter), the hold-A timer.

## Plans (parallel after plan 1)

1. **Live socket, positions and ghosts:** `platform/live`, `/ws/live` + `hello`; gen3 `pos`,
   `Gender`, `ow`/`free` and `MapKey`; wire `Where`, worker read, `fleet.OnWhere`, `ground.Move`,
   `here`; the ROM sprite table, `PlayerSheet` and the sprites route; the `/play` overlay with
   ghosts and tags; the chart's settings ConfigMap. Ghost sprites belong here: the overlay is built
   once, with the real sprite, instead of a plain marker replaced later. Everything else builds on
   this.
2. **Chat:** handles, `chat`, mentions, mute and delete, chat panel, bubbles and edge bubbles.
   Exposes a mention/DM hook; plan 3 consumes it through `app`.
3. **Alerts and email:** `alerts`, the bell, `turf.OnFlip`, `runs.OnSide`, the Brevo mailer and
   its start check, the digest, Settings toggle. Before merging, the user adds
   `PPPP_MAIL_PASSWORD` to `ppppv3-backend-env` in turing-pi-server.
4. **Notes:** ROM word lists (`gen3.Words`), the Things and phrase lists, `notes`, Good, the
   composer, the note box.
5. **Stains and footprints:** gen3 `blackout` tile, stains, the frame ring and `Replay`, replays,
   reactions and the `stain` alert, the stain box; footprints in the game (tile prints in side colours) and on `/turf`, going dark.

2 to 5 touch `app/routes.go`, the migration and `arch_test.go`: each adds its own rows; merge
conflicts there are expected and trivial. Plan 5's `stain` alert needs plan 3's `alerts`; without
it, the reaction still counts and the alert waits.

## Open questions

1. **Cross-family maps:** settled in plan 1: a map splits (`@E`) when its size or tilesets differ or
   more than 15% of its metatiles do (47 maps), and 17 maps Emerald renamed are aliased to one key.
2. **Position cost:** four peeks (five on Emerald) every 250 ms per watched console, plus `watchGame`'s, on a Pi 4, plus the 5.8 MB
   replay ring per console; measure in plan 1 and plan 5 before raising or lowering either.
