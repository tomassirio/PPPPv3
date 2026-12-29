package alerts

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Web push: every alert Add stores also goes to the browsers its Pib subscribed (frontend/static/sw.js
// shows it). RFC 8030 (the request), 8291 (the encryption) and 8292 (who we are).

// ErrBadSub: not a browser's push subscription.
var ErrBadSub = errors.New("not a push subscription")

const maxSubs = 10 // a Pib's browsers; the oldest goes

// The browsers' push services. The endpoint comes from the client: nothing else is ever called.
var pushHosts = []string{"fcm.googleapis.com", ".push.apple.com", ".notify.windows.com", ".push.services.mozilla.com"}

// Sub is a browser's subscription as PushSubscription.toJSON gives it.
type Sub struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
	Expires *float64 `json:"expirationTime"`
}

func knownHost(endpoint string) bool {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	for _, h := range pushHosts {
		if u.Host == h || h[0] == '.' && strings.HasSuffix(u.Host, h) {
			return true
		}
	}
	return false
}

// pushClient never follows a redirect: it could lead anywhere.
var pushClient = &http.Client{Timeout: 10 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// LoadPushKey reads the site's key, making it on the first boot. Without it nothing is pushed.
func (s *Service) LoadPushKey(ctx context.Context) error {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	der, err := x509.MarshalECPrivateKey(k)
	if err != nil {
		return err
	}
	if _, err := s.db.Exec(ctx, "INSERT INTO push_key (private) VALUES ($1) ON CONFLICT DO NOTHING", der); err != nil {
		return fmt.Errorf("push key: %w", err)
	}
	if err := s.db.QueryRow(ctx, "SELECT private FROM push_key").Scan(&der); err != nil {
		return fmt.Errorf("push key: %w", err)
	}
	s.pushKey, err = x509.ParseECPrivateKey(der)
	return err
}

// PushKey is the site's public key as PushManager.subscribe takes it; "" when there is none.
func (s *Service) PushKey() string {
	if s.pushKey == nil {
		return ""
	}
	p, err := s.pushKey.PublicKey.ECDH()
	if err != nil {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString(p.Bytes())
}

// Subscribe keeps a browser's subscription for pib; a browser belongs to whoever subscribed it last.
func (s *Service) Subscribe(ctx context.Context, pib int64, sub Sub) error {
	pub, err1 := base64.RawURLEncoding.DecodeString(strings.TrimRight(sub.Keys.P256dh, "="))
	auth, err2 := base64.RawURLEncoding.DecodeString(strings.TrimRight(sub.Keys.Auth, "="))
	_, err3 := ecdh.P256().NewPublicKey(pub)
	if err1 != nil || err2 != nil || err3 != nil || len(auth) != 16 || len(sub.Endpoint) > 2000 || !knownHost(sub.Endpoint) {
		return ErrBadSub
	}
	if _, err := s.db.Exec(ctx, `INSERT INTO push_subs (endpoint, pib, p256dh, auth, at) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (endpoint) DO UPDATE SET pib = $2, p256dh = $3, auth = $4, at = $5`, sub.Endpoint, pib, pub, auth, s.Now()); err != nil {
		return err
	}
	_, err := s.db.Exec(ctx, `DELETE FROM push_subs WHERE pib = $1 AND endpoint NOT IN
		(SELECT endpoint FROM push_subs WHERE pib = $1 ORDER BY at DESC, endpoint LIMIT $2)`, pib, maxSubs)
	return err
}

// Unsubscribe forgets one of pib's browsers.
func (s *Service) Unsubscribe(ctx context.Context, pib int64, endpoint string) error {
	_, err := s.db.Exec(ctx, "DELETE FROM push_subs WHERE pib = $1 AND endpoint = $2", pib, endpoint)
	return err
}

// notify pushes an alert to each of pib's browsers; one that is gone is forgotten.
// ponytail: one try, one after another; a queue with retries when a missed push matters (the bell keeps the alert).
func (s *Service) notify(ctx context.Context, pib int64, a Alert) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	type row struct {
		Endpoint  string
		Pub, Auth []byte
	}
	rows, _ := s.db.Query(ctx, "SELECT endpoint, p256dh, auth FROM push_subs WHERE pib = $1", pib)
	subs, err := pgx.CollectRows(rows, pgx.RowToStructByPos[row])
	if err != nil {
		slog.Error("push: subscriptions", "pib", pib, "err", err)
		return
	}
	a.Text = cut(a.Text, 300) // a push holds 4 KB
	body, err := json.Marshal(a)
	if err != nil {
		slog.Error("push", "err", err)
		return
	}
	for _, sub := range subs {
		status, err := s.pushTo(ctx, sub.Endpoint, sub.Pub, sub.Auth, body)
		switch {
		case status == http.StatusNotFound || status == http.StatusGone:
			_, err = s.db.Exec(ctx, "DELETE FROM push_subs WHERE endpoint = $1", sub.Endpoint)
		case err == nil && status >= 300:
			err = fmt.Errorf("the push service said %d", status)
		}
		if err != nil {
			slog.Warn("alert not pushed", "pib", pib, "err", err)
		}
	}
}

func (s *Service) pushTo(ctx context.Context, endpoint string, pub, auth, body []byte) (status int, err error) {
	as, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return 0, err
	}
	salt := make([]byte, 16)
	rand.Read(salt)
	sealed, err := seal(as, pub, auth, salt, body)
	if err != nil {
		return 0, err
	}
	who, err := s.vapid(endpoint)
	if err != nil {
		return 0, err
	}
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(sealed))
	if err != nil {
		return 0, err
	}
	r.Header.Set("Authorization", who)
	r.Header.Set("Content-Encoding", "aes128gcm")
	r.Header.Set("Content-Type", "application/octet-stream")
	r.Header.Set("TTL", "86400") // a phone off for longer finds the bell
	resp, err := pushClient.Do(r)
	if err != nil {
		return 0, err
	}
	resp.Body.Close()
	return resp.StatusCode, nil
}

