package events

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// The archive: a topic's events of whole UTC days move out of Redis into one gzipped file of JSON
// lines per day, <dir>/<topic>/<yyyy-mm-dd>.jsonl.gz (":" in the topic becomes "-"). Readers read
// the files, then Redis, in one id order (Reader.Archive).

const day = 24 * time.Hour

func topicDir(dir, topic string) string {
	return filepath.Join(dir, strings.ReplaceAll(topic, ":", "-"))
}

// ms is a stream id's millisecond.
func ms(id string) int64 {
	m, _, _ := strings.Cut(id, "-")
	n, _ := strconv.ParseInt(m, 10, 64)
	return n
}

// Archive moves topic's events of every whole UTC day that ended by before, oldest first, into
// files under dir: each day is written to a temporary file, fsynced, renamed, read back and compared,
// and only then trimmed from Redis (XTRIM MINID). It stops at a day some reader of topic has not
// applied whole (event_offsets), and says how many events it moved.
func Archive(ctx context.Context, db *pgxpool.Pool, rdb *redis.Client, dir, topic string, before time.Time) (int, error) {
	rows, err := db.Query(ctx, "SELECT id FROM event_offsets WHERE topic = $1", topic)
	if err != nil {
		return 0, err
	}
	offs, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return 0, err
	}
	slowest := ""
	for _, o := range offs {
		if slowest == "" || Less(o, slowest) {
			slowest = o
		}
	}
	moved := 0
	for {
		first, err := Range(ctx, rdb, topic, "0-0", 1)
		if err != nil || len(first) == 0 {
			return moved, err
		}
		start := time.UnixMilli(ms(first[0].ID)).UTC().Truncate(day)
		end := start.Add(day)
		if end.After(before) {
			return moved, nil
		}
		var es []Event
		for from := strconv.FormatInt(start.UnixMilli(), 10); ; {
			page, err := parse(rdb.XRangeN(ctx, topic, from, strconv.FormatInt(end.UnixMilli()-1, 10), 1000).Result())
			if err != nil {
				return moved, err
			}
			es = append(es, page...)
			if len(page) < 1000 {
				break
			}
			from = "(" + page[len(page)-1].ID
		}
		if slowest != "" && Less(slowest, es[len(es)-1].ID) {
			return moved, nil // a reader is still in that day
		}
		if err := writeDay(topicDir(dir, topic), start, es); err != nil {
			return moved, fmt.Errorf("archive %s %s: %w", topic, start.Format(time.DateOnly), err)
		}
		if err := rdb.XTrimMinID(ctx, topic, strconv.FormatInt(end.UnixMilli(), 10)+"-0").Err(); err != nil {
			return moved, fmt.Errorf("archive %s: trim: %w", topic, err)
		}
		moved += len(es)
	}
}

// writeDay writes es as day's file in dir, durably, and checks it on disk. A file already there (a
// run that stopped before its trim) must hold exactly es.
func writeDay(dir string, day time.Time, es []Event) error {
	var raw bytes.Buffer
	enc := json.NewEncoder(&raw)
	enc.SetEscapeHTML(false) // data as it was in Redis
	for _, e := range es {
		if err := enc.Encode(e); err != nil {
			return err
		}
	}
	path := filepath.Join(dir, day.Format(time.DateOnly)+".jsonl.gz")
	if got, err := readGz(path); err == nil {
		if !bytes.Equal(got, raw.Bytes()) {
			return fmt.Errorf("%s is there and holds other events", path)
		}
		return nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) //nolint:errcheck // gone after the rename
	// CreateTemp's 0600: readable by whoever reads the NAS.
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return err
	}
	zw := gzip.NewWriter(tmp)
	if _, err := zw.Write(raw.Bytes()); err != nil {
		tmp.Close()
		return err
	}
	if err := zw.Close(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return err
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	err = d.Sync() // the rename
	d.Close()
	if err != nil {
		return err
	}
	got, err := readGz(path)
	if err != nil {
		return err
	}
	if !bytes.Equal(got, raw.Bytes()) {
		return fmt.Errorf("%s reads back different", path)
	}
	return nil
}

func readGz(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	return io.ReadAll(zr)
}

// archived is topic's archived events after id, from the first file that has any to its end (a
// day: tens of MB at most), or none. Only when Redis may not hold what comes after id: its first
// event is past it, or it has none.
func archived(ctx context.Context, rdb *redis.Client, dir, topic, after string) ([]Event, error) {
	first, err := Range(ctx, rdb, topic, "0-0", 1)
	if err != nil {
		return nil, err
	}
	if len(first) > 0 && !Less(after, first[0].ID) {
		return nil, nil
	}
	tdir := topicDir(dir, topic)
	files, err := os.ReadDir(tdir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	names := []string{}
	for _, f := range files {
		if strings.HasSuffix(f.Name(), ".jsonl.gz") && !strings.HasPrefix(f.Name(), ".") {
			names = append(names, f.Name())
		}
	}
	slices.Sort(names) // yyyy-mm-dd: in time order
	for _, name := range names {
		d, err := time.Parse(time.DateOnly, strings.TrimSuffix(name, ".jsonl.gz"))
		if err != nil || d.Add(day).UnixMilli() <= ms(after) {
			continue // every event in it is at or before after
		}
		raw, err := readGz(filepath.Join(tdir, name))
		if err != nil {
			return nil, fmt.Errorf("archive %s: %w", name, err)
		}
		var out []Event
		sc := bufio.NewScanner(bytes.NewReader(raw))
		sc.Buffer(nil, 16<<20) // a report may be large
		for sc.Scan() {
			var e Event
			if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
				return nil, fmt.Errorf("archive %s: %w", name, err)
			}
			if Less(after, e.ID) {
				out = append(out, e)
			}
		}
		if err := sc.Err(); err != nil {
			return nil, fmt.Errorf("archive %s: %w", name, err)
		}
		if len(out) > 0 {
			return out, nil
		}
	}
	return nil, nil
}
