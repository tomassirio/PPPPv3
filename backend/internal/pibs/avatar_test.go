package pibs_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

// No photo means a Pokémon of one's own; anyone may pick any other.
func TestAvatars(t *testing.T) {
	ctx := context.Background()
	s := pibs.New(testkit.Postgres(t))
	join := func(email string) pibs.Pib {
		t.Helper()
		p, err := s.Ensure(ctx, email, "Pib")
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	own := func(id int64) int { return int(id*97%386 + 1) }
	mon := func(n int) string { return fmt.Sprintf("mon:%d", n) }

	a, b := join("a@x.io"), join("b@x.io")
	if a.Picture != fmt.Sprintf("/api/v1/avatars/%d.png", own(a.ID)) || a.Picture == b.Picture || a.Photo != "" {
		t.Fatalf("no photo: %q and %q, want a Pokémon each", a.Picture, b.Picture)
	}
	next := own(b.ID + 1) // the next Pib's own: free until they come
	a, err := s.SetAvatar(ctx, a.ID, mon(next))
	if err != nil || a.Picture != fmt.Sprintf("/api/v1/avatars/%d.png", next) {
		t.Fatalf("picked: %q, %v", a.Picture, err)
	}
	if got, err := s.SetAvatar(ctx, b.ID, mon(next)); err != nil || got.Picture != a.Picture {
		t.Fatalf("the same as a's: %q, %v", got.Picture, err)
	}
	if c := join("c@x.io"); c.ID != b.ID+1 || c.Avatar != mon(next%386+1) {
		t.Fatalf("c, whose own a has: %+v, want the next free one", c)
	}
	for _, bad := range []string{"photo", "mon:", "mon:0", "mon:387", "mon:25/..", "spinda:0a1b2c3d"} {
		if _, err := s.SetAvatar(ctx, a.ID, bad); !errors.Is(err, pibs.ErrBadAvatar) {
			t.Errorf("%q: %v", bad, err)
		}
	}
	if err := s.SetPicture(ctx, a.ID, "https://lh3.googleusercontent.com/a"); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.ByID(ctx, a.ID); got.Picture != a.Picture || got.Photo == "" { // a new photo does not undo a pick
		t.Fatalf("with a photo: %+v", got)
	}
	if got, err := s.SetAvatar(ctx, a.ID, ""); err != nil || got.Picture != got.Photo {
		t.Fatalf("back to the photo: %+v, %v", got, err)
	}
	if got, err := s.SetAvatar(ctx, a.ID, "spinda"); err != nil || !strings.HasPrefix(got.Picture, "/api/v1/spinda/") {
		t.Fatalf("the drawn Spinda: %+v, %v", got, err)
	}
}
