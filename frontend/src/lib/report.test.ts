// node --test (npm test): the daily report's lines.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { hash, lines, list, loser, rewardText } from './report.ts';
import type { Report } from './api.ts';

const report = (over: Partial<Report> = {}): Report => ({
	tick: '2026-12-08T19:00:00Z',
	side: 'magma',
	war: {
		score: { magma: 20, aqua: 23 },
		flips: [{ zone: 'route-104', name: 'Route 104', from: 'magma', to: 'aqua' }],
		closest: { id: 'route-110', name: 'Route 110', share: 0.52 },
		weekLeader: 'aqua'
	},
	you: { points: 41.5, tipped: [], rank: 7, rankDelta: 2, title: '' },
	crowd: { mvp: { magma: { pib: 1, name: 'Ana', side: 'magma', points: 60 } }, firsts: [], newcomers: [] },
	forecast: { weather: { sun: 18, rain: 21 }, atRisk: [{ id: 'route-110', name: 'Route 110', share: 0.52 }], needYou: [] },
	reward: { day: 12, item: 3, name: 'Great Ball', qty: 3, bonus: null, streak: 4, claimed: false },
	...over
});

test('the loser is the side holding fewer zones; a tie has none', () => {
	assert.equal(loser(report()), 'magma');
	assert.equal(loser(report({ war: { ...report().war, score: { magma: 5, aqua: 5 } } })), null);
});

test("the losing side's host is salty, the winner opens", () => {
	const ls = lines(report());
	assert.equal(ls[0].host, 'marlin'); // Aqua won the night
	assert.equal(ls[0].salty, false);
	const war = ls.filter((l) => l.segment === 'war');
	assert.equal(war[1].host, 'cinder');
	assert.equal(war[1].salty, true);
	assert.match(war[1].text, /Route 104/);
	assert.match(war[1].text, /Route 110, 52–48/);
});

test('segments with no data are skipped', () => {
	const quiet = report({
		you: null,
		crowd: { mvp: {}, firsts: [], newcomers: [] },
		forecast: { weather: { sun: 0, rain: 0 }, atRisk: [], needYou: [] }
	});
	assert.deepEqual([...new Set(lines(quiet).map((l) => l.segment))], ['war', 'reward']);
	const full = lines(report({ crowd: { mvp: {}, firsts: [{ pib: 2, name: 'Bo', side: 'aqua', species: 359, speciesName: 'ABSOL' }], newcomers: [] } }));
	assert.deepEqual([...new Set(full.map((l) => l.segment))], ['war', 'you', 'crowd', 'forecast', 'reward']);
	assert.ok(full.length >= 6 && full.length <= 8, `${full.length} lines`);
});

test('your day, the forecast link and the reward', () => {
	const ls = lines(report({ forecast: { weather: { sun: 1, rain: 2 }, atRisk: [], needYou: [{ id: 'route-111', name: 'Route 111', share: 0.3 }] } }));
	const you = ls.find((l) => l.segment === 'you');
	assert.equal(you?.host, 'cinder');
	assert.match(you!.text, /41\.5 points.*Up 2 to #7/);
	const fc = ls.find((l) => l.segment === 'forecast');
	assert.equal(fc?.href, '/turf/route-111');
	assert.equal(ls.at(-1)?.text, 'Day 12 of your calendar: 3× Great Ball.');
	assert.equal(
		rewardText({ day: 7, item: 68, name: 'Rare Candy', qty: 2, bonus: { item: 110, name: 'Nugget', qty: 1 }, streak: 7, claimed: false }),
		'Day 7 of your calendar: 2× Rare Candy, plus a 7-tick streak bonus: 1× Nugget.'
	);
});

test('a tick always reads the same; ticks differ', () => {
	assert.deepEqual(lines(report()), lines(report()));
	assert.equal(hash('a'), hash('a'));
	const texts = new Set(['07', '08', '09', '10', '11'].map((d) => lines(report({ tick: `2026-12-${d}T19:00:00Z` }))[0].text));
	assert.ok(texts.size > 1, 'every tick read the same opener');
});

test('list', () => {
	assert.equal(list(['A']), 'A');
	assert.equal(list(['A', 'B']), 'A and B');
	assert.equal(list(['A', 'B', 'C']), 'A, B and C');
	assert.equal(list(['A', 'B', 'C', 'D']), 'A, B and 2 more');
});
