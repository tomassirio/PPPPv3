package ground

import (
	"fmt"
	"net/http"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// Dev ghosts (PPPP_DEV_TOOLS=true only; app/routes.go leaves the routes out otherwise): fake Pibs
// with negative ids, standing or walking a 2x2 square, so every game, gender, side and gait can be
// seen on /play without a second console.

// Bot is one dev ghost: POST /api/v1/dev/ghosts.
type Bot struct {
	Game   gen3.Game `json:"game"`
	Gender string    `json:"gender"` // "brendan" or "may"
	Side   string    `json:"side"`
	Group  int8      `json:"group"`
	Num    int8      `json:"num"`
	X      int16     `json:"x"`
	Y      int16     `json:"y"`
	Gait   gen3.Gait `json:"gait"`  // walk (the default), run, bike, mach, jump, surf, dive
	Buddy  uint16    `json:"buddy"` // the Pokémon behind it, by National Dex number
	Walk   bool      `json:"walk"`  // around the square right, down, left, up from x, y
}

var square = [4][2]int16{{0, 0}, {1, 0}, {1, 1}, {0, 1}}

// AddBot puts b on the map until ClearBots, reporting like a watched console; its id is negative.
func (s *Service) AddBot(b Bot) (int64, error) {
	switch {
	case b.Game != gen3.Ruby && b.Game != gen3.Sapphire && b.Game != gen3.Emerald:
		return 0, fmt.Errorf("game %q", b.Game)
	case b.Gender != "brendan" && b.Gender != "may":
		return 0, fmt.Errorf("gender %q", b.Gender)
	case b.Side != "magma" && b.Side != "aqua":
		return 0, fmt.Errorf("side %q", b.Side)
	}
	if b.Gait == "" {
		b.Gait = gen3.GaitWalk
	}
	switch b.Gait {
	case gen3.GaitWalk, gen3.GaitRun, gen3.GaitBike, gen3.GaitMach, gen3.GaitJump, gen3.GaitSurf, gen3.GaitDive:
	default:
		return 0, fmt.Errorf("gait %q", b.Gait)
	}
	every := 250 * time.Millisecond // one tile per read: a run or a bike
	if b.Gait == gen3.GaitWalk {
		every = 500 * time.Millisecond
	}
	s.mu.Lock()
	s.bots++
	id := -s.bots
	if s.stopBots == nil {
		s.stopBots = make(chan struct{})
	}
	stop := s.stopBots
	s.who[id] = Who{Handle: fmt.Sprintf("%s %s", b.Game, b.Gait), Side: b.Side, Game: b.Game}
	s.mu.Unlock()

	w := gen3.Where{Group: b.Group, Num: b.Num, X: b.X, Y: b.Y, OW: true, Free: true, Gait: b.Gait, Buddy: b.Buddy}
	if b.Gender == "may" {
		w.Gender = 1
	}
	s.Move(id, w)
	go func() {
		t := time.NewTicker(every)
		defer t.Stop()
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			case <-t.C:
			}
			if b.Walk {
				d := square[(i+1)%len(square)]
				w.X, w.Y = b.X+d[0], b.Y+d[1]
			}
			s.Move(id, w) // standing still: the heartbeat keeps it from going stale
		}
	}()
	return id, nil
}

// ClearBots takes every dev ghost off the map.
func (s *Service) ClearBots() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopBots != nil {
		close(s.stopBots)
		s.stopBots = nil
	}
	keys := map[string]bool{}
	for pib, sp := range s.at {
		if pib < 0 {
			keys[sp.key] = true
			delete(s.at, pib)
		}
	}
	for pib := range s.who {
		if pib < 0 {
			delete(s.who, pib)
		}
	}
	for key := range keys {
		s.push(key)
	}
}

// AddBot: POST {game, gender, side, group, num, x, y, gait, walk} → {"pib": -1}.
func (h Handlers) AddBot(w http.ResponseWriter, r *http.Request) {
	var b Bot
	if err := web.Decode(r, &b); err != nil {
		web.Error(w, http.StatusBadRequest, "bad body")
		return
	}
	id, err := h.S.AddBot(b)
	if err != nil {
		web.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	web.JSON(w, http.StatusOK, map[string]int64{"pib": id})
}

// ClearBots: DELETE, every dev ghost goes.
func (h Handlers) ClearBots(w http.ResponseWriter, r *http.Request) {
	h.S.ClearBots()
	w.WriteHeader(http.StatusNoContent)
}
