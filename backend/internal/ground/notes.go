package ground

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// Phrases are what a note says; "____" is the word (social spec, "Notes").
var Phrases = []string{
	"____ ahead", "No ____ ahead", "Beware of ____", "Try ____", "Need ____", "Could this be ____?",
	"If only I had ____...", "Visions of ____...", "Praise ____!", "Time for ____", "Weakness: ____",
	"Didn't expect ____...", "Trust ____", "Don't trust ____", "Hold out for ____", "For ____!",
	"____ was here",
}

// Conjunctions join a note's two parts.
var Conjunctions = []string{"and then", "but", "therefore", "or", "in short", "by the way", "so to speak", "all the more", ","}

// Things are the words no cartridge names.
var Things = []string{
	"Team Magma", "Team Aqua", "the turf", "a held zone", "a contested zone",
	"the daily tick", "the weaker side", "the enemy", "an ally", "a defector",
	"a spy", "an ambush", "a trap", "a lie", "the truth",
	"a hidden item", "a shortcut", "a dead end", "tall grass", "a cave",
	"the sea", "surfing", "diving", "rain", "harsh sun",
	"a sandstorm", "falling ash", "fog", "a Secret Base", "Berries",
	"a Contest", "the Gym Leader", "the Elite Four", "the rival", "a strong foe",
	"a shiny", "a legend", "treasure", "healing", "running away",
	"revenge", "victory", "despair", "good luck", "AAAA",
}

// The word categories, in the composer's order.
const (
	CatPokemon = "Pokémon"
	CatItems   = "Items"
	CatMoves   = "Moves"
	CatThings  = "Things"
)

// Words is GET /notes/words: everything the composer picks from. The ROM lists are empty until a
// cartridge is uploaded.
type Words struct {
	Phrases      []string            `json:"phrases"`
	Conjunctions []string            `json:"conjunctions"`
	Words        map[string][]string `json:"words"`
}

// Draft is a note as the composer sends it: indexes into Phrases and Conjunctions, words by name.
// Conj, Phrase2, Cat2 and Word2 come together or not at all.
type Draft struct {
	Phrase  int    `json:"phrase"`
	Cat     string `json:"cat"`
	Word    string `json:"word"`
	Conj    *int   `json:"conj,omitempty"`
	Phrase2 *int   `json:"phrase2,omitempty"`
	Cat2    string `json:"cat2,omitempty"`
	Word2   string `json:"word2,omitempty"`
	Scope   string `json:"scope"` // "public" or "team"
}

// Note is one note as one Pib sees it.
type Note struct {
	ID     int64     `json:"id"`
	X      int16     `json:"x"`
	Y      int16     `json:"y"`
	Scope  string    `json:"scope"`
	Side   string    `json:"side"`
	Handle string    `json:"handle"`
	Text   string    `json:"text"` // one or two lines, split by "\n"
	At     time.Time `json:"at"`
	Goods  int       `json:"goods"`
	Good   bool      `json:"good"` // you found it good
	Mine   bool      `json:"mine"`
}

// NotesHere is the notes part of the live "ground" message: every note on map that the Pib reads.
// Other layers (plan 5's stains) send their own part under the same "t" and "map".
type NotesHere struct {
	T     string `json:"t"`
	Map   string `json:"map"`
	Notes []Note `json:"notes"`
}

var (
	ErrBadNote     = errors.New("that note is not made from the lists")
	ErrNotStanding = errors.New("stand somewhere first")
	ErrTaken       = errors.New("someone left a note on this spot already")
	ErrNoNote      = errors.New("no such note")
	ErrOwnNote     = errors.New("that is your own note")
	ErrNotYours    = errors.New("not your note")
)

// Notes are the notes Pibs leave on tiles: Postgres, pushed live to the Pibs on that map.
type Notes struct {
	db     *pgxpool.Pool
	g      *Service
	carts  *carts.Service
	perPib int
	keep   time.Duration

	// OnGood, if set, is told the author of a note someone found good (achievements).
	OnGood func(ctx context.Context, author int64)

	wmu      sync.Mutex
	wordsSHA string // the cartridge the cached lists came from
	words    gen3.WordLists
}

// NewNotes keeps each Pib's perPib newest notes, each for keep. It sends through g's live sender and
// reads positions from g.
func NewNotes(db *pgxpool.Pool, g *Service, c *carts.Service, perPib int, keep time.Duration) *Notes {
	return &Notes{db: db, g: g, carts: c, perPib: perPib, keep: keep}
}

