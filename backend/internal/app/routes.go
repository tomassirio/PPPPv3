package app

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/tomassirio/PPPPv3/backend/internal/alerts"
	"github.com/tomassirio/PPPPv3/backend/internal/auth"
	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/chat"
	"github.com/tomassirio/PPPPv3/backend/internal/dex"
	"github.com/tomassirio/PPPPv3/backend/internal/feed"
	"github.com/tomassirio/PPPPv3/backend/internal/fleet"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/help"
	"github.com/tomassirio/PPPPv3/backend/internal/link"
	"github.com/tomassirio/PPPPv3/backend/internal/mentor"
	"github.com/tomassirio/PPPPv3/backend/internal/nuzlocke"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
	"github.com/tomassirio/PPPPv3/backend/internal/report"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/score"
	"github.com/tomassirio/PPPPv3/backend/internal/turf"
	"github.com/tomassirio/PPPPv3/backend/internal/veterans"
	"github.com/tomassirio/PPPPv3/backend/internal/watch"
)

// googleCallback is registered here and given to Google as the redirect URI (PPPP_PUBLIC_URL + it).
const googleCallback = "/api/v1/auth/google/callback"

// workerLink is where workers connect (PPPP_BRAIN_URL + it).
const workerLink = "/internal/worker"

// handlers is everything the route table points at.
type handlers struct {
	auth         *auth.Auth
	signIn       auth.Handlers
	pibs         pibs.AdminHandlers
	adminPlayers adminPlayers
	history      history
	startOver    http.HandlerFunc
	audit        func(kind string, f http.HandlerFunc, values ...string) http.HandlerFunc // ev:admin's record of f
	carts        carts.Handlers
	runs         runs.Handlers
	play         fleet.Handlers
	fleet        fleet.AdminHandlers
	feed         feed.Handlers
	party        http.HandlerFunc // your own party's stat cards, from the running game
	turf         turf.Handlers
	score        score.Handlers
	dex          dex.Handlers
	ground       ground.Handlers
	live         http.HandlerFunc
	chat         chat.Handlers
	me           pibs.Handlers
	alerts       alerts.Handlers
	report       report.Handlers
	watch        watch.Handlers
	help         help.Handlers
	mentor       mentor.Handlers
	veterans     veterans.Handlers
	nuzlocke     nuzlocke.Handlers
	link         link.Handlers
	system       system
	frames       http.HandlerFunc // Settings' window frames, cut from a cartridge
	sendOut      http.HandlerFunc // a party Pokémon sent out from the page
	music        http.HandlerFunc // 1x-speed BGM tracks rendered from cartridges for 4x mode
	cry          http.HandlerFunc // the cry of the legendary on a cartridge's box
	follower     http.HandlerFunc // a Pokémon walking, from HeartGold's sprites
	emotes       http.HandlerFunc // the emotes over a character's head, for the Pokémon walking behind you
	musicScore   http.HandlerFunc // polyphonic note scores for Cinder & Reef menu singing
	gate         gate
	balance      balance
	pulse        pulse
	publicScene  http.HandlerFunc // full-city Hoenn map PNGs for the signed-out backdrop

	devTools bool // PPPP_DEV_TOOLS: the /api/v1/dev routes exist (404 otherwise)
}

