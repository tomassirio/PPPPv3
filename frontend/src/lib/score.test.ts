// node --test (npm test): the scoreboard's and trainer card's pure logic.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { achievementGroups, clock, recordValue, advice, badgeList, bars, byDay, gapAbove, nextTitle, progressOf, rarest, sourceLabel, tierColour, whereLine } from './score.ts';
import type { Achievement, AchievementTier, ScoreRow } from './api.ts';

test('bars: each part as its share of 1000, clamped to its maximum', () => {
	const b = bars({ story: 200, pokedex: 100, team: 0, keyItems: 50, side: 999, rarities: 25 });
	assert.deepEqual(
		b.map((x) => [x.key, x.width]),
		[['story', 20], ['pokedex', 10], ['team', 0], ['keyItems', 5], ['side', 10], ['rarities', 2.5]]
	);
	assert.equal(b.reduce((n, x) => n + x.max, 0), 1000);
});

test('whereLine: playing, just now, or how long ago', () => {
	const now = Date.parse('2026-12-08T12:00:00Z');
	assert.equal(whereLine({ zone: 'Route 110', online: true, at: '2026-12-08T10:00:00Z' }, now), 'Route 110 · playing');
	assert.equal(whereLine({ zone: 'Route 110', online: false, at: '2026-12-08T10:00:00Z' }, now), 'Route 110 · 2h ago');
	assert.equal(whereLine({ online: false, at: '2026-12-08T12:00:00Z' }, now), 'Off the map · just now');
});

test('labels, colours and badges', () => {
	assert.equal(sourceLabel('first_badge'), 'First on the server to a badge');
	assert.equal(sourceLabel('club_win'), 'club_win');
	assert.equal(tierColour.A, '#F2C94C');
	assert.deepEqual(badgeList(0b101), [true, false, true, false, false, false, false, false]);
});

test('nextTitle: the next floor, what is left, and the Hall of Fame when it is missing', () => {
	assert.equal(nextTitle(41, 'Magma Youngster')?.line, 'Bug Catcher at 100 · 59 to go');
	assert.equal(nextTitle(498, 'Aqua Elite Four', false)?.line, 'Champion at 600 · 102 to go · needs the Hall of Fame');
	assert.equal(nextTitle(498, 'Aqua Elite Four')?.line, 'Champion at 600 · 102 to go'); // unknown: not said yet
	assert.equal(nextTitle(650, 'Aqua Elite Four')?.line, 'Champion at 600 · needs the Hall of Fame');
	assert.equal(nextTitle(990, 'Magma Pokémon Master'), null);
});

test('advice: the two parts with most left, each with a hint', () => {
	const a = advice({ story: 120, pokedex: 168, team: 110, keyItems: 55, side: 30, rarities: 15 }, 5, false);
	assert.deepEqual(a.map((x) => [x.key, x.left]), [['pokedex', 232], ['story', 80]]);
	assert.match(a[1].hint, /badge: \+15/);
});

const row = (pib: number, rank: number, score: number, week = 0) => ({ pib, rank, score, week, badges: 0, dex: 0, turf: 0 }) as ScoreRow;

test('gapAbove: the gap to the row above in the sort, level on a tie, none at the top', () => {
	const rows = [row(1, 1, 600), row(2, 2, 517), row(3, 3, 498, 190), row(4, 4, 498)];
	assert.equal(gapAbove(rows, 3, 'score'), '19 to #2');
	assert.equal(gapAbove(rows, 4, 'score'), 'level with #3');
	assert.equal(gapAbove(rows, 1, 'score'), null);
	assert.equal(gapAbove(rows, 9, 'score'), null);
});

test('byDay: today, yesterday, then the date; totals per day', () => {
	const now = new Date(2026, 11, 9, 20, 0).getTime();
	const at = (d: number, h: number) => new Date(2026, 11, d, h).toISOString();
	const days = byDay(
		[
			{ id: 4, source: 'badge', ref: 1, points: 40, at: at(9, 18) },
			{ id: 3, source: 'trainer', ref: 2, points: 12, at: at(9, 9) },
			{ id: 2, source: 'trainer', ref: 3, points: 50, at: at(8, 9) },
			{ id: 1, source: 'catch', ref: 4, points: 30, at: at(6, 9) }
		],
		now
	);
	assert.deepEqual(days.map((d) => [d.label, d.total, d.items.length]), [['Today', 52, 2], ['Yesterday', 50, 1], ['Sun 6 Dec', 30, 1]]);
});

test('achievements: grouped in order, the rarest three unlocked, progress on locked ones', () => {
	const a = (id: string, tier: AchievementTier, group: Achievement['group'], at: string | null, pibs: number, have = 0, goal = 1): Achievement => ({
		id, name: id, hint: '', tier, group, goal, have, at, pibs
	});
	const list = [
		a('badge1', 'bronze', 'Journey', '2026-12-09T10:00:00Z', 9),
		a('champion', 'gold', 'Journey', '2026-12-10T10:00:00Z', 3),
		a('own100', 'silver', 'Collector', null, 0, 63, 100),
		a('shiny', 'gold', 'Collector', '2026-12-10T11:00:00Z', 1),
		a('zone1', 'bronze', 'Turf', '2026-12-10T11:00:00Z', 2),
		a('streak7', 'silver', 'Habits', '2026-12-10T11:00:00Z', 4)
	];
	assert.deepEqual(
		achievementGroups(list).map((g) => [g.group, g.items.map((x) => x.id), g.got]),
		[['Journey', ['badge1', 'champion'], 2], ['Collector', ['own100', 'shiny'], 1], ['Turf', ['zone1'], 1], ['Habits', ['streak7'], 1]]
	);
	assert.deepEqual(rarest(list).map((x) => x.id), ['shiny', 'champion', 'streak7']);
	assert.equal(progressOf(list[2]), '63/100');
	assert.equal(progressOf(list[1]), '');
	assert.equal(progressOf(a('shiny', 'gold', 'Collector', null, 0)), '');
	assert.equal(sourceLabel('achievement'), 'Achievement');
});

test('recordValue: clocks, levels, days and turf to one place', () => {
	assert.equal(clock(12 * 3600 + 5 * 60 + 59), '12h 05m');
	assert.equal(recordValue('badges8', 3600), '1h 00m');
	assert.equal(recordValue('toplevel', 54), 'Lv 54');
	assert.equal(recordValue('streak', 1), '1 day');
	assert.equal(recordValue('streak', 7), '7 days');
	assert.equal(recordValue('turf', 120.5), '120.5');
	assert.equal(recordValue('turf', 120), '120');
	assert.equal(recordValue('owned', 63), '63');
});
