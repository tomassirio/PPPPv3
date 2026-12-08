// The scoreboard's and trainer card's pure logic: tier colours, the Score's parts as a bar, where
// a Pib is, and what each Points source is called.
import type { Parts, ScoreRow, ScoreSort, Tier } from './api.ts';
import { ago } from './alerts.ts';

/** A species tier's colour (the canvas's ProfileDesk; S+, M, S and E added in its scale). */
export const tierColour: Record<Tier, string> = {
	'S+': '#FF7AC6',
	M: '#B48CFF',
	S: '#FF9F43',
	A: '#F2C94C',
	B: '#C9CED8',
	C: '#7FD18B',
	D: '#7FB5E6',
	E: '#A3A6B4',
	F: '#8A8D9C'
};

export const sorts: { key: ScoreSort; label: string }[] = [
	{ key: 'score', label: 'Score' },
	{ key: 'points', label: 'Points' },
	{ key: 'badges', label: 'Badges' },
	{ key: 'dex', label: 'Dex' },
	{ key: 'turf', label: 'Turf' },
	{ key: 'time', label: 'Play time' }
];

const parts: { key: keyof Parts; label: string; max: number }[] = [
	{ key: 'story', label: 'Story', max: 200 },
	{ key: 'pokedex', label: 'Pokédex', max: 400 },
	{ key: 'team', label: 'Team', max: 150 },
	{ key: 'keyItems', label: 'Key items', max: 100 },
	{ key: 'side', label: 'Side', max: 100 },
	{ key: 'rarities', label: 'Rarities', max: 50 }
];

/** The Score's parts in order, each with its share of the 1000 as a width (%) for the bar. */
export const bars = (p: Parts) =>
	parts.map(({ key, label, max }) => ({ key, label, value: p[key], max, width: Math.min(p[key], max) / 10 }));

/** Where a Pib is: "Route 110 · playing", or "Route 110 · 2h ago" while away. */
export function whereLine(w: ScoreRow['where'], now: number): string {
	const at = w.zone || 'Off the map';
	if (w.online) return `${at} · playing`;
	const a = ago(w.at, now);
	return a === 'now' ? `${at} · just now` : `${at} · ${a} ago`;
}

const labels: Record<string, string> = {
	seen: 'Seen a species',
	catch: 'Caught a species',
	first_catch: 'First on the server to catch',
	catch_any: 'Caught',
	badge: 'Badge',
	first_badge: 'First on the server to a badge',
	e4: 'Beat an Elite Four member',
	champion: 'Became Champion',
	first_champion: 'First Champion on the server',
	trainer: 'Beat a trainer',
	level: 'Level milestone',
	evolve: 'Evolved',
	hatch: 'Hatched an egg',
	shiny: 'Shiny',
	ribbon: 'Contest ribbon',
	tower: 'Battle Tower streak',
	frontier: 'Frontier symbol',
	base: 'Set up a secret base',
	plant: 'Planted a berry',
	pick: 'Picked berries'
};

/** What a Points source is called on the card; an unknown one (a later item's) shows as is. */
export const sourceLabel = (source: string) => labels[source] ?? source;

/** The 8 badges as booleans from the bitmask (bit n-1 = badge n). */
export const badgeList = (flags: number) => Array.from({ length: 8 }, (_, i) => (flags & (1 << i)) !== 0);
