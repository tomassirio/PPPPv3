// The bell's pure logic: the badge, the stack of notices, where they show and for how long, how long ago, an
// alert's words (title, line, action) and its group on /alerts.
import type { Alert, Reward, Side } from './api.ts';
import type { Mood } from './report.ts';

/** The bell's badge: nothing at 0, the count up to 9, then 9+. */
export const badge = (n: number) => (n <= 0 ? '' : n > 9 ? '9+' : String(n));

/** What a bubble or an /alerts row says: a title, one line, one action (a label and where it leads;
 * none when there is nowhere to go) and the side of its mark (none: the viewer's). ask: see asks. */
export type Card = { title: string; line: string; action: string; href: string | null; side?: Side; ask?: true };

/** A bubble on screen (canvas SlateNotifyDesk): an alert, a new title (to the trainer card), a
 * server-first catch (to the Pokédex), a chat line that pinged you (line), a daily reward on its way to or in your PC (gift) or
 * /play's answer to what you just did (note). key:
 * unique in the tab; lineId: a chat line's, so a delete drops it. */
export type Bubble = Card & {
	key: number;
	kind: Alert['kind'] | 'title' | 'dex' | 'line' | 'gift' | 'record' | 'story' | 'note';
	lineId?: number;
	chip?: string;
	mood?: Mood;
};

/** A gift's bubble: claimed (on its way), landed in the PC, or waiting for room there; from: a mentor's. */
export function giftCard(g: { item: string; qty: number; level?: number; full?: boolean; from?: string }, landed: boolean): Card {
	const what = g.level ? `${g.item} Lv ${g.level}` : `${g.qty}× ${g.item}`;
	if (g.from && landed && !g.full) return { title: `Gift from ${g.from}: ${what}`, line: 'In your PC: withdraw it at any Pokémon Center.', action: '', href: null };
	if (g.full && g.level) return { title: 'Boxes full, make room', line: `${what} waits for a free slot in your PC's boxes.`, action: '', href: null, ask: true };
	if (g.full) return { title: 'PC full, make room', line: `${what} waits for a free slot in your PC.`, action: '', href: null, ask: true };
	if (landed) return { title: `${what} in your PC`, line: 'Withdraw it from any PC. Save the game to keep it.', action: '', href: null };
	return { title: `${what} on its way`, line: 'It lands in your PC the next time you walk the overworld.', action: '', href: null };
}

/** A claimed reward's bubbles: the day's, its streak bonus, a season's prize. */
export const granted = (w: Pick<Reward, 'name' | 'qty' | 'bonus' | 'prize'>): Card[] => [
	giftCard({ item: w.name, qty: w.qty }, false),
	...(w.bonus ? [giftCard({ item: w.bonus.name, qty: w.bonus.qty }, false)] : []),
	...(w.prize ? [giftCard({ item: w.prize.name, qty: 1, level: w.prize.level }, false)] : [])
];

/** /play's notice when gifts wait for the player to be free on the overworld; '' when
 * none wait or the player is free (they land with the next report). */
export const giftsWaitingLine = (n: number, free: boolean) =>
	n > 0 && !free ? `${n} gift${n === 1 ? '' : 's'} waiting: close your menus to receive ${n === 1 ? 'it' : 'them'}` : '';

/** Whether a bubble needs you (a call for help, a full PC): it goes before news, and stays longer. */
export const asks = (b: { kind: string; ask?: true }) => b.kind === 'help' || !!b.ask;

/** Its place in the stack: an answer to what you just did (0), what needs you (1), news (2). */
export const rank = (b: { kind: string; ask?: true }) => (b.kind === 'note' ? 0 : asks(b) ? 1 : 2);

/** Every bubble with a new one, by rank, the newest of each first: one note, two asks, two of news, so
 * news never pushes out a call for help. A phone shows only the first. */
export function stack<T extends { kind: string; ask?: true }>(bubbles: T[], b: T): T[] {
	const all = [b, ...bubbles];
	return [0, 1, 2].flatMap((r) => all.filter((x) => rank(x) === r).slice(0, r ? 2 : 1));
}

/** How long a bubble stays, in seconds: as long as it takes to read; what needs you 30. */
export function lasts(b: { kind: string; ask?: true; title: string; line: string }): number {
	if (asks(b)) return 30;
	const [least, most] = b.kind === 'note' ? [3, 6] : [5, 9];
	return Math.min(most, Math.max(least, Math.ceil((b.title.length + b.line.length) * 0.08)));
}

/** When a notice with a deadline ends here, in ms: the brain's time, unless this device's clock is off (it
 * would be over already, or later than secs from now): then secs from now. */
export function endsAt(until: string, secs: number, now: number): number {
	const left = Date.parse(until) - now;
	return now + (left > 0 && left <= secs * 1000 ? left : secs * 1000);
}

