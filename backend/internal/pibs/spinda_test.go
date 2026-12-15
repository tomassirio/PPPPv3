package pibs

import (
	"strings"
	"testing"
)

func TestSpindaSpotsFollowThePersonality(t *testing.T) {
	if Spinda(0x88888888) != Spinda(0x88888888) {
		t.Fatal("not the same twice")
	}
	if !strings.Contains(Spinda(0x88888888), `<circle cx="19" cy="26" r="7"/>`) {
		t.Errorf("all nibbles 8 leave the spots in place: %s", Spinda(0x88888888))
	}
	if !strings.Contains(Spinda(0x000000F0), `<circle cx="11" cy="33" r="7"/>`) { // x 0-8, y 15-8
		t.Errorf("spot 1 moves by byte 0: %s", Spinda(0xF0))
	}
	if Spinda(1) == Spinda(2) {
		t.Error("two personalities, one Spinda")
	}
}
