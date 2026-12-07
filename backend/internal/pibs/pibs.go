// Package pibs owns the Pibs (players) and the access requests of people not yet let in.
package pibs

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Role string

const (
	RolePib   Role = "pib"
	RoleAdmin Role = "admin"
)

type Pib struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  Role   `json:"role"`
}

type AccessRequest struct {
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

var ErrNotFound = errors.New("pib not found")

type Service struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Service { return &Service{db: db} }

func norm(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

const cols = "id, email, name, role"

func scan(row pgx.Row) (Pib, error) {
	var p Pib
	err := row.Scan(&p.ID, &p.Email, &p.Name, &p.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}

func (s *Service) ByID(ctx context.Context, id int64) (Pib, error) {
	return scan(s.db.QueryRow(ctx, "SELECT "+cols+" FROM pibs WHERE id = $1", id))
}

func (s *Service) ByEmail(ctx context.Context, email string) (Pib, error) {
	return scan(s.db.QueryRow(ctx, "SELECT "+cols+" FROM pibs WHERE email = $1", norm(email)))
}

// insertPib creates a Pib or returns the existing one with that email (the no-op update makes
// RETURNING give the row either way).
const insertPib = `INSERT INTO pibs (email, name) VALUES ($1, $2)
	ON CONFLICT (email) DO UPDATE SET email = EXCLUDED.email RETURNING ` + cols

// Ensure returns the Pib with this email, creating it if missing. Only the dev login uses it.
func (s *Service) Ensure(ctx context.Context, email, name string) (Pib, error) {
	return scan(s.db.QueryRow(ctx, insertPib, norm(email), name))
}

// SeedAdmins makes each email an admin, creating the Pib (named after the email's local part) if needed.
func (s *Service) SeedAdmins(ctx context.Context, emails []string) error {
	for _, e := range emails {
		if e = norm(e); e == "" {
			continue
		}
		name, _, _ := strings.Cut(e, "@")
		if _, err := s.db.Exec(ctx, `INSERT INTO pibs (email, name, role) VALUES ($1, $2, 'admin')
			ON CONFLICT (email) DO UPDATE SET role = 'admin'`, e, name); err != nil {
			return err
		}
	}
	return nil
}

// RequestAccess records a request; asking again changes nothing (a denied one stays denied).
func (s *Service) RequestAccess(ctx context.Context, email, name string) error {
	_, err := s.db.Exec(ctx, `INSERT INTO access_requests (email, name) VALUES ($1, $2)
		ON CONFLICT (email) DO NOTHING`, norm(email), name)
	return err
}

func (s *Service) PendingRequests(ctx context.Context) ([]AccessRequest, error) {
	rows, err := s.db.Query(ctx, `SELECT email, name, status, created_at FROM access_requests
		WHERE status = 'pending' ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[AccessRequest])
}

// Approve lets the requester in: the request is marked approved and the Pib created, together.
func (s *Service) Approve(ctx context.Context, email string) (Pib, error) {
	var p Pib
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var name string
		err := tx.QueryRow(ctx, `UPDATE access_requests SET status = 'approved' WHERE email = $1
			RETURNING name`, norm(email)).Scan(&name)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		p, err = scan(tx.QueryRow(ctx, insertPib, norm(email), name))
		return err
	})
	return p, err
}

func (s *Service) Deny(ctx context.Context, email string) error {
	tag, err := s.db.Exec(ctx, "UPDATE access_requests SET status = 'denied' WHERE email = $1", norm(email))
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (s *Service) Seen(ctx context.Context, id int64) error {
	_, err := s.db.Exec(ctx, "UPDATE pibs SET last_seen_at = now() WHERE id = $1", id)
	return err
}