/** A notice's seconds left, a second later. One with an end counts to it, whatever happens; the rest
 * wait while held (under the mouse or a finger, focused, out of sight). */
export const countdown = (left: number, o: { end?: number; now: number; held: boolean }): number =>
	o.end !== undefined ? Math.max(0, Math.ceil((o.end - o.now) / 1000)) : o.held ? left : left - 1;

/** Whether an alert bubbles on this page: on /play, DMs and mentions are the chat's edge bubbles; a
 * mentor's gift to you never (its gift toast says it). */
export const bubblesOn = (a: Pick<Bubble, 'kind'> & { ref?: string }, path: string) =>
	!(path === '/play' && (a.kind === 'dm' || a.kind === 'mention' || a.kind === 'tier')) && !(a.kind === 'mentor' && a.ref?.startsWith('gift:'));

/** How long ago at was: now, 5m, 2h, 3d. */
export function ago(at: string, now: number): string {
	const m = Math.floor((now - Date.parse(at)) / 60_000);
	if (m < 1) return 'now';
	if (m < 60) return `${m}m`;
	if (m < 24 * 60) return `${Math.floor(m / 60)}h`;
	return `${Math.floor(m / (24 * 60))}d`;
}

/** Where an alert leads: a DM to its conversation, a mention to its line (a nearby line is never read
 * back: to the team tab), a flip to its zone, a call for help to the Rookie's screen on Watch, an achievement to the trainer card; null when its ref cannot say (stains, older alerts). */
export function alertHref(a: Pick<Alert, 'kind' | 'ref'>): string | null {
	if (a.kind === 'flip') return a.ref ? `/turf/${a.ref}` : null;
	if (a.kind === 'help') return /^\d+$/.test(a.ref) ? `/team/watch?pib=${a.ref}` : null;
	if (a.kind === 'mentor') return '/team';
	if (a.kind === 'champion') return '/settings?s=mode';
	if (a.kind === 'tier') return /^(S\+|[A-F])$/.test(a.ref) ? `/play?tier=${encodeURIComponent(a.ref)}` : null;
	if (a.kind === 'achievement') {
		const pib = /^(\d+):/.exec(a.ref)?.[1];
		return pib ? `/trainer/${pib}#achievements` : null;
	}
	const m = /^(team|all|say|dm):(\d+)$/.exec(a.ref);
	if (!m || (a.kind === 'dm') !== (m[1] === 'dm')) return null;
	if (m[1] === 'dm') return `/play?chat=dm&with=${m[2]}`;
	return m[1] === 'say' ? '/play?chat=team' : `/play?chat=${m[1]}&line=${m[2]}`;
}

const sideOf: Record<string, Side> = { Magma: 'magma', Aqua: 'aqua' };

/** An alert's words. DM "ANA: hi" → "DM from ANA", “hi”, Reply; mention "CAMI mentioned you in Team:
 * hi" → "CAMI mentioned you in Team", “hi”, Reply; flip "Aqua took Route 104" → that, in Aqua's mark,
 * Open zone; anything else (stains) → its text, no action. */
export function card(a: Pick<Alert, 'kind' | 'text' | 'ref'>): Card {
	const href = alertHref(a);
	if (a.kind === 'flip') {
		return { title: a.text, line: 'Your side held it until the tick.', action: href ? 'Open zone' : '', href, side: sideOf[a.text.split(' ')[0]] };
	}
	if (a.kind === 'achievement') return { title: a.text, line: 'Your trainer card has it.', action: href ? 'Open card' : '', href };
	if (a.kind === 'help') return { title: a.text, line: 'Open their screen, then tap or draw on it to show the way.', action: href ? 'Help' : '', href };
	if (a.kind === 'mentor') return { title: a.text, line: '', action: 'Open team', href };
	if (a.kind === 'tier') return { title: a.text, line: 'Your tier-up, with Cinder and Reef.', action: href ? 'Replay' : '', href };
	if (a.kind === 'champion') return { title: a.text, line: 'Your play mode and rates are in Settings.', action: 'Open Settings', href };
	const i = a.text.indexOf(': ');
	if ((a.kind === 'dm' || a.kind === 'mention') && i > 0) {
		const who = a.text.slice(0, i);
		return { title: a.kind === 'dm' ? `DM from ${who}` : who, line: `“${a.text.slice(i + 2)}”`, action: href ? 'Reply' : '', href };
	}
	return { title: a.text, line: '', action: '', href };
}

/** An alert's group on /alerts: Now (under an hour ago), Today (since local midnight), Earlier. */
export function group(at: string, now: number): 'Now' | 'Today' | 'Earlier' {
	const t = Date.parse(at);
	if (now - t < 3_600_000) return 'Now';
	return t >= new Date(now).setHours(0, 0, 0, 0) ? 'Today' : 'Earlier';
}
