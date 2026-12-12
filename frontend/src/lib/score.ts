// The scoreboard's and trainer card's pure logic: tier colours, the Score's parts as a bar, where
// a Pib is, and what each Points source is called.
import type { Achievement, AchievementTier, Award, Parts, RecordId, ScoreRow, ScoreSort, Tier } from './api.ts';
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
	{ key: 'week', label: 'This week' },
	{ key: 'badges', label: 'Badges' },
	{ key: 'dex', label: 'Dex' },
	{ key: 'turf', label: 'Turf' }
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
	pick: 'Picked berries',
	achievement: 'Achievement',
	mentor: 'Mentor bonus'
};

/** What a Points source is called on the card; an unknown one (a later item's) shows as is. */
export const sourceLabel = (source: string) => labels[source] ?? source;

/** The Hoenn gym badges in order: badge n is badgeNames[n - 1]. */
export const badgeNames = ['Stone', 'Knuckle', 'Dynamo', 'Heat', 'Balance', 'Feather', 'Mind', 'Rain'];

/** The 8 badges as booleans from the bitmask (bit n-1 = badge n). */
export const badgeList = (flags: number) => Array.from({ length: 8 }, (_, i) => (flags & (1 << i)) !== 0);

/** The titles by floor (score.Title's table): Champion and above need the Hall of Fame, Pokémon
 * Master the Hoenn Dex too. */
const titles: { name: string; at: number; hof?: boolean; fullDex?: boolean }[] = [
	{ name: 'Youngster', at: 0 },
	{ name: 'Bug Catcher', at: 100 },
	{ name: 'Ace Trainer', at: 200 },
	{ name: 'Gym Leader', at: 300 },
	{ name: 'Elite Four', at: 450 },
	{ name: 'Champion', at: 600, hof: true },
	{ name: 'Sky Pillar Legend', at: 800, hof: true },
	{ name: 'Pokémon Master', at: 920, hof: true, fullDex: true }
];

/** The title after title ("Aqua Elite Four"): "Champion at 600 · 102 to go · needs the Hall of Fame".
 * hof: whether the Pib is in the Hall of Fame (undefined: unknown, said only once the points are there).
 * null at the top. */
export function nextTitle(score: number, title: string, hof?: boolean): { name: string; at: number; line: string } | null {
	const i = titles.findIndex((t) => title.endsWith(t.name));
	const next = titles[i + 1];
	if (i < 0 || !next) return null;
	const parts = [`${next.name} at ${next.at}`];
	if (score < next.at) parts.push(`${next.at - score} to go`);
	if (next.hof && hof === false) parts.push(next.fullDex ? 'needs the Hoenn Dex' : 'needs the Hall of Fame');
	else if (next.hof && hof === undefined && score >= next.at) parts.push(next.fullDex ? 'needs the Hoenn Dex' : 'needs the Hall of Fame');
	return { name: next.name, at: next.at, line: parts.join(' · ') };
}

/** The two parts with the most left to win, each with one thing to do about it. */
export function advice(p: Parts, badges: number, hof: boolean) {
	const hint: Record<keyof Parts, string> = {
		story:
			badges < 8
				? `Win your next Gym badge: +15.`
				: hof
					? 'Get the National Dex: +30.'
					: 'Beat the Elite Four and enter the Hall of Fame: +50.',
		pokedex: 'Catch Hoenn species you lack: the rarer, the more each counts.',
		team: 'Level your party, or train stronger species: tier × level counts.',
		keyItems: 'Teach HMs (+6 each) and find the key items you lack.',
		side: 'Contest ribbons (+2), Battle Tower streaks, a secret base, a planted berry.',
		rarities: 'A shiny is +10, each legendary you hold +2.'
	};
	return bars(p)
		.map((b) => ({ ...b, left: b.max - Math.min(b.value, b.max), hint: hint[b.key] }))
		.sort((a, b) => b.left - a.left)
		.slice(0, 2)
		.filter((b) => b.left > 0);
}

