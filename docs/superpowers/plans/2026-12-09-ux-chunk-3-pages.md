# UX chunk 3: one number and better pages

Spec: `docs/superpowers/specs/2026-12-08-ux-pass-design.md`, "Chunk 3". Boards: canvas page 17
(SlatePlayDesk, SlateScore*, SlateTrainer*, SlateDex*, SlateTeamDesk, SlateTurfDesk, SlateZoneDesk,
SlateSettings*, SlateRail). Stacked on chunk 2 (#35): the phone /play stays as it is.

## Backend (only what paging, "Here" and "Your week" need)

| Task | Change | Test |
| --- | --- | --- |
| B1 score | `Row.Week` (Points since `WeekStart`, app wires `turf.WeekStart`); sort `week` replaces `points`, `time` goes; `Recent.ID`; `History(pib, before)` and `GET /api/v1/trainers/{pib}/points?before=` | `score_test.go` TestWeekAndHistory, TestBoard sorts |
| B2 turf feed | `Entry.ID`, `Entry.Zone`; `Feed(zone, side, before)`: the zone page's Live and the team's activity, 50 a page; `GET /api/v1/turf/zones/{id}/feed?before=`, `GET /api/v1/team/feed?before=` (a dark Pib's zone blanked) | `turf_test.go` |
| B3 turf week | `ZoneToday` adds `weekYou`, `weekSide`; `Week(pib, side)`: points added this week, zones tipped to the side at this week's ticks with the Pib's points before, points per day; `GET /api/v1/turf/week`; `Map` zones get `weekAgo` (Magma's share 7 ticks back) for the trend | `turf_test.go` |

Team's MVP, roster week points, online and zone come from the scoreboard (`?side=`): no new endpoint.
"Where we need you" is computed in the frontend from the map (`needs` in `turf.ts`); `Team.NeedYou` goes.

## Frontend, one task per page

1. **Rail** (`+layout.svelte`): Sign out leaves the rail for the avatar menu (name, title · score,
   Trainer card, Settings, Sign out).
2. **Scoreboard**: sorts Score / This week / Badges / Dex / Turf; Score big, "+N this week" small;
   half-height podium; Party = six small sprites; Where under the name; "Jump to me"; phones: the
   compact list with a sticky You row ("19 to #11", `gapAbove` in `score.ts`).
3. **Trainer card**: Score big + "+N this week"; tiles Badges, Dex, Turf, Week; next title
   (`nextTitle`) and the two parts with most left (`advice`); Party | Badges | Recent points on
   desktop, tabs on phones; Recent grouped by day (`byDay`) with "Load older".
4. **Dex**: sprite-only tiles (13 columns at 1440, 6 on phones), number on hover/focus, name only in
   the card; caught sprite / seen silhouette / unknown number; jump links by range (`ranges`).
5. **Team**: "Where Aqua needs you" never empty (`needs`); Team activity and a team-chat preview;
   MVP of the week; roster with week points, online dot, zone; ×handicap only when not 1.00.
6. **Turf**: "Your week" under the map (added, tipped, sparkline); "All zones" table (holder, split,
   7-day trend, contested first; All / Land / Sea / Near me); legend of four, the rest in "How turf
   is won".
7. **Zone**: "Your share here this week", "Earns here", Live "Load older".
8. **/play desktop**: status row above the game (place, nearby, "Turf today 39/60"); the today
   counter leaves the game; control row with "Keys and controls" (the legend shows for the first five
   sessions, `keysShown` in `prefs.ts`); Party card (sprite, name, level, HP) in the left column;
   Run card: Score big, title · grade, "+N this week", next title; dock rows show Score over
   "+N this week", top six then you.
9. **Settings desktop**: left keyboard (controller line) and sound; right handle, email, go dark,
   the shell picker collapsed; phone order unchanged.

Logic tests: `frontend/src/lib/{score,turf,dex,prefs}.test.ts`.
