// Package app is the composition root: it builds each role from its config and the domain modules.
// It is the only package that knows every other one; nothing imports it but cmd/pppp3.
package app

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/png"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/alerts"
	"github.com/tomassirio/PPPPv3/backend/internal/auth"
	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/chat"
	"github.com/tomassirio/PPPPv3/backend/internal/dex"
	"github.com/tomassirio/PPPPv3/backend/internal/feed"
	"github.com/tomassirio/PPPPv3/backend/internal/fleet"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/gen4"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/guide"
	"github.com/tomassirio/PPPPv3/backend/internal/help"
	"github.com/tomassirio/PPPPv3/backend/internal/link"
	"github.com/tomassirio/PPPPv3/backend/internal/mentor"
	"github.com/tomassirio/PPPPv3/backend/internal/nuzlocke"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/config"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/live"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/postgres"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
	"github.com/tomassirio/PPPPv3/backend/internal/report"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/score"
	"github.com/tomassirio/PPPPv3/backend/internal/turf"
	"github.com/tomassirio/PPPPv3/backend/internal/veterans"
	"github.com/tomassirio/PPPPv3/backend/internal/watch"
	"github.com/tomassirio/PPPPv3/backend/migrations"
)

// RunBrain serves the web side until ctx ends.
func RunBrain(ctx context.Context, cfg config.Config, version string) error {
	db, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("postgres: %w", err)
	}
	defer db.Close()
	if err := postgres.Migrate(ctx, db, migrations.FS); err != nil {
		return err
	}
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	defer rdb.Close()

	guideSvc, err := guide.New(rdb, cfg.WhatNowStuck)
	if err != nil {
		return err
	}
	pibsSvc := pibs.New(db)
	cartsSvc, err := carts.New(db, cfg.DataDir)
	if err != nil {
		return err
	}
	runsSvc := runs.New(db, cartsSvc, pibsSvc)
	if old, err := runsSvc.Archived(ctx); err != nil { // one run per Pib: the others' files to <data>/archive
		return fmt.Errorf("archived runs: %w", err)
	} else if err := archive(cfg.DataDir, old); err != nil {
		slog.Error("archived runs' files not moved", "err", err) // the next start tries again
	}
	if err := turf.SetTick(cfg.TurfTick, cfg.TurfTZ); err != nil {
		return err
	}
	if err := turf.SetSeasons(cfg.Seasons, cfg.SeasonStart, cfg.SeasonTicks, cfg.SeasonCycle, cfg.SeasonNewCycle); err != nil {
		return err
	}
	if err := turf.SetJackpots(cfg.SeasonJackpots); err != nil {
		return err
	}
	hub := live.New()
	mailer := alerts.Mailer{On: cfg.MailEnabled, Host: cfg.MailHost, Port: cfg.MailPort,
		Username: cfg.MailUsername, Password: cfg.MailPassword, From: cfg.MailFrom}
	go mailer.LogCheck() // the start check: logs, never stops the brain
	alertsSvc := alerts.New(db, pibsSvc, hub.Send)
	alertsSvc.Send, alertsSvc.Link, alertsSvc.Every, alertsSvc.Retention = mailer.Send, cfg.PublicURL, cfg.MailEvery, cfg.AlertsRetention
	if err := alertsSvc.LoadPushKey(ctx); err != nil {
		return err
	}
	go alertsSvc.Loop(ctx)
	scoreSvc := score.New(db, runsSvc, pibsSvc)
	scoreSvc.DayStart, scoreSvc.WeekStart, scoreSvc.Online = turf.LastTick, turf.WeekStart, hub.Online // daily caps reset at the tick
	scoreSvc.BaseTotals = baseTotals(cartsSvc)
	scoreSvc.OnTitle = func(pib int64, title, grade string) { // a toast on the Pib's open tabs, and the bell
		hub.Send(pib, map[string]string{"t": "title", "title": title, "grade": grade})
		if _, err := alertsSvc.Add(ctx, pib, alerts.Tier, tierText(title, grade), grade); err != nil {
			slog.Error("tier alert", "pib", pib, "err", err)
		}
	}
	turfLoc, err := time.LoadLocation(cfg.TurfTZ) // SetTick checked it
	if err != nil {
		return err
	}
	mentorSvc := mentor.New(db, runsSvc, pibsSvc, turfLoc) // a mentor's week starts Monday 00:00 there
	mentorSvc.Bonus, mentorSvc.Alert, scoreSvc.Mentors = scoreSvc.MentorBonus, mentorAlert(alertsSvc), mentorsOf(mentorSvc)
	turfSvc := turf.New(db, runsSvc, pibsSvc)
	runsSvc.Strength, turfSvc.Scores, scoreSvc.TurfOf = turfSvc.Strength, scoreSvc.Totals, turfSvc.Totals
	turfSvc.OnFlip = flipAlerts(runsSvc, alertsSvc) // "Aqua took Route 104" to the side that held it
	consoles := fleet.New()
	prometheus.MustRegister(consoles.Collectors()...)
	prometheus.MustRegister(events.Collector(db, rdb))
	turfSvc.Weather = cfg.TurfWeather
	feedSvc := feed.New(db)
	runsSvc.Played = func(ctx context.Context, run int64) (bool, error) {
		_, err := feedSvc.Progress(ctx, run)
		if errors.Is(err, feed.ErrNotFound) {
			return false, nil
		}
		return err == nil, err
	}
	dexSvc := dex.New(db, runsSvc, pibsSvc, cartsSvc)
	dexSvc.Tiers = func(ctx context.Context) (t [387]dex.Tier) {
		for i, x := range scoreSvc.Tiers(ctx) {
			t[i] = dex.Tier{Letter: x.Letter, Points: x.Pts}
		}
		return t
	}
	dexSvc.OnFirst = func(f dex.First) { // a server-first catch: a toast for everyone on the site
		hub.Broadcast(map[string]any{"t": "dex_first", "pib": f.Pib, "name": f.Name, "side": f.Side,
			"species": f.Species, "speciesName": f.SpeciesName})
	}
	groundSvc := ground.New(hub.Send, cartsSvc)
	scenery := &towns{carts: cartsSvc}
	notesSvc := ground.NewNotes(db, groundSvc, cartsSvc, cfg.NotesPerPib, cfg.NotesRetention)
	groundSvc.OnEnter(notesSvc.Enter) // a Pib shown a map gets its notes
	bordersSvc := ground.NewBorders(groundSvc, cartsSvc)
	groundSvc.OnEnter(bordersSvc.Enter)               // and, on a held zone's town or route, its walkable outline
	turfSvc.OnLooks = func(looks map[string]string) { // zone looks: the tint in the games (and turf weather, if on), the borders on /play
		consoles.SetLooks(looks)
		bordersSvc.SetLooks(looks)
	}
	if err := turfSvc.Looks(ctx); err != nil {
		return fmt.Errorf("turf: %w", err)
	}
	marksSvc, err := ground.NewMarks(groundSvc, rdb, cfg.DataDir, ground.Limits{StainsFor: cfg.StainsFor, StainsPerPib: cfg.StainsPerPib,
		FootprintsFor: cfg.FootprintsFor, StepsFor: cfg.StepsFor, StepsPerMap: cfg.StepsPerMap})
	if err != nil {
		return fmt.Errorf("marks: %w", err)
	}
	marksSvc.OnAlert = func(ctx context.Context, pib int64, kind, text, ref string) { // a reaction to your stain
		if _, err := alertsSvc.Add(ctx, pib, alerts.Kind(kind), text, ref); err != nil {
			slog.Error("stain alert not added", "pib", pib, "err", err)
		}
	}
	reportSvc := report.New(db, runsSvc, pibsSvc)
	reportSvc.Tick, reportSvc.NextTick, reportSvc.Night = turfSvc.Latest, turf.NextTick, night(turfSvc)
	reportSvc.Firsts, reportSvc.Standing = firsts(dexSvc), standing(scoreSvc)
	reportSvc.Seasons, reportSvc.SeasonAt, reportSvc.Earned, reportSvc.MVPs = seasonsOf(turfSvc), seasonAt, turfSvc.Earned, mvps(turfSvc) // the season finale and prizes
	reportSvc.Podium, reportSvc.ServerFirsts, reportSvc.Holders = podium(turfSvc), serverFirsts(scoreSvc), holders(scoreSvc)              // the Hall of Fame
	give := gifts(runsSvc.ByID, reportSvc, mentorSvc, giftInto(consoles), hub.Send)                                                       // claimed rewards, prizes and mentors' gifts into the PCs
	chatSvc := chat.New(db, rdb, pibsSvc, runsSvc, chat.Limits{MaxLen: cfg.ChatMaxLen, Every: cfg.ChatEvery,
		MassEvery: cfg.MassMentionEvery, Retention: cfg.ChatRetention})
	chatSvc.Send, chatSvc.Online, chatSvc.Near = hub.Send, hub.Online, groundSvc.Near // lines out on /ws/live; say reaches the map
	chatSvc.OnPing = mentionAlerts(alertsSvc)                                         // DMs and mentions ring the bell
	// Achievements: counted from every module, checked after each report (score.Record), the tick
	// and a good note; unlocks ring the bell, gold ones post on Everyone.
	scoreSvc.Counts = counts(runsSvc, feedSvc, turfSvc, reportSvc, notesSvc)
	scoreSvc.OnUnlock = unlocks(pibsSvc, alertsSvc, chatSvc)
	// Team watch: the wall, the daily spy (picked after the tick; spy streams end with it), the
	// consoles' last frames.
	watchSvc := watch.New(db, rdb, runsSvc, pibsSvc)
	watchSvc.On, watchSvc.Tick, watchSvc.Played = cfg.Spy, latestTick(turfSvc), feedSvc.Played
	watchSvc.Announce, watchSvc.Playing, watchSvc.Intel = chatSvc.AnnounceTeam, consoles.Playing, intel(feedSvc, turfSvc, scoreSvc.Card, turfSvc.Map)
	consoles.OnStill = stills(ctx, watchSvc)
	// Help me: a Rookie's request rings the side's bells; teammates' marks go to the Rookie's tabs.
	helpSvc := help.New(rdb, runsSvc, pibsSvc)
	helpSvc.Zone, helpSvc.Alert, helpSvc.Send, helpSvc.Mentors = helpZone(feedSvc), helpAlert(alertsSvc), hub.Send, mentorSvc.MentorIDs
	watchSvc.Help = helpSvc.OpenMany // the wall's "Needs help"
	// ev:social: chat lines and notes through their readers; stains' reactions kept as the record.
	chatSvc.Social, chatSvc.Admin, notesSvc.Social = writer(db, rdb, evSocial, "chat"), writer(db, rdb, evAdmin, "chat"), writer(db, rdb, evSocial, "notes")
	marksSvc.Record = keep(rdb, evSocial)
	// ev:world: the clock appends each tick, then (once turf applied it) the handicap and the tick's
	// achievement check, and the spy targets; a brain that starts after a tick catches up, once.
	clock := newWorld(db, rdb, turfSvc)
	clock.who = whosOf(scoreSvc, runsSvc.Current) // the tick's achievement check, as the tick saw it
	if cfg.Spy {
		clock.spy = watchSvc.Choose
	}
	turfSvc.Clock = clock.force // the dev tools' ticks too
	linkSvc := link.New(link.Deps{
		LinkStart:        consoles.LinkStart,
		LinkStop:         consoles.LinkStop,
		LinkStopPib:      consoles.LinkStopPib,
		Dig:              consoles.Dig,
		StartInvasion:    consoles.StartInvasionBattle,
		OnCooldownChange: groundSvc.RefreshAll,
		Profile: func(pib int64) (gen3.Game, string, string, []gen3.Mon) {
			gender := groundSvc.GenderOf(pib)
			var sprite string
			if p, err := pibsSvc.ByID(ctx, pib); err == nil {
				sprite = p.Sprite
			}
			r, err := runsSvc.Current(ctx, pib)
			if err != nil {
				return "", gender, sprite, nil
			}
			var party []gen3.Mon
			if p, err := feedSvc.Progress(ctx, r.ID); err == nil {
				party = p.Party
			}
			return gen3.Game(r.Game), gender, sprite, party
		},
		AwardInvasion: invasionWon(rdb, runsSvc.Current, scoreSvc.WhoOf), // ev:link: turf's reader pays it, toasts it
		Record:        keep(rdb, evLink),
		Standing: func(pib int64) (link.Spot, bool) {
			sp, ok := groundSvc.Standing(pib)
			if !ok {
				return link.Spot{}, false
			}
			return link.Spot{Map: sp.Map, Group: sp.Group, Num: sp.Num, X: sp.X, Y: sp.Y, Handle: sp.Who.Handle, Side: sp.Who.Side, Game: sp.Who.Game}, true
		},
		Locate: func(pib int64) (link.Spot, bool, bool) {
			sp, free, ok := groundSvc.Locate(pib)
			if !ok {
				return link.Spot{}, false, false
			}
			return link.Spot{Map: sp.Map, Group: sp.Group, Num: sp.Num, X: sp.X, Y: sp.Y, Handle: sp.Who.Handle, Side: sp.Who.Side, Game: sp.Who.Game}, free, true
		},
		Send:      hub.Send,
		Online:    hub.Online,
		Broadcast: hub.Broadcast,
		Handle: func(pib int64) string {
			p, err := pibsSvc.ByID(ctx, pib)
			if err != nil {
				return ""
			}
			return p.Handle
		},
		Side: func(pib int64) string {
			r, err := runsSvc.Current(ctx, pib)
			if err != nil {
				return ""
			}
			return string(r.Side)
		},
	})
	groundSvc.CooldownUntil = linkSvc.CooldownUntil
	// Game clear and the Nuzlocke rules: each report of an active run.
	nuzSvc, nuzWorld := nuzlocke.New(db), nuzlockeWorld(cartsSvc)
	rec := record(rdb)
	nuzBox := newMailbox[nuzlocke.Result]() // ev:game's Nuzlocke reader's results, for the hook
	// Reports go to ev:game; feed, turf, score, the Pokédex and the veterans' milestones are its
	// projections; veterans' rewards are delivered with the gifts.
	glog := newGameLog(rdb)
	glog.who = func(ctx context.Context, r runs.Run) (score.Who, error) { return scoreSvc.WhoOf(ctx, r, false) } // the readers read no other module
	glog.invaded = linkSvc.Battling                                                                              // the Nuzlocke rules spare an invasion's faints
	vetSvc := veterans.New(db)
	pibUUIDs(db)                                                  // every event about a Pib carries its uuid
	wire(db, rdb, pibsSvc, runsSvc, reportSvc, mentorSvc, vetSvc) // site actions to ev:player, writes into games to ev:delivery
	dexSvc.Known = vetSvc.Species                                 // veterans' species show their sprites before anyone sees them
	scoreSvc.Veterans = vetSvc.Veterans                           // the v2 veteran tag on the board and the card
	vx := vets{trust: func(pib, run int64) {
		if err := glog.imported(context.Background(), time.Now(), pib, run); err != nil {
			slog.Error("veterans: dex_import not appended: the report may be dropped as torn", "run", run, "err", err)
		}
	}, run: runsSvc.ByID, pib: pibsSvc.ByID, svc: vetSvc, mon: consoles.GiftVet, dex: consoles.GiftDex, toast: consoles.Notify, send: hub.Send}
	vDeliver := vetDeliver(vx)
	giveAll := func(run int64) {
		give(run)
		if r, err := runsSvc.ByID(context.Background(), run); err == nil && r.Active {
			vDeliver(r.PibID, run)
		}
	}
	inked := func(ctx context.Context) (map[runs.Side]float64, error) { // points landed: a zone may have become contested, or stopped
		if err := turfSvc.Looks(ctx); err != nil {
			slog.Error("zone looks after points", "err", err)
		}
		return turfSvc.LiveShare(ctx)
	}
	fx := effects{toast: consoles.Notify, send: hub.Send, inked: inkBar(2*time.Second, inked, hub.Broadcast),
		tick: func(ctx context.Context, flips []turf.Flip) { // after a tick: "Aqua took Route 104" to the side that held it
			for _, f := range flips {
				for _, z := range gen3.Zones {
					if z.ID == f.Zone {
						turfSvc.OnFlip(ctx, z, f.From, f.To)
					}
				}
			}
			if err := turfSvc.Looks(ctx); err != nil {
				slog.Error("zone looks after the tick", "err", err)
			}
			clock.nudge() // the handicap, the achievements and the spy follow
		},
		spy: func(ctx context.Context, targets map[runs.Side]int64) {
			if err := watchSvc.Tell(ctx, targets); err != nil {
				slog.Error("spy targets not announced", "err", err)
			}
			consoles.EndSpies()
		}}
	// The readers' own Redis client: each parks a connection in a blocking XREAD, so they get one
	// each (and their walk-backs, in the same goroutine) apart from the pool sessions, rate limits
	// and presence use.
	evr := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr, PoolSize: len(replayTables) + 4})
	defer evr.Close()
	readers := append(projections(evr, feedSvc, turfSvc, scoreSvc, dexSvc, vetSvc, nuzReader{svc: nuzSvc, world: nuzWorld, box: nuzBox}, fx), playerReaders()...)
	for _, r := range append(readers, socialReaders()...) {
		r.Archive = eventsDir(cfg.DataDir)
		if err := r.Ensure(ctx, db, evr); err != nil { // before anything appends: a Late reader's genesis is now
			return fmt.Errorf("events: %s: %w", r.Name, err)
		}
		go r.Run(ctx, db, evr)
	}
	go func() { // ev:player: once the pibs reader is through what came before (a first start reads ev:game's past)
		for ctx.Err() == nil {
			err := pibsSvc.SeedAdmins(ctx, cfg.Admins)
			if err == nil {
				return
			}
			slog.Warn("admins not seeded yet: trying again", "err", err)
			time.Sleep(5 * time.Second)
		}
	}()
	go clock.loop(ctx)
	names := battleNames(cartsSvc)
	tierOf := func(ctx context.Context, d uint16) string {
		t := scoreSvc.Tiers(ctx)
		return t.Of(d).Letter
	}
	battle, battleUp, clearBattle := battleLive(runsSvc.ByID, pibsSvc.ByID, names, tierOf, func(ctx context.Context, side runs.Side, d uint16) bool {
		c, err := dexSvc.SideCaught(ctx, side, d)
		return err != nil || c
	}, hub.Send)
	learnHook, learnUp := learnLive(runsSvc.ByID, names, hub.Send)
	onLearn := learnQueue(ctx, learnHook)
	consoles.OnLearn = onLearn
	pushParty, clearParty := partyLive(hub.Send)
	nuzHook, _ := nuzlockeHook(rules{run: runsSvc.ByID, pib: pibsSvc.ByID, clear: runsSvc.Clear, end: runsSvc.End,
		alert: alertsSvc.Add, world: nuzWorld, write: consoles.Nuzlocke, giveDitto: consoles.GiftHMDitto,
		endGame: func(pib int64) error {
			clearBattle(pib)
			onLearn(pib, 0, gen3.MoveLearn{})
			return consoles.End(pib)
		},
		toast: consoles.Notify, send: hub.Send, invaded: linkSvc.Battling, block: catchBlock(consoles.CatchBlock, rec), svc: nuzSvc,
		retry: 3 * time.Second, attempts: 10, record: rec,
		step: func(ctx context.Context, id string) (nuzlocke.Result, bool) {
			if id == "" {
				return nuzlocke.Result{}, false
			}
			ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
			defer cancel()
			return nuzBox.take(ctx, id)
		}})
	consoles.OnProgress = recorder(ctx, glog, runsSvc.ByID, marks(marksSvc, runsSvc.ByID, wipeOf(nuzSvc.Graveyard)), both(whatNow(guideSvc, runsSvc.ByID, hub.Send), linkReady(runsSvc.ByID, linkSvc.Observe)),
		battle, pushParty, nuzHook, giveAll)
	go groundSvc.Loop(ctx)
	go chatSvc.Loop(ctx)
	go marksSvc.Loop(ctx)
	consoles.OnReplay = replays(marksSvc) // a blackout's last 5 s, on its stain
	secret, local := cfg.WorkerSecret, make(chan error, 1)
	if secret == "" { // local dev: one worker in this process, over the same link
		secret = rand.Text()
		slog.Warn("PPPP_WORKER_SECRET is empty: consoles run in the brain's process")
		go func() { local <- work(ctx, cfg, secret) }()
	} else {
		local <- nil
	}
	a := auth.New(auth.NewSessions(rdb, 30*24*time.Hour), pibsSvc, strings.HasPrefix(cfg.PublicURL, "https://"))
	var google *auth.Google
	if cfg.GoogleClientID != "" {
		if google, err = auth.NewGoogle(ctx, cfg.GoogleClientID, cfg.GoogleClientSecret,
			cfg.PublicURL+googleCallback); err != nil {
			return fmt.Errorf("google: %w", err)
		}
	} else {
		slog.Warn("PPPP_GOOGLE_CLIENT_ID is empty: Google sign-in is off")
	}
	if cfg.DevLogin {
		slog.Warn("PPPP_DEV_LOGIN is on: anyone can sign in as anyone")
	}
	if g := gateOf(cfg); g.on {
		slog.Warn("PPPP_COMING_SOON is on: only admins get in", "closed", g.isClosed(), "launch_at", g.launchAt())
	}
	if cfg.DevTools {
		slog.Warn("PPPP_DEV_TOOLS is on: /api/v1/dev puts fake Pibs on the map. NEVER IN PRODUCTION")
	}

	hover := hoverLive(hub.Send)
	consoles.OnWhere = func(pib int64, w gen3.Where) {
		hover(pib, w.Hover)
		if _, ok := cartsSvc.Followers(); !ok {
			w.Buddy = 0 // nothing to draw it with: nobody walks behind anyone
		}
		groundSvc.Move(pib, w)
		linkSvc.ObserveWhere(pib, w.OW, w.BattleOutcome)
	}

	mux := routes(handlers{
		auth:         a,
		signIn:       auth.Handlers{Auth: a, Pibs: pibsSvc, Google: google, DevLogin: cfg.DevLogin, Closed: gateOf(cfg).isClosed},
		pibs:         pibs.AdminHandlers{S: pibsSvc, PibOf: pibOf},
		adminPlayers: adminPlayers{db: db, online: hub.Online, devTools: cfg.DevTools},
		startOver: startOver{runs: runsSvc, log: glog, forget: nuzSvc.Forget, send: hub.Send,
			wait: func(ctx context.Context, reader, id string) error { return events.Wait(ctx, db, reader, evGame, id) },
			end: func(pib int64) error {
				clearBattle(pib)
				onLearn(pib, 0, gen3.MoveLearn{})
				consoles.LinkStopPib(pib)
				return consoles.End(pib)
			}}.ServeHTTP,
		audit:   audited(rdb),
		history: history{db: db, rdb: rdb, cfg: cfg},
		carts:   carts.Handlers{S: cartsSvc},
		runs: runs.Handlers{S: runsSvc, PibOf: pibOf, OnStart: func(t runs.Tone) {
			hub.Broadcast(map[string]any{"t": "tone", "pib": t.Pib, "handle": t.Handle, "name": t.Name, "side": t.Side, "tone": t.Tone})
		}},
		feed: feed.Handlers{S: feedSvc, RunOf: func(ctx context.Context) (int64, bool) {
			r, err := runsSvc.Current(ctx, pibOf(ctx))
			return r.ID, err == nil
		}},
		party: partyCards(pibOf, func(ctx context.Context, pib int64) (int64, error) {
			r, err := runsSvc.Current(ctx, pib)
			return r.CartridgeID, err
		}, consoles.PartyDetails, names, tierOf),
		sendOut: sendOut(pibOf, consoles.Switch),
		turf:    turf.Handlers{S: turfSvc, PibOf: pibOf, Region: picture(cartsSvc, "the region map", gen3.RegionMap), Stone: picture(cartsSvc, "a gravestone", gen3.Gravestone), Scene: scenes(cartsSvc)},
		score:   score.Handlers{S: scoreSvc, PibOf: pibOf},
		dex:     dex.Handlers{S: dexSvc, PibOf: pibOf},
		play: fleet.Handlers{F: consoles, CartOf: func(ctx context.Context) (fleet.Cart, error) {
			me, _ := auth.Current(ctx)
			cart, run, err := cartOf(ctx, runsSvc, cartsSvc, me.ID, me.Sprite, me.Mode == "nuzlocke")
			if err == nil { // the play socket opens: ground learns who this Pib's ghost is
				groundSvc.Playing(me.ID, ground.Who{Handle: me.Handle, Side: string(run.Side), Game: cart.Game, Sprite: me.Sprite})
			}
			if res, ok := nuzSvc.Last(run.ID); err == nil && ok && me.Mode == "nuzlocke" && run.ClearedAt == nil {
				w := gen3.CatchBlockWrite(res.Used, res.Allow) // a new placement starts with it (the hook sends changes)
				cart.Block = &w
			}
			return cart, err
		}, Secret: secret, MayWatch: func(ctx context.Context, pib int64) (bool, bool, error) {
			if meOf(ctx).Role == pibs.RoleAdmin { // admins watch anyone, never as a spy
				return true, false, nil
			}
			return watchSvc.May(ctx, pibOf(ctx), pib)
		}, Ground: groundSvc.Watch, OnReset: func(ctx context.Context, c fleet.Cart) { // the card's party was the game before the power cycle
			// ponytail: the card may ask before feed's reader applied it (milliseconds); wait for the
			// reader's offset here if a stale party ever shows.
			if err := glog.reset(ctx, time.Now(), c.PibID, c.RunID); err != nil {
				slog.Error("reset: party not cleared", "run", c.RunID, "err", err)
			}
			clearParty(c.RunID)
			clearBattle(c.PibID)
			onLearn(c.PibID, 0, gen3.MoveLearn{})
			hub.Send(c.PibID, map[string]any{"t": "party"})
		}},
		watch:  watch.Handlers{S: watchSvc, PibOf: pibOf, Admin: func(ctx context.Context) bool { return meOf(ctx).Role == pibs.RoleAdmin }},
		help:   help.Handlers{S: helpSvc, PibOf: pibOf},
		mentor: mentor.Handlers{S: mentorSvc, PibOf: pibOf},
		veterans: veterans.Handlers{S: vetSvc, Names: vetNames(cartsSvc),
			Me: func(ctx context.Context) (int64, string) { p := meOf(ctx); return p.ID, p.Email },
			RunOf: func(ctx context.Context, pib int64) (int64, bool) {
				r, err := runsSvc.Current(ctx, pib)
				return r.ID, err == nil
			},
			Deliver: func(pib, run int64) { go vDeliver(pib, run) }},
		nuzlocke: nuzlocke.Handlers{S: nuzSvc, Runs: runsSvc, World: nuzWorld, PibOf: pibOf,
			Far: func(ctx context.Context, run int64) (nuzlocke.Far, error) {
				p, err := feedSvc.Progress(ctx, run)
				if err != nil {
					return nuzlocke.Far{}, nil // no report ever: nothing to show
				}
				return nuzlocke.Far{Badges: p.Badges, DexOwned: p.DexOwned, PlaySeconds: p.PlaySeconds}, nil
			},
			Where: func(ctx context.Context, run int64) (int8, int8, bool) {
				p, err := feedSvc.Progress(ctx, run)
				return int8(p.MapGroup), int8(p.MapNum), err == nil
			}},
		link: link.Handlers{S: linkSvc, PibOf: pibOf},
		live: hub.Handler(pibOf, hello(runsSvc, groundSvc, cfg.ChatMaxLen, guideSvc.Last, battleUp, learnUp)),
		chat: chat.Handlers{S: chatSvc, Me: meOf},
		me: pibs.Handlers{
			S:     pibsSvc,
			PibOf: pibOf,
			OnAdvice: func(pib int64, on bool) {
				if !on { // mid-battle: the panel goes now
					hub.Send(pib, battleOff)
				}
			},
			ValidateSprite: func(ctx context.Context, pib int64, sprite string) error {
				if sprite == "" {
					return nil
				}
				run, err := runsSvc.Current(ctx, pib)
				if errors.Is(err, runs.ErrNoRun) {
					return errors.New("start a run before choosing a sprite")
				}
				if err != nil {
					return err
				}
				if !gen3.ValidSprite(gen3.Game(run.Game), sprite) {
					return errors.New("unknown sprite for your game")
				}
				return nil
			},
			OnSprite: func(ctx context.Context, pib int64, sprite string) {
				groundSvc.SetSprite(pib, sprite)
				// The running game takes the new sprite in place: unsaved progress (the intro) stays.
				p, err := pibsSvc.ByID(ctx, pib)
				if err != nil {
					slog.Warn("sprite recart", "pib", pib, "err", err)
					return
				}
				cart, _, err := cartOf(ctx, runsSvc, cartsSvc, pib, sprite, p.Mode == "nuzlocke") // the same patches as a boot: the Nuzlocke ones stay
				if err == nil {
					err = consoles.Recart(cart)
				}
				if err == nil || errors.Is(err, fleet.ErrNoCart) {
					return
				}
				slog.Warn("sprite recart", "pib", pib, "err", err)
				if err := consoles.End(pib); err != nil { // a state, then the next Watch boots the new sprite
					slog.Warn("sprite console end", "pib", pib, "err", err)
				}
			},
		},
		ground: ground.Handlers{S: groundSvc, N: notesSvc, M: marksSvc, PibOf: pibOf, Admin: isAdmin,
			SideOf: func(ctx context.Context, pib int64) string {
				r, err := runsSvc.Current(ctx, pib)
				if err != nil {
					return "" // no run (or a failed read): no footprints shown
				}
				return string(r.Side)
			},
		},
		alerts:     alerts.Handlers{S: alertsSvc, PibOf: pibOf},
		report:     report.Handlers{S: reportSvc, PibOf: pibOf, Dev: cfg.DevTools},
		frames:     windowFrames(cartsSvc),
		music:      musicHandler(ctx, cartsSvc, cfg.DataDir),
		musicScore: musicScoreHandler(cartsSvc),
		cry:        cryHandler(cartsSvc),
		emotes:     emotes(cartsSvc),
		follower:   follower(cartsSvc),
		fleet: fleet.AdminHandlers{F: consoles,
			RunOf: func(ctx context.Context, pib int64) (int64, error) {
				r, err := runsSvc.Current(ctx, pib)
				if errors.Is(err, runs.ErrNoRun) {
					return 0, fleet.ErrNoCart
				}
				return r.ID, err
			},
			NameOf: func(ctx context.Context, pib int64) string {
				p, _ := pibsSvc.ByID(ctx, pib) // ponytail: one query per console, a batch when the list is long
				return p.Name
			},
		},
		system:      system{version: version, db: db, rdb: rdb},
		balance:     balance{runs: runsSvc, turf: turfSvc, consoles: consoles, online: hub.Online},
		pulse:       pulse{turf: turfSvc, runs: runsSvc, pibs: pibsSvc, feed: feedSvc, gender: groundSvc.GenderOf, ground: scenery.ground, gate: gateOf(cfg)},
		publicScene: scenery.ServeHTTP,
		gate:        gateOf(cfg),
		devTools:    cfg.DevTools,
	})

	// Cross-site requests that change things are refused (Sec-Fetch-Site / Origin): the CSRF guard.
	handler := http.NewCrossOriginProtection().Handler(a.Middleware(mux))
	srv := &http.Server{Addr: cfg.Addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	slog.Info("brain listening", "addr", cfg.Addr, "version", version)
	err = srv.ListenAndServe()
	stop, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	consoles.Stop(stop) // workers park their consoles
	if werr := <-local; werr != nil {
		slog.Error("in-process worker", "err", werr)
	}
	if !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// recorder appends each report of an active run to ev:game off the consoles' path (a game never
// waits on Redis), stamped with when the brain got it; feed, turf, score and the Pokédex read it from
// there. A full queue drops the update (the next one, at most 30 s later, carries the snapshot; its
// events are lost). Then the live side effects: rules has the game clear and the Nuzlocke rules,
// marks the report (stains, footprints), What now? the step, battle advice the battle, and give, in
// its own goroutine (it waits on the worker), delivers the run's Pib's claimed gifts.
// partyLive pushes a run's live party over /ws/live whenever it changes (HP, level, species, order).
func partyLive(send func(int64, any)) (push func(run, pib int64, party []gen3.Mon), clear func(run int64)) {
	var mu sync.Mutex
	last := map[int64][]gen3.Mon{}
	push = func(run, pib int64, party []gen3.Mon) {
		mu.Lock()
		prev, seen := last[run]
		same := seen && slices.Equal(prev, party)
		if !same {
			cp := make([]gen3.Mon, len(party))
			copy(cp, party)
			last[run] = cp
		}
		mu.Unlock()
		if !same {
			send(pib, map[string]any{"t": "party", "party": append([]gen3.Mon{}, party...)})
		}
	}
	clear = func(run int64) {
		mu.Lock()
		delete(last, run)
		mu.Unlock()
	}
	return push, clear
}

func recorder(ctx context.Context, log *gameLog, runOf func(context.Context, int64) (runs.Run, error),
	marks func(context.Context, int64, gen3.Snapshot, []gen3.Event, bool), whatNow, advise func(context.Context, int64, gen3.Snapshot),
	party func(int64, int64, []gen3.Mon), rules func(context.Context, int64, gen3.Snapshot, string), give func(run int64)) func(int64, gen3.Snapshot, []gen3.Event, bool) {
	type update struct {
		at     time.Time
		run    int64
		snap   gen3.Snapshot
		events []gen3.Event
		active bool
	}
	q := make(chan update, 256)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case u := <-q:
				wctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				advise(wctx, u.run, u.snap) // first: the foe card is what the player waits on
				r, err := runOf(wctx, u.run)
				id := ""
				switch {
				case err != nil:
					slog.Error("report not appended: run", "run", u.run, "events", len(u.events), "err", err)
				case !r.Active: // an old console of an archived run: it changes nothing
				default:
					if id, err = log.add(wctx, u.at, r, u.snap, u.events, u.active); err != nil {
						slog.Error("report not appended to ev:game", "run", u.run, "events", len(u.events), "err", err)
					}
					shown := u.snap.Party
					if len(u.snap.Lent) > 0 {
						shown = u.snap.Lent // Wally's Zigzagoon alone, while he borrows the party
					}
					party(u.run, r.PibID, shown)
				}
				rules(wctx, u.run, u.snap, id) // before marks: a blackout's stain reads the deaths it stored
				marks(wctx, u.run, u.snap, u.events, u.active)
				whatNow(wctx, u.run, u.snap)
				cancel()
				go give(u.run)
			}
		}
	}()
	return func(run int64, snap gen3.Snapshot, events []gen3.Event, active bool) {
		select {
		case q <- update{time.Now(), run, snap, events, active}:
		default:
			slog.Error("progress queue full: update dropped", "run", run, "events", len(events))
		}
	}
}

