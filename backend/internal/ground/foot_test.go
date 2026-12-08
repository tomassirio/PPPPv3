package ground

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestFootprintsAndDark(t *testing.T) {
	s, _ := marked(t)
	ctx := context.Background()
	at := time.Now()
	s.now = func() time.Time { return at }
	for _, c := range []struct {
		pib        int64
		side, zone string
	}{{1, "magma", "route-101"}, {1, "magma", "oldale"}, {2, "aqua", "route-104"}, {1, "magma", ""}} {
		if err := s.Seen(ctx, c.pib, c.side, c.zone); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.Footprints(ctx, "aqua") // Aqua sees Magma's
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || !got["route-101"].Equal(time.UnixMilli(at.UnixMilli())) {
		t.Fatalf("Aqua sees %v", got)
	}
	if got, _ := s.Footprints(ctx, "magma"); len(got) != 1 || got["route-104"].IsZero() {
		t.Fatalf("Magma sees %v", got)
	}
	if ttl := s.rdb.PTTL(ctx, "foot:magma").Val(); ttl <= 0 || ttl > testLimits.FootprintsFor {
		t.Fatalf("foot:magma expires in %v", ttl)
	}
	s.now = func() time.Time { return at.Add(testLimits.FootprintsFor + time.Second) }
	if got, _ := s.Footprints(ctx, "aqua"); len(got) != 0 {
		t.Fatalf("past the window: %v", got)
	}

	// Dark: no marks for an hour, once a day.
	s.now = func() time.Time { return at }
	if u, _ := s.DarkUntil(ctx, 2); u != nil {
		t.Fatalf("dark before going dark: %v", u)
	}
	until, err := s.GoDark(ctx, 2)
	if err != nil || !until.Equal(at.Add(time.Hour)) {
		t.Fatalf("go dark: %v %v", until, err)
	}
	if u, _ := s.DarkUntil(ctx, 2); u == nil || u.Sub(until).Abs() > time.Second {
		t.Fatalf("dark until %v, want %v", u, until)
	}
	if err := s.Seen(ctx, 2, "aqua", "route-110"); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Footprints(ctx, "magma"); !got["route-110"].IsZero() {
		t.Fatal("a dark Pib left a footprint")
	}
	var soon TooSoon
	if _, err := s.GoDark(ctx, 2); !errors.As(err, &soon) || soon.Until.Sub(at.Add(24*time.Hour)).Abs() > 2*time.Second {
		t.Fatalf("again: %v", err)
	}
}
