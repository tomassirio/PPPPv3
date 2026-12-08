# PPPPv3 Social (3) — design

Date: 2026-12-08. Status: decisions from brainstorming, awaiting spec review.

Roadmap item 3, "Social": chat, DMs, mentions, the alerts bell, bubbles over the game, notes on the
ground, bloodstains and footprints. The design canvas (boards ChatPhone, NotifyDesk, NotifyPhone,
PlayGround, PlayDesk) is the look; where it disagrees, the decisions below win. v2 (PPPPv2
`CLAUDE.md`) is the precedent for chat, notes, bloodstains and its ConfigMap of settings.

## Decisions

- **Everyone can talk to everyone.** Four channels: `team` (your side, the default), `all`,
  `dm` (any two Pibs, across sides too) and `say` (nearby: everyone on your map, both sides).
- **Pibs on your map are drawn over the game** as small team-coloured markers at their real tile
  relative to you. Lines from them (`say`, `team`, `all` you can read) show as a bubble over their
  marker; DMs and mentions show as an edge bubble with the name. Everything also lands in the chat
  panel.
- **Mentions:** `@handle`, `@team`, `@all`, open to every Pib.
- **Alerts bell** on every page: DMs, mentions, "your zone flipped". Tick results later.
- **Email alerts:** opt-in per Pib, a digest of unread alerts, from `pppp-v3@tomassir.io` over SMTP
  with Go's `net/smtp`.
- **History is kept**, retention is a setting. Every tunable comes from the chart.
- **Emoji are allowed** in chat and notes.
- **Notes on the ground** come back from v2: public (both sides read them: the place to mislead) or
  team-only. **Bloodstains** mark where a Pib blacked out.
- **Footprints:** the turf map shows where the enemy has been recently. A Pib may **go dark** for an
  hour: no footprints, points as usual.
- **Moderation:** admins delete any line and mute a Pib; a Pib deletes their own lines. No editing:
  delete and send again.
- **Storage rule** as always: lose it and it hurts → Postgres; rebuildable → Redis.

## Scope

In: the four channels with history; mentions; markers, bubbles and edge bubbles on `/play`; the
alerts bell and the email digest; notes; bloodstains; footprints and going dark; mute and delete;
the chart settings; one site-wide live socket.

Out (later): map pings; tick results in the bell; quiet hours and phone buzz (canvas NotifyDesk);
reactions to lines, notes or stains; the bloodstain's foe line and replay GIF (v2; need Gen 3 battle
reads); god messages and prayers (v2; with item 8); `/dance`-style commands; message editing;
blocking a Pib.

## Where a Pib is

Markers, `say`, notes, stains and footprints all need each Pib's map and tile.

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
  SaveBlock1 copy `gen3.Read` already makes: no new peek for the 1 s read. Battles leave it alone (a blackout reads where the battle was).
  Ceiling: in a scripted camera pan (cutscenes) `pos` is the camera, not the player; the marker
  drifts for those seconds.

**Same map across games.** Ruby/Sapphire and Emerald number indoor maps differently, so maps are
compared by a **map key**: the pret constant (`MAP_ROUTE101`). `gen3.MapKey(game, group, num)` is
generated next to the zone tables from both projects' `map_groups.json`; a map whose layout differs
between the families (`layouts.json`) gets the key `MAP_X@E` for Emerald, so tiles never mix. A map
with no key (none expected) has no markers, notes or stains.

**The stream.** The worker reads SaveBlock1's first 8 bytes (`pos`, map group and number) every 250 ms while the console has a viewer
(Emerald: through `gSaveBlock1Ptr`), and sends a new link message `Where` `{run, map, x, y}` when it
changed, and every 10 s anyway. A Pib without a viewer sends nothing and drops off the map after
30 s. The brain keeps the latest `Where` per Pib in memory (one brain; a restart costs 10 s of
markers) and pushes to every Pib on that map the full list of who is there (a map holds a handful
of Pibs; diffing is not worth it).

## Chat