// seal encrypts body for a browser (RFC 8291): one aes128gcm record, our one-use key in its header.
func seal(as *ecdh.PrivateKey, pub, auth, salt, body []byte) ([]byte, error) {
	ua, err := ecdh.P256().NewPublicKey(pub)
	if err != nil {
		return nil, err
	}
	shared, err := as.ECDH(ua)
	if err != nil {
		return nil, err
	}
	ours := as.PublicKey().Bytes()
	derive := func(secret, salt []byte, info string, n int) []byte {
		if err != nil {
			return nil
		}
		var k []byte
		k, err = hkdf.Key(sha256.New, secret, salt, info, n)
		return k
	}
	ikm := derive(shared, auth, "WebPush: info\x00"+string(pub)+string(ours), 32)
	key := derive(ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	nonce := derive(ikm, salt, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	out := append(binary.BigEndian.AppendUint32(bytes.Clone(salt), 4096), byte(len(ours)))
	out = append(out, ours...)
	return gcm.Seal(out, nonce, append(bytes.Clone(body), 2), nil), nil // 2: the last record
}

// vapid is the Authorization header (RFC 8292): a token for the endpoint's host, signed with the site's key.
func (s *Service) vapid(endpoint string) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	b64 := base64.RawURLEncoding.EncodeToString
	claims, err := json.Marshal(map[string]any{"aud": u.Scheme + "://" + u.Host, "exp": time.Now().Add(12 * time.Hour).Unix(), "sub": s.Link})
	if err != nil {
		return "", err
	}
	token := b64([]byte(`{"typ":"JWT","alg":"ES256"}`)) + "." + b64(claims)
	sum := sha256.Sum256([]byte(token))
	r, ss, err := ecdsa.Sign(rand.Reader, s.pushKey, sum[:])
	if err != nil {
		return "", err
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	ss.FillBytes(sig[32:])
	return "vapid t=" + token + "." + b64(sig) + ", k=" + s.PushKey(), nil
}
