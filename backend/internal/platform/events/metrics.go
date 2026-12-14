package events

import (
	"context"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/go-redis/v9"
)

var (
	memUsed = prometheus.NewDesc("pppp_redis_memory_used_bytes", "Redis used_memory.", nil, nil)
	memMax  = prometheus.NewDesc("pppp_redis_memory_max_bytes", "Redis maxmemory: full, it refuses writes (noeviction).", nil, nil)
	length  = prometheus.NewDesc("pppp_events_stream_length", "Events of a topic in Redis (XLEN).", []string{"topic"}, nil)
	oldest  = prometheus.NewDesc("pppp_events_stream_oldest_age_seconds",
		"Age of a topic's oldest event in Redis: past the archive's keep by more than a day, the archive is not running.", []string{"topic"}, nil)
	lag = prometheus.NewDesc("pppp_events_reader_lag_seconds",
		"How far a reader's offset is behind its topic's newest event, in the events' own time.", []string{"reader", "topic"}, nil)
)

// Collector reports Redis's memory, each topic's length and oldest event, and each reader's lag,
// read at every scrape.
func Collector(db *pgxpool.Pool, rdb *redis.Client) prometheus.Collector { return collector{db, rdb} }

type collector struct {
	db  *pgxpool.Pool
	rdb *redis.Client
}

func (collector) Describe(ch chan<- *prometheus.Desc) {
	for _, d := range []*prometheus.Desc{memUsed, memMax, length, oldest, lag} {
		ch <- d
	}
}

func (c collector) Collect(ch chan<- prometheus.Metric) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if info, err := c.rdb.Info(ctx, "memory").Result(); err == nil {
		for _, line := range strings.Split(info, "\n") {
			k, v, _ := strings.Cut(strings.TrimSpace(line), ":")
			n, err := strconv.ParseFloat(v, 64)
			switch {
			case err != nil:
			case k == "used_memory":
				ch <- prometheus.MustNewConstMetric(memUsed, prometheus.GaugeValue, n)
			case k == "maxmemory":
				ch <- prometheus.MustNewConstMetric(memMax, prometheus.GaugeValue, n)
			}
		}
	} else {
		slog.Warn("metrics: redis info", "err", err)
	}
	heads := map[string]string{}
	iter := c.rdb.ScanType(ctx, 0, "ev:*", 100, "stream").Iterator()
	for iter.Next(ctx) {
		t := iter.Val()
		ch <- prometheus.MustNewConstMetric(length, prometheus.GaugeValue, float64(c.rdb.XLen(ctx, t).Val()), t)
		if first, err := Range(ctx, c.rdb, t, "0-0", 1); err == nil && len(first) > 0 {
			ch <- prometheus.MustNewConstMetric(oldest, prometheus.GaugeValue, time.Since(time.UnixMilli(ms(first[0].ID))).Seconds(), t)
		}
		if last, err := Before(ctx, c.rdb, t, "", 1); err == nil && len(last) > 0 {
			heads[t] = last[0].ID
		}
	}
	rows, err := c.db.Query(ctx, "SELECT reader, topic, id FROM event_offsets")
	if err != nil {
		slog.Warn("metrics: event offsets", "err", err)
		return
	}
	var reader, topic, id string
	_, err = pgx.ForEachRow(rows, []any{&reader, &topic, &id}, func() error {
		behind := 0.0
		if head, ok := heads[topic]; ok && Less(id, head) {
			behind = float64(ms(head)-ms(id)) / 1000
		}
		ch <- prometheus.MustNewConstMetric(lag, prometheus.GaugeValue, behind, reader, topic)
		return nil
	})
	if err != nil {
		slog.Warn("metrics: event offsets", "err", err)
	}
}
