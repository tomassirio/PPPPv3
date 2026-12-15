# Full admin (Roadmap 8b)

Canvas boards `AdminDesk` and `AdminPlayer`; gap map rows "Full admin". The admin page keeps its
tabs and look (the canvas windows are the "Admin tab look" row, not this slice); this adds what
running the game needs.

## Scope

- **Watch anyone.** Admins pass `/ws/watch/{pib}`, `/api/v1/watch/{pib}/intel` and `last.png` for
  any Pib (players keep their side and the spy target). Watching is read only and never counts for
  keep-alive, as before. The Desk's "Watch everyone" is a wall of every console someone is playing.
- **Mystery Gift.** `POST /api/v1/admin/gifts` `{"pib": n}` or `{"all": true}`, with `{"item", "qty"}`
  (the report's item list, qty 1–99) or `{"species", "level"}` (National Dex 1–386, level 1–100).
  `GET /api/v1/admin/gifts` is the item list. Each Pib gets an `ev:admin` `mystery_gift`
  `{by, gifts: [{id, item, qty | species, level}]}` (ids reserved by the handler, as claims do); the
  `report` reader now also reads `ev:admin` (that kind only) and queues them in `gifts`
  (`tick` = the event's time, `mystery` true: migration `0039_report_mystery_gift`). Delivery is the
  existing loop with its `ev:delivery` outcomes; the toast says "Gift from Mystery Gift". "All" is
  every Pib with an active run at send time.
- **Per console:** Save now (a state, the resume point: worker op `save`), Download the current
  `.sav` (worker op `sav`, the file as the game last saved it; 404 before its first save), Close the
  Game Boy (worker op `close`: a state, then parked; the player is dropped with "An admin closed your
  Game Boy" and plays again from that state). Save and close are recorded on `ev:admin`
  (`console_saved`, `console_closed`), like restarts; a download changes nothing, so no event.
- **Mode override:** `POST /api/v1/admin/pibs/{pib}/mode` `{"mode"}` appends `ev:admin` `mode`
  `{mode, by}`; the pibs reader applies it as the Pib's own pick. Decided (safe mid-run): an admin may
  move a Pib between Rookie and Experienced either way, and out of Never Taxi; **never into Never
  Taxi** (409): its rules judge a game from its start (the nuzlocke spec: nothing before the pick to
  grandfather), so only a new run may be one. ponytail (as the Pib's own step down): a console running
  when Never Taxi is left keeps its patched ROM until it restarts.
- **Clear system messages:** `DELETE /api/v1/admin/chat/system` appends `ev:admin` `system_cleared`
  `{by}`; the `chat` reader now also reads `ev:admin` (that kind only) and soft-deletes every system
  line not deleted yet (stream order: lines appended after it stay). Open sites drop them live.
- **Workers panel** (`GET /api/v1/admin/workers`): each linked worker's name (its hostname), CPU
  cores, 1-minute load average (`/proc/loadavg`; absent off Linux) and the consoles placed on it. The
  console list carries each console's worker. No "of 6": placement has no cap.
- **Team balance** (`GET /api/v1/admin/balance`): per side the Pibs with an active run, online, the
  consoles running, strength, open/closed (the side guard, `runs.Closed`: 15 % stronger closes a
  side to new Pibs), the handicap in force, and the map share and zones held.
- **Header counts:** online Pibs, Game Boys awake (running consoles), workers.
- **Player page** `/admin/pibs/{pib}` (People "Manage"): the live screen (read only), header (side,
  game, console state and worker, Profile, Gift, Download save, Close Game Boy), and tabs: Overview
  (trainer card facts, mode override, mute), Party (Intel's party and zone), Turf (turf total, zone,
  zones tipped today), Recent (Player History, the shared component), Link cable (the same, `ev:link`
  only), Game Boy (Save now, restart, snapshots and restore: the shared Consoles piece). The History
  and Consoles tabs use the same components.
- `GET /api/v1/admin/pibs/{pib}` is the Pib's row (mode, role, mute) for the page.

## Out

Feature flags, god messages and prayers (rejected), a per-Pib turf ledger page (the card's total and
Intel cover it), a worker's node name (would need the chart's downward API), the canvas's admin look.

ponytail: a Mystery Gift Pokémon not in the report's prize tables is named "No. N" in the toast.
