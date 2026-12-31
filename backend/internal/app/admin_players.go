package app

import (
	"cmp"
	"context"
	"log/slog"
	"math"
	"math/bits"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// adminPlayers serves the enriched, sortable, filterable, paginated admin player directory,
// plus small admin metadata (like whether devTools are enabled).
type adminPlayers struct {
	db       *pgxpool.Pool
	online   func(pib int64) bool
	devTools bool
}

// adminPlayer is one row in GET /api/v1/admin/pibs.
type adminPlayer struct {
	Pib         int64       `json:"pib"`
	Handle      string      `json:"handle"`
	Name        string      `json:"name"`
	Email       string      `json:"email"`
	Role        pibs.Role   `json:"role"`
	Origin      pibs.Origin `json:"origin"`
	EarlyAccess bool        `json:"earlyAccess,omitempty"`
	Side        string      `json:"side,omitempty"`
	Game        string      `json:"game,omitempty"`
	Mode        string      `json:"mode,omitempty"`
	Online      bool        `json:"online"`
	MutedUntil  *time.Time  `json:"mutedUntil,omitempty"`
	LastSeenAt  *time.Time  `json:"lastSeenAt,omitempty"`
	Score       int         `json:"score"`
	Grade       string      `json:"grade,omitempty"`
	Points      int         `json:"points"`
	Turf        float64     `json:"turf"`
	Badges      int         `json:"badges"`
}

type adminPlayerCounts struct {
	All    int `json:"all"`
	Online int `json:"online"`
	Muted  int `json:"muted"`
	Real   int `json:"real"`
	Bots   int `json:"bots"`
	Dev    int `json:"dev"`
}

// Meta serves GET /api/v1/admin/meta: feature flags relevant to the Admin Control Center.
func (a adminPlayers) Meta(w http.ResponseWriter, _ *http.Request) {
	web.JSON(w, http.StatusOK, map[string]any{"devTools": a.devTools})
}

// List serves GET /api/v1/admin/pibs?q=&origin=&filter=&sort=&dir=&page=&pageSize=.
// Default sort: online first, then score/points descending (matching the scoreboard's rank key),
// then handle ascending.
func (a adminPlayers) List(w http.ResponseWriter, r *http.Request) {
	all, err := a.loadAll(r.Context())
	if err != nil {
		slog.Error("admin pibs", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	now := time.Now()
	var counts adminPlayerCounts
	counts.All = len(all)
	for _, p := range all {
		if p.Online {
			counts.Online++
		}
		if p.MutedUntil != nil && now.Before(*p.MutedUntil) {
			counts.Muted++
		}
		switch p.Origin {
		case pibs.OriginSeed:
			counts.Bots++
		case pibs.OriginDev:
			counts.Dev++
		default:
			counts.Real++
		}
	}

	q := r.URL.Query()
	search := strings.ToLower(strings.TrimSpace(q.Get("q")))
	originFilter := q.Get("origin") // "", "google", "dev", "seed"
	statusFilter := q.Get("filter") // "", "online", "magma", "aqua", "muted"
	sortBy := q.Get("sort")         // "", "default", "points", "score", "turf", "handle", "lastSeen"
	dir := q.Get("dir")             // "asc" | "desc"

	filtered := make([]adminPlayer, 0, len(all))
	for _, p := range all {
		if originFilter != "" && string(p.Origin) != originFilter {
			continue
		}
		switch statusFilter {
		case "online":
			if !p.Online {
				continue
			}
		case "magma", "aqua":
			if p.Side != statusFilter {
				continue
			}
		case "muted":
			if p.MutedUntil == nil || !now.Before(*p.MutedUntil) {
				continue
			}
		case "alpha":
			if !p.EarlyAccess {
				continue
			}
		}
		if search != "" &&
			!strings.Contains(strings.ToLower(p.Handle), search) &&
			!strings.Contains(strings.ToLower(p.Name), search) &&
			!strings.Contains(strings.ToLower(p.Email), search) {
			continue
		}
		filtered = append(filtered, p)
	}

	sortAdminPlayers(filtered, sortBy, dir)

	pageSize, _ := strconv.Atoi(q.Get("pageSize"))
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	total := len(filtered)
	totalPages := max(1, (total+pageSize-1)/pageSize)
	if page > totalPages {
		page = totalPages
	}
	start := (page - 1) * pageSize
	end := min(total, start+pageSize)
	items := filtered[start:end]
	if items == nil {
		items = []adminPlayer{}
	}

	web.JSON(w, http.StatusOK, map[string]any{
		"items":      items,
		"total":      total,
		"page":       page,
		"pageSize":   pageSize,
		"totalPages": totalPages,
		"counts":     counts,
	})
}

func (a adminPlayers) loadAll(ctx context.Context) ([]adminPlayer, error) {
	rows, err := a.db.Query(ctx, `
		SELECT
			p.id,
			p.handle,
			p.name,
			p.email,
			p.role,
			p.origin,
			p.early_access,
			coalesce(r.side, ''),
			coalesce(r.game, ''),
			coalesce(p.mode, ''),
			p.muted_until,
			p.last_seen_at,
			coalesce(s.total, 0),
			coalesce(s.grade, ''),
			coalesce(s.badges, 0),
			coalesce(tp.pts, 0),
			coalesce(tf.pts, 0)
		FROM pibs p
		LEFT JOIN runs r ON r.pib_id = p.id AND r.active
		LEFT JOIN scores s ON s.run_id = r.id
		LEFT JOIN (
			SELECT pib_id, sum(points)::int AS pts FROM trainer_points GROUP BY pib_id
		) tp ON tp.pib_id = p.id
		LEFT JOIN (
			SELECT pib_id, sum(points) AS pts FROM turf_points GROUP BY pib_id
		) tf ON tf.pib_id = p.id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	now := time.Now()
	out := []adminPlayer{}
	for rows.Next() {
		var p adminPlayer
		var badgesMask int
		if err := rows.Scan(
			&p.Pib, &p.Handle, &p.Name, &p.Email, &p.Role, &p.Origin, &p.EarlyAccess,
			&p.Side, &p.Game, &p.Mode, &p.MutedUntil, &p.LastSeenAt,
			&p.Score, &p.Grade, &badgesMask, &p.Points, &p.Turf,
		); err != nil {
			return nil, err
		}
		p.Badges = bits.OnesCount(uint(badgesMask))
		p.Turf = math.Round(p.Turf*10) / 10
		if p.MutedUntil != nil && !now.Before(*p.MutedUntil) {
			p.MutedUntil = nil // expired mute: don't clutter the UI
		}
		if a.online != nil {
			p.Online = a.online(p.Pib)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func sortAdminPlayers(ps []adminPlayer, sortBy, dir string) {
	if sortBy == "" {
		sortBy = "default"
	}
	asc := dir == "asc"
	if dir == "" && sortBy == "handle" {
		asc = true
	}
	boolCmp := func(a, b bool) int {
		if a == b {
			return 0
		}
		if a {
			return 1
		}
		return -1
	}
	timeVal := func(t *time.Time) int64 {
		if t == nil {
			return 0
		}
		return t.UnixNano()
	}
	scoreRank := func(p adminPlayer) int64 {
		return int64(p.Score)*100000 + int64(p.Points)
	}

	slices.SortFunc(ps, func(a, b adminPlayer) int {
		var c int
		switch sortBy {
		case "default":
			// Online first, then Trainer Score + Points descending (or ascending if toggled).
			if c = boolCmp(b.Online, a.Online); c != 0 {
				return c
			}
			c = cmp.Compare(scoreRank(b), scoreRank(a))
			if asc {
				c = -c
			}
		case "score":
			c = cmp.Compare(scoreRank(b), scoreRank(a))
			if asc {
				c = -c
			}
		case "points":
			c = cmp.Compare(b.Points, a.Points)
			if asc {
				c = -c
			}
		case "turf":
			c = cmp.Compare(b.Turf, a.Turf)
			if asc {
				c = -c
			}
		case "lastSeen":
			if c = boolCmp(b.Online, a.Online); c != 0 {
				if asc {
					c = -c
				}
				return c
			}
			c = cmp.Compare(timeVal(b.LastSeenAt), timeVal(a.LastSeenAt))
			if asc {
				c = -c
			}
		case "handle":
			c = strings.Compare(strings.ToLower(a.Handle), strings.ToLower(b.Handle))
			if !asc {
				c = -c
			}
		default:
			if c = boolCmp(b.Online, a.Online); c != 0 {
				return c
			}
			c = cmp.Compare(scoreRank(b), scoreRank(a))
		}
		if c != 0 {
			return c
		}
		return strings.Compare(strings.ToLower(a.Handle), strings.ToLower(b.Handle))
	})
}
