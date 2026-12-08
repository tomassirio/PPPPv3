package emu

import "testing"

func TestSplit(t *testing.T) {
	if g, f := split(1<<15 | 1<<3); g != 1<<3 || !f {
		t.Fatalf("got %x %v", g, f)
	}
	if g, f := split(1 << 9); g != 1<<9 || f {
		t.Fatalf("got %x %v", g, f)
	}
}