// routes is the one table of every URL the brain serves, with the guard each sits behind.
// Modules export plain handlers; no URL is written anywhere else (frontend: src/lib/api.ts).
func routes(h handlers) *http.ServeMux {
	mux := http.NewServeMux()
	open := func(pattern string, f http.HandlerFunc) { mux.HandleFunc(pattern, f) }
	// While the launch gate is closed, signed-in routes (sockets too) are admins only (gate.go).
	signedIn := func(pattern string, f http.HandlerFunc) { mux.Handle(pattern, h.gate.guard(h.auth.Required(f))) }
	admin := func(pattern string, f http.HandlerFunc) { mux.Handle(pattern, h.auth.Admin(f)) }
	if h.audit == nil { // tests
		h.audit = func(_ string, f http.HandlerFunc, _ ...string) http.HandlerFunc { return f }
	}
	if h.publicScene == nil {
		h.publicScene = http.NotFound
	}
	if h.music == nil {
		h.music = http.NotFound
	}
	if h.cry == nil {
		h.cry = http.NotFound
	}
	if h.follower == nil {
		h.follower = http.NotFound
	}
	if h.emotes == nil {
		h.emotes = http.NotFound
	}
	if h.musicScore == nil {
		h.musicScore = http.NotFound
	}

	// Probes and metrics: in-cluster only, nginx proxies just /api and /ws.
	open("GET /healthz", h.system.Health)
	open("GET /readyz", h.system.Ready)
	mux.Handle("GET /metrics", promhttp.Handler())

	open("GET /api/v1/status", h.system.Status)
	open("GET /api/v1/gate", h.gate.Status)                            // {closed, launch_at}: the Coming soon page
	open("GET /api/v1/pulse", h.pulse.Pulse)                           // the war in brief: the signed-out stage
	open("GET /api/v1/public/scenes/{zone}", h.publicScene)            // a whole town, its backdrop
	open("GET /api/v1/public/sprites/{game}/{sheet}", h.ground.Sprite) // the characters walking on it
	open("GET /api/v1/public/mons/{file}", h.dex.Avatar)               // their Pokémon

	// Signing in and out
	open("GET /api/v1/auth/options", h.signIn.Options)
	open("GET /api/v1/auth/google", h.signIn.GoogleStart)
	open("GET "+googleCallback, h.signIn.GoogleCallback)
	open("GET /api/v1/auth/dev", h.signIn.Dev) // 404 unless PPPP_DEV_LOGIN=true
	open("POST /api/v1/auth/logout", h.signIn.Logout)
	signedIn("GET /api/v1/me", h.signIn.Me)

	// Side and game
	signedIn("GET /api/v1/sides", h.runs.Sides)
	signedIn("GET /api/v1/games", h.carts.Games)
	signedIn("GET /api/v1/run", h.runs.Current)
	signedIn("POST /api/v1/run", h.runs.Start)              // {"side": "magma", "game": "emerald"}: when joining; again until a mode is picked
	signedIn("GET /api/v1/run/ended", h.runs.Ended)         // the run that ended (USOABDNTT game over), while there is no other
	signedIn("POST /api/v1/run/again", h.runs.Again)        // after a game over: a new run, same game and side, fresh save
	signedIn("POST /api/v1/run/tier-seen", h.runs.SeenTier) // {"grade": "B"}: the tier-up moment shown up to it; only raises
	signedIn("GET /api/v1/tones", h.runs.Tones)             // [{pib, handle, name, side, tone}]: every active run, for name colours
	signedIn("GET /api/v1/progress", h.feed.Mine)
	signedIn("GET /api/v1/party", h.party) // your own party with stats, IVs, nature and moves, from the running game

	// Turf war
	signedIn("GET /api/v1/turf", h.turf.Map)
	signedIn("GET /api/v1/turf/today", h.turf.Today) // {"used": 41.0, "cap": 60}
	signedIn("GET /api/v1/turf/rules", h.turf.Rules) // the rules' numbers and a worked example for you
	signedIn("GET /api/v1/turf/zones/{id}", h.turf.Zone)
	signedIn("GET /api/v1/turf/region.png", h.turf.RegionPNG)       // the region map, from a cartridge
	signedIn("GET /api/v1/turf/stone.png", h.turf.StonePNG)         // a gravestone of Mt. Pyre's, likewise
	signedIn("GET /api/v1/turf/scenes/{zone}", h.turf.ScenePNG)     // a screen of the zone, ?look=magma|aqua, from a cartridge
	signedIn("GET /api/v1/turf/zones/{id}/today", h.turf.ZoneToday) // {"you", "side"}: since the tick; {"weekYou", "weekSide"}
	signedIn("GET /api/v1/turf/zones/{id}/feed", h.turf.ZoneFeed)   // ?before=<earning id>: 50 older Live lines
	signedIn("GET /api/v1/turf/week", h.turf.YourWeek)              // {added, tipped: [zone ids], days: one per day so far}
	signedIn("GET /api/v1/team", h.turf.Team)
	signedIn("GET /api/v1/team/feed", h.turf.TeamFeed)            // ?before=<earning id>: your side's earnings, 50 a page
	signedIn("GET /api/v1/scoreboard", h.score.Board)             // ?side=magma|aqua&sort=score|week|badges|dex|turf
	signedIn("GET /api/v1/trainers/{pib}", h.score.Card)          // a trainer card
	signedIn("GET /api/v1/trainers/{pib}/points", h.score.Points) // ?before=<award id>: 20 older Recent points
	signedIn("GET /api/v1/achievements", h.score.Achievements)    // ?pib=: every achievement as that Pib has it
	signedIn("GET /api/v1/records/board", h.score.RecordBoard)    // ?id=<record>&side=magma|aqua: the top 50 and your row below them
	signedIn("GET /api/v1/hall", h.report.Hall)                   // the Hall of Fame: seasons, Grand Champions, firsts, record holders

	// The daily report (?day=N&streak=S previews a reward with PPPP_DEV_TOOLS)
	signedIn("GET /api/v1/report", h.report.Report)       // the latest tick's facts and reward; 404 before the first tick
	signedIn("POST /api/v1/report/claim", h.report.Claim) // the reward (and a season's prize) into the PC's queue; 409 once claimed
	signedIn("POST /api/v1/report/pack", h.report.Pick)   // {"pack": id}: a Grand Champion's pack; 409 once picked, 404 without one

	// The Pibs' Pokédex
	signedIn("GET /api/v1/dex", h.dex.List)                          // every species, the firsts, the top first catchers
	signedIn("GET /api/v1/dex/{n}", h.dex.Card)                      // one species by National Dex number
	signedIn("GET /api/v1/dex/sprite/{file}", h.dex.Sprite)          // {file}: 359.png
	signedIn("GET /api/v1/dex/shadow/{file}", h.dex.Shadow)          // the sprite, or its silhouette while unseen
	signedIn("GET /api/v1/dex/icon/{file}", h.dex.Icon)              // any species' party menu icon, two frames of 32x32
	signedIn("GET /api/v1/report/sprite/{file}", h.dex.PublicSprite) // seasonal prize, pack & cover legendaries
	signedIn("GET /api/v1/badge/{file}", h.dex.Badge)                // {file}: 1.png .. 8.png

	// Playing: the Pib's own console (video, audio, input) over a WebSocket
	signedIn("GET /ws/play", h.play.Play)
	signedIn("POST /api/v1/battle/switch", h.sendOut) // {"personality": n} → 204; 409 when the battle has no such choice now
	signedIn("POST /api/v1/console/reset", h.play.Reset)
	signedIn("GET /api/v1/music/{game}/{song}", h.music) // 1x-speed BGM rendered from the cartridge for 4x mode
	signedIn("GET /api/v1/cries/{game}/{cry}", h.cry)
	signedIn("GET /api/v1/cries/{game}/mon/{dex}", h.cry) // a Pokémon's
	signedIn("GET /api/v1/followers/{file}", h.follower)  // {file}: <National Dex number>.png
	signedIn("GET /api/v1/emotes.png", h.emotes)
	signedIn("GET /api/v1/cries/{game}", h.cry)                     // the box legendary's, for the cartridge pick
	signedIn("GET /api/v1/music/{game}/{song}/score", h.musicScore) // polyphonic note score for Cinder & Reef menu singing

	// Cable Club (2–4 player cross-pod GBA link) & Dark Souls-style map invasions
	signedIn("GET /api/v1/link", h.link.State)
	signedIn("POST /api/v1/link/rooms", h.link.CreateRoom) // {"kind": "trade"|"battle"|"multi"|"mix", "maxPlayers": 2..4}
	signedIn("POST /api/v1/link/rooms/{id}/join", h.link.JoinRoom)
	signedIn("POST /api/v1/link/leave", h.link.LeaveRoom)
	signedIn("POST /api/v1/link/start", h.link.StartRoom)
	signedIn("POST /api/v1/link/unplug", h.link.Unplug)
	signedIn("POST /api/v1/link/invites", h.link.Invite)                 // {"to": pib}: into the caller's room
	signedIn("POST /api/v1/link/invites/{id}", h.link.RespondInvite)     // {"accept": true|false}
	signedIn("POST /api/v1/link/invade", h.link.Invade)                  // {"target": pib, "mode": "live"|"ghost"}
	signedIn("POST /api/v1/link/invasions/{id}", h.link.RespondInvasion) // {"accept": true|false}

	// Team watch: your side's screens and today's spy target, read only (403 for anyone else)
	signedIn("GET /api/v1/watch", h.watch.Wall)                // teammates (you left out), then the spy target: online or last seen
	signedIn("GET /api/v1/watch/{pib}/intel", h.watch.Intel)   // {progress, zone, today: {catches, badges, tipped}}
	signedIn("GET /api/v1/watch/{pib}/last.png", h.watch.Last) // the last frame, Last-Modified its time; 404 before one
	signedIn("GET /ws/watch/{pib}", h.play.Watch)              // frames only; closes 4404 offline, 4403 at a new spy target

	// Help me: a Rookie asks their side; teammates tap or draw on their screen while it is open
	signedIn("GET /api/v1/help", h.help.Mine)              // your open request, or null
	signedIn("POST /api/v1/help", h.help.Ask)              // 201 the request; 403 not a Rookie, 409 no run or {error, until} cooling down
	signedIn("DELETE /api/v1/help", h.help.Done)           // 204
	signedIn("POST /api/v1/help/{pib}/marks", h.help.Mark) // {"kind": "tap"|"line", "points": [[x, y]]} (0–1) → 204; 403, 404 none open, 429

	// Mentors and gifts for Rookies
	signedIn("GET /api/v1/mentor", h.mentor.Get)                   // the Mentor panel, or a Rookie's mentors
	signedIn("POST /api/v1/mentor/pupil", h.mentor.Pick)           // {"pib": n} → 200 the view; 403 not a mentor, not a Rookie or other side, 409 full, switched, no run or the Rookie has no run yet
	signedIn("POST /api/v1/mentor/gifts", h.mentor.Send)           // {"gift": "rare-candy"} → 201 the view; 400 no such gift, 409 no pupil, sent already or none left this week
	signedIn("DELETE /api/v1/mentor/mentors/{pib}", h.mentor.Drop) // a Rookie drops a mentor → 204
	// Veterans: v1's and v2's collections and Pokédexes
	signedIn("GET /api/v1/veterans", h.veterans.Get)                       // the page: each source, its locks, party and boxes
	signedIn("GET /api/v1/veterans/me", h.veterans.Who)                    // {"v1", "v2"}: played v1, has a v2 collection (the sidebar's tab)
	signedIn("POST /api/v1/veterans/withdraw", h.veterans.Withdraw)        // {"mon": id} → 200 the page; 404 not yours, 409 locked, an egg, taken or no run
	signedIn("GET /api/v1/nuzlocke", h.nuzlocke.Get)                       // {run, status, unnamed, graves, far, areas, alive}: the current run, else the ended one; 404 never played
	signedIn("GET /api/v1/trainers/{pib}/graveyard", h.nuzlocke.Graveyard) // the Pib's fainted USOABDNTT Pokémon, latest first

	// The site-wide live socket (out only: hello, here) and the character sprite sheets
	signedIn("GET /ws/live", h.live)
	signedIn("GET /api/v1/sprites/{game}/choices", h.ground.SpriteChoices)
	signedIn("GET /api/v1/sprites/{game}/{sheet}", h.ground.Sprite) // {sheet}: <sprite-id>.png

	// The bell and email alerts
	signedIn("GET /api/v1/alerts", h.alerts.List)                 // ?before=<id>: newest first, with the unread count
	signedIn("POST /api/v1/alerts/read", h.alerts.Read)           // {"upTo": id}
	signedIn("PUT /api/v1/me/email-alerts", h.alerts.EmailAlerts) // {"on": true}
	signedIn("PUT /api/v1/me/alerts", h.alerts.AlertsOff)         // {"off": ["flip"]}: the kinds turned off, the rest on
	signedIn("GET /api/v1/push", h.alerts.PushKey)                // {"key": the site's}
	signedIn("POST /api/v1/push", h.alerts.Subscribe)             // a PushSubscription: alerts reach this browser
	signedIn("DELETE /api/v1/push", h.alerts.Unsubscribe)         // {"endpoint": url}

	// Settings' look and the gags (8e, 8f)
	signedIn("GET /api/v1/frames/{n}", h.frames)         // window frame n (1–20), a 24x24 PNG from a cartridge
	signedIn("GET /api/v1/spinda/{pid}", pibs.SpindaSVG) // {pid}: <8 hex>.svg, a Spinda avatar (a Pib's picture)
	signedIn("PUT /api/v1/me/avatar", h.me.SetAvatar)    // {"avatar": "mon:<dex>"}, "spinda" or "" (the photo)
	signedIn("GET /api/v1/avatars/{file}", h.dex.Avatar) // {file}: 359.png, any species: a Pib's picture
	signedIn("POST /api/v1/konami", h.report.Konami)     // the Konami code's gift into the PC: once; 409 after, 404 without a run

	// Notes on the ground (the live socket's "ground" brings them)
	signedIn("GET /api/v1/notes/words", h.ground.NoteWords)
	// {file}: "Poké Ball.png", the item word's bag icon (Emerald's; 404 on Ruby or Sapphire)
	signedIn("GET /api/v1/notes/item/{file}", h.ground.NoteItemIcon)
	signedIn("POST /api/v1/notes", notMuted(h.ground.LeaveNote)) // {phrase, cat, word, conj?, phrase2?, cat2?, word2?, scope}
	signedIn("DELETE /api/v1/notes/{id}", h.ground.RemoveNote)   // the author or an admin
	signedIn("POST /api/v1/notes/{id}/good", h.ground.GoodNote)  // not your own; again changes nothing

	// Bloodstains, footprints (the live socket's "ground" brings stains and prints)
	signedIn("PUT /api/v1/stains/{id}/reaction", h.ground.React) // {"face": "like"}; not on your own
	signedIn("DELETE /api/v1/stains/{id}/reaction", h.ground.Unreact)
	signedIn("DELETE /api/v1/stains/{id}", h.ground.RemoveStain) // owner or admin
	signedIn("GET /api/v1/stains/{id}/replay.gif", h.ground.ReplayGIF)
	signedIn("GET /api/v1/footprints", h.ground.Footprints) // {zone: lastSeen} of the other side

	// Dev tools (PPPP_DEV_TOOLS=true only)
	if h.devTools {
		signedIn("POST /api/v1/dev/ghosts", h.ground.AddBot) // {game, gender, side, group, num, x, y, gait, walk}
		signedIn("DELETE /api/v1/dev/ghosts", h.ground.ClearBots)
		signedIn("DELETE /api/v1/dev/report", h.report.Reset)      // the latest tick's claim forgotten: the report plays again
		admin("POST /api/v1/dev/tick", h.turf.AdvanceTick)         // advance one daily tick immediately
		admin("POST /api/v1/dev/season/reset", h.turf.ResetSeason) // reset ticks/seasons/claims back to Season 1 Day 1
	}

	// Chat (sending is HTTP; lines arrive on /ws/live)
	signedIn("GET /api/v1/chat", h.chat.History)        // ?ch=log|team|all|dm&with=<pib>&before=<id>: 50, newest first
	signedIn("GET /api/v1/chat/dms", h.chat.DMs)        // conversations: the other Pib and the last line
	signedIn("POST /api/v1/chat", h.chat.Post)          // {"ch": "dm", "to": "JO", "text": "hi"} → 201 the line
	signedIn("DELETE /api/v1/chat/{id}", h.chat.Delete) // own line, or any by an admin
	signedIn("GET /api/v1/people", h.chat.People)       // every Pib: handle, name, side, online (@ list, DMs)
	signedIn("PUT /api/v1/me/handle", h.me.SetHandle)   // {"handle": "JO"}
	signedIn("PUT /api/v1/me/sprite", h.me.SetSprite)   // {"sprite": "steven"} ("" for default)
	signedIn("PUT /api/v1/me/mode", h.me.SetMode)       // {"mode": "rookie"}, "experienced" or "nuzlocke"
	signedIn("PUT /api/v1/me/advice", h.me.SetAdvice)   // {"on": false}: a Rookie's battle advice
	signedIn("PUT /api/v1/me/tour", h.me.Tour)          // the first day tour seen or skipped

	// Workers: in-cluster only (not proxied), behind PPPP_WORKER_SECRET
	open("GET "+workerLink, h.play.Worker)

	// Admin
	admin("POST /api/v1/admin/tick", h.turf.AdvanceTick)         // advance one daily tick immediately
	admin("POST /api/v1/admin/season/reset", h.turf.ResetSeason) // reset ticks/seasons/claims back to Season 1 Day 1
	admin("DELETE /api/v1/admin/report", h.report.Reset)         // the latest tick's claim forgotten: the report plays again
	admin("GET /api/v1/admin/access-requests", h.pibs.ListRequests)
	admin("POST /api/v1/admin/access-requests/{email}/approve", h.pibs.Approve)
	admin("POST /api/v1/admin/access-requests/{email}/deny", h.pibs.Deny)
	admin("GET /api/v1/admin/cartridges", h.carts.List)
	admin("POST /api/v1/admin/cartridges", h.carts.Upload) // the ROM as the raw body
	admin("GET /api/v1/admin/consoles", h.fleet.Consoles)
	admin("POST /api/v1/admin/consoles/{pib}/restart", h.audit("console_restarted", h.fleet.Restart))
	admin("GET /api/v1/admin/consoles/{pib}/snapshots", h.fleet.Snapshots) // of the Pib's current run, newest first
	admin("POST /api/v1/admin/consoles/{pib}/snapshots/{stamp}/restore", h.audit("snapshot_restored", h.fleet.Restore, "stamp"))
	admin("GET /api/v1/admin/consoles/{pib}/save.sav", h.fleet.Sav)                                // the current run's .sav, a download; 404 before the game's first save
	admin("POST /api/v1/admin/consoles/{pib}/save", h.audit("console_saved", h.fleet.Save))        // a state now (the resume point); 404 not running
	admin("POST /api/v1/admin/consoles/{pib}/close", h.audit("console_closed", h.fleet.Close))     // a state, then parked: the player is dropped
	admin("GET /api/v1/admin/workers", h.fleet.Workers)                                            // [{name, cores, load, consoles}]
	admin("GET /api/v1/admin/balance", h.balance.Balance)                                          // {magma, aqua}: pibs, online, playing, strength, open, handicap, share, held
	admin("GET /api/v1/admin/gifts", h.report.Items)                                               // what a Mystery Gift may be besides a Pokémon
	admin("POST /api/v1/admin/gifts", h.report.Mystery)                                            // {"pib": n | "all": true, "item", "qty" | "species", "level"} → {sent}
	admin("DELETE /api/v1/admin/chat/system", h.chat.ClearSystem)                                  // every system line → {cleared}
	admin("GET /api/v1/admin/meta", h.adminPlayers.Meta)                                           // {devTools}
	admin("GET /api/v1/admin/pibs", h.adminPlayers.List)                                           // enriched, sortable, filterable, paginated player directory
	admin("POST /api/v1/admin/pibs/invite", h.pibs.Invite)                                         // {"email", "earlyAccess"}: pre-create a Pib and optionally grant alpha access
	admin("GET /api/v1/admin/pibs/{pib}", h.pibs.Get)                                              // the Pib's row: mode, role, mute, earlyAccess
	admin("POST /api/v1/admin/pibs/{pib}/mode", h.pibs.SetMode)                                    // {"mode"}: 409 into USOABDNTT
	admin("POST /api/v1/admin/pibs/{pib}/early-access", h.pibs.SetEarlyAccess)                     // {"on": true|false}: alpha access past Coming Soon
	admin("POST /api/v1/admin/pibs/{pib}/start-over", h.startOver)                                 // their progress deleted (startover.go); 404 without a run
	admin("POST /api/v1/admin/pibs/{pib}/mute", h.pibs.Mute)                                       // {"for": "10m" | "1h" | "24h" | "0"}
	admin("DELETE /api/v1/admin/link/cooldowns", h.audit("cooldown_reset", h.link.ResetCooldowns)) // optional ?pib=<id>
	admin("GET /api/v1/admin/pibs/{pib}/events", h.history.Events)                                 // ?topic=&kind=&from=&to=: one Pib's events, every topic
	admin("GET /api/v1/admin/pibs/{pib}/state", h.history.State)                                   // ?at=: their rows as a replay to then rebuilds them

	return mux
}

// workerRoutes is what a worker serves: probes and metrics, in-cluster.
func workerRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", system{}.Health)
	mux.Handle("GET /metrics", promhttp.Handler())
	return mux
}

// notMuted refuses a muted Pib as chat does (403 with the mute's end): muted Pibs leave no notes.
func notMuted(f http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if p := meOf(r.Context()); p.Muted(time.Now()) {
			web.JSON(w, http.StatusForbidden, map[string]any{"error": "you are muted", "until": p.MutedUntil})
			return
		}
		f(w, r)
	}
}
