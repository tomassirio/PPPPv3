package ground

import (
	"context"
	"os"
	"path/filepath"
	"sync"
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

	mu      sync.Mutex
	pending map[string][]Step // new prints by map key, until the next flush

	rmu  sync.Mutex           // a stain and a replay of the same blackout meet under it
	gifs map[int64]waitingGIF // a replay that came before its stain
}

// NewMarks keeps marks in rdb and the replay GIFs in dataDir/replays, and sets itself on g. Call it
// while wiring, before g's first Move.
func NewMarks(g *Service, rdb *redis.Client, dataDir string, l Limits) (*Marks, error) {
	dir := filepath.Join(dataDir, "replays")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	m := &Marks{g: g, rdb: rdb, replays: dir, lim: l, now: time.Now,
		pending: map[string][]Step{}, gifs: map[int64]waitingGIF{}}
	g.marks = m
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