/** How far you are from the row above on the board, in its sort: "19 to #11"; level when tied on it. null at the top. */
export function gapAbove(rows: ScoreRow[], me: number, sort: ScoreSort): string | null {
	const i = rows.findIndex((r) => r.pib === me);
	if (i <= 0) return null;
	const key = (r: ScoreRow) => (sort === 'week' ? r.week : sort === 'badges' ? r.badges : sort === 'dex' ? r.dex : sort === 'turf' ? Math.round(r.turf) : r.score);
	const d = key(rows[i - 1]) - key(rows[i]);
	return d > 0 ? `${d} to #${rows[i - 1].rank}` : `level with #${rows[i - 1].rank}`;
}

/** Recent points by local day, newest first: "Today", "Yesterday", then "Sun 6 Dec"; each with its total. */
export function byDay(awards: Award[], now: number) {
	const key = (t: number) => new Date(t).toDateString();
	const today = key(now);
	const yesterday = key(now - 86_400_000);
	const out: { label: string; total: number; items: Award[] }[] = [];
	for (const a of awards) {
		const t = Date.parse(a.at);
		const k = key(t);
		const label =
			k === today ? 'Today' : k === yesterday ? 'Yesterday' : new Date(t).toLocaleDateString('en-GB', { weekday: 'short', day: 'numeric', month: 'short' });
		const last = out.at(-1);
		if (last?.label === label) {
			last.items.push(a);
			last.total += a.points;
		} else out.push({ label, total: a.points, items: [a] });
	}
	return out;
}

/** An achievement tier's colour. */
export const achievementColour: Record<AchievementTier, string> = { gold: '#F2C94C', silver: '#C9CED8', bronze: '#D69560' };

const groupOrder: Achievement['group'][] = ['Journey', 'Collector', 'Battler', 'Turf', 'Habits'];

/** Achievements by group, in the card's order, each with how many are unlocked. */
export const achievementGroups = (list: Achievement[]) =>
	groupOrder
		.map((group) => {
			const items = list.filter((a) => a.group === group);
			return { group, items, got: items.filter((a) => a.at).length };
		})
		.filter((g) => g.items.length > 0);

const tierRank: Record<AchievementTier, number> = { gold: 0, silver: 1, bronze: 2 };

/** The n rarest unlocked: gold before silver before bronze, then the fewest Pibs. */
export const rarest = (list: Achievement[], n = 3) =>
	list
		.filter((a) => a.at)
		.sort((a, b) => tierRank[a.tier] - tierRank[b.tier] || a.pibs - b.pibs)
		.slice(0, n);

/** A locked achievement's progress, "63/100"; '' for an unlocked or a yes/no one. */
export const progressOf = (a: Achievement) => (a.at || a.goal <= 1 ? '' : `${a.have}/${a.goal}`);

/** The records in the board's picker, short names. */
export const recordChips: { id: RecordId; label: string }[] = [
	{ id: 'playtime', label: 'Playtime' },
	{ id: 'owned', label: 'Dex owned' },
	{ id: 'catches', label: 'Catches' },
	{ id: 'shinies', label: 'Shinies' },
	{ id: 'toplevel', label: 'Top level' },
	{ id: 'tower', label: 'Tower' },
	{ id: 'trainers', label: 'Trainers' },
	{ id: 'ribbons', label: 'Ribbons' },
	{ id: 'badges8', label: '8 badges' },
	{ id: 'champion', label: 'Champion' },
	{ id: 'turf', label: 'Turf season' },
	{ id: 'streak', label: 'Streak' }
];

/** A play-clock time: "12h 05m". */
export const clock = (s: number) => `${Math.floor(s / 3600)}h ${String(Math.floor((s % 3600) / 60)).padStart(2, '0')}m`;

/** A record's value as shown: clocks for playtime and the speed records, "Lv 54", "7 days", turf to one place. */
export function recordValue(id: RecordId, v: number): string {
	switch (id) {
		case 'playtime':
		case 'badges8':
		case 'champion':
			return clock(v);
		case 'toplevel':
			return `Lv ${v}`;
		case 'streak':
			return `${v} ${v === 1 ? 'day' : 'days'}`;
		case 'turf':
			return Number.isInteger(v) ? `${v}` : v.toFixed(1);
	}
	return `${v}`;
}
