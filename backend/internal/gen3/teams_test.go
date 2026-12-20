package gen3

import "testing"

// TestTeamTrainerROM: emeraldTeams is exactly the trainers whose class in Emerald's gTrainers is a
// team's (struct Trainer: 0x28 bytes, trainerClass at +1).
func TestTeamTrainerROM(t *testing.T) {
	classes := map[byte]string{3: "aqua", 11: "aqua", 13: "aqua", 9: "magma", 49: "magma", 53: "magma"}
	for name, rom := range testROMs(t) {
		if r, _ := Identify(rom); r.Game != Emerald {
			continue
		}
		for tid := range 855 {
			want := classes[rom[0x310030+tid*0x28+1]]
			if got := TeamTrainer(Emerald, tid); got != want {
				t.Errorf("%s: trainer %d is %q, ROM says %q", name, tid, got, want)
			}
		}
	}
	if TeamTrainer(Ruby, 2) != "" {
		t.Error("Ruby has a team table")
	}
}