// baseTotals reads base-stat totals from the newest cartridge of any game (every revision has the
// same stats); ok false while none is uploaded.
func baseTotals(cs *carts.Service) func(context.Context) ([387]int, bool) {
	return func(ctx context.Context) ([387]int, bool) {
		for _, g := range []carts.Game{carts.GameEmerald, carts.GameRuby, carts.GameSapphire} {
			c, err := cs.ForGame(ctx, g)
			if err != nil {
				continue
			}
			rom, err := cs.Load(ctx, c.ID)
			if err != nil {
				slog.Error("cartridge not loaded for base stats", "cartridge", c.ID, "err", err)
				continue
			}
			if t, ok := gen3.BaseTotals(rom); ok {
				return t, true
			}
		}
		return [387]int{}, false
	}
}

// picture is one of gen3's pictures (the region map, a gravestone) as a PNG from the newest cartridge, Emerald
// first; ok false while none is uploaded. Kept in memory once drawn: never on disk.
func picture(cs *carts.Service, what string, draw func(rom []byte) (*image.Paletted, bool)) func(context.Context) ([]byte, bool) {
	art := cartArt(cs, what, func(rom []byte) ([]*image.Paletted, bool) {
		img, ok := draw(rom)
		return []*image.Paletted{img}, ok
	})
	return func(ctx context.Context) ([]byte, bool) {
		pngs, ok := art(ctx)
		if !ok {
			return nil, false
		}
		return pngs[0], true
	}
}

