package worker

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Snapshot reasons written into the filename (<stamp>.<reason>.state).
// Legacy plain <stamp>.state files parse as ReasonAuto.
const (
	ReasonAuto       = "auto"
	ReasonManual     = "manual"
	ReasonPark       = "park"
	ReasonClose      = "close"
	ReasonPreRestore = "pre-restore"
	ReasonPreLink    = "pre-link"
	ReasonRestored   = "restored"
)

// Retention tiers assigned to snapshots for GFS pruning and admin display.
const (
	TierRecent = "recent"
	TierHourly = "hourly"
	TierDaily  = "daily"
	TierPinned = "pinned"
)

// Tiered GFS retention caps per run (~25–30 files covering 7+ active days).
const (
	keepRecent = 6  // last 6 active 5-min auto snapshots (~30 min of active play)
	keepHourly = 12 // 1 auto snapshot per active hour (12 active hours)
	keepDaily  = 7  // 1 auto snapshot per active day (7 active days)
	keepPinned = 5  // newest 5 manual / safety-event snapshots
)

// stateGzipMagic sits right after the 40-byte cartridge SHA1 header on compressed states.
// Older uncompressed states lack this magic and are loaded directly as raw bytes.
var stateGzipMagic = []byte("GZ1\x00")

type stateMeta struct {
	path   string
	stamp  int64
	reason string
	tier   string
}

func isPinnedReason(reason string) bool {
	return reason != "" && reason != ReasonAuto
}

func parseStateName(base string) (stamp int64, reason string, ok bool) {
	if !strings.HasSuffix(base, ".state") {
		return 0, "", false
	}
	stem := strings.TrimSuffix(base, ".state")
	if i := strings.IndexByte(stem, '.'); i >= 0 {
		n, err := strconv.ParseInt(stem[:i], 10, 64)
		if err != nil {
			return 0, "", false
		}
		r := stem[i+1:]
		if r == "" {
			r = ReasonAuto
		}
		return n, r, true
	}
	n, err := strconv.ParseInt(stem, 10, 64)
	if err != nil {
		return 0, "", false
	}
	return n, ReasonAuto, true
}

func stateFileName(stamp int64, reason string) string {
	if reason == "" || reason == ReasonAuto {
		return strconv.FormatInt(stamp, 10) + "." + ReasonAuto + ".state"
	}
	return strconv.FormatInt(stamp, 10) + "." + reason + ".state"
}

// listStateMeta lists all state files in dir, newest first.
func listStateMeta(dir string) []stateMeta {
	paths, _ := filepath.Glob(filepath.Join(dir, "*.state"))
	out := make([]stateMeta, 0, len(paths))
	for _, p := range paths {
		stamp, reason, ok := parseStateName(filepath.Base(p))
		if !ok {
			continue
		}
		out = append(out, stateMeta{path: p, stamp: stamp, reason: reason})
	}
	slices.SortFunc(out, func(a, b stateMeta) int { return cmp.Compare(b.stamp, a.stamp) })
	return out
}

// findStateFile locates a snapshot by numeric stamp (matching both legacy <stamp>.state and <stamp>.<reason>.state).
func findStateFile(dir string, stamp int64) (string, bool) {
	for _, m := range listStateMeta(dir) {
		if m.stamp == stamp {
			return m.path, true
		}
	}
	return "", false
}

// planRetention partitions newest-first state files into those to keep (with their assigned tier)
// and those to delete using Grandfather-Father-Son retention:
//   - Pinned reasons (manual, pre-restore, pre-link, park, close, restored): keep newest keepPinned.
//   - Auto snapshots: keep newest keepRecent as TierRecent, then 1 per UTC hour up to keepHourly
//     as TierHourly, then 1 per UTC day up to keepDaily as TierDaily.
//   - Index 0 (the newest overall file, "boots next") is always kept.
func planRetention(files []stateMeta) (keep, drop []stateMeta) {
	pinnedCount := 0
	recentCount := 0
	hourBuckets := map[int64]bool{}
	dayBuckets := map[int64]bool{}

	for i, m := range files {
		if isPinnedReason(m.reason) {
			if pinnedCount < keepPinned || i == 0 {
				m.tier = TierPinned
				pinnedCount++
				keep = append(keep, m)
			} else {
				drop = append(drop, m)
			}
			continue
		}
		// Auto snapshot
		t := time.UnixMilli(m.stamp).UTC()
		hourKey := t.Truncate(time.Hour).Unix()
		dayKey := t.Truncate(24 * time.Hour).Unix()

		switch {
		case recentCount < keepRecent:
			m.tier = TierRecent
			recentCount++
			hourBuckets[hourKey] = true
			dayBuckets[dayKey] = true
			keep = append(keep, m)
		case !hourBuckets[hourKey] && len(hourBuckets) < keepHourly+keepRecent:
			// Count hourly-tier snapshots strictly up to keepHourly.
			if countTier(keep, TierHourly) < keepHourly {
				m.tier = TierHourly
				hourBuckets[hourKey] = true
				dayBuckets[dayKey] = true
				keep = append(keep, m)
			} else if !dayBuckets[dayKey] && countTier(keep, TierDaily) < keepDaily {
				m.tier = TierDaily
				dayBuckets[dayKey] = true
				keep = append(keep, m)
			} else {
				drop = append(drop, m)
			}
		case !dayBuckets[dayKey] && countTier(keep, TierDaily) < keepDaily:
			m.tier = TierDaily
			dayBuckets[dayKey] = true
			keep = append(keep, m)
		default:
			if i == 0 {
				m.tier = TierRecent
				keep = append(keep, m)
			} else {
				drop = append(drop, m)
			}
		}
	}
	return keep, drop
}

func countTier(ms []stateMeta, tier string) int {
	n := 0
	for _, m := range ms {
		if m.tier == tier {
			n++
		}
	}
	return n
}

// encodeStatePayload writes sha1 + gzip magic + gzip-compressed raw state bytes.
func encodeStatePayload(sha1Header string, raw []byte) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString(sha1Header)
	buf.Write(stateGzipMagic)
	zw, err := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	if err != nil {
		return nil, err
	}
	if _, err := zw.Write(raw); err != nil {
		_ = zw.Close()
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// decodeStatePayload strips sha1Header and transparently decompresses GZ1 states (or returns raw
// bytes for legacy uncompressed states).
func decodeStatePayload(sha1Header string, b []byte) ([]byte, bool) {
	head := []byte(sha1Header)
	if !bytes.HasPrefix(b, head) || len(b) <= len(head) {
		return nil, false
	}
	rest := b[len(head):]
	if bytes.HasPrefix(rest, stateGzipMagic) {
		zr, err := gzip.NewReader(bytes.NewReader(rest[len(stateGzipMagic):]))
		if err != nil {
			return nil, false
		}
		defer zr.Close()
		out, err := io.ReadAll(zr)
		if err != nil || len(out) == 0 {
			return nil, false
		}
		return out, true
	}
	return rest, true
}

func pruneStateDir(dir string) {
	_, drop := planRetention(listStateMeta(dir))
	for _, m := range drop {
		_ = os.Remove(m.path)
	}
}
