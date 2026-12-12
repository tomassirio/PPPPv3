package guide

import (
	"context"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// Now is the /ws/live message: the Pib's step and whether they have been on it for stuckFor.
type Now struct {
	T     string `json:"t"`
	Step  string `json:"step"`
	Text  string `json:"text"`
	Stuck bool   `json:"stuck"`
}

// track keeps per Pib, in Redis hash whatnow:pib:<pib>, the run, step, text, the play time the step
// began at (seconds) and the stuck last sent. Losing it restarts the timer, nothing more.
type track struct {
	rdb      *redis.Client
	stuckFor time.Duration
}

// New is the Guide over the embedded steps.yaml; stuckFor is PPPP_WHATNOW_STUCK.
func New(rdb *redis.Client, stuckFor time.Duration) (*Guide, error) {
	g, err := Parse(stepsYAML)
	if err != nil {
		return nil, err
	}
	g.track = track{rdb, stuckFor}
	return g, nil
}

// Played is the save's own clock: time parked or idle does not count.
func Played(s gen3.Snapshot) time.Duration {
	return time.Duration(s.PlayHours)*time.Hour + time.Duration(s.PlayMinutes)*time.Minute + time.Duration(s.PlaySeconds)*time.Second
}

func key(pib int64) string { return "whatnow:pib:" + strconv.FormatInt(pib, 10) }

// Track records the Pib's step at played and says whether the page needs it again (a new step,
// text or stuck). A new run or step restarts the timer, and so does a played below its start (an
// older save loaded).
func (g *Guide) Track(ctx context.Context, pib, run int64, id, text string, played time.Duration) (Now, bool, error) {
	h, err := g.rdb.HGetAll(ctx, key(pib)).Result()
	if err != nil {
		return Now{}, false, err
	}
	r := strconv.FormatInt(run, 10)
	since := played
	if h["run"] == r && h["step"] == id {
		if s, err := strconv.ParseInt(h["since"], 10, 64); err == nil && time.Duration(s)*time.Second <= played {
			since = time.Duration(s) * time.Second
		}
	}
	now := Now{T: "whatnow", Step: id, Text: text, Stuck: played-since >= g.stuckFor}
	changed := h["step"] != id || h["text"] != text || h["stuck"] != strconv.FormatBool(now.Stuck)
	err = g.rdb.HSet(ctx, key(pib), "run", r, "step", id, "text", text, "since", int64(since/time.Second), "stuck", strconv.FormatBool(now.Stuck)).Err()
	return now, changed, err
}

// Last is what a new tab gets: the step last tracked and the run it was for, ok false before any.
func (g *Guide) Last(ctx context.Context, pib int64) (Now, int64, bool, error) {
	h, err := g.rdb.HGetAll(ctx, key(pib)).Result()
	if err != nil || h["step"] == "" {
		return Now{}, 0, false, err
	}
	run, _ := strconv.ParseInt(h["run"], 10, 64)
	return Now{T: "whatnow", Step: h["step"], Text: h["text"], Stuck: h["stuck"] == "true"}, run, true, nil
}
