package ground

import (
	"context"
	"testing"
	"time"
)

func TestFootprints(t *testing.T) {
	s, _ := marked(t)
	ctx := context.Background()
	at := time.Now()
	s.now = func() time.Time { return at }
	for _, c := range []struct {
		side, zone string
	}{{"magma", "route-101"}, {"magma", "oldale"}, {"aqua", "route-104"}, {"magma", ""}} {
		if err := s.Seen(ctx, c.side, c.zone); err != nil {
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
}
