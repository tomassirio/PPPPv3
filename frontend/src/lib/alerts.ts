// The bell's pure logic: the badge, the two-bubble stack, where bubbles show, how long ago.
import type { Alert, Side } from './api.ts';

/** The bell's badge: nothing at 0, the count up to 9, then 9+. */
export const badge = (n: number) => (n <= 0 ? '' : n > 9 ? '9+' : String(n));

/** A bubble: an alert (to the bell), a new title (to the Pib's trainer card) or a server-first catch
 * (to the species in the Pokédex, in the catcher's side colour). */
export type Bubble = { id: number; kind: Alert['kind'] | 'title' | 'dex'; text: string; href: string; side?: Side };

/** The bubble stack with a new bubble: newest on top, at most max. */
export const stack = <T>(bubbles: T[], a: T, max = 2) => [a, ...bubbles].slice(0, max);

/** Whether an alert bubbles on this page: on /play, DMs and mentions are the chat's edge bubbles. */
export const bubblesOn = (a: Pick<Bubble, 'kind'>, path: string) => !(path === '/play' && (a.kind === 'dm' || a.kind === 'mention'));

/** How long ago at was: now, 5m, 2h, 3d. */
export function ago(at: string, now: number): string {
	const m = Math.floor((now - Date.parse(at)) / 60_000);
	if (m < 1) return 'now';
	if (m < 60) return `${m}m`;
	if (m < 24 * 60) return `${Math.floor(m / 60)}h`;
	return `${Math.floor(m / (24 * 60))}d`;
}

/** Where an alert leads: a DM to its conversation, a mention to its line (a nearby line is never read
 * back: to the team tab), a flip to its zone; null when its ref cannot say (stains, older alerts). */
export function alertHref(a: Pick<Alert, 'kind' | 'ref'>): string | null {
	if (a.kind === 'flip') return a.ref ? `/turf/${a.ref}` : null;
	const m = /^(team|all|say|dm):(\d+)$/.exec(a.ref);
	if (!m || (a.kind === 'dm') !== (m[1] === 'dm')) return null;
	if (m[1] === 'dm') return `/play?chat=dm&with=${m[2]}`;
	return m[1] === 'say' ? '/play?chat=team' : `/play?chat=${m[1]}&line=${m[2]}`;
}
