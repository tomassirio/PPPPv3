import type { AreaRow, AreaStatus, Mode, Run, Section, Grave } from './api.ts';
import { zoneIds } from './hoenn.ts';
import { centreOf } from './marks.ts';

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

/** Areas off the grid (caves, woods, the sea floor) as pins at their box's middle, in cells; those sharing a box side by side. */
export function pins(rows: AreaRow[]): { row: AreaRow; x: number; y: number }[] {
	const off = rows.filter((r) => !areaZone(r.name) && r.w > 0);
	return off.map((r) => {
		const same = off.filter((o) => o.x === r.x && o.y === r.y && o.w === r.w && o.h === r.h);
		const i = same.indexOf(r);
		return { row: r, x: Math.round((r.x + r.w / 2 + (i - (same.length - 1) / 2) * 0.6) * 100) / 100, y: r.y + r.h / 2 };
	});
}

/** Where the You are here pin goes, in cells: the area's square or dot when here is a row (areaNames'), else its town's or route's square, else its box's middle; undefined for none. */
export function hereAt(here: Section | undefined, rows: AreaRow[]): { x: number; y: number; name: string } | undefined {
	if (!here) return undefined;
	const r = rows.find((o) => o.id === here.id);
	const name = r?.name ?? here.name;
	const z = areaZone(name);
	const c = z ? centreOf(z) : undefined;
	if (c) return { x: c.x + 0.5, y: c.y + 0.5, name };
	const p = r && pins(rows).find((o) => o.row === r);
	if (p) return { x: p.x, y: p.y, name };
	return here.w > 0 ? { x: here.x + here.w / 2, y: here.y + here.h / 2, name } : undefined;
}

/** Where the fallen lie on the map, in cells, a stone a place: a town's or route's square, else its area's pin. A place the map lacks has none. */
export function stonesAt(graves: Grave[], rows: AreaRow[]): { x: number; y: number; graves: Grave[] }[] {
	const pin = pins(rows);
	return [...Map.groupBy(graves, (g) => g.area)].flatMap(([area, graves]) => {
		const z = areaZone(area);
		const c = z ? centreOf(z) : undefined;
		if (c) return [{ x: c.x + 0.5, y: c.y + 0.5, graves }];
		const p = pin.find((o) => o.row.name === area);
		return p ? [{ x: p.x, y: p.y, graves }] : [];
	});
}
