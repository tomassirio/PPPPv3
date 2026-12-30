import type { AreaRow, AreaStatus, Mode, Run, Section } from './api.ts';
import { CELL, middle, places, zoneIds, type Spot } from './hoenn.ts';

// USOABDNTT (Nuzlocke) words for /play, the Graveyard and the Game over screen, and the rates after
// the game clear. The brain enforces the rules; this only says them.

/** The Here card's line: what the area the player is in allows. */
export function areaLine(s: AreaStatus): string {
	switch (s.kind) {
		case 'free':
			return 'Encounter available';
		case 'encounter':
			return `Encounter used: ${s.species}`;
		case 'used':
			return `Encounter used: ${s.species}`;
		case 'shiny':
			return "Shiny: catch it, it's free";
		case 'static':
			return "A special Pokémon: catch it, it's free";
		case 'dupe':
			return `Already have ${s.species}'s family: this one doesn't count`;
		case 'noballs':
			return "No Poké Balls yet: this one doesn't count";
	}
	return '';
}

/** The same for a badge (NuzBadge): a small head, a word or two, and how it looks. */
export function areaShort(s: AreaStatus): { head: string; text: string; tone: 'open' | 'spent' | 'gold' } | null {
	switch (s.kind) {
		case 'free':
			return { head: 'Encounter', text: 'Open', tone: 'open' };
		case 'encounter':
		case 'used':
			return { head: 'Encounter used', text: s.species ?? '', tone: 'spent' };
		case 'shiny':
			return { head: 'Free catch', text: 'Shiny!', tone: 'gold' };
		case 'static':
			return { head: 'Free catch', text: 'Special', tone: 'gold' };
		case 'dupe':
			return { head: 'Family owned', text: "Doesn't count", tone: 'spent' };
		case 'noballs':
			return { head: 'No balls yet', text: "Doesn't count", tone: 'spent' };
	}
	return null;
}

/** areaShort in the few words one row has room for. */
export function areaRow(s: AreaStatus): ReturnType<typeof areaShort> {
	const a = areaShort(s);
	if (a?.tone !== 'spent') return a;
	const used = s.kind !== 'dupe' && s.kind !== 'noballs' && a.text;
	return used ? { ...a, head: 'Used' } : { ...a, head: '', text: a.head };
}

/** Play time as the game shows it: 12:05. */
export function playTime(seconds: number): string {
	const h = Math.floor(seconds / 3600);
	const m = Math.floor((seconds % 3600) / 60);
	return `${h}:${String(m).padStart(2, '0')}`;
}

/** A Pib's rates, as pibs.Rate and pibs.PointsRate: by mode, or after the game clear by the mode it was cleared in. */
export function ratesOf(mode: Mode | '', cleared?: Mode | ''): { turf: number; points: number } {
	if (cleared === 'nuzlocke') return { turf: 1.6, points: 1 };
	if (cleared === 'experienced') return { turf: 1.2, points: 1 };
	if (cleared === 'rookie') return { turf: 1, points: 1 };
	if (mode === 'rookie') return { turf: 0.75, points: 1 };
	if (mode === 'nuzlocke') return { turf: 1.6, points: 1.6 };
	return { turf: 1, points: 1 };
}

/** The line Settings and /mode show a Champion; '' before the game clear. */
export function championLine(run: Pick<Run, 'clearedAt' | 'clearedMode'> | null | undefined): string {
	if (!run?.clearedAt) return '';
	const r = ratesOf('', run.clearedMode ?? 'experienced');
	const rates = `Turf ×${r.turf} · Points ×${r.points}`;
	return run.clearedMode === 'nuzlocke' ? `Champion: Nuzlocke rules are over. ${rates}` : `Champion: ${rates}`;
}

/** What the run did in an area: caught (alive or not known dead), dead (caught, then fainted), away (the encounter got away), open (not met yet). */
export function areaState(r: AreaRow): 'caught' | 'dead' | 'away' | 'open' {
	if (!r.species) return 'open';
	if (!r.caught) return 'away';
	return r.dead ? 'dead' : 'caught';
}

/** An area's line on the Nuzlocke page. */
export function areaWords(r: AreaRow): string {
	switch (areaState(r)) {
		case 'open':
			return 'Not met yet';
		case 'away':
			return `${r.speciesName} got away`;
	}
	return `Caught ${r.speciesName}${r.nickname ? ` · ${r.nickname}${r.dead ? ' fainted' : ''}` : r.dead ? ' · fainted' : ''}`;
}

/** The turf zone (hoenn.ts) an area is drawn as on the grid: towns and routes; undefined for caves and the like. */
export function areaZone(name: string): string | undefined {
	const id = name
		.replace(/ (Town|City)$/, '')
		.toLowerCase()
		.replace(/ /g, '-');
	return zoneIds.includes(id) ? id : undefined;
}

/** The rows, twin names ("Underwater") told apart by the town or route whose box they share. */
export function areaNames(rows: AreaRow[]): AreaRow[] {
	const twice = new Set(rows.filter((r, i) => rows.findIndex((o) => o.name === r.name) !== i).map((r) => r.name));
	return rows.map((r) => {
		if (!twice.has(r.name)) return r;
		const under = rows.find((o) => o !== r && areaZone(o.name) && o.x === r.x && o.y === r.y && o.w === r.w && o.h === r.h);
		return under ? { ...r, name: `${r.name} (${under.name})` } : r;
	});
}

/** The middle of a region-map section's box (cells), in units. */
const boxed = (s: Pick<Section, 'x' | 'y' | 'w' | 'h'>): Spot => ({ x: (s.x + s.w / 2) * CELL, y: (s.y + s.h / 2) * CELL });

/** Areas that are no town or route (caves, woods, the sea floor) as pins where the region map has them, in units; those in one spot side by side. */
export function pins(rows: AreaRow[]): (Spot & { row: AreaRow })[] {
	const off = rows.filter((r) => !areaZone(r.name) && r.w > 0).map((row) => ({ row, ...boxed(row) }));
	return off.map((p) => {
		const same = off.filter((o) => o.x === p.x && o.y === p.y);
		return { ...p, x: p.x + (same.indexOf(p) - (same.length - 1) / 2) * 17 };
	});
}

/** Where an area's mark stands on its zone, in units: the middle, or along the zone away from a cave's pin there. */
export function markAt(zone: string, caves: Spot[]): Spot {
	const mid = middle(zone)!;
	const [, , w, h] = places[zone];
	const step = w > h ? { x: w / 3, y: 0 } : { x: 0, y: h / 3 };
	const spots = [0, 1, -1].map((n) => ({ x: mid.x + n * step.x, y: mid.y + n * step.y }));
	return spots.find((s) => caves.every((c) => Math.hypot(c.x - s.x, c.y - s.y) >= 18)) ?? mid;
}

/** Where you stand, in units: the middle of the town or route, or the cave's pin; undefined for none. */
export function hereAt(here: Section | undefined, rows: AreaRow[]): (Spot & { name: string }) | undefined {
	if (!here) return undefined;
	const r = rows.find((o) => o.id === here.id);
	const name = r?.name ?? here.name;
	const z = areaZone(name);
	if (z) return { ...middle(z)!, name };
	const p = r && pins(rows).find((o) => o.row === r);
	if (p) return { x: p.x, y: p.y, name };
	return here.w > 0 ? { ...boxed(here), name } : undefined;
}
