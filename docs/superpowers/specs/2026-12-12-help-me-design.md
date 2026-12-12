# Help me (roadmap 5, part 3)

A Rookie who is stuck asks their side for help. A teammate opens the Rookie's screen through team
watch and taps or draws on it; the Rookie sees the marks over their own game, fading after a few
seconds. Completes roadmap 5 (buddy system stays deferred). Builds on team watch
(`2026-12-10-team-watch-design.md`) and play modes (`2026-12-11-rookie-mode-design.md`).

Decided with the user 2026-12-12: Rookies ask; their side gets an alert; a teammate watching taps or
draws lines the Rookie sees over the game, fading after a few seconds. This deliberately lifts team
watch's "nothing written on screens" for a Rookie who asked, and only while they ask.

Defaults chosen (the user asked to build it without further questions):

- Only Rookies can ask. Any teammate on the same side may answer, several at once.
- A request stays open 15 minutes, or until the Rookie taps "Done". (A Rookie cannot switch mode,
  modes only go down, and a run is for good, so nothing else closes it.)
  One request at a time; a new one at most every 5 minutes.
- Marks only while the request is open, only from the Rookie's side, at most 30 marks per helper
  per 10 seconds.
- Marks fade over 4 seconds. Each shows the helper's name (in their name tone) beside it.

## Brain

- New package `internal/help` (imports `platform/`, `pibs`, `runs`): Redis key `help:pib:<pib>`
  (TTL 15 min) holding the request's start; `help:cool:<pib>` (TTL 5 min).
  - `Ask(ctx, pib) (Request, error)`: Rookie with an active run only (else `ErrNotRookie`,
    `ErrNoRun`); `ErrCooldown` inside 5 minutes; returns `{pib, handle, side, zone, until}`.
    Already open: returns the same request (`until` unchanged, no new alerts; 200 over HTTP).
    The cooldown is set only once the request is saved; after that, a failing alert or side lookup
    is logged and never fails the ask.
  - `Done(ctx, pib)` closes and tells the side stored in the request (a missing run is fine; after
    the key is deleted it never fails), `Open(ctx, pib) (Request, bool, error)`, `OpenMany` (the watch wall, through a
    func `app` wires: `watch` may not import `help`). The zone name, the alert and the live send are
    funcs too (`Zone`, `Alert`, `Send`), so `help` imports only `platform`, `pibs`, `runs`.
  - `Mark(ctx, from, to int64, m Mark) error`: `to` has an open request, `from` is on the same
    side and not `to` (checked first, so the other side gets 403 whether or not `to` asks; 404 is
    for a teammate only), rate limit per helper (Redis counter, 10 s window); else 403 / 429 errors.
  - `Mark{Kind: "tap" | "line"; Points [][2]float64}`: points normalised to the screen, 0–1 both
    axes, at most 64 points per line (the page simplifies longer strokes), at least 1 for a tap.
- Routes (`app/routes.go`, signedIn):
  - `GET /api/v1/help` → your open request or null (a reloaded /play knows it is open).
  - `POST /api/v1/help` → 201 the request, 200 when already open (409 `{error, until}` cooldown, 403 not a Rookie, 409 no run).
  - `DELETE /api/v1/help` → 204.
  - `POST /api/v1/help/{pib}/marks` `{kind, points}` → 204 (403 / 404 no open request / 429).
- Live (`hub`):
  - On Ask: each Pib of the Rookie's side (the Rookie left out) gets an alert through the alerts
    service (kind `help`, text `<handle> needs help in <zone>`, link `/team/watch?pib=<pib>`), which
    also gives the bell and bubble; plus `{"t":"help", pib, handle, open: true, until}` sent to
    every tab of the side (the Rookie's too, so their other tabs know) so the watch wall badges the
    tile. Alert kind `help` needs migration 0027 (the alerts kind check).
  - On Done or expiry: `{"t":"help", pib, open: false}` to the side. Expiry is noticed lazily: the
    wall reads `Open` on load and the page drops a request after `until`.
  - Help alerts are never in the email digest. After a socket reconnect the page refetches
    `GET /api/v1/help` and drops others' requests past their `until`.
  - A mark: `{"t":"mark", from: {pib, handle, side}, kind, points}` to the Rookie's tabs only.
- Wall (`GET /api/v1/watch`): each teammate tile gains `help: until | null`.

## Page

- /play, Rookie only: a "Help me" button beside "? What now" (desktop under the screen; phone in the
  strip row). Open: it reads "Helpers can draw on your screen · Done", Done closes it. Errors (cool
  down) as a short line under it.
- /play overlay: an SVG absolutely over the game canvas, `pointer-events: none`, same box as the
  screen (CSS only). A tap draws an expanding ring; a line draws a stroke; both in the helper's tone,
  with the helper's name near the first point, fading out over 4 s (CSS animation), then removed. A mark is stamped on arrival; those older
  than 4 s are dropped (a tab off /play would otherwise burst them on return).
- /team/watch: a tile whose Pib asks for help shows a "Needs help" tag; the alert link opens the
  page with that Pib enlarged (with no pick, an asking teammate takes the spotlight first). On an enlarged screen of a Pib with an open request a bar says
  "Draw on NAME's screen: tap to point, drag to draw a line" and the screen takes pointer input:
  tap → `tap` mark (a press that never moves 2% of the screen away); drag → `line` mark sent on
  pointer up (only the pointer that began it; points closer than 1% of the screen to the last are
  skipped; then simplified to ≤ 64, evenly picked, ends kept; nothing is sent if the request closed,
  and the helper's own mark shows only once the send succeeded). The helper
  sees their own mark fade the same way. Not on a spy target, never without an open request.
- Never sends game input: marks are pictures only.

## Testing

- help: Ask rules (Rookie, run, cooldown), Done, Open with TTL, Mark rules (side, open request,
  self, rate limit, point validation).
- app: routes' status codes; Ask sends the side's alerts and the live message; Mark reaches only the
  Rookie.
- Frontend: `npm run check`; the stroke simplifier (≤ 64 points, keeps ends) as a pure function with
  a unit test.
