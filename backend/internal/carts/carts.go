// Package carts owns the cartridges: the ROM files admins upload, which revisions are supported,
// and the patches applied when a console loads one.
package carts

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/gen4"
)

type Game string

const (
	GameRuby     Game = "ruby"
	GameSapphire Game = "sapphire"
	GameEmerald  Game = "emerald"
)

type Revision struct {
	Game Game
	Name string
}

// Known holds the supported dumps by sha1: the US English revisions, as the pret projects list them.
var Known = map[string]Revision{
	"f28b6ffc97847e94a6c21a63cacf633ee5c8df1e": {GameRuby, "1.0"},
	"610b96a9c9a7d03d2bafb655e7560ccff1a6d894": {GameRuby, "1.1"},
	"5b64eacf892920518db4ec664e62a086dd5f5bc8": {GameRuby, "1.2"},
	"3ccbbd45f8553c36463f13b938e833f652b793e4": {GameSapphire, "1.0"},
	"4722efb8cd45772ca32555b98fd3b9719f8e60a9": {GameSapphire, "1.1"},
	"89b45fb172e6b55d51fc0e61989775187f6fe63c": {GameSapphire, "1.2"},
	"f3ae088181bf583e55daf962a92bb46f4f1d07b7": {GameEmerald, "1.0"},
}

type Cartridge struct {
	ID         int64     `json:"id"`
	Game       Game      `json:"game"`
	Revision   string    `json:"revision"`
	SHA1       string    `json:"sha1"`
	UploadedAt time.Time `json:"uploadedAt"`
}

var (
	ErrUnsupported = errors.New("unsupported ROM")
	ErrNotFound    = errors.New("cartridge not found")
)

type Service struct {
	db   *pgxpool.Pool
	roms string

	fmu       sync.Mutex
	followers []byte // Followers: read once
}

// New keeps ROMs in <dataDir>/roms and refuses to start if it cannot write there.
func New(db *pgxpool.Pool, dataDir string) (*Service, error) {
	roms := filepath.Join(dataDir, "roms")
	f, err := func() (*os.File, error) {
		if err := os.MkdirAll(roms, 0o755); err != nil {
			return nil, err
		}
		return os.CreateTemp(roms, ".probe-*")
	}()
	if err != nil {
		return nil, fmt.Errorf("data dir %s is not writable: %w", dataDir, err)
	}
	f.Close()
	os.Remove(f.Name())
	return &Service{db: db, roms: roms}, nil
}

// GameHeartGold is no game to play: the walking Pokémon cut from it (gen4), one file next to the ROMs.
const GameHeartGold Game = "heartgold"

func (s *Service) followersPath() string { return filepath.Join(s.roms, "followers.narc") }

// Followers is the sprite archive gen4.Follower reads; ok is false until an admin adds it.
func (s *Service) Followers() (narc []byte, ok bool) {
	s.fmu.Lock()
	defer s.fmu.Unlock()
	if s.followers == nil {
		b, err := os.ReadFile(s.followersPath())
		if err != nil || sum(b) != gen4.FollowersSHA1 {
			return nil, false
		}
		s.followers = b
	}
	return s.followers, true
}

// followersCart is the archive as the admin's list shows it.
func (s *Service) followersCart() (Cartridge, bool) {
	f, err := os.Stat(s.followersPath())
	if err != nil {
		return Cartridge{}, false
	}
	return Cartridge{Game: GameHeartGold, SHA1: gen4.FollowersSHA1, UploadedAt: f.ModTime()}, true
}

func (s *Service) path(sha string) string { return filepath.Join(s.roms, sha+".gba") }

func sum(b []byte) string {
	h := sha1.Sum(b)
	return hex.EncodeToString(h[:])
}

const cols = "id, game, revision, sha1, uploaded_at"

func scan(row pgx.Row) (Cartridge, error) {
	var c Cartridge
	err := row.Scan(&c.ID, &c.Game, &c.Revision, &c.SHA1, &c.UploadedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, ErrNotFound
	}
	return c, err
}

// Upload stores a supported ROM; uploading the same one again returns the existing cartridge.
func (s *Service) Upload(ctx context.Context, rom []byte) (Cartridge, error) {
	sha := sum(rom)
	if sha == gen4.FollowersSHA1 {
		if err := s.write(s.followersPath(), rom); err != nil {
			return Cartridge{}, err
		}
		c, _ := s.followersCart()
		return c, nil
	}
	rev, ok := Known[sha]
	if !ok {
		return Cartridge{}, fmt.Errorf("%w (sha1 %s)", ErrUnsupported, sha)
	}
	if err := s.write(s.path(sha), rom); err != nil {
		return Cartridge{}, err
	}
	return scan(s.db.QueryRow(ctx, `INSERT INTO cartridges (game, revision, sha1) VALUES ($1, $2, $3)
		ON CONFLICT (sha1) DO UPDATE SET sha1 = EXCLUDED.sha1 RETURNING `+cols, rev.Game, rev.Name, sha))
}

// write puts b at path whole or not at all.
func (s *Service) write(path string, b []byte) error {
	tmp, err := os.CreateTemp(s.roms, ".upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // a no-op once renamed
	_, err = tmp.Write(b)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	return err
}

// List returns every cartridge, newest first.
func (s *Service) List(ctx context.Context) ([]Cartridge, error) {
	rows, err := s.db.Query(ctx, "SELECT "+cols+" FROM cartridges ORDER BY uploaded_at DESC, id DESC")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Cartridge, error) { return scan(r) })
}

// Games lists the games that have a cartridge, Ruby first.
func (s *Service) Games(ctx context.Context) ([]Game, error) {
	rows, err := s.db.Query(ctx, `SELECT game FROM cartridges GROUP BY game
		ORDER BY array_position(ARRAY['ruby', 'sapphire', 'emerald'], game)`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[Game])
}

// ForGame returns the newest cartridge of g.
func (s *Service) ForGame(ctx context.Context, g Game) (Cartridge, error) {
	return scan(s.db.QueryRow(ctx, "SELECT "+cols+" FROM cartridges WHERE game = $1 ORDER BY uploaded_at DESC, id DESC LIMIT 1", g))
}

func (s *Service) ByID(ctx context.Context, id int64) (Cartridge, error) {
	return scan(s.db.QueryRow(ctx, "SELECT "+cols+" FROM cartridges WHERE id = $1", id))
}

// Load reads the cartridge's file, checks it is still the ROM that was uploaded, and applies every
// patch made for it.
func (s *Service) Load(ctx context.Context, id int64) ([]byte, error) {
	c, err := s.ByID(ctx, id)
	if err != nil {
		return nil, err
	}
	rom, err := os.ReadFile(s.path(c.SHA1))
	if err != nil {
		return nil, err
	}
	if sum(rom) != c.SHA1 {
		return nil, fmt.Errorf("cartridge %d: file %s does not match its sha1", c.ID, s.path(c.SHA1))
	}
	for _, p := range Patches {
		if p.SHA1 == c.SHA1 {
			if rom, err = Apply(rom, p); err != nil {
				return nil, err
			}
		}
	}
	return rom, nil
}
