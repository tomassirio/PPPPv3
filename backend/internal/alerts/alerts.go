// Package alerts owns the bell: what happened to a Pib while they looked away (a DM, a mention, a
// zone their side lost, a reaction to their stain), pushed live and to the browsers that asked
// (push.go), kept in Postgres with a read mark, and mailed as a digest to the Pibs who opted in.
package alerts

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
)

type Kind string

const (
	DM       Kind = "dm"          // ref: "dm:<sender's pib>" (before 2026-12: the message id)
	Mention  Kind = "mention"     // ref: "<channel>:<message id>" (before 2026-12: the message id)
	Flip     Kind = "flip"        // ref: the zone id
	Stain    Kind = "stain"       // ref: the stain id
	Achieve  Kind = "achievement" // ref: "<pib>:<achievement id>" (the card it is on)
	Help     Kind = "help"        // ref: the Rookie's pib (their screen on /team/watch)
	Champion Kind = "champion"    // the Pib beat the Champion (a Rookie became Experienced, USOABDNTT rules ended); ref: the run id
	Tier     Kind = "tier"        // the Pib's grade went up ("You are now a Gym Leader · C"); ref: the grade
	Mentor   Kind = "mentor"      // a mentor's gift landed; ref: "gift:<mentor's pib>" (the pupil's) or "reached:<pupil's pib>" (the mentor's)
)

// Toggles are the kinds a Pib may turn off in Settings (8e). Champion is once a run, a tier once a grade: always on.
var Toggles = []Kind{DM, Mention, Flip, Stain, Achieve, Help, Mentor}

type Alert struct {
	ID   int64     `json:"id"`
	Kind Kind      `json:"kind"`
	Text string    `json:"text"`
	Ref  string    `json:"ref"`
	At   time.Time `json:"at"`
	Read bool      `json:"read"`
}

// Page is a page of the bell, newest first, with the Pib's unread count.
type Page struct {
	Alerts []Alert `json:"alerts"`
	Unread int     `json:"unread"`
}

const (
	pageSize = 50
	quiet    = 5 * time.Minute // an alert read this soon is never mailed
	mailCut  = 140             // runes of an alert's text in a mail
)

var emailsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "pppp_emails_total", Help: "Alert digests mailed, by result (sent or failed).",
}, []string{"result"})

type Service struct {
	db      *pgxpool.Pool
	pibs    *pibs.Service
	push    func(pib int64, v any)
	pushKey *ecdsa.PrivateKey // push.go; nil pushes nothing

	Now       func() time.Time
	Send      func(to, subject, body string) error // the mailer; New sets one with mail off (logs)
	Link      string                               // PPPP_PUBLIC_URL, for links in mail
	Every     time.Duration                        // PPPP_MAIL_EVERY: at most one mail per Pib this often
	Retention time.Duration                        // PPPP_ALERTS_RETENTION; 0 keeps them forever
}

// New makes the service; push sends a Pib a live message (live.Hub.Send).
func New(db *pgxpool.Pool, p *pibs.Service, push func(pib int64, v any)) *Service {
	return &Service{db: db, pibs: p, push: push, Now: time.Now, Send: Mailer{}.Send,
		Every: time.Hour, Retention: 720 * time.Hour}
}

// Add stores an alert for pib and pushes it to their open tabs as {"t": "alert", ...}; nothing (a
// zero Alert) when the Pib turned its kind off.
func (s *Service) Add(ctx context.Context, pib int64, kind Kind, text, ref string) (Alert, error) {
	a := Alert{Kind: kind, Text: text, Ref: ref, At: s.Now()}
	if off, err := s.pibs.Quiet(ctx, pib, string(kind)); err != nil || off {
		return Alert{}, err
	}
	if err := s.db.QueryRow(ctx, "INSERT INTO alerts (pib, kind, text, ref, at) VALUES ($1, $2, $3, $4, $5) RETURNING id",
		pib, kind, text, ref, a.At).Scan(&a.ID); err != nil {
		return a, fmt.Errorf("add alert: %w", err)
	}
	s.push(pib, struct {
		T string `json:"t"`
		Alert
	}{"alert", a})
	if s.pushKey != nil {
		go s.notify(context.WithoutCancel(ctx), pib, a)
	}
	return a, nil
}

