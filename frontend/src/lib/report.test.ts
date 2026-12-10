// node --test (npm test): the daily report's lines.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { claimError, hash, lines, list, loser, prizeText, rewardText } from './report.ts';
import type { Report, Season } from './api.ts';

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
	reward: { day: 12, item: 3, name: 'Great Ball', qty: 3, bonus: null, streak: 4, claimed: false, prize: null },
	finale: null,
	pack: null,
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
		rewardText({ day: 7, item: 68, name: 'Rare Candy', qty: 2, bonus: { item: 110, name: 'Nugget', qty: 1 }, streak: 7, claimed: false, prize: null }),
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

const season = (over: Partial<Season> = {}): Season => ({
	n: 2, cycle: 1, pos: 2, from: '2026-12-21T03:00:00Z', to: '2026-12-28T03:00:00Z',
	share: { magma: 0.463, aqua: 0.41 }, winner: 'magma', grand: '', prized: true, ...over
});

test('the finale opens the report: shares, MVPs, the crown with a salty loser, your prize, the next season', () => {
	const r = report({
		finale: { season: season(), mvp: { aqua: { pib: 2, name: 'Bo', side: 'aqua', points: 310 } }, prize: { species: 251, level: 5, name: 'Celebi' } }
	});
	const ls = lines(r);
	const fin = ls.filter((l) => l.segment === 'finale');
	assert.equal(ls[0].segment, 'finale');
	assert.match(fin[0].text, /Season 2.*Magma 46%, Aqua 41%/);
	assert.equal(fin[0].host, 'cinder');
	assert.match(fin[1].text, /Bo for Aqua \(310\)/);
	const crown = fin.find((l) => /takes|belongs/.test(l.text));
	assert.equal(crown?.host, 'cinder');
	assert.equal(crown?.salty, false);
	const salty = fin.find((l) => l.host === 'marlin' && l.salty);
	assert.ok(salty, 'the loser\'s host is salty');
	assert.ok(fin.some((l) => l.text === 'Your prize: Celebi Lv 5.'));
	assert.equal(fin.at(-1)?.text, 'Season 3 starts now: the map is empty.');
	assert.equal(ls.at(-1)?.segment, 'reward'); // the usual segments follow
});

test('a draw has its own lines; a Grand Champion and the pack', () => {
	const draw = lines(report({ finale: { season: season({ winner: '' }), mvp: {}, prize: { item: 1, name: 'Master Ball' } } }));
	const fin = draw.filter((l) => l.segment === 'finale');
	assert.ok(fin.some((l) => /A draw!/.test(l.text)));
	assert.ok(fin.every((l) => !l.salty));
	assert.ok(fin.some((l) => l.text === 'Your prize: a Master Ball.'));
	// Past the cycle with no new one, a draw pays nothing and says so.
	const bare = lines(report({ finale: { season: season({ winner: '', prized: false }), mvp: {}, prize: null } }));
	assert.ok(bare.every((l) => !/Master Ball/.test(l.text)));
	const grand = lines(
		report({
			finale: { season: season({ n: 5, pos: 5, grand: 'aqua', winner: 'aqua' }), mvp: {}, prize: null },
			pack: { season: 5, packs: [] }
		})
	);
	assert.ok(grand.some((l) => l.text === 'And that closes the cycle: Aqua is Grand Champion!' && l.host === 'marlin'));
	assert.ok(grand.some((l) => /choose one pack/.test(l.text)));
	// Days later the pack still waits, before the reward.
	const later = lines(report({ pack: { season: 5, packs: [] } }));
	assert.match(later.at(-2)!.text, /pack is waiting/);
	assert.equal(prizeText({ species: 151, level: 5, name: 'Mew' }), 'Mew Lv 5');
});

test('claimError: 409 is claimed, anything else asks for a retry', () => {
	const http = (status: number, message: string) => Object.assign(new Error(message), { status });
	assert.equal(claimError(http(409, 'claimed already')), '');
	assert.equal(claimError(http(500, 'HTTP 500')), 'The claim failed: HTTP 500. Try again.');
	assert.equal(claimError(new TypeError('Failed to fetch')), 'No connection, the claim did not go through. Try again.');
});
