package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrNoSession = errors.New("no session")

// Sessions live in Redis: sess:<token> holds the Pib id; pibsess:<id> lists a Pib's tokens so they
// can all be revoked. Losing Redis signs everyone out, nothing worse.
type Sessions struct {
	rdb *redis.Client
	ttl time.Duration
}

func NewSessions(rdb *redis.Client, ttl time.Duration) *Sessions { return &Sessions{rdb, ttl} }

func (s *Sessions) Create(ctx context.Context, pibID int64) (string, error) {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // never fails (crypto/rand docs)
	token := base64.RawURLEncoding.EncodeToString(b)
	set := "pibsess:" + strconv.FormatInt(pibID, 10)
	_, err := s.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.Set(ctx, "sess:"+token, pibID, s.ttl)
		p.SAdd(ctx, set, token)
		p.Expire(ctx, set, s.ttl)
		return nil
	})
	return token, err
}

// Lookup returns the session's Pib and slides its expiry.
func (s *Sessions) Lookup(ctx context.Context, token string) (int64, error) {
	id, err := s.rdb.GetEx(ctx, "sess:"+token, s.ttl).Int64()
	if errors.Is(err, redis.Nil) {
		return 0, ErrNoSession
	}
	return id, err
}

func (s *Sessions) Delete(ctx context.Context, token string) error {
	return s.rdb.Del(ctx, "sess:"+token).Err()
}

func (s *Sessions) RevokeAll(ctx context.Context, pibID int64) error {
	set := "pibsess:" + strconv.FormatInt(pibID, 10)
	tokens, err := s.rdb.SMembers(ctx, set).Result()
	if err != nil {
		return err
	}
	keys := []string{set}
	for _, t := range tokens {
		keys = append(keys, "sess:"+t)
	}
	return s.rdb.Del(ctx, keys...).Err()
}
