# The bedroom clock opens at your time

The game asks you to set a clock that always opens at 10:00 AM. It now opens at your own time; you can still
move it, and you still confirm it.

- The browser sends its minutes east of UTC on the play socket (`/ws/play?utc=60`): an offset, not a time, so
  it is right whenever the clock opens. The brain takes -720 to 840; anything else counts as not known, and the
  clock opens at 10:00 as before.
- It travels in the `Cart` to the worker, and from there to the console (`wire.UTCOffset`) on every watch and
  every boot.
- The console writes the time into the clock's task (`gen3.WallClock`) while the screen fades in, and never
  after. RAM, not a ROM patch: the zone is the player's, not the cartridge's.

Only setting the clock changes. The game keeps one offset from its own clock, so a clock already set stays as
it is, and daylight saving or a trip does not move it.
