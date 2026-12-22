# Play screen: bigger game, folding panels, one chat log

Date: 2026-12-22. Status: approved by the user on clickable mockups. Desktop only, except the chat
log, which phones get in their sheet too. Replaces the three columns and the
Scoreboard | Activity | Chat tabs.

## Layout

- Two columns. Left: the game, as wide as the window's height allows (3:2), at most 60% of the row.
  One bar on top of it holds the place, its holder, "Turf today" and the controls. The party is one
  row of six under it. The key legend is gone: keys are in Settings.
- Right: four panels, **dynamic**, **your run**, **chat**, **standings**. Chat and standings sit side
  by side, near half each; they stack when either is folded or the column is narrow. Chat takes the space the
  others give up.
- Each panel folds to a 44px bar that still says the one thing that matters (the zone and its
  verdict, the foe's HP, the grade, the gap to the next rival, the newest line and how many are
  unread). A folded panel never opens by itself; a link to a chat line opens the chat. What is
  folded is kept in the browser (`pppp:folded`).
- Places and sizes are CSS `calc()` on the panels, so folding is a CSS transition and nothing is
  measured in JS.

## Dynamic panel

Move learning, then a battle's foe, then a Rookie's battle advice, then a link session, else where
you are. When the kind changes, ink in the new kind's colour crosses the panel and the new content
lands block by block. Walking into another zone only lands. The panel's height is fixed, so nothing
under it moves. In a battle it shows HP, nature, ability, Hidden Power and the moves (a Rookie: the
advice in their place); "All stats" opens the phone's foe window with stats and IVs.

## Chat log

As in League of Legends: team, everyone, your DMs, what is said nearby and events in one log.

- Plain text goes to your team (to everyone before you have a side). `/all`, `/team`, `/say` and
  `/dm @handle` pick another channel for one line; Shift+Enter sends to everyone. The label in the box
  says who will read the line while you type, and a click on it switches team and everyone.
- A name starts a DM. "DMs" lists the conversations; one of them opens on its own, as before.
- `GET /api/v1/chat?ch=log` is one query over what the reader may read, paged by line id.
- Events are not chat lines: the page mixes them in by time. Zones that changed hands at the latest
  tick (from the daily report, one line per side), calls for help, mentors' news, your
  achievements, and gifts landing while the tab is open. An event older than the oldest loaded line
  waits until that page is loaded. A gold achievement already posted on Everyone shows once.
- Reactions, DMs, mentions, lost zones and tier-ups stay on the bell; the bell alone marks alerts read.

## Party

The party's cards follow the game: while someone watches, the worker compares the party every 250 ms and
a change wakes the full read, so HP, levels and status (`gen3.Mon.Status`) reach the page at once. The
bar runs down with a pale trail, a hit shakes the card, a new status pops its tag (PSN, PAR, BRN, FRZ,
SLP), a faint greys the sprite (FNT), and a reordered party trades places. Phones have the same.

The foe card does the same: between two choices the worker follows the foe's HP and status in battle memory
(`gen3.Battle.Follow`), so the last hit shows 0 before the battle ends. A critical hit bursts over the card of whoever took it, a foe or
your own: `gCritMultiplier` is 2 while the move runs, and it counts once its target loses HP (`gen3.Crit`).

## Where you are

The zone's bar is the season's ink bar (`WarBar`), splashing when a side's points there grow. Under it a ring
runs down over the day to the next count, with the time left and what the count will do. Each way to earn is
a tile with its icon, the home bonus in the side's colour.

## Phones, portrait

Under the game one toolbar: Fast, Turf today, Cable Club, chat, sound (a Rookie also has "?" and Help me).
Restart is in the menu, away from Fast. Under the pad one zone card: the place, what the count will do, the
time left and the zone's bar; a fight, a move to learn or a link takes its place at the same height, so the pad
never moves. A status takes the level's place on a party card, as in the game's party menu. On short phones the
buttons come first: at 760px the zone card keeps one line, at 700px the party goes, at 600px the game shrinks
and SELECT and START move beside the D-pad.

## Motion

The ink is three wavy sheets with the new kind's mark on them: from the left into a battle, from the right
back to the map. The old content stays until they cover it (`INK_COVERS`), then the new one lands behind.

Ink sweep, content landing, new lines popping in, standings trading places (`animate:flip`), panels
sliding. Reduced motion: no movement.
