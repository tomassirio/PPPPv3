package ground

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// Limits are the chart's settings for stains and footprints (social spec, Settings).
type Limits struct {
	StainsFor     time.Duration // PPPP_STAINS_RETENTION: a stain, its reactions and its GIF
	StainsPerPib  int           // PPPP_STAINS_PER_PIB: a Pib's newest kept
	FootprintsFor time.Duration // PPPP_FOOTPRINTS_WINDOW: zones on the turf map
	StepsFor      time.Duration // PPPP_STEPS_WINDOW: prints in the game, fading over it
	StepsPerMap   int           // PPPP_FOOTPRINTS_PER_MAP: a map's newest prints kept
	DarkFor       time.Duration // PPPP_DARK_FOR
	DarkEvery     time.Duration // PPPP_DARK_EVERY
}

// Marks are what Pibs leave behind without meaning to: bloodstains with their replays and reactions
// (stains.go), prints in the game (steps.go), footprints on the turf map and going dark (foot.go).
// All in Redis, the GIFs in files.
type Marks struct {
	g       *Service
	rdb     *redis.Client
	replays string // <data dir>/replays: one GIF per stain, never in the repo
	lim     Limits
	now     func() time.Time // tests set a fixed clock

	// OnAlert, if set, alerts a Pib: kind "stain", the text, ref the stain id. app sets it to the
	// alerts module's Add (social plan 3); nil, a reaction still counts and no alert is made.
	OnAlert func(ctx context.Context, pib int64, kind, text, ref string)
	// Record, if set, keeps what a Pib did to a stain (ev:social, no reader: stains are Redis's):
	// kind reacted, unreacted or stain_removed, d with the stain and the Pibs it is about.
	Record func(kind string, pib int64, d map[string]any)

	mu      sync.Mutex
	pending map[string][]Step // new prints by map key, until the next flush
	lastAt  atomic.Int64      // newest print or stain ms: a sorted set tie would order by member, not by time

	rmu  sync.Mutex           // a stain and a replay of the same blackout meet under it
	gifs map[int64]waitingGIF // a replay that came before its stain
}

// NewMarks keeps marks in rdb and the replay GIFs in dataDir/replays, and sets itself on g: g's Move
// queues the prints of each step, and a Pib shown a map gets its prints and stains (OnEnter). Call
// it while wiring, before g's first Move.
func NewMarks(g *Service, rdb *redis.Client, dataDir string, l Limits) (*Marks, error) {
	dir := filepath.Join(dataDir, "replays")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	m := &Marks{g: g, rdb: rdb, replays: dir, lim: l, now: time.Now,
		pending: map[string][]Step{}, gifs: map[int64]waitingGIF{}}
	g.marks = m
	g.OnEnter(m.Enter)
	return m, nil
}

// Step is a print in the game: a Pib of side passed tile (x, y) going dir, by gait, at (unix ms).
type Step struct {
	X    int16     `json:"x"`
	Y    int16     `json:"y"`
	Side string    `json:"side"`
	Dir  string    `json:"dir"` // up, down, left, right
	Gait gen3.Gait `json:"gait"`
	Pib  int64     `json:"pib"`
	At   int64     `json:"at"`
}

// StepsHere is the prints' part of the live "ground" message: every print on the map in the window
// but your own, on entering it and each second it gets new ones.
type StepsHere struct {
	T     string `json:"t"`
	Map   string `json:"map"`
	Steps []Step `json:"steps"`
}

// waitingGIF is a replay that came before its stain (Replay, Stain).
type waitingGIF struct {
	gif []byte
	at  time.Time
}

const (
	flushEvery    = time.Second // new prints are written and pushed this often
	gifSweepEvery = time.Hour   // replay GIFs older than the stain retention are deleted this often
)

// Loop writes and pushes new prints every second and deletes old replay GIFs every hour, until ctx
// ends.
func (s *Marks) Loop(ctx context.Context) {
	flush := time.NewTicker(flushEvery)
	defer flush.Stop()
	sweep := time.NewTicker(gifSweepEvery)
	defer sweep.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-flush.C:
			s.flushSteps(ctx)
		case <-sweep.C:
			s.sweepGIFs()
		}
	}
}

// Enter sends pib the prints and stains on key (ground's OnEnter hook).
func (s *Marks) Enter(pib int64, key string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	steps, err := s.Steps(ctx, key, pib)
	if err != nil {
		slog.Warn("prints not sent", "map", key, "err", err)
	} else {
		s.g.send(pib, StepsHere{T: "ground", Map: key, Steps: steps})
	}
	stains, err := s.stainsOn(ctx, key)
	if err != nil {
		slog.Warn("stains not sent", "map", key, "err", err)
		return
	}
	s.g.send(pib, stains.msg(key, pib))
}

// tick is now in ms, but past every earlier print and stain: Redis orders equal scores by member, which
// would shuffle prints and stains made in one millisecond.
//
// ponytail: prints and stains share one clock, and a burst runs it ahead of the wall by one ms each.
func (s *Marks) tick() int64 {
	for {
		old := s.lastAt.Load()
		if n := max(s.now().UnixMilli(), old+1); s.lastAt.CompareAndSwap(old, n) {
			return n
		}
	}
}
