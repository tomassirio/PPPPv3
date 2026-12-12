// Package help is Help me (spec 2026-12-12-help-me): a stuck Rookie asks their side for help, their
// teammates get an alert, and while the request is open any of them watching may tap or draw on the
// Rookie's screen. Marks are pictures only, never game input. Requests, cooldowns and rate limits
// live in Redis: losing them only closes a request early.
package help

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

const (
	OpenFor   = 15 * time.Minute // a request stays open this long, or until Done
	CoolFor   = 5 * time.Minute  // one request at most this often
	markEvery = 10 * time.Second // the rate limit's window
	marksPer  = 30               // marks per helper per window
	maxPoints = 64               // points in a line (the page simplifies longer strokes)
)

var (
	ErrNotRookie = errors.New("only Rookies can ask for help")
	ErrNoRun     = errors.New("start a run before asking for help")
	ErrCooldown  = errors.New("you asked a moment ago: one request every 5 minutes")
	ErrNotOpen   = errors.New("they are not asking for help")
	ErrNotMate   = errors.New("you can draw only on a teammate's screen who asked for help")
	ErrTooMany   = errors.New("too many marks: wait a few seconds")
	ErrBadMark   = errors.New("a mark is a tap (one point) or a line (2 to 64 points), each 0 to 1")
)

// Request is a Rookie's open call for help.
type Request struct {
	Pib    int64     `json:"pib"`
	Handle string    `json:"handle"`
	Side   runs.Side `json:"side"`
	Zone   string    `json:"zone"` // the zone's name; "" off the map or before a report
	Until  time.Time `json:"until"`
}

// Mark is a helper's tap or line on the Rookie's screen, points normalised to it (0–1 both axes).
type Mark struct {
	Kind   string       `json:"kind"` // "tap" or "line"
	Points [][2]float64 `json:"points"`
}

func (m Mark) valid() bool {
	n := len(m.Points)
	if (m.Kind != "tap" || n != 1) && (m.Kind != "line" || n < 2 || n > maxPoints) {
		return false
	}
	for _, p := range m.Points {
		if p[0] < 0 || p[0] > 1 || p[1] < 0 || p[1] > 1 {
			return false
		}
	}
	return true
}

// From is who made a mark.
type From struct {
	Pib    int64     `json:"pib"`
	Handle string    `json:"handle"`
	Side   runs.Side `json:"side"`
}

type Service struct {
	rdb  *redis.Client
	runs *runs.Service
	pibs *pibs.Service

	Zone  func(ctx context.Context, r runs.Run) string                 // the zone name the run's last report stands in; "" none
	Alert func(ctx context.Context, pib int64, text, ref string) error // a help alert on pib's bell
	Send  func(pib int64, v any)                                       // a live message to pib's tabs
	// Mentors is the Rookie's mentors (mentor.MentorIDs): their alert says "Your pupil". Nil: none.
	Mentors func(ctx context.Context, pupil int64) []int64
}

func New(rdb *redis.Client, r *runs.Service, p *pibs.Service) *Service {
	return &Service{rdb: rdb, runs: r, pibs: p}
}

func key(pib int64) string  { return "help:pib:" + strconv.FormatInt(pib, 10) }
func cool(pib int64) string { return "help:cool:" + strconv.FormatInt(pib, 10) }
func rate(pib int64) string { return "help:rate:" + strconv.FormatInt(pib, 10) }

// Ask opens pib's request for OpenFor: each teammate (pib left out) gets an alert, and every tab of
// the side a {"t": "help", open: true} message. A Rookie with an active run only, once per CoolFor
// (ErrCooldown carries when it ends through Cooldown).
func (s *Service) Ask(ctx context.Context, pib int64) (Request, error) {
	p, err := s.pibs.ByID(ctx, pib)
	if err != nil {
		return Request{}, fmt.Errorf("ask: %w", err)
	}
	if p.Mode != "rookie" {
		return Request{}, ErrNotRookie
	}
	r, err := s.runs.Current(ctx, pib)
	if errors.Is(err, runs.ErrNoRun) {
		return Request{}, ErrNoRun
	}
	if err != nil {
		return Request{}, fmt.Errorf("ask: %w", err)
	}
	if req, ok, err := s.Open(ctx, pib); err != nil || ok { // already asking: the same request, nobody told again
		return req, err
	}
	ok, err := s.rdb.SetNX(ctx, cool(pib), 1, CoolFor).Result()
	if err != nil {
		return Request{}, fmt.Errorf("ask: %w", err)
	}
	if !ok {
		return Request{}, ErrCooldown
	}
	req := Request{Pib: pib, Handle: p.Handle, Side: r.Side, Zone: s.Zone(ctx, r), Until: time.Now().Add(OpenFor).Truncate(time.Millisecond)}
	b, _ := json.Marshal(req)
	if err := s.rdb.Set(ctx, key(pib), b, OpenFor).Err(); err != nil {
		s.rdb.Del(ctx, cool(pib)) // nothing opened: no cooldown
		return Request{}, fmt.Errorf("ask: %w", err)
	}
	// From here the request is open: a failed alert or lookup is logged, never an error for the Rookie.
	mates, err := s.runs.OnSide(ctx, r.Side)
	if err != nil {
		slog.Error("help: side lookup", "pib", pib, "err", err)
		return req, nil
	}
	text := req.Handle + " needs help"
	if req.Zone != "" {
		text += " in " + req.Zone
	}
	var mentors []int64
	if s.Mentors != nil {
		mentors = s.Mentors(ctx, pib)
	}
	msg := map[string]any{"t": "help", "pib": pib, "handle": req.Handle, "open": true, "until": req.Until}
	for _, m := range mates {
		if m != pib {
			text := text
			if slices.Contains(mentors, m) {
				text = "Your pupil " + text
			}
			if err := s.Alert(ctx, m, text, strconv.FormatInt(pib, 10)); err != nil {
				slog.Error("help: alert", "pib", m, "err", err)
			}
		}
		s.Send(m, msg)
	}
	return req, nil
}