// follower serves GET /api/v1/followers/{file}: a Pokémon walking (gen4.Follower), <National Dex number>.png.
func follower(cs *carts.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		n, _ := strconv.Atoi(strings.TrimSuffix(r.PathValue("file"), ".png"))
		narc, _ := cs.Followers()
		img, ok := gen4.Follower(narc, n)
		if !ok {
			web.Error(w, http.StatusNotFound, "no such walking Pokémon")
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
		_ = png.Encode(w, img)
	}
}

// emotes serves GET /api/v1/emotes.png (gen3.Emotes).
func emotes(cs *carts.Service) http.HandlerFunc {
	draw := picture(cs, "the emotes", gen3.Emotes)
	return func(w http.ResponseWriter, r *http.Request) {
		b, ok := draw(r.Context())
		if !ok {
			web.Error(w, http.StatusNotFound, "no cartridge to draw it from yet")
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "private, max-age=86400")
		_, _ = w.Write(b)
	}
}

// scenes is a screen of a zone in a look ("", "magma", "aqua") as a PNG from the newest cartridge.
func scenes(cs *carts.Service) func(context.Context, string, string) ([]byte, bool) {
	art := cartArt(cs, "the zones' screens", gen3.Scenes)
	return func(ctx context.Context, zone, look string) ([]byte, bool) {
		i := slices.IndexFunc(gen3.Zones, func(z gen3.Zone) bool { return z.ID == zone })
		j := slices.Index(gen3.SceneLooks, look)
		if i < 0 || j < 0 {
			return nil, false
		}
		pngs, ok := art(ctx)
		if !ok {
			return nil, false
		}
		return pngs[i*len(gen3.SceneLooks)+j], true
	}
}

