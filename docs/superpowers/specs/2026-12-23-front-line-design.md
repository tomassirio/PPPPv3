# The Front Line: sign-in, Coming soon and Pending

Approved 2026-12-23, from a moving mockup.

## The stage

`FrontLine.svelte` is the whole screen for everyone signed out: two places in Hoenn, each in its team's look, torn
apart by a jagged seam. Magma's land burns on the left, Aqua's floods on the right, Cinder and Reef stand on their sides.
On a phone held upright Magma is on top and Aqua below.

- The seam sits where the war does (`splash.ts` `frontLine`, from `GET /api/v1/pulse`), and stops short of the hosts
  however lopsided it gets. The percentages are the map's own, so unheld land is why they miss 100.
- The wordmark is drawn once per land and cut by the same seam: a letter changes team where the tear crosses it.
  Upright phones draw it whole, over the seam, because there the tear runs along the letters.
- The leading side's host is hyped and the other salty, from 4 points apart.
- Each land is the zone where one of its Pibs is in their game, their character on their tile, with their handle,
  their party round them (no eggs: the picture would tell). Every 4 seconds one land flashes and is another Pib's, the sides taking turns.
- Where they are is their last progress (`progress.out_*`): indoors, the door they went in by; before a first
  report from outdoors, a free tile in the middle of the zone. Dev-seed bots are left out.
- The page is public, so the pulse has no name, email or photo; a handle starts out as the Pib's name until they
  change it.
- A side with no Pibs shows a contested landmark, or any. Without a cartridge the lands are plain colour.
- The entrance takes about a second and nothing waits for it. The pointer pushes the seam.
- Sign in: the hosts crash into the seam, the screen goes white, then Google. A modified click skips it.
- The score is each side's emblem with its share of the turf slammed over it, as a fighting game shows damage.
- Reduced motion: a still picture and a plain link.

## Pages

The page puts one thing on the stage: the Google button, Coming soon's countdown (admins sign in under it), or
Pending's status. The dev sign-in form keeps its place under the button.

## Gone

The console, the card, the feature tiles, the cartridge picker, the intro and the arcade font: that was PPPPv2.
The pulse carries only what the stage draws, as it is public.
