package worker

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestEncodeDecodeState(t *testing.T) {
	sha := "0123456789abcdef0123456789abcdef01234567"
	raw := bytes.Repeat([]byte("GBA-WRAM-BLOCK-"), 10000)

	encoded, err := encodeStatePayload(sha, raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(encoded) >= len(raw)/4 {
		t.Fatalf("expected strong gzip compression: encoded=%d raw=%d", len(encoded), len(raw))
	}
	got, ok := decodeStatePayload(sha, encoded)
	if !ok || !bytes.Equal(got, raw) {
		t.Fatalf("roundtrip mismatch: ok=%v len=%d", ok, len(got))
	}

	// Wrong cartridge SHA1 must be rejected.
	if _, ok := decodeStatePayload("ffffffffffffffffffffffffffffffffffffffff", encoded); ok {
		t.Fatal("accepted state from another cartridge")
	}

	// Legacy uncompressed state (sha + raw bytes without GZ1 magic) must still load.
	legacy := append([]byte(sha), []byte("legacy-raw-state")...)
	gotLegacy, ok := decodeStatePayload(sha, legacy)
	if !ok || string(gotLegacy) != "legacy-raw-state" {
		t.Fatalf("legacy load failed: ok=%v got=%q", ok, gotLegacy)
	}
}

func TestParseStateName(t *testing.T) {
	cases := []struct {
		name   string
		stamp  int64
		reason string
		ok     bool
	}{
		{"1700000000000.state", 1700000000000, ReasonAuto, true},
		{"1700000000000.manual.state", 1700000000000, ReasonManual, true},
		{"1700000000000.pre-restore.state", 1700000000000, ReasonPreRestore, true},
		{"1700000000000.pre-link.state", 1700000000000, ReasonPreLink, true},
		{"bad.state", 0, "", false},
		{"1700000000000.sav", 0, "", false},
	}
	for _, tc := range cases {
		stamp, reason, ok := parseStateName(tc.name)
		if ok != tc.ok || stamp != tc.stamp || reason != tc.reason {
			t.Errorf("parseStateName(%q) = (%d, %q, %v), want (%d, %q, %v)",
				tc.name, stamp, reason, ok, tc.stamp, tc.reason, tc.ok)
		}
	}
}

func TestPlanRetentionGFS(t *testing.T) {
	base := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	var files []stateMeta

	// 8 pinned snapshots -> should keep newest 5.
	for i := range 8 {
		ts := base.Add(-time.Duration(i*10) * time.Minute).UnixMilli()
		files = append(files, stateMeta{path: "p", stamp: ts, reason: ReasonManual})
	}
	// 10 recent auto snapshots in the last hour -> keep newest 6 as recent.
	for i := range 10 {
		ts := base.Add(-time.Duration(i*5+1) * time.Minute).UnixMilli()
		files = append(files, stateMeta{path: "r", stamp: ts, reason: ReasonAuto})
	}
	// 20 distinct previous hours (2 auto snaps per hour) -> keep 12 hourly.
	for h := 1; h <= 20; h++ {
		for m := range 2 {
			ts := base.Add(-time.Duration(h)*time.Hour - time.Duration(m*15)*time.Minute).UnixMilli()
			files = append(files, stateMeta{path: "h", stamp: ts, reason: ReasonAuto})
		}
	}
	// 10 distinct previous days (2 auto snaps per day) -> keep 7 daily.
	for d := 2; d <= 11; d++ {
		for m := range 2 {
			ts := base.Add(-time.Duration(d)*24*time.Hour - time.Duration(m*30)*time.Minute).UnixMilli()
			files = append(files, stateMeta{path: "d", stamp: ts, reason: ReasonAuto})
		}
	}

	// Sort newest first (as listStateMeta does).
	dir := t.TempDir()
	for idx, m := range files {
		// Ensure distinct stamps
		stamp := m.stamp + int64(idx)
		p := filepath.Join(dir, stateFileName(stamp, m.reason))
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	keep, drop := planRetention(listStateMeta(dir))
	if got := countTier(keep, TierPinned); got != keepPinned {
		t.Errorf("pinned = %d, want %d", got, keepPinned)
	}
	if got := countTier(keep, TierRecent); got != keepRecent {
		t.Errorf("recent = %d, want %d", got, keepRecent)
	}
	if got := countTier(keep, TierHourly); got != keepHourly {
		t.Errorf("hourly = %d, want %d", got, keepHourly)
	}
	if got := countTier(keep, TierDaily); got != keepDaily {
		t.Errorf("daily = %d, want %d", got, keepDaily)
	}
	if len(drop) == 0 {
		t.Fatal("expected excess files to be dropped")
	}
}

func TestSnapshotsAndRestoreParked(t *testing.T) {
	dir := t.TempDir()
	f := New(dir, "")
	sha := "0123456789abcdef0123456789abcdef01234567"
	c := &console{f: f, cart: Cart{PibID: 9, RunID: 4, SHA1: sha}}

	if err := c.writeStateReason([]byte("first-state"), ReasonManual); err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	if err := c.writeStateReason([]byte("second-state"), ReasonAuto); err != nil {
		t.Fatal(err)
	}

	snaps := f.Snapshots(9, 4)
	if len(snaps) != 2 {
		t.Fatalf("len(snaps) = %d, want 2", len(snaps))
	}
	if snaps[0].Reason != ReasonAuto || snaps[0].Tier != TierRecent {
		t.Fatalf("snaps[0] = %+v", snaps[0])
	}
	if snaps[1].Reason != ReasonManual || snaps[1].Tier != TierPinned {
		t.Fatalf("snaps[1] = %+v", snaps[1])
	}

	// Restore while console is parked (not running) must succeed and boot the restored state next.
	if err := f.Restore(9, 4, snaps[1].Stamp); err != nil {
		t.Fatalf("restore parked: %v", err)
	}
	if got := string(c.newestState()); got != "first-state" {
		t.Fatalf("newestState after restore = %q, want first-state", got)
	}
	after := f.Snapshots(9, 4)
	if after[0].Reason != ReasonRestored || after[0].Tier != TierPinned {
		t.Fatalf("after[0] = %+v, want restored/pinned", after[0])
	}
}