// towns is every zone's whole map for the signed-out stage, drawn from the newest cartridge, Emerald
// first, when first asked for and then kept in memory: ROM art is never on disk.
type towns struct {
	carts *carts.Service

	mu    sync.Mutex
	rom   []byte
	drawn map[string]town
}

type town struct {
	pngs   [][]byte    // by gen3.SceneLooks
	ground image.Point // for a Pib whose own tile is not known
}

func (t *towns) of(ctx context.Context, zone string) (town, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if v, ok := t.drawn[zone]; ok {
		return v, true
	}
	for _, g := range []carts.Game{carts.GameEmerald, carts.GameRuby, carts.GameSapphire} {
		if t.rom != nil {
			break
		}
		if c, err := t.carts.ForGame(ctx, g); err == nil {
			t.rom, _ = t.carts.Load(ctx, c.ID)
		}
	}
	imgs, ground, ok := gen3.FullScene(t.rom, zone)
	if !ok {
		return town{}, false
	}
	v := town{ground: ground}
	for _, img := range imgs {
		var b bytes.Buffer
		if err := png.Encode(&b, img); err != nil {
			return town{}, false
		}
		v.pngs = append(v.pngs, b.Bytes())
	}
	if t.drawn == nil {
		t.drawn = map[string]town{}
	}
	t.drawn[zone] = v
	return v, true
}

