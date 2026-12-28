# Notifications by importance

> Places, looks and times: replaced by `2026-12-28-notices-design.md`.

Every notification used the same host card for 8 seconds, over the panels on /play. "+0.1 points" looked
like a call for help. Now four kinds, each with its place on /play:

| Kind | Desktop | Phone |
|---|---|---|
| Points earned | `+0.1` pops by "Turf today"; gains while it shows add up | the same |
| Note (an answer to what you did, a rule's message) | one-line pill at the foot of the game, 3 s or longer for a long text | the same |
| News (server first, record, story, gift, champion, bloodstain…) | a line in the chat log, which glows; a folded chat's bar shows it | slim pill under the top bar, swipe to dismiss, and the log |
| Needs you (help call, full PC, Cable Club invite, invasion) | host card on top of the right column, pushes the panels down | host card over the pad, alerts swipe down |

- What needs you stays until answered or dismissed. A help call leaves when the request closes, a full PC
  when a gift lands.
- `asks` (`lib/alerts.ts`) tells the last two apart. Two of each at most.
- Other pages keep the corner card; one that needs you has no fuse there.
- The bell keeps every alert as before. Zones lost come as the tick's one line per side, not one each.
- `LinkPanel` owns the invites and invasions and moves their box into `Asks`' dock.

Not here: push notifications while the app is closed.
