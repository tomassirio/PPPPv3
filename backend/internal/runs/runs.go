// Package runs owns each Pib's run: the side they fight for and the cartridge they play.
package runs

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
)

type Side string

const (
	Magma Side = "magma"
	Aqua  Side = "aqua"
)

type Run struct {
	ID          int64      `json:"id"`
	PibID       int64      `json:"pibId"`
	CartridgeID int64      `json:"cartridgeId"`
	Game        carts.Game `json:"game"`
	Side        Side       `json:"side"`
	StartedAt   time.Time  `json:"startedAt"`
}

type SideState struct {
	Pibs int  `json:"pibs"`
	Open bool `json:"open"`
}

var (
	ErrNoRun       = errors.New("no run")
	ErrHasRun      = errors.New("you already have a run")
	ErrSideClosed  = errors.New("side is full for now")
	ErrNoCartridge = errors.New("no cartridge for that game yet")
	ErrBadChoice   = errors.New("pick magma or aqua, and ruby, sapphire or emerald")
)

// Closed says whether a side with mine Pibs, against theirs, takes no new ones: it leads by 2 or
// more Pibs, or by more than 15% of all of them.
func Closed(mine, theirs int) bool {
	lead := mine - theirs
	return lead >= 2 || (lead > 0 && lead*100 > 15*(mine+theirs))
}

type Service struct {
	db    *pgxpool.Pool
	carts *carts.Service
}

func New(db *pgxpool.Pool, c *carts.Service) *Service { return &Service{db: db, carts: c} }

func (s *Service) Current(ctx context.Context, pibID int64) (Run, error) {
	var r Run
	err := s.db.QueryRow(ctx, `SELECT r.id, r.pib_id, r.cartridge_id, c.game, r.side, r.started_at
		FROM runs r JOIN cartridges c ON c.id = r.cartridge_id WHERE r.pib_id = $1`, pibID).
		Scan(&r.ID, &r.PibID, &r.CartridgeID, &r.Game, &r.Side, &r.StartedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrNoRun
	}
	return r, err
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func counts(ctx context.Context, q querier) (map[Side]int, error) {
	rows, err := q.Query(ctx, "SELECT side, count(*) FROM runs GROUP BY side")
	if err != nil {
		return nil, err
	}
	n := map[Side]int{}
	var side Side
	var c int
	_, err = pgx.ForEachRow(rows, []any{&side, &c}, func() error { n[side] = c; return nil })
	return n, err
}

// Sides gives each side's Pibs and whether it takes new ones.
func (s *Service) Sides(ctx context.Context) (map[Side]SideState, error) {
	n, err := counts(ctx, s.db)
	if err != nil {
		return nil, err
	}
	return map[Side]SideState{
		Magma: {Pibs: n[Magma], Open: !Closed(n[Magma], n[Aqua])},
		Aqua:  {Pibs: n[Aqua], Open: !Closed(n[Aqua], n[Magma])},
	}, nil
}

// startLock serialises Start, so two Pibs cannot both slip onto a side that is about to close.
const startLock = 3_2026_12_08

// Start gives the Pib their one run, on the newest cartridge of game.
func (s *Service) Start(ctx context.Context, pibID int64, side Side, game carts.Game) (Run, error) {
	if (side != Magma && side != Aqua) || (game != carts.GameRuby && game != carts.GameSapphire && game != carts.GameEmerald) {
		return Run{}, ErrBadChoice
	}
	c, err := s.carts.ForGame(ctx, game)
	if errors.Is(err, carts.ErrNotFound) {
		return Run{}, ErrNoCartridge
	}
	if err != nil {
		return Run{}, err
	}
	r := Run{PibID: pibID, CartridgeID: c.ID, Game: game, Side: side}
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", startLock); err != nil {
			return err
		}
		n, err := counts(ctx, tx)
		if err != nil {
			return err
		}
		other := Aqua
		if side == Aqua {
			other = Magma
		}
		if Closed(n[side], n[other]) {
			return ErrSideClosed
		}
		return tx.QueryRow(ctx, `INSERT INTO runs (pib_id, cartridge_id, side) VALUES ($1, $2, $3)
			RETURNING id, started_at`, pibID, c.ID, side).Scan(&r.ID, &r.StartedAt)
	})
	if pgErr := (*pgconn.PgError)(nil); errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return Run{}, ErrHasRun
	}
	return r, err
}