func (t *towns) ground(ctx context.Context, zone string) (image.Point, bool) {
	v, ok := t.of(ctx, zone)
	return v.ground, ok
}

// ServeHTTP serves GET /api/v1/public/scenes/{zone}?look=magma.
func (t *towns) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	look := slices.Index(gen3.SceneLooks, r.URL.Query().Get("look"))
	v, ok := t.of(r.Context(), r.PathValue("zone"))
	if look < 0 || !ok {
		web.Error(w, http.StatusNotFound, "no such picture")
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(v.pngs[look])
}

// cartArt is what draw cuts from the newest cartridge, Emerald first, as PNGs; ok false while no
// cartridge has it. Kept in memory once drawn: ROM art is never on disk.
func cartArt(cs *carts.Service, what string, draw func(rom []byte) ([]*image.Paletted, bool)) func(context.Context) ([][]byte, bool) {
	var mu sync.Mutex
	var cached [][]byte
	return func(ctx context.Context) ([][]byte, bool) {
		mu.Lock()
		defer mu.Unlock()
		if cached != nil {
			return cached, true
		}
		for _, g := range []carts.Game{carts.GameEmerald, carts.GameRuby, carts.GameSapphire} {
			c, err := cs.ForGame(ctx, g)
			if err != nil {
				continue
			}
			rom, err := cs.Load(ctx, c.ID)
			if err != nil {
				slog.Error("cartridge not loaded for "+what, "cartridge", c.ID, "err", err)
				continue
			}
			imgs, ok := draw(rom)
			if !ok {
				continue
			}
			pngs := make([][]byte, len(imgs))
			for i, img := range imgs {
				var b bytes.Buffer
				if err := png.Encode(&b, img); err != nil {
					slog.Error(what, "err", err)
					return nil, false
				}
				pngs[i] = b.Bytes()
			}
			cached = pngs
			return cached, true
		}
		return nil, false
	}
}

