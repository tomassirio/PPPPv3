package alerts

import (
	"context"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

var b64 = base64.RawURLEncoding

func raw(t *testing.T, s string) []byte {
	t.Helper()
	b, err := b64.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// The example of RFC 8291, section 5.
func TestSeal(t *testing.T) {
	as, err := ecdh.P256().NewPrivateKey(raw(t, "yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := seal(as, raw(t, "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4"),
		raw(t, "BTBZMqHH6r4Tts7J_aSIgg"), raw(t, "DGv6ra1nlYgDCS1FRnbzlw"), []byte("When I grow up, I want to be a watermelon"))
	want := "DGv6ra1nlYgDCS1FRnbzlwAAEABBBP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27mlmlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A_yl95bQpu6cVPTpK4Mqgkf1CXztLVBSt2Ks3oZwbuwXPXLWyouBWLVWGNWQexSgSxsj_Qulcy4a-fN"
	if err != nil || b64.EncodeToString(got) != want {
		t.Fatalf("seal = %s %v", b64.EncodeToString(got), err)
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPush(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	ps := pibs.New(db)
	s := New(db, ps, func(int64, any) {})
	s.Link = "https://site.test"
	if err := s.LoadPushKey(ctx); err != nil {
		t.Fatal(err)
	}
	key := s.PushKey()
	if err := s.LoadPushKey(ctx); err != nil || s.PushKey() != key || len(raw(t, key)) != 65 {
		t.Fatalf("the key changed: %q %q %v", key, s.PushKey(), err)
	}
	ana, _ := ps.Ensure(ctx, "ana@x.io", "Ana")
	bo, _ := ps.Ensure(ctx, "bo@x.io", "Bo")
	ua, _ := ecdh.P256().GenerateKey(rand.Reader)
	sub := func(endpoint string) (v Sub) {
		v.Endpoint = endpoint
		v.Keys.P256dh, v.Keys.Auth = b64.EncodeToString(ua.PublicKey().Bytes()), b64.EncodeToString(make([]byte, 16))
		return v
	}
	for _, bad := range []string{"http://fcm.googleapis.com/x", "https://127.0.0.1/x", "https://evil.test/fcm.googleapis.com", "https://fcm.googleapis.com.evil.test/x",
		"https://fcm.googleapis.com:8080/x", "https://evilpush.apple.com/x", "https://a@fcm.googleapis.com/x", ""} {
		if err := s.Subscribe(ctx, ana.ID, sub(bad)); err != ErrBadSub {
			t.Errorf("%q: %v", bad, err)
		}
	}
	const phone, gone = "https://web.push.apple.com/phone", "https://fcm.googleapis.com/fcm/send/gone"
	for _, e := range []string{phone, gone} {
		if err := s.Subscribe(ctx, ana.ID, sub(e)); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Unsubscribe(ctx, bo.ID, phone); err != nil { // not Bo's
		t.Fatal(err)
	}
	var to []string
	old := pushClient.Transport
	defer func() { pushClient.Transport = old }()
	pushClient.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		to = append(to, r.URL.String())
		if b, _ := io.ReadAll(r.Body); len(b) < 100 || strings.Contains(string(b), "rematch") {
			t.Errorf("body %q", b)
		}
		token, k, _ := strings.Cut(strings.TrimPrefix(r.Header.Get("Authorization"), "vapid t="), ", k=")
		at := strings.LastIndex(token, ".")
		sum, sig := sha256.Sum256([]byte(token[:at])), raw(t, token[at+1:])
		claims := string(raw(t, strings.Split(token, ".")[1]))
		if k != key || !ecdsa.Verify(&s.pushKey.PublicKey, sum[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) ||
			!strings.Contains(claims, `"aud":"https://`+r.URL.Host+`"`) || !strings.Contains(claims, `"sub":"https://site.test"`) {
			t.Errorf("vapid %s", claims)
		}
		w := httptest.NewRecorder()
		w.WriteHeader(map[string]int{phone: 201, gone: 410}[r.URL.String()])
		return w.Result(), nil
	})
	s.notify(ctx, ana.ID, Alert{Kind: DM, Text: "BO: rematch at 9?"})
	s.notify(ctx, ana.ID, Alert{Kind: DM, Text: "BO: rematch at 9?"})
	s.notify(ctx, bo.ID, Alert{Kind: DM, Text: "BO: rematch at 9?"})
	if len(to) != 3 || to[2] != phone { // both, then only the one that still lives
		t.Fatalf("pushed to %q", to)
	}
	if err := s.Subscribe(ctx, bo.ID, sub(phone)); err != nil { // Bo signs in on Ana's phone
		t.Fatal(err)
	}
	s.notify(ctx, ana.ID, Alert{Kind: DM, Text: "BO: rematch at 9?"})
	if len(to) != 3 {
		t.Fatal("Bo's phone got Ana's alert")
	}
}