// Words gives the composer's lists. The ROM's come from one cartridge, Emerald's when there is one
// (its items are a superset), cut once per cartridge and kept in memory; none uploaded yet: empty
// lists, and the next ask looks again.
func (n *Notes) Words(ctx context.Context) (Words, error) {
	w := Words{Phrases: Phrases, Conjunctions: Conjunctions, Words: map[string][]string{
		CatPokemon: {}, CatItems: {}, CatMoves: {}, CatThings: Things,
	}}
	var c carts.Cartridge
	var err error
	for _, g := range []carts.Game{carts.GameEmerald, carts.GameRuby, carts.GameSapphire} {
		if c, err = n.carts.ForGame(ctx, g); !errors.Is(err, carts.ErrNotFound) {
			break
		}
	}
	if errors.Is(err, carts.ErrNotFound) {
		return w, nil
	}
	if err != nil {
		return w, err
	}
	n.wmu.Lock()
	defer n.wmu.Unlock()
	if n.wordsSHA != c.SHA1 {
		rom, err := n.carts.Load(ctx, c.ID)
		if err != nil {
			return w, err
		}
		l, ok := gen3.Words(rom)
		if !ok {
			return w, fmt.Errorf("cartridge %d: gen3 has no word table for it", c.ID)
		}
		n.wordsSHA, n.words = c.SHA1, l
	}
	w.Words[CatPokemon], w.Words[CatItems], w.Words[CatMoves] = n.words.Pokemon, n.words.Items, n.words.Moves
	return w, nil
}

// Render is a note's text: the phrase with its word; with a conjunction, a second line of it and
// the second phrase, lowercased unless it starts with the word. The "," conjunction ends the first
// line with a comma and starts the second as written. Indexes must be in range.
func Render(phrase int, word string, conj *int, phrase2 int, word2 string) string {
	first := strings.Replace(Phrases[phrase], "____", word, 1)
	if conj == nil {
		return first
	}
	second := strings.Replace(Phrases[phrase2], "____", word2, 1)
	if Conjunctions[*conj] == "," {
		return first + ",\n" + second
	}
	if !strings.HasPrefix(Phrases[phrase2], "____") {
		r, size := utf8.DecodeRuneInString(second)
		second = string(unicode.ToLower(r)) + second[size:]
	}
	return first + "\n" + Conjunctions[*conj] + " " + second
}

// check renders d after checking every index and word against the lists.
func (n *Notes) check(ctx context.Context, d Draft) (string, error) {
	w, err := n.Words(ctx)
	if err != nil {
		return "", err
	}
	ok := func(p int, cat, word string) bool {
		return p >= 0 && p < len(Phrases) && slices.Contains(w.Words[cat], word)
	}
	if !ok(d.Phrase, d.Cat, d.Word) || d.Scope != "public" && d.Scope != "team" {
		return "", ErrBadNote
	}
	if d.Conj == nil {
		if d.Phrase2 != nil || d.Cat2 != "" || d.Word2 != "" {
			return "", ErrBadNote
		}
		return Render(d.Phrase, d.Word, nil, 0, ""), nil
	}
	if *d.Conj < 0 || *d.Conj >= len(Conjunctions) || d.Phrase2 == nil || !ok(*d.Phrase2, d.Cat2, d.Word2) {
		return "", ErrBadNote
	}
	return Render(d.Phrase, d.Word, d.Conj, *d.Phrase2, d.Word2), nil
}