// pibOf is the signed-in Pib's id; only used behind auth.Required, where there always is one.
func pibOf(ctx context.Context) int64 {
	p, _ := auth.Current(ctx)
	return p.ID
}

// meOf is the signed-in Pib; only used behind auth.Required.
func meOf(ctx context.Context) pibs.Pib {
	p, _ := auth.Current(ctx)
	return p
}

// cartOf is what the Pib's console boots: their run's cartridge, patched with their chosen sprite
// and, with nicknames (a USOABDNTT Pib) on a run not past the Hall of Fame, the Nuzlocke nickname
// patch and catch block; and the run. SHA1 is computed from the unpatched ROM so save states stay valid across both
// (neither moves memory layout). PatchSprite runs for the default sprite too: see PatchSprite.
func cartOf(ctx context.Context, rs *runs.Service, cs *carts.Service, pib int64, sprite string, nicknames bool) (fleet.Cart, runs.Run, error) {
	run, err := rs.Current(ctx, pib)
	if errors.Is(err, runs.ErrNoRun) {
		return fleet.Cart{}, run, fleet.ErrNoCart
	}
	if err != nil {
		return fleet.Cart{}, run, err
	}
	rom, err := cs.Load(ctx, run.CartridgeID)
	if err != nil {
		return fleet.Cart{}, run, err
	}
	sum := sha1.Sum(rom)
	gen3.PatchSprite(rom, sprite)
	gen3.PatchTeamOutfit(rom, sprite, string(run.Side))
	// Every console: a veteran Pokémon traded anywhere shows its PPPPv1 or PPPPv2 Ribbon.
	if err := gen3.PatchRibbons(rom); err != nil {
		if _, seen := noRibbonPatch.LoadOrStore(run.CartridgeID, true); !seen {
			slog.Warn("veterans' ribbon patch not applied: they show as the Earth and World Ribbons", "cartridge", run.CartridgeID, "err", err)
		}
	}
	if err := gen3.PatchQoL(rom); err != nil {
		if _, seen := noQoLPatch.LoadOrStore(run.CartridgeID, true); !seen {
			slog.Warn("QoL patch not applied", "cartridge", run.CartridgeID, "err", err)
		}
	}
	// Link rooms draw each Pib in their own sprite (the table is filled as the cable plugs).
	if err := gen3.PatchLinkSprites(rom); err != nil && !errors.Is(err, gen3.ErrNoLinkSpritePatch) {
		slog.Warn("link room sprite patch not applied", "cartridge", run.CartridgeID, "err", err)
	}
	// A Pib may trade their only Pokémon (the Cable Club skips the counter's two-Pokémon check).
	if err := gen3.PatchTradeOne(rom); err != nil && !errors.Is(err, gen3.ErrNoTradeOnePatch) {
		slog.Warn("1-for-1 trade patch not applied", "cartridge", run.CartridgeID, "err", err)
	}
	// Emerald's Space Center multi battle counts as beating Maxie and Tabitha (only Emerald has it).
	if err := gen3.PatchSpaceCenter(rom); err != nil && !errors.Is(err, gen3.ErrNoSpaceCenterPatch) {
		slog.Warn("Space Center patch not applied", "cartridge", run.CartridgeID, "err", err)
	}
	// The grunts, admins and bosses talk turf war, as the Pib's side hears it.
	if err := gen3.PatchTeamDialogues(rom, string(run.Side)); err != nil {
		if _, seen := noDialoguePatch.LoadOrStore(fmt.Sprint(run.CartridgeID, run.Side), true); !seen {
			slog.Warn("team dialogue patch not applied", "cartridge", run.CartridgeID, "side", run.Side, "err", err)
		}
	}
	// ponytail: the patch is chosen when the console boots; a run cleared (or a mode changed) mid-session
	// keeps it until the console restarts (park, crash, rollout). The rules themselves stop at once
	// (the hook reads ClearedAt and the mode at each report); restart the console there if it matters.
	// ponytail: the patch is the only thing that makes Pokémon wear a nickname. Unknown revisions get
	// no patch, and R/S Castform and hatched eggs have no prompt to patch: those may keep their
	// species' name. A brain-side check (and write) if players skip names that way.
	// ponytail: an unknown revision gets no catch block either: an illegal catch is only released
	// afterwards (nuzlocke.Step), as on every ROM in the second before the block lands.
	if nicknames {
		if err := gen3.PatchHMDitto(rom); err != nil {
			if _, seen := noHMDittoPatch.LoadOrStore(run.CartridgeID, true); !seen {
				slog.Warn("Nuzlocke HM Ditto patch not applied", "cartridge", run.CartridgeID, "err", err)
			}
		}
	}
	if nicknames && run.ClearedAt == nil { // the rules end at the Hall of Fame
		if err := gen3.PatchNicknames(rom); err != nil {
			if _, seen := noNickPatch.LoadOrStore(run.CartridgeID, true); !seen {
				slog.Warn("Nuzlocke nickname patch not applied: nicknames are not enforced", "cartridge", run.CartridgeID, "err", err)
			}
		}
		if err := gen3.PatchCatchBlock(rom); err != nil {
			if _, seen := noCatchPatch.LoadOrStore(run.CartridgeID, true); !seen {
				slog.Warn("Nuzlocke catch block not applied: illegal catches are only released after", "cartridge", run.CartridgeID, "err", err)
			}
		}
	}
	return fleet.Cart{RunID: run.ID, PibID: pib, Game: gen3.Game(run.Game), ROM: rom, SHA1: hex.EncodeToString(sum[:])}, run, nil
}

// noNickPatch, noCatchPatch, noRibbonPatch, noQoLPatch and noDialoguePatch: cartridges whose patch
// failed, logged once each.
var noNickPatch, noCatchPatch, noHMDittoPatch, noRibbonPatch, noQoLPatch, noDialoguePatch sync.Map

func isAdmin(ctx context.Context) bool {
	p, _ := auth.Current(ctx)
	return p.Role == pibs.RoleAdmin
}

func canPassGate(ctx context.Context) bool {
	p, _ := auth.Current(ctx)
	return p.CanPassGate()
}
