// The bell's pure logic: the badge, the two-bubble stack, where bubbles show, how long ago.
import type { Alert } from './api.ts';

/** The bell's badge: nothing at 0, the count up to 9, then 9+. */
export const badge = (n: number) => (n <= 0 ? '' : n > 9 ? '9+' : String(n));

/** The bubble stack with a new alert: newest on top, at most max. */
export const stack = (bubbles: Alert[], a: Alert, max = 2) => [a, ...bubbles].slice(0, max);

/** Whether an alert bubbles on this page: on /play, DMs and mentions are the chat's edge bubbles. */
export const bubblesOn = (a: Pick<Alert, 'kind'>, path: string) => !(path === '/play' && (a.kind === 'dm' || a.kind === 'mention'));

/** How long ago at was: now, 5m, 2h, 3d. */
export function ago(at: string, now: number): string {
	const m = Math.floor((now - Date.parse(at)) / 60_000);
	if (m < 1) return 'now';
	if (m < 60) return `${m}m`;
	if (m < 24 * 60) return `${Math.floor(m / 60)}h`;
	return `${Math.floor(m / (24 * 60))}d`;
}