// Leave puts pib's note on the tile the brain last saw them stand free on. Expired notes go first
// (so they free their tiles), then the Pib's oldest past perPib.
func (n *Notes) Leave(ctx context.Context, pib int64, d Draft) (Note, error) {
	text, err := n.check(ctx, d)
	if err != nil {
		return Note{}, err
	}
	spot, ok := n.g.Standing(pib)
	if !ok || spot.Who.Side == "" {
		return Note{}, ErrNotStanding
	}
	maps := map[string]bool{spot.Map: true}
	note := Note{X: spot.X, Y: spot.Y, Scope: d.Scope, Side: spot.Who.Side, Handle: spot.Who.Handle, Text: text, Mine: true}
	err = pgx.BeginFunc(ctx, n.db, func(tx pgx.Tx) error {
		if err := gone(ctx, tx, maps, "DELETE FROM notes WHERE at < $1 RETURNING map", time.Now().Add(-n.keep)); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `INSERT INTO notes (pib_id, handle, map, x, y, scope, side, text) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id, at`, pib, note.Handle, spot.Map, note.X, note.Y, note.Scope, note.Side, text).Scan(&note.ID, &note.At)
		if pgErr := (*pgconn.PgError)(nil); errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrTaken
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO notes_left (pib_id, n) VALUES ($1, 1)
			ON CONFLICT (pib_id) DO UPDATE SET n = notes_left.n + 1`, pib); err != nil {
			return err
		}
		return gone(ctx, tx, maps, `DELETE FROM notes WHERE pib_id = $1 AND id NOT IN
			(SELECT id FROM notes WHERE pib_id = $1 ORDER BY id DESC LIMIT $2) RETURNING map`, pib, n.perPib)
	})
	if err != nil {
		return Note{}, err
	}
	for m := range maps {
		n.push(m)
	}
	return note, nil
}

// gone runs a DELETE … RETURNING map and adds the maps it touched.
func gone(ctx context.Context, tx pgx.Tx, maps map[string]bool, sql string, args ...any) error {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return err
	}
	ms, err := pgx.CollectRows(rows, pgx.RowTo[string])
	for _, m := range ms {
		maps[m] = true
	}
	return err
}

// Good marks someone else's note good, once (again changes nothing). A team note of the other side
// is not there for you.
func (n *Notes) Good(ctx context.Context, pib, id int64) error {
	var author int64
	var scope, side, key string
	err := n.db.QueryRow(ctx, "SELECT pib_id, scope, side, map FROM notes WHERE id = $1 AND at >= $2", id, time.Now().Add(-n.keep)).
		Scan(&author, &scope, &side, &key)
	who, _ := n.g.WhoIs(pib)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && scope == "team" && side != who.Side {
		return ErrNoNote
	}
	if err != nil {
		return err
	}
	if author == pib {
		return ErrOwnNote
	}
	if _, err := n.db.Exec(ctx, "INSERT INTO note_goods (note_id, pib_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", id, pib); err != nil {
		return err
	}
	n.push(key)
	if n.OnGood != nil {
		n.OnGood(ctx, author)
	}
	return nil
}

// Feats is what achievements read from the notes: how many pib ever left, and the most Pibs who
// found one of their notes on the map good.
func (n *Notes) Feats(ctx context.Context, pib int64) (left, best int, err error) {
	err = n.db.QueryRow(ctx, `SELECT coalesce((SELECT n FROM notes_left WHERE pib_id = $1), 0),
		coalesce((SELECT max(c) FROM (SELECT count(*) AS c FROM note_goods g JOIN notes x ON x.id = g.note_id
			WHERE x.pib_id = $1 GROUP BY g.note_id) m), 0)`, pib).Scan(&left, &best)
	if err != nil {
		return 0, 0, fmt.Errorf("note feats: %w", err)
	}
	return left, best, nil
}

// Remove deletes a note: its author's, or any by an admin.
func (n *Notes) Remove(ctx context.Context, pib int64, admin bool, id int64) error {
	var author int64
	var key string
	err := n.db.QueryRow(ctx, "SELECT pib_id, map FROM notes WHERE id = $1", id).Scan(&author, &key)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNoNote
	}
	if err != nil {
		return err
	}
	if author != pib && !admin {
		return ErrNotYours
	}
	if _, err := n.db.Exec(ctx, "DELETE FROM notes WHERE id = $1", id); err != nil {
		return err
	}
	n.push(key)
	return nil
}

// Enter sends pib the notes on key (ground's OnEnter hook).
func (n *Notes) Enter(pib int64, key string) {
	if who, ok := n.g.WhoIs(pib); ok {
		n.send(key, map[int64]Who{pib: who})
	}
}

// push sends every Pib on key its notes there.
func (n *Notes) push(key string) { n.send(key, n.g.On(key)) }

// send gives each of to the notes on key that they read. Errors are logged: the next change or map
// entry sends them again.
func (n *Notes) send(key string, to map[int64]Who) {
	if len(to) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	type row struct {
		Note
		pib   int64
		goods []int64
	}
	rows, err := n.db.Query(ctx, `SELECT n.id, n.pib_id, n.x, n.y, n.scope, n.side, n.handle, n.text, n.at,
			coalesce(array_agg(g.pib_id) FILTER (WHERE g.pib_id IS NOT NULL), '{}')
		FROM notes n LEFT JOIN note_goods g ON g.note_id = n.id
		WHERE n.map = $1 AND n.at >= $2 GROUP BY n.id ORDER BY n.id`, key, time.Now().Add(-n.keep))
	if err != nil {
		slog.Error("notes not sent", "map", key, "err", err)
		return
	}
	all, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
		var x row
		err := r.Scan(&x.ID, &x.pib, &x.X, &x.Y, &x.Scope, &x.Side, &x.Handle, &x.Text, &x.At, &x.goods)
		return x, err
	})
	if err != nil {
		slog.Error("notes not sent", "map", key, "err", err)
		return
	}
	for pib, who := range to {
		msg := NotesHere{T: "ground", Map: key, Notes: []Note{}}
		for _, r := range all {
			if r.Scope == "team" && r.Side != who.Side {
				continue
			}
			v := r.Note
			v.Goods, v.Good, v.Mine = len(r.goods), slices.Contains(r.goods, pib), r.pib == pib
			msg.Notes = append(msg.Notes, v)
		}
		n.g.send(pib, msg)
	}
}
