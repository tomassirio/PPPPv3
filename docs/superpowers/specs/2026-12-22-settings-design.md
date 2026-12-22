# Settings, window frames and the shared handheld

Approved 2026-12-22.

## Settings

- Sections in a list (You, Mode, Handheld, Controls, Look, Sound, Alerts, What's new), one open beside it. The
  section is in the address (`/settings?s=mode`), so alerts link to one and Back works. Phones: the list, then
  the section. The page never scrolls on a desktop.
- Mode: a step down asks first and says what drops (`stepDown`), Stay focused. The brain already refused a step
  up (`pibs.SetMode`); higher modes show locked.
- Controls: the handheld with each key, or gamepad button, on its button. A taken one swaps.

## One handheld

`Pad` (the buttons) and `Casing` (the GBA's shell) came out of `/play` unchanged; `/play` and Settings both draw
them, so a preview cannot drift from the real one. `Handheld` lays them out at a phone's size and scales them.
Which body to draw is a prop (`gba`), no longer a media query, because Settings shows both on any screen.

## Window frames

- The brain clears the paper inside each frame (`gen3.hollow`), so a panel keeps the theme's own colours: dark
  in dark, paper in light. Before, a frame forced cream paper and dark ink.
- `.win`, `.framed` and the dialogs wear it, on every page. It is a `border-image` drawn over the panel's edge and
  6px out into the gap, so no panel changes size and no page starts to scroll. One frame deep: a panel inside a
  framed panel stays plain.
- On a phone's `/play` the screen has no frame: the handheld is its frame.

## Pictures

- No Google photo: a Pokémon of the Pib's own instead of initials, on every page (`pibs/avatar.go`).
- Anyone may pick another of the 386 (`mon:<dex>`), drawn from a cartridge like every sprite here. Two players
  may pick the same; only the one a new player starts with is nobody else's (`freeMon`).
- The picker shows species nobody has seen yet, which the Pokédex keeps hidden.
- Google sends a letter on a colour as the photo of accounts without one; it counts as a photo.

## Where frames go

Every page's panels, the account menu and the pop-ups. Content that reaches or scrolls to a panel's edge: `.edge`.
Scrollers around panels: `.frame-room`. Not framed: buttons and cards you pick (zones that need you, party, modes,
cartridges, podium), the top bar, the handheld, and what is drawn over the game itself.

## Who you are: on the trainer card

Picture, character and handle left Settings for your own trainer card: Edit there (or a click on the picture or the
character) opens one window (`EditYou.svelte`): you, as others see you, with the handle on the left; every picture
(by region) or character (by group) on the right. A pick is saved at once. It also opens before the card exists.
Settings and Admin are in the avatar's menu on desktop, not on the rail; phones keep them in the drawer.

Go dark is gone, backend included. No page carries tips: text is a label, a state, an error, or the next step.

## Cinder and Reef's voices

On by default wherever they speak, host cards (alerts, invites, What now?, game over) included, and apart from the
game's mute: their own switch under Sound, which the mute button beside them also sets (`voice.ts`). The volume is
shared. Browsers allow no sound before the first click, tap or key on the page.