// Cooldown is when pib may ask again; zero: now.
func (s *Service) Cooldown(ctx context.Context, pib int64) time.Time {
	d, err := s.rdb.PTTL(ctx, cool(pib)).Result()
	if err != nil || d <= 0 {
		return time.Time{}
	}
	return time.Now().Add(d)
}

// Done closes pib's request, if open, and tells the side it was opened for. Once the key is gone
// nothing fails: a side that cannot be found is logged.
func (s *Service) Done(ctx context.Context, pib int64) error {
	b, err := s.rdb.GetDel(ctx, key(pib)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("done: %w", err)
	}
	var req Request
	if err := json.Unmarshal(b, &req); err != nil {
		slog.Error("help: done", "pib", pib, "err", err)
		return nil
	}
	mates, err := s.runs.OnSide(ctx, req.Side)
	if err != nil {
		slog.Error("help: side lookup", "pib", pib, "err", err)
		return nil
	}
	for _, m := range mates {
		s.Send(m, map[string]any{"t": "help", "pib": pib, "open": false})
	}
	return nil
}

// Open is pib's open request; ok false: none (never asked, Done or expired).
func (s *Service) Open(ctx context.Context, pib int64) (Request, bool, error) {
	b, err := s.rdb.Get(ctx, key(pib)).Bytes()
	if errors.Is(err, redis.Nil) {
		return Request{}, false, nil
	}
	if err != nil {
		return Request{}, false, fmt.Errorf("open: %w", err)
	}
	var req Request
	if err := json.Unmarshal(b, &req); err != nil {
		return Request{}, false, fmt.Errorf("open: %w", err)
	}
	return req, true, nil
}

// OpenMany is when each of pibs' open requests ends; pibs without one are left out.
func (s *Service) OpenMany(ctx context.Context, pibs []int64) (map[int64]time.Time, error) {
	out := map[int64]time.Time{}
	if len(pibs) == 0 {
		return out, nil
	}
	keys := make([]string, len(pibs))
	for i, p := range pibs {
		keys[i] = key(p)
	}
	vs, err := s.rdb.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, fmt.Errorf("open: %w", err)
	}
	for i, v := range vs {
		var req Request
		if str, ok := v.(string); ok && json.Unmarshal([]byte(str), &req) == nil {
			out[pibs[i]] = req.Until
		}
	}
	return out, nil
}

// Mark sends m from a helper to the Rookie to's tabs only: to has an open request, from is on its
// side and not to, at most 30 marks per helper per 10 s.
func (s *Service) Mark(ctx context.Context, from, to int64, m Mark) error {
	if !m.valid() {
		return ErrBadMark
	}
	if from == to {
		return ErrNotMate
	}
	// Side first, so the other side learns nothing about who is asking.
	theirs, err := s.runs.Current(ctx, to)
	if errors.Is(err, runs.ErrNoRun) {
		return ErrNotMate
	}
	if err != nil {
		return fmt.Errorf("mark: %w", err)
	}
	r, err := s.runs.Current(ctx, from)
	if errors.Is(err, runs.ErrNoRun) || (err == nil && r.Side != theirs.Side) {
		return ErrNotMate
	}
	if err != nil {
		return fmt.Errorf("mark: %w", err)
	}
	if _, ok, err := s.Open(ctx, to); err != nil {
		return err
	} else if !ok {
		return ErrNotOpen
	}
	// ponytail: a fixed 10 s window, so a burst at its edge may reach 60; a sliding window if that matters.
	var n *redis.IntCmd
	if _, err := s.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		n = p.Incr(ctx, rate(from))
		p.ExpireNX(ctx, rate(from), markEvery)
		return nil
	}); err != nil {
		return fmt.Errorf("mark: %w", err)
	}
	if n.Val() > marksPer {
		return ErrTooMany
	}
	p, err := s.pibs.ByID(ctx, from)
	if err != nil {
		return fmt.Errorf("mark: %w", err)
	}
	s.Send(to, map[string]any{"t": "mark", "from": From{from, p.Handle, r.Side}, "kind": m.Kind, "points": m.Points})
	return nil
}
