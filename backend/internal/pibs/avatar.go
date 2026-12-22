package pibs

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
)

// A Pib's picture: their Google photo, or a Pokémon (its sprite from a cartridge, dex.Avatar). Anyone
// may pick any; the one a Pib starts with is nobody else's. pibs.avatar is "" (the photo, else that
// first Pokémon), "mon:<dex>" (one they picked) or "spinda" (the drawn Spinda of spinda.go, its spots
// their own).

var ErrBadAvatar = errors.New(`an avatar is "", "spinda" or "mon:" and a Pokédex number`)

// species is how many Pokémon there are to wear.
const species = 386

// ownMon is the Pokémon Pib row a wears unless they pick another, in SQL: 97 shares no factor with
// 386, so 386 Pibs in a row all differ and neighbours look random. ponytail: Pib 387 shows Pib 1's
// (freeMon gives them a free one while there is any).
func ownMon(a string) string { return fmt.Sprintf("(%s.id * 97 %% %d + 1)", a, species) }

// wornMon is the Pokémon that is row a's: the one they picked, else their own (kept for them while
// their photo shows).
func wornMon(a string) string {
	return fmt.Sprintf("(CASE WHEN %[1]s.avatar LIKE 'mon:%%' THEN substr(%[1]s.avatar, 5)::bigint ELSE %[2]s END)", a, ownMon(a))
}

// othersMons selects the Pokémon that are taken for row a. Not those of Pibs a replay has yet to
// create (Reset's placeholders): when it happened they were not there.
func othersMons(a string) string {
	return fmt.Sprintf("(SELECT %s FROM pibs o WHERE o.id <> %s.id AND o.handle <> '__' || o.id)", wornMon("o"), a)
}

var (
	// pictureCol is the picture everyone sees, in SQL.
	pictureCol = `CASE WHEN avatar LIKE 'spinda%' THEN '/api/v1/spinda/' || substr(md5(uuid::text), 1, 8) || '.svg'
		WHEN avatar <> '' OR picture = '' THEN '/api/v1/avatars/' || ` + wornMon("pibs") + ` || '.png' ELSE picture END`

	// freeMon gives the Pib with email $1, just created and with no photo, the next free Pokémon when
	// their own was picked before they came.
	freeMon = fmt.Sprintf(`UPDATE pibs p SET avatar = coalesce('mon:' || (SELECT n FROM generate_series(1, %[1]d) n
			WHERE n NOT IN %[2]s ORDER BY (n - %[3]s + %[1]d) %% %[1]d LIMIT 1), '')
		WHERE email = $1 AND avatar = '' AND picture = '' AND %[3]s IN %[2]s`, species, othersMons("p"), ownMon("p"))
)

var avatarRe = regexp.MustCompile(`^(spinda|mon:[1-9][0-9]{0,2})?$`)

// SetAvatar sets the Pib's avatar.
func (s *Service) SetAvatar(ctx context.Context, id int64, avatar string) (Pib, error) {
	n, _ := strconv.Atoi(strings.TrimPrefix(avatar, "mon:"))
	if !avatarRe.MatchString(avatar) || n > species {
		return Pib{}, ErrBadAvatar
	}
	if err := s.do(ctx, events.Event{Kind: "avatar", Pib: id, Data: events.Data(map[string]string{"avatar": avatar})}); err != nil {
		return Pib{}, err
	}
	return s.ByID(ctx, id)
}
