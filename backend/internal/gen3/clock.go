package gen3

import (
	"encoding/binary"
	"time"
)

// The bedroom's clock (pret src/wallclock.c) always opens at 10:00 AM. WallClock moves it to the
// player's own time while the screen is still fading in; from then on it is the game's and theirs.
//
// clockTask is the task that waits for that fade, by CB2_Overworld as popupTask: R/S Task_SetClock1,
// Emerald Task_SetClock_WaitFadeIn, from pret's .sym files. Its data[]: minute hand and hour hand
// (degrees), hours, minutes, direction, 0 AM or 1 PM, speed.
var clockTask = map[uint32]uint32{
	0x080543A4: 0x0810AB54, // Ruby 1.0
	0x080543A8: 0x0810AB54, // Sapphire 1.0
	0x080543C4: 0x0810AB74, // Ruby 1.1, 1.2
	0x080543C8: 0x0810AB74, // Sapphire 1.1, 1.2
	0x08085E5C: 0x08134CB8, // Emerald
}

// WallClock is the writes that set an opening clock to now's time of day; none for the zero time
// (the player's is not known). Run it between two frames.
func WallClock(r ROM, read func(addr, n uint32) []byte, now time.Time) []Write {
	fn, tasks := clockTask[r.overworld], uint32(rsTasks)
	if r.Game == Emerald {
		tasks = eTasks
	}
	if fn == 0 || now.IsZero() {
		return nil
	}
	all := read(tasks, numTasks*taskSize)
	if len(all) != numTasks*taskSize {
		return nil
	}
	le := binary.LittleEndian
	for i := range numTasks {
		t := all[i*taskSize:]
		if le.Uint32(t)&^1 != fn || t[4] != 1 {
			continue
		}
		h, m := now.Hour(), now.Minute()
		var d []byte
		for _, v := range []int{m * 6, h%12*30 + m/10*5, h, m, 0, h / 12} {
			d = le.AppendUint16(d, uint16(v))
		}
		return []Write{{tasks + uint32(i*taskSize) + 8, d}}
	}
	return nil
}
