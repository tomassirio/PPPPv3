// Package chat is the four channels (team, all, dm, say): sending lines, who reads them, mentions,
// deleting, history and its retention. Lines go out on the live socket; app wires where.
package chat

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

type Channel string

const (
	Team Channel = "team" // the sender's side
	All  Channel = "all"  // everyone
	DM   Channel = "dm"   // two Pibs
	Say  Channel = "say"  // everyone on the sender's map at that moment; never read back
)

// Limits are the chart's settings (platform/config).
type Limits struct {
	MaxLen    int           // runes in a line
	Every     time.Duration // one line per Pib this often
	MassEvery time.Duration // one @team or @all per Pib this often
	Retention time.Duration // lines older than this are deleted; 0 keeps them
}

// From is who sent a line.
type From struct {
	Pib    int64     `json:"pib"`
	Handle string    `json:"handle"`
	Side   runs.Side `json:"side,omitempty"` // when sent; "" without a run
}

// To is a DM's receiver.
type To struct {
	Pib    int64  `json:"pib"`
	Handle string `json:"handle"`
}

// Line is one chat line, as the live socket's "line" and as history.
type Line struct {
	T        string    `json:"t"` // "line"
	ID       int64     `json:"id"`
	Ch       Channel   `json:"ch"`
	From     From      `json:"from"`
	To       *To       `json:"to"`
	Text     string    `json:"text"`
	Mentions []int64   `json:"mentions"` // the Pibs this line pinged (live only; history has none)
	At       time.Time `json:"at"`
	System   bool      `json:"system,omitempty"` // the server posted it (Announce): From is who it is about
}

// Del is the live socket's "del": a line was deleted.
type Del struct {
	T  string `json:"t"` // "del"
	ID int64  `json:"id"`
}

// Person is a Pib as chat shows them (the @ list, DMs).
type Person struct {
	Pib    int64     `json:"pib"`
	Handle string    `json:"handle"`
	Name   string    `json:"name"`
	Side   runs.Side `json:"side,omitempty"`
	Online bool      `json:"online"`
	// MutedUntil is set while an admin's mute runs (the admin page shows it).
	MutedUntil *time.Time `json:"mutedUntil,omitempty"`
}

var (
	ErrBadText  = errors.New("say something")
	ErrBadChan  = errors.New("no such channel")
	ErrNoTarget = errors.New("no Pib with that handle")
	ErrNoSide   = errors.New("pick a side first")
	ErrNowhere  = errors.New("stand somewhere first")
	ErrNotFound = errors.New("no such line")
	ErrNotYours = errors.New("that line is not yours")
	ErrTooLong  = errors.New("too long")
)

// WaitError is a refusal with an end: muted until, or too fast until.
type WaitError struct {
	Muted bool
	Until time.Time
}

func (e WaitError) Error() string {
	if e.Muted {
		return "muted until " + e.Until.UTC().Format(time.RFC3339)
	}
	return "slow down"
}

type Service struct {
	db   *pgxpool.Pool
	rdb  *redis.Client
	pibs *pibs.Service
	runs *runs.Service
	lim  Limits

	// Send pushes a live message to a Pib (live.Hub.Send); it must not block.
	Send func(pib int64, v any)
	// Online says whether a Pib has the site open (live.Hub.Online).
	Online func(pib int64) bool
	// Near is pib's map key and every Pib on it, pib included (ground.Service.Near); "" for nowhere.
	Near func(pib int64) (key string, pibs []int64)
	// OnPing, if set, is told each Pib a line pings: kind "dm" for a DM's receiver, "mention" for a
	// mentioned Pib who receives the line. Called after the line is stored and sent; one call per Pib
	// and line (a DM's receiver mentioned in it gets only "dm"); never for the sender. Social plan 3
	// (alerts) consumes it.
	OnPing func(ctx context.Context, pib int64, kind string, l Line)
}

func New(db *pgxpool.Pool, rdb *redis.Client, p *pibs.Service, r *runs.Service, lim Limits) *Service {
	return &Service{db: db, rdb: rdb, pibs: p, runs: r, lim: lim}
}

// Clean strips control characters and spaces at the ends, and makes the text valid UTF-8.
func Clean(text string) string {
	text = strings.ToValidUTF8(text, "")
	text = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, text)
	return strings.TrimSpace(text)
}

// Mentions gives the handles a text mentions, lowercased, once each, in order: every word that is
// "@" and 2 to 16 letters, digits or _ ("team" and "all" included). A word is what lies between
// characters other than letters, digits, _ and @.
func Mentions(text string) []string {
	var out []string
	words := strings.FieldsFunc(text, func(r rune) bool {
		return !(r == '@' || r == '_' || r < utf8.RuneSelf && (unicode.IsLetter(r) || unicode.IsDigit(r)))
	})
	for _, w := range words {
		h, ok := strings.CutPrefix(w, "@")
		if !ok || !handleLike(h) {
			continue
		}
		h = strings.ToLower(h)
		if !slices.Contains(out, h) {
			out = append(out, h)
		}
	}
	return out
}

