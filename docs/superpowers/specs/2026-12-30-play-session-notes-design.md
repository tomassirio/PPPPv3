# Notes from one play session

2026-12-30. Thirteen notes from the user after an evening on the phone. What was decided, where it was not obvious.

- **Send out from the party bar.** Pressing a Pokémon opens its stats as always; in a fight a "Send out" button is there.
  The console walks the game's own menus with the game's own buttons, looking at the screen before each press, and
  writes nothing: the game can only end up where a player could take it. A screen it does not expect, or 15 seconds of
  game, and the buttons are the player's again. Only from one of the battle's menus; not for a fainted Pokémon, an egg,
  one already out, a link battle or Wally's lesson (409 "wait for your turn"). A trapped Pokémon: the game itself says so.
  `TestBattleMenus` does it on the three cartridges from every menu.
- **The game's cursor in the bar.** The party menu's selection is read from RAM and sent as `hover`.
- **Wally's lesson.** It is a fight of its own kind (`Tutorial`): no alert, no encounter, no catch. The party is Wally's
  while the game lends it, and the bar reads "Facing Wally".
- **Badge words.** "Family owned", "First for Magma", "New to you", "Caught", in place of "dupe" and "team".
- **Turf today is gone** from `/play`: the top bar and `/turf` say it already. The console's lens stands there.
- **What now?** is for Rookies and Experienced Pibs. A Nuzlocke has no guide.
- **Push.** Web Push (RFC 8291, 8292) on Go's stdlib, no dependency. The key pair is made once in Postgres and kept by
  reset-world: losing it silences every phone. Endpoints are only accepted on the browsers' own push hosts, so the brain
  cannot be told to call anything else. One switch per device in Settings, hidden where the browser has no push (an
  iPhone's Safari has it only once the site is on the Home Screen). A visible tab gets no notification: it has the bell.
- **Haptics on iPhones.** There is no vibration API; a real switch under the finger ticks. It ticks when the finger lifts.