// List is a page of pib's alerts older than before (0: the newest), and their unread count.
func (s *Service) List(ctx context.Context, pib, before int64) (Page, error) {
	p := Page{Alerts: []Alert{}}
	rows, err := s.db.Query(ctx, `SELECT id, kind, text, ref, at, read_at IS NOT NULL FROM alerts
		WHERE pib = $1 AND ($2::bigint = 0 OR id < $2) ORDER BY id DESC LIMIT $3`, pib, before, pageSize)
	if err != nil {
		return p, err
	}
	if p.Alerts, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Alert]); err != nil {
		return p, err
	}
	err = s.db.QueryRow(ctx, "SELECT count(*) FROM alerts WHERE pib = $1 AND read_at IS NULL", pib).Scan(&p.Unread)
	return p, err
}

// Read marks every alert of pib up to id read.
func (s *Service) Read(ctx context.Context, pib, upTo int64) error {
	_, err := s.db.Exec(ctx, "UPDATE alerts SET read_at = $3 WHERE pib = $1 AND id <= $2 AND read_at IS NULL", pib, upTo, s.Now())
	return err
}

// Prune deletes alerts older than Retention.
func (s *Service) Prune(ctx context.Context) error {
	if s.Retention <= 0 {
		return nil
	}
	_, err := s.db.Exec(ctx, "DELETE FROM alerts WHERE at < $1", s.Now().Add(-s.Retention))
	return err
}

// Digest mails each opted-in Pib their unread alerts (help ones never: too late by then) older than 5 minutes that no mail carried yet,
// unless they got a mail in the last Every; then stamps them. A failed mail is logged, ends the
// round and is tried again at the next call.
func (s *Service) Digest(ctx context.Context) error {
	to, err := s.pibs.Mailable(ctx)
	if err != nil || len(to) == 0 {
		return err
	}
	ids := make([]int64, 0, len(to))
	for id := range to {
		ids = append(ids, id)
	}
	now := s.Now()
	rows, err := s.db.Query(ctx, `SELECT a.pib, a.id, a.text FROM alerts a
		WHERE a.pib = ANY($1) AND a.read_at IS NULL AND a.emailed_at IS NULL AND a.kind <> 'help' AND a.at <= $2
		AND NOT EXISTS (SELECT 1 FROM alerts b WHERE b.pib = a.pib AND b.emailed_at > $3)
		ORDER BY a.pib, a.id`, ids, now.Add(-quiet), now.Add(-s.Every))
	if err != nil {
		return fmt.Errorf("digest: %w", err)
	}
	type digest struct {
		ids   []int64
		lines []string
	}
	by := map[int64]*digest{}
	var pib, id int64
	var text string
	if _, err := pgx.ForEachRow(rows, []any{&pib, &id, &text}, func() error {
		d := by[pib]
		if d == nil {
			d = &digest{}
			by[pib] = d
		}
		d.ids = append(d.ids, id)
		d.lines = append(d.lines, "- "+cut(text, mailCut))
		return nil
	}); err != nil {
		return fmt.Errorf("digest: %w", err)
	}
	for pib, d := range by {
		subject, body := s.mail(d.lines)
		if err := s.Send(to[pib], subject, body); err != nil {
			emailsTotal.WithLabelValues("failed").Inc()
			slog.Error("alert digest not mailed", "pib", pib, "err", err)
			// A relay down or refusing fails every mail alike: one 10 s dial a minute, not one per Pib.
			// The rest wait for the next call (map order varies, so one bad address starves nobody).
			break
		}
		emailsTotal.WithLabelValues("sent").Inc()
		if _, err := s.db.Exec(ctx, "UPDATE alerts SET emailed_at = $2 WHERE id = ANY($1)", d.ids, now); err != nil {
			return fmt.Errorf("digest: %w", err)
		}
	}
	return nil
}

// mail is a digest's subject and plain-text body.
func (s *Service) mail(lines []string) (subject, body string) {
	n := fmt.Sprintf("%d unread alert", len(lines))
	if len(lines) > 1 {
		n += "s"
	}
	return "PPPPv3: " + n, fmt.Sprintf("You have %s on PPPPv3:\n\n%s\n\nRead them: %s/alerts\n\n"+
		"You get these because email alerts are on. Turn them off in Settings: %s/settings\n",
		n, strings.Join(lines, "\n"), s.Link, s.Link)
}

// cut keeps the first n runes of s, marking a cut with an ellipsis.
func cut(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

// Loop mails digests every minute and prunes every hour until ctx ends.
func (s *Service) Loop(ctx context.Context) {
	minute, hour := time.NewTicker(time.Minute), time.NewTicker(time.Hour)
	defer minute.Stop()
	defer hour.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-minute.C:
			if err := s.Digest(ctx); err != nil {
				slog.Error("alerts", "err", err)
			}
		case <-hour.C:
			if err := s.Prune(ctx); err != nil {
				slog.Error("alerts", "err", err)
			}
		}
	}
}