func handleLike(h string) bool {
	if len(h) < 2 || len(h) > 16 {
		return false
	}
	for _, r := range h {
		if !(r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

// people is every Pib with their active side, by id.
//
// ponytail: two queries per line sent or read; cache for a few seconds if chat gets busy.
func (s *Service) people(ctx context.Context) (map[int64]Person, error) {
	all, err := s.pibs.All(ctx)
	if err != nil {
		return nil, fmt.Errorf("people: %w", err)
	}
	sides, err := s.runs.ActiveSides(ctx)
	if err != nil {
		return nil, fmt.Errorf("people: %w", err)
	}
	out := make(map[int64]Person, len(all))
	now := time.Now()
	for _, p := range all {
		person := Person{Pib: p.ID, Handle: p.Handle, Name: p.Name, Side: sides[p.ID]}
		if p.Muted(now) {
			person.MutedUntil = p.MutedUntil
		}
		out[p.ID] = person
	}
	return out, nil
}

// Post sends a line from a Pib: checks it, stores it, pushes it to everyone it reaches and pings
// the DM's receiver and the mentioned. to is a DM's receiver by handle; ignored on other channels.
func (s *Service) Post(ctx context.Context, from pibs.Pib, ch Channel, to, text string) (Line, error) {
	now := time.Now()
	if from.Muted(now) {
		return Line{}, WaitError{Muted: true, Until: *from.MutedUntil}
	}
	text = Clean(text)
	if text == "" {
		return Line{}, ErrBadText
	}
	if utf8.RuneCountInString(text) > s.lim.MaxLen {
		return Line{}, fmt.Errorf("%w: %d characters at most", ErrTooLong, s.lim.MaxLen)
	}
	if ch != Team && ch != All && ch != DM && ch != Say {
		return Line{}, ErrBadChan
	}
	people, err := s.people(ctx)
	if err != nil {
		return Line{}, err
	}
	me := people[from.ID]
	line := Line{T: "line", Ch: ch, From: From{from.ID, me.Handle, me.Side}, Text: text, Mentions: []int64{}}
	var reach []int64 // everyone who receives the line, the sender included
	var side, place *string
	var toPib *int64
	switch ch {
	case Team:
		if me.Side == "" {
			return Line{}, ErrNoSide
		}
		for id, p := range people {
			if p.Side == me.Side {
				reach = append(reach, id)
			}
		}
	case All:
		for id := range people {
			reach = append(reach, id)
		}
	case DM:
		other, ok := byHandle(people, strings.TrimPrefix(to, "@"))
		if !ok || other.Pib == from.ID {
			return Line{}, ErrNoTarget
		}
		line.To = &To{other.Pib, other.Handle}
		toPib = &other.Pib
		reach = []int64{from.ID, other.Pib}
	case Say:
		key, on := s.Near(from.ID)
		if key == "" {
			return Line{}, ErrNowhere
		}
		place, reach = &key, on
	}
	if me.Side != "" {
		v := string(me.Side)
		side = &v
	}
	if until, ok, err := s.slot(ctx, "rl:chat:", from.ID, s.lim.Every); err != nil {
		return Line{}, err
	} else if !ok {
		return Line{}, WaitError{Until: until}
	}
	if err := s.db.QueryRow(ctx, `INSERT INTO messages (pib_id, ch, side, to_pib, map, text)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, at`, from.ID, ch, side, toPib, place, text).Scan(&line.ID, &line.At); err != nil {
		return Line{}, fmt.Errorf("post: %w", err)
	}
	pinged, err := s.mentioned(ctx, from.ID, me.Side, text, reach, people)
	if err != nil {
		slog.Warn("chat: mentions dropped", "line", line.ID, "err", err)
	}
	line.Mentions = pinged
	for _, pib := range reach {
		s.Send(pib, line)
	}
	if s.OnPing != nil {
		if toPib != nil {
			s.OnPing(ctx, *toPib, "dm", line)
		}
		for _, pib := range pinged {
			if toPib == nil || pib != *toPib {
				s.OnPing(ctx, pib, "mention", line)
			}
		}
	}
	return line, nil
}

// Announce posts a system line on Everyone about pib ("TOMAS unlocked Champion!"): no limits, no
// mentions.
func (s *Service) Announce(ctx context.Context, pib int64, text string) error {
	people, err := s.people(ctx)
	if err != nil {
		return err
	}
	me := people[pib]
	line := Line{T: "line", Ch: All, From: From{pib, me.Handle, me.Side}, Text: text, Mentions: []int64{}, System: true}
	if err := s.db.QueryRow(ctx, `INSERT INTO messages (pib_id, ch, text, system) VALUES ($1, 'all', $2, true) RETURNING id, at`,
		pib, text).Scan(&line.ID, &line.At); err != nil {
		return fmt.Errorf("announce: %w", err)
	}
	for id := range people {
		s.Send(id, line)
	}
	return nil
}

// AnnounceTeam posts a system line on side's team channel about pib (the daily spy: "Today's spy
// target: JO (Aqua)"): only side reads it, live and in its history; no limits, no mentions.
func (s *Service) AnnounceTeam(ctx context.Context, side runs.Side, pib int64, text string) error {
	people, err := s.people(ctx)
	if err != nil {
		return err
	}
	line := Line{T: "line", Ch: Team, From: From{pib, people[pib].Handle, side}, Text: text, Mentions: []int64{}, System: true}
	if err := s.db.QueryRow(ctx, `INSERT INTO messages (pib_id, ch, side, text, system) VALUES ($1, 'team', $2, $3, true) RETURNING id, at`,
		pib, side, text).Scan(&line.ID, &line.At); err != nil {
		return fmt.Errorf("announce to %s: %w", side, err)
	}
	for id, p := range people {
		if p.Side == side {
			s.Send(id, line)
		}
	}
	return nil
}

func byHandle(people map[int64]Person, h string) (Person, bool) {
	for _, p := range people {
		if strings.EqualFold(p.Handle, h) {
			return p, true
		}
	}
	return Person{}, false
}

// mentioned is who a line's mentions ping: only Pibs in reach, never the sender. @all pings all of
// reach, @team the sender's side in reach; both at most once per MassEvery per sender, past which
// the line goes without them.
func (s *Service) mentioned(ctx context.Context, sender int64, side runs.Side, text string, reach []int64, people map[int64]Person) ([]int64, error) {
	out := []int64{}
	add := func(pib int64) {
		if pib != sender && !slices.Contains(out, pib) {
			out = append(out, pib)
		}
	}
	hs := Mentions(text)
	mass := slices.Contains(hs, "all") || slices.Contains(hs, "team")
	var err error
	if mass {
		var ok bool
		_, ok, err = s.slot(ctx, "rl:mass:", sender, s.lim.MassEvery)
		mass = ok && err == nil
	}
	for _, pib := range reach {
		p, ok := people[pib]
		if !ok { // the dev tools' ghosts are on the map but are nobody
			continue
		}
		switch {
		case mass && slices.Contains(hs, "all"):
			add(pib)
		case mass && slices.Contains(hs, "team") && side != "" && p.Side == side:
			add(pib)
		case slices.Contains(hs, strings.ToLower(p.Handle)):
			add(pib)
		}
	}
	return out, err
}

// slot takes a once-per-every slot for pib under prefix (Redis SET NX PX): ok, or when it frees.
func (s *Service) slot(ctx context.Context, prefix string, pib int64, every time.Duration) (time.Time, bool, error) {
	if every <= 0 {
		return time.Time{}, true, nil
	}
	key := prefix + strconv.FormatInt(pib, 10)
	ok, err := s.rdb.SetNX(ctx, key, 1, every).Result()
	if err != nil || ok {
		return time.Time{}, ok, err
	}
	left, err := s.rdb.PTTL(ctx, key).Result()
	return time.Now().Add(max(left, 0)), false, err
}

// Delete soft-deletes a line: its sender's own (a system line is nobody's), or any by an admin. Everyone with the site open is
// told (the id means nothing to those who never got the line).
func (s *Service) Delete(ctx context.Context, by pibs.Pib, id int64) error {
	var owner int64
	var system bool // a server line is about its pib_id, not theirs: only an admin deletes it
	err := s.db.QueryRow(ctx, "SELECT pib_id, system FROM messages WHERE id = $1 AND deleted_at IS NULL", id).Scan(&owner, &system)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("delete: %w", err)
	}
	if (owner != by.ID || system) && by.Role != pibs.RoleAdmin {
		return ErrNotYours
	}
	if _, err := s.db.Exec(ctx, "UPDATE messages SET deleted_at = now(), deleted_by = $2 WHERE id = $1", id, by.ID); err != nil {
		return fmt.Errorf("delete: %w", err)
	}
	people, err := s.people(ctx)
	if err != nil {
		return err
	}
	for pib := range people {
		s.Send(pib, Del{T: "del", ID: id})
	}
	return nil
}

// Prune hard-deletes lines older than the retention (none with retention 0).
func (s *Service) Prune(ctx context.Context, now time.Time) (int64, error) {
	if s.lim.Retention <= 0 {
		return 0, nil
	}
	tag, err := s.db.Exec(ctx, "DELETE FROM messages WHERE at < $1", now.Add(-s.lim.Retention))
	return tag.RowsAffected(), err
}

// Loop prunes every hour until ctx ends.
func (s *Service) Loop(ctx context.Context) {
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			if n, err := s.Prune(ctx, now); err != nil {
				slog.Error("chat retention", "err", err)
			} else if n > 0 {
				slog.Info("chat retention", "deleted", n)
			}
		}
	}
}
