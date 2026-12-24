// Motion (8d): the pure logic behind the moments. Which zones flipped since the last read, which
// records you just took, when the bell may swing, and the odometer's columns.
import type { Alert, PibRecord, Side, Zone } from './api.ts';

export type ZoneState = Side | 'contested' | 'nobody';
export const zoneState = (z: Pick<Zone, 'holder' | 'contested'>): ZoneState => (z.contested ? 'contested' : (z.holder ?? 'nobody'));

/** The zones a side took since seen (zone → state at the last read): held by a side now, in another
 * state then. A zone seen for the first time never flips. */
export const flipped = (seen: Record<string, ZoneState>, zones: Zone[]) =>
	zones.filter((z) => {
		const now = zoneState(z);
		return (now === 'magma' || now === 'aqua') && seen[z.id] !== undefined && seen[z.id] !== now;
	});

/** The map's states to remember. */
export const states = (zones: Zone[]) => Object.fromEntries(zones.map((z) => [z.id, zoneState(z)])) as Record<string, ZoneState>;

/** The news line: "Aqua took Littleroot Town!", or with more, "… and 2 more!". */
export function flipNews(zones: Pick<Zone, 'name' | 'holder'>[]): string {
	if (!zones.length) return '';
	const z = zones[0];
	const more = zones.length > 1 ? ` and ${zones.length - 1} more` : '';
	return `${z.holder === 'magma' ? 'Magma' : 'Aqua'} took ${z.name}${more}!`;
}

/** The records you hold #1 of now and did not when last seen (record id → rank then). A record
 * never seen before does not count: the first look only remembers. */
export const newRecords = (seen: Record<string, number>, records: PibRecord[]) =>
	records.filter((r) => r.at && r.rank === 1 && seen[r.id] !== undefined && seen[r.id] !== 1);

/** A team alert: one about your side, not just you (a zone lost, a teammate asking for help). */
export const teamAlert = (kind: Alert['kind']) => kind === 'flip' || kind === 'help';

/** Whether the bell swings for this alert: a team alert that bubbles, at most once a minute after
 * the last swing (last: its time, 0 for never). */
export const swings = (kind: Alert['kind'], bubbles: boolean, last: number, now: number) =>
	teamAlert(kind) && bubbles && now - last >= 60_000;

/** An odometer's text: fixed decimals when given, else whole numbers as they are and others to one decimal. */
export const odoText = (v: number, fixed?: number) => (fixed !== undefined ? v.toFixed(fixed) : Number.isInteger(v) ? String(v) : v.toFixed(1));

/** A gain's text: "+3", "+1.5"; '' for none or a loss (only gains float). */
export const gainText = (d: number) => (d > 0.0001 ? `+${odoText(Math.round(d * 10) / 10)}` : '');

/** Reads a JSON value from localStorage, fallback on any trouble. */
export function remembered<T>(key: string, fallback: T): T {
	try {
		const raw = globalThis.localStorage?.getItem(key);
		return raw ? (JSON.parse(raw) as T) : fallback;
	} catch {
		return fallback;
	}
}

export function remember(key: string, v: unknown) {
	try {
		globalThis.localStorage?.setItem(key, JSON.stringify(v));
	} catch {
		// private mode or full: the moment just plays again next time
	}
}

export type War = Record<Side, number>;
/** A moment of the war bar as your side lives it: delta is what flies off side on's number. */
export type WarMoment = { kind: 'gain' | 'loss'; lead: boolean; on: Side; delta: number };

/** What the bar's move means to side: its margin (yours minus theirs) up is a gain, down a loss; lead
 * when it takes or loses the front. null when the margin stands. */
export function warMoment(before: War, after: War, side: Side): WarMoment | null {
	const foe: Side = side === 'magma' ? 'aqua' : 'magma';
	const was = before[side] - before[foe];
	const is = after[side] - after[foe];
	if (is === was) return null;
	const gain = is > was;
	const on = after[side] !== before[side] ? side : foe;
	return { kind: gain ? 'gain' : 'loss', lead: gain ? was <= 0 && is > 0 : was >= 0 && is < 0, on, delta: after[on] - before[on] };
}