| Channel | Who reads it | History |
| --- | --- | --- |
| `team` | Pibs whose active run is on that side (a switcher reads the new side's) | kept |
| `all` | everyone | kept |
| `dm` | the two Pibs | kept |
| `say` | Pibs on the sender's map key at that moment | stored for moderation, never replayed: you heard it or you didn't |

- **Text:** 1 to `PPPP_CHAT_MAX_LEN` runes (300), UTF-8, emoji fine, control characters stripped.
  The client turns `/all …`, `/say …` and `/dm @handle …` into the channel; the server only takes
  `{ch, to, text}`.
- **Handles:** mentions need a unique, spaceless name. `pibs.handle`: `[A-Za-z0-9_]{2,16}`, unique
  case-insensitively, made from the Google first name at sign-up (a digit appended on clashes),
  backfilled the same way. `team` and `all` are reserved. Shown uppercase like the canvas (`@JO`).
- **Mentions** are parsed on the server. A mention alerts only Pibs who receive the line: `@all` in
  the team channel reaches the team, `@JOSE` (Magma) in Aqua's team channel alerts nobody, `@x` in
  `say` alerts x only if x is on the map. `@team` and `@all` at most once per Pib per
  `PPPP_MASS_MENTION_EVERY` (10 m); past that the line is sent without the pings.
- **Rate limit:** one line per Pib per `PPPP_CHAT_EVERY` (1 s), Redis `SET NX PX`.
- **Delete:** own lines, or any line by an admin: soft delete (`deleted_at`, `deleted_by`), gone
  from reads, pushed live as `del`. The row stays until retention.
- **Mute:** admins mute a Pib for a duration (`pibs.muted_until`). A muted Pib reads everything and
  plays on; sending lines and leaving notes answer `403 muted until …`.
- **Retention:** an hourly job hard-deletes lines older than `PPPP_CHAT_RETENTION` (0 = forever).

**Bubbles (frontend, `/play`).** The overlay sits on the game canvas's box and places everything in
percent of 240×160, so it scales with the screen in CSS (no JS measuring). A marker for a Pib at
`(dx, dy)` tiles from you sits at the player's anchor + 16 px per tile; the anchor is one constant,
calibrated once against a frame. Pibs off screen pin to the edge with an arrow (v2's radar). A line
from a Pib with a marker: a bubble over it, one per Pib, the newest replaces, ~5 s. A DM or a
mention: an edge bubble with the name, two at most, 8 s, newest on top (canvas NotifyDesk).
Markers move with a short tween between `Where` updates.

## Alerts

| Kind | To | Text |
| --- | --- | --- |
| `dm` | the receiver | "ANA: rematch at 9?" |
| `mention` | each Pib the mention reaches | "CAMI mentioned you in Team" |
| `flip` | Pibs of both sides who earned points in that zone in the last 7 days | "Aqua took Route 104" |

- Stored in Postgres with `read_at`; the bell shows the unread count, the list marks all read up to
  an id. Pushed live; the site shows the same two-bubble stack as the edge bubbles (canvas).
- `flip` needs the tick to say which zones changed holder: `turf` gains an `OnFlip(zone, from, to)`
  hook called after its transaction commits, and `turf.Contributors(zone, since)`. The tick time
  itself (21:00 America/Argentina/Buenos_Aires, configurable) belongs to another branch.
- Retention: `PPPP_ALERTS_RETENTION` (30 d), same hourly job.

**Email digest.** `pibs.email_alerts` (off by default, a toggle in Settings). Every minute, when
`PPPP_EMAIL=true`: for each opted-in Pib with unread alerts older than 5 minutes that no email
carried yet, and no email in the last `PPPP_EMAIL_EVERY` (1 h), send one plain-text email listing
them (DM text cut to 140 runes) with a link to the site, then stamp `alerts.emailed_at`. Reading the
alert within 5 minutes means no email. `net/smtp.SendMail` with `PlainAuth` (STARTTLS when offered);
CR/LF stripped from anything in headers. A failure is logged and retried next minute;
`pppp_emails_total{result}`.

## Notes and bloodstains

**Notes.** `POST /api/v1/notes {text, scope}` leaves a note on the tile the brain last saw you on
(your `Where` from the last 5 s; never a client position, so no remote notes). `scope` is `public`
(both sides) or `team` (your side, at the time of writing). Free text, 1 to `PPPP_NOTE_MAX_LEN`
runes (100). One public note per tile, one team note per side per tile (`409` otherwise); a Pib's
`PPPP_NOTES_PER_PIB` newest (30) are kept, older ones go; `PPPP_NOTES_RETENTION` (60 d). The
author or an admin deletes. Others mark one "Good" once (canvas: "12 Pibs found it good"). Drawn
as a glow on its tile; standing on it opens it.

**Bloodstains.** `gen3.Diff`'s `blackout` event gains `x`, `y` and the map (from the same read, so
where the battle was). The recorder hands it to `ground`, which stores the stain in Redis (a
sorted set per map key, scored by time, trimmed to `PPPP_STAINS_RETENTION`, 7 d, and
`PPPP_STAINS_PER_PIB`, 10). Losing Redis loses them; the `game_events` row keeps the record
(rebuilding is not built). Everyone sees every stain: "JO blacked out here · 2 h ago".

Notes and stains for your map arrive on the live socket when you enter it and when one is added or
removed there.

## Footprints and going dark

- The recorder already gets each active report (`active`: a key in the last 5 minutes, every 30 s).
  For each, unless the Pib is dark, `ground` marks the zone (`gen3.ZoneOf`) for the Pib's side:
  Redis sorted set `foot:<side>`, member zone, score last seen.
- `GET /api/v1/footprints` gives the **other** side's zones seen within `PPPP_FOOTPRINTS_WINDOW`
  (6 h) with "last seen"; the turf map fades them by age. Your own side's are not shown.
- `POST /api/v1/me/dark` hides you from footprints for `PPPP_DARK_FOR` (1 h): Redis `dark:<pib>`
  with that TTL; at most once per `PPPP_DARK_EVERY` (24 h), `429` with when. Points, markers and
  `say` are unaffected.

## Settings

All tunables are flat `PPPP_*` variables read once in `platform/config`, as today. Instead of
growing `brain.yaml`'s `env` list, the chart gains a ConfigMap `<release>-brain-config` rendered
from `values.yaml` `brain.settings` and loaded with `envFrom: configMapRef` (v2 had
`ppppv2-backend-config`); a checksum annotation restarts the brain on a change. Secrets stay in
`ppppv3-backend-env` (sops in turing-pi-server), already `envFrom`.

| Variable | Default | Where |
| --- | --- | --- |
| `PPPP_CHAT_MAX_LEN` | 300 | ConfigMap |
| `PPPP_CHAT_EVERY` | 1s | ConfigMap |
| `PPPP_MASS_MENTION_EVERY` | 10m | ConfigMap |
| `PPPP_CHAT_RETENTION` | 4320h (180 d; 0 = forever) | ConfigMap |
| `PPPP_ALERTS_RETENTION` | 720h | ConfigMap |
| `PPPP_NOTE_MAX_LEN`, `PPPP_NOTES_PER_PIB`, `PPPP_NOTES_RETENTION` | 100, 30, 1440h | ConfigMap |
| `PPPP_STAINS_RETENTION`, `PPPP_STAINS_PER_PIB` | 168h, 10 | ConfigMap |
| `PPPP_FOOTPRINTS_WINDOW` | 6h | ConfigMap |
| `PPPP_DARK_FOR`, `PPPP_DARK_EVERY` | 1h, 24h | ConfigMap |
| `PPPP_EMAIL`, `PPPP_EMAIL_EVERY`, `PPPP_EMAIL_FROM` | false, 1h, `pppp-v3@tomassir.io` | ConfigMap |
| `PPPP_SMTP_HOST`, `PPPP_SMTP_PORT`, `PPPP_SMTP_USER`, `PPPP_SMTP_PASSWORD` | — | Secret (sops) |

Durations use Go's `time.ParseDuration`. The browser gets the limits it needs (lengths) in the live
socket's `hello`.

## Data (one migration, next free number at merge)

| Table / column | What |
| --- | --- |
| `pibs.handle` | text, unique on `lower(handle)` |
| `pibs.muted_until` | timestamptz, nullable |
| `pibs.email_alerts` | bool, default false |
| `messages` | id, pib, ch (`team`/`all`/`dm`/`say`), side (team), to_pib (dm), map (say), text, at, deleted_at, deleted_by; indexes per channel by id |
| `alerts` | id, pib, kind (`dm`/`mention`/`flip`), text, ref (message id or zone), at, read_at, emailed_at |
| `notes` | id, pib, map, x, y, scope (`public`/`team`), side, text, at; unique (map, x, y) where public, (map, x, y, side) where team |
| `note_goods` | note, pib, primary key both |

Redis (all rebuildable or ephemeral): `rl:chat:<pib>`, `rl:mass:<pib>`, `stains:<map>`,
`foot:<side>`, `dark:<pib>`, `dark:cool:<pib>`. Positions live in the brain's memory.

## Modules

| Package | Owns | May import |
| --- | --- | --- |
| `platform/live` (new) | `/ws/live`: a Pib's open sockets, `Send(pib, v)`; out only, no game words | `platform` |
| `chat` (new) | channels, lines, mentions, delete, retention job, HTTP | `platform`, `pibs`, `runs` |
| `alerts` (new) | alerts, the bell API, the email digest | `platform`, `pibs` |
| `ground` (new) | positions and markers, notes, stains, footprints, going dark, HTTP | `platform`, `gen3`, `runs`, `pibs` |

Changes elsewhere:

- **gen3:** `Snapshot.X, Y` (`pos`); `MapKey` tables; `blackout` carries map, x, y; a `Where`
  read of the 8 bytes.
- **wire:** `Where` (`'X'`, worker → brain, `{run, map, x, y}` JSON). **worker:** the 250 ms read
  while watched. **fleet:** `OnWhere` hook, like `OnProgress`.
- **turf:** `OnFlip` hook after the tick commits; `Contributors(zone, since)`.
- **pibs:** handle, mute, email opt-in; `Mute(pib, until)`.
- **app:** wires the hooks (as the recorder does today): `chat` lines → `live.Send` and mentions/DMs
  → `alerts.Add` → `live.Send`; `turf.OnFlip` → `alerts`; `fleet.OnWhere` → `ground.Move`;
  the recorder's blackouts → `ground.Stain` and active reports → `ground.Seen`. Routes below.
- **arch_test.go:** rows for `chat`, `alerts`, `ground`, `platform/live`.
- **frontend:** chat panel (tabs Team / Everyone / DMs, `@` autocomplete), the overlay on `/play`,
  the bell in the top bar, notes and stains on the overlay, footprints on `/turf`, Settings toggle
  for email, Go dark button, admin mute; one `live.svelte.ts` holding the socket.

`fleet.Notify` toasts stay on the play socket; moving them to `/ws/live` is a later cleanup.

## HTTP and WebSocket

```
GET    /ws/live                               signed in; out only, text JSON {"t": ...}
GET    /api/v1/chat?ch=team|all|dm&with=&before=   50 lines, newest first (no `say`)
GET    /api/v1/chat/dms                       conversations: other Pib, last line, unread
POST   /api/v1/chat                           {ch, to, text} → 201 the line
DELETE /api/v1/chat/{id}                      own line, or admin
GET    /api/v1/people                         [{pib, handle, name, side, online}] for @ and DMs
GET    /api/v1/alerts?before=                 newest first, with unread count
POST   /api/v1/alerts/read                    {upTo}
PUT    /api/v1/me/email-alerts                {on}
POST   /api/v1/me/dark                        → {until}
POST   /api/v1/notes                          {text, scope} → 201
DELETE /api/v1/notes/{id}                     author or admin
POST   /api/v1/notes/{id}/good
GET    /api/v1/footprints                     {zone: lastSeen} of the other side
POST   /api/v1/admin/pibs/{pib}/mute          admin; {for: "1h"}, "0" unmutes
```

`/ws/live` messages out:

| `t` | Body |
| --- | --- |
| `hello` | me (handle, side, muted_until, dark_until), limits, unread alerts |
| `line` | id, ch, from {pib, handle, side}, to, text, mentions, at |
| `del` | id |
| `alert` | id, kind, text, ref, at |
| `here` | map, you {x, y}, pibs [{pib, handle, side, x, y}] |
| `ground` | map, notes [{id, x, y, scope, handle, text, goods, mine}], stains [{x, y, handle, at}] |

Sending stays on HTTP (CSRF, status codes); the socket only listens, so it has no input to parse.
It checks the session and Origin like `/ws/play`. One brain: the hub is in memory (`ponytail:`
Redis pub/sub when there are two brains).

## Errors

| Case | Answer |
| --- | --- |
| Empty, too long, unknown channel, unknown DM target | `400` |
| Muted | `403` with the end time |
| Too fast; going dark again too soon | `429` with when |
| Reading another side's team, deleting someone else's line or note | `403` |
| Note with no recent position (not playing, or a map with no key) | `409 "stand somewhere first"` |
| Note on a taken tile | `409` |
| SMTP down | logged, retried next minute, metric; the bell is unaffected |
| Brain restart | live sockets reconnect (client backoff) and get `hello`; markers return within 10 s |
| Worker link lost | that worker's Pibs drop off maps after 30 s |

## Testing

- **gen3:** `pos` against committed RAM dumps for R/S and Emerald; `MapKey` covers every map of
  both families and the `@E` split; `blackout` carries the tile.
- **chat** (testcontainers): channel read rules (team after a switch, DM pair, `say` not listed),
  mention reach (team-only, `say` on map, mass-mention limit), rate limit, mute, delete,
  retention.
- **alerts:** add/read/unread count; digest picks only opted-in, unread, older than 5 min, once per
  window (fake clock, fake sender).
- **ground:** markers per map key, the 30 s drop, note tile rules and per-Pib cap, stain trim,
  footprints skip dark Pibs, dark cooldown.
- **turf:** `OnFlip` fires once per changed holder, not on a re-run tick.
- **frontend** (`node --test`): command parsing (`/all`, `/say`, `/dm @x`), mention highlighting,
  marker placement from `(dx, dy)` and edge pinning.

## Plans (parallel after plan 1)

1. **Live socket and positions:** `platform/live`, `/ws/live` + `hello`; gen3 `pos` and `MapKey`;
   wire `Where`, worker read, `fleet.OnWhere`, `ground.Move`, `here`; the `/play` overlay with
   markers; the chart's settings ConfigMap. Everything else builds on this.
2. **Chat:** handles, `chat`, mentions, mute and delete, chat panel, bubbles and edge bubbles.
   Exposes a mention/DM hook; plan 3 consumes it through `app`.
3. **Alerts and email:** `alerts`, the bell, `turf.OnFlip` and `Contributors`, the digest, Settings
   toggle; SMTP secret keys in turing-pi-server.
4. **Ground:** notes, stains (gen3 `blackout` tile), footprints, going dark, `/turf` footprints.

2, 3 and 4 touch `app/routes.go`, the migration and `arch_test.go`: each adds its own rows; merge
conflicts there are expected and trivial. One migration per plan is fine (numbers at merge).

## Open questions

1. **Handles:** is a generated `@handle` from the first name right, and may a Pib change it (v2
   allowed a nickname)?
2. **"Your zone flipped":** proposed as any zone you earned points in over the last 7 days, both
   directions. Or only zones your side held, or zones you captain later?
3. **Going dark:** only footprints (as decided), or also your marker and `say`? Is once per 24 h
   the right cooldown?
4. **Retention defaults:** chat 180 d, alerts 30 d, notes 60 d, stains 7 d, footprints 6 h: fine?
5. **SMTP:** which server, port and account sends as `pppp-v3@tomassir.io`; does the mailbox
   exist, and are SPF/DKIM set for the domain? Should DM text appear in the email or only "ANA
   sent you a message"?
6. **Notes:** free text (proposed, the point is misleading) or v2's phrase + word templates (harder
   to abuse)? Keep "Good"? Allowed anywhere, including gyms and the League?
7. **`say` history:** not replayed (proposed). Confirm, or replay the last lines of the map you
   enter?
8. **Mass mentions:** `@all` by any Pib is spam-prone; is 1 per 10 min enough, or admins only after
   all?
9. **Cross-family maps:** the `@E` split assumes few layouts differ; to be confirmed when the tables
   are generated.
10. **Position cost:** a 250 ms 8-byte peek per watched console on a Pi 4; measure before raising or
    lowering. Markers lag up to ~0.5 s behind your own smooth camera: acceptable?
11. **Mute scope and durations:** chat and notes only (proposed); presets 10 m / 1 h / 1 d as in v2?
12. **God messages and prayers** (on the canvas's PlayGround): which roadmap item owns them?
