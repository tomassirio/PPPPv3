package chat_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/chat"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

func TestHandlers(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t, limits)
	ana, cami := w.pib("ana", runs.Magma), w.pib("cami", runs.Aqua)
	as := ana
	h := chat.Handlers{S: w.s, Me: func(context.Context) pibs.Pib { return as }}
	call := func(f http.HandlerFunc, method, target, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, target, strings.NewReader(body))
		if i := strings.LastIndexByte(target, '/'); method == "DELETE" {
			r.SetPathValue("id", target[i+1:])
		}
		rec := httptest.NewRecorder()
		f(rec, r)
		return rec
	}

	rec := call(h.Post, "POST", "/", `{"ch":"dm","to":"@cami","text":"hi"}`)
	var l chat.Line
	if rec.Code != 201 || json.Unmarshal(rec.Body.Bytes(), &l) != nil || l.To == nil || l.To.Pib != cami.ID {
		t.Fatalf("post = %d %s", rec.Code, rec.Body)
	}
	if rec := call(h.Post, "POST", "/", `{"ch":"all","text":"again"}`); rec.Code != 429 || !strings.Contains(rec.Body.String(), `"until"`) {
		t.Fatalf("too fast = %d %s", rec.Code, rec.Body)
	}
	for body, code := range map[string]int{
		`{"ch":"all","text":""}`: 400, `{"ch":"yell","text":"x"}`: 400, `{"ch":"dm","to":"nobody","text":"x"}`: 400,
		`{"ch":"say","text":"x"}`: 409, `{"nope":1}`: 400,
	} {
		if rec := call(h.Post, "POST", "/", body); rec.Code != code {
			t.Errorf("post %s = %d %s, want %d", body, rec.Code, rec.Body, code)
		}
	}
	muted, _ := w.pibs.Mute(ctx, 0, ana.ID, time.Hour)
	as = muted
	if rec := call(h.Post, "POST", "/", `{"ch":"all","text":"x"}`); rec.Code != 403 || !strings.Contains(rec.Body.String(), "muted") {
		t.Fatalf("muted = %d %s", rec.Code, rec.Body)
	}

	if rec := call(h.History, "GET", "/?ch=dm&with="+strconv.FormatInt(cami.ID, 10), ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"hi"`) {
		t.Fatalf("history = %d %s", rec.Code, rec.Body)
	}
	if rec := call(h.History, "GET", "/?ch=say", ""); rec.Code != 400 {
		t.Fatalf("history say = %d", rec.Code)
	}
	if rec := call(h.DMs, "GET", "/", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"handle":"cami"`) {
		t.Fatalf("dms = %d %s", rec.Code, rec.Body)
	}
	if rec := call(h.People, "GET", "/", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"handle":"ana"`) || !strings.Contains(rec.Body.String(), `"mutedUntil"`) {
		t.Fatalf("people = %d %s", rec.Code, rec.Body)
	}

	as = cami
	id := strconv.FormatInt(l.ID, 10)
	if rec := call(h.Delete, "DELETE", "/"+id, ""); rec.Code != 403 {
		t.Fatalf("delete someone else's = %d", rec.Code)
	}
	as = ana
	if rec := call(h.Delete, "DELETE", "/"+id, ""); rec.Code != 204 {
		t.Fatalf("delete own = %d %s", rec.Code, rec.Body)
	}
	if rec := call(h.Delete, "DELETE", "/x", ""); rec.Code != 404 {
		t.Fatalf("delete bad id = %d", rec.Code)
	}
}
