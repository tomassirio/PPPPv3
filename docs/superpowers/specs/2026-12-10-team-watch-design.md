# Team watch and the daily spy (roadmap 5, part 1)

v2 had an admin-only watch wall (`/admin/watch` in PPPPv2: every running Game Boy live, read only,
chat beside it). v3 gives every Pib a team version, plus one enemy screen a day.

## Decisions (user)

- Every Pib has it; no admin gate.
- No messages written on screens (no god messages here). Talking is the chat, shown beside the wall.
- The daily spy target is secret: the target is never told, sees nothing.
- Spying shows the live screen plus party, location and today's activity.
- An offline Pib shows their last frame, greyed, with "last seen".

## The page

`/watch`, in the rail and the phone drawer (after Team).

- Desktop: a grid of read-only live screens: your teammates first (yourself excluded), then today's
  spy target, framed in the other side's colour with a "Spy" tag and their name. The chat beside
  it (team tab first, the existing chat component), as v2's watch page.
- Picking a screen enlarges it and shows a side panel: party (levels, HP, the existing party
  cards), location (zone name and a marker on a small turf map), today's activity (catches, badges,
  zone flips since the last tick).
- Phones: one screen at a time with a list/strip to switch, chat below. Heights from CSS only.
- Each tile: name, side, game, online or "last seen …". Sound never plays from watched screens.

## Rules (enforced in the brain, not the page)

- You may watch: a Pib on your side, and your side's spy target of the day. Anything else: 403.
  Checked when the stream opens; a stream to a target closes at the tick that replaces it.
- Read only: a watch stream carries frames (and nothing of the player's audio), and sends no input.
- Watching never starts, wakes or keeps a console running: watchers are not viewers for the
  console's keep-alive / unwatched-pause logic. Only the player's own /play does that.
- Cost: frames are encoded once per console; the worker fans them out to each watcher. A console
  with no player is paused as today and its watchers see the offline tile.
- Offline frame: when a console pauses or parks, its last frame is kept (a small PNG, Redis or
  files: rebuildable, so not Postgres) and served to watchers with the time.

## The daily spy

- At each daily tick, each side gets one target from the other side: random among Pibs who played
  in the last 3 days, avoiding the last 7 days' targets when anyone else qualifies. None qualify:
  no target that day.
- Stored in Postgres (`spy_targets (day, side, target_pib)`); shown to the whole side on /watch and
  announced in team chat as a system line ("Today's spy target: HANDLE (Aqua)"). The target's side
  is never told.
- `PPPP_SPY` flag ("true" default) in the ConfigMap to turn it off.

## API

- `GET /api/v1/watch`: the wall: teammates and the target, each with online/last seen, game, side.
- `GET /ws/watch/{pib}`: the read-only stream (same frame format as /ws/play, camera bytes included).
- `GET /api/v1/watch/{pib}/intel`: party, location, today's activity, for those you may watch.
- `GET /api/v1/watch/{pib}/last.png`: the last frame.
