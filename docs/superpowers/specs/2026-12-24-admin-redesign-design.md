# Admin redesign and Start over

The admin screens grew by accretion: the same action in up to three places, internal words for
labels, a six-column table on phones. This makes them task-first (find a player, open them, fix the
problem), the same on a phone, with no scrolling, and adds Start over: an admin deletes a Pib's
progress.

## Rules for every admin screen

- The page never scrolls, and nothing inside it does. A list shows the rows that fit, then
  Prev/Next. `/admin` and `/admin/pibs/{pib}` join the layout's `fixed` routes; phones get the same.
- Rows that fit come from the list box's size (`bind:clientHeight` over a fixed row height, at least
  one row). The page's own height stays CSS (`100dvh`), never JS.
- One component tree for phone and desktop; only CSS differs. Touch targets are at least 44 px.
- An action lives in one place. No hint paragraphs: the label says it.
- Long content (one event's JSON, a DB replay) opens in a dialog, which pages its text too.

| Was | Now |
| --- | --- |
| Restart (console) | Restart game |
| Close Game Boy | Stop game |
| Snapshots, Restore | Go back to a save |
| Parked | Not playing |
| Workers | Servers |
| Activity & Audit Timeline | History |
| Replay DB State | Technical |

## `/admin`

Three tabs, Players first. Mystery Gift to everyone and Refresh stay in the header.

- **Players:** pending access requests (Approve, Deny) above the list, paged; search; one filter
  select (all, online, muted, Magma, Aqua, real, bots, dev) and one sort select. A row is a link to
  the player: online dot, handle, side and game, score, last seen; phones drop the score. The `⋯`
  menu goes: its actions are on the player's page.
- **Live:** a switch between Playing (screens of the consoles with viewers), Crashed and Servers
  (name, consoles, load). A tile opens the player; the per-console buttons go, as they are there.
- **World:** a switch between Season (live report, advance tick, reset cycle, reset all invasion
  cooldowns), Cartridges, Chat (clear system messages), Balance and, with dev tools, Previews
  (war, broadcast, tier-up, reset my claim). Every destructive action keeps its confirmation.

## `/admin/pibs/{pib}`

Header: back, handle, side and game, online or last seen. Then the live screen beside the tabs
(desktop) or above them (phone, sized so the tabs fit under it).

- **Help** (first): Restart game, Stop game, Save now, Go back to a save, Gift, Mute or Unmute, Mode,
  Reset invasion cooldown, Download save, Start over. What needs input opens a `<dialog>`, a bottom
  sheet on phones. An action that cannot run now is disabled.
- **Player:** Profile link, score, badges and Pokédex, play time, email, turf and zone; the party.
- **History:** the category filter and the events in plain words, paged. Technical opens a dialog
  with the time range, heartbeats, JSON and the DB replay.

## Start over

`POST /api/v1/admin/pibs/{pib}/start-over`, behind the `admin` guard, on any Pib, the admin included.
204; 404 without an active or ended run. The button is danger-styled and confirms first: "Start @x
over? Their save, Trainer Score, Points, Pokédex and achievements go. Turf they won stays. This can't
be undone."

One event, `ev:game` `progress_reset` `{by}` with the Pib and run. It is on `ev:game` so stream
order puts it after every report of the old run, live and on replay. No second `ev:admin` record:
History shows this one, in the Admin category.

| Reader | Does |
| --- | --- |
| `runs` | the run inactive, `ended_at`, `end_reason = 'reset'` |
| `pibs` | `mode = NULL`, `toured_at = NULL` (the welcome plays again) |
| `score` | deletes the Pib's `scores`, `trainer_points`, `tier_ups`, `achievements`, `achievement_checks`, `records` |
| `dex` | deletes the Pib's `dex_owners` |
| `report` | deletes `daily_claims`, `pack_picks`, `konami`, `gifts` not delivered |
| `mentor` | ends their pairs, both ways; deletes `mentor_gifts` to them not delivered |

- `report` and `mentor` start reading `ev:game`, that kind only (`Skip`). Their offsets there start
  at `0-0` and skip through the history once.
- **Late reports.** The score and dex readers do not check that a run is active. `gameLog` appends
  the event under its lock and drops every later report of that run, so none refills the tables.
- **Then,** as a game over does: forget the run's Nuzlocke state, tell the Pib's tabs (`{"t":
  "startover"}`), end the console. A console that does not end is logged: its reports are dropped.
- **Picking again.** `Ended` ignores runs that ended by `reset`, so the Pib goes to `/start`, not the
  Game over screen. `Start` and `CanRepick` ignore every run up to the Pib's last reset one, or `Start`
  would answer "you already have a run". The side guard applies as for a new Pib.
- **Tabs.** On `startover` a tab clears its mode, run and pending start and goes to `/start`;
  a tab on an admin page (an admin resetting themselves) stays there.

Kept: account, handle, role, mute, picture, settings, chat, notes, tours seen, turf points. Turf
achievements may be earned again, since the turf stays.

Server firsts they held are released: the Points award to the next Pib to do it, a Pokédex first to
the next Pib who caught the species. Rows keyed by run (Nuzlocke, veterans, progress) stay with the
old run. Its files stay until the next brain start moves them to `<data>/archive`; nothing erases them.

## Tests

- App, on testcontainers: a Pib with progress in every table above starts over; the tables are empty
  for them and untouched for another Pib, turf stays, a late report changes nothing, they can pick
  another game and side; a truncate-and-replay gives the same rows.
- Routes: a non-admin gets 403; an admin resets themselves; no run is 404.
- Frontend: `npm run check`, `npm test`; then headless Chrome (muted) at 1440×900, 1024×768, 390×844,
  360×640 and 844×390: no element of either page scrolls, and every action is reachable.

## Out

An undo button, erasing the archived files, removing the Pib's turf, a typed confirmation.
