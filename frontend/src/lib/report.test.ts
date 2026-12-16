// node --test (npm test): the daily report's lines.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { claimError, formatLine, gauge, hash, lines, list, loser, moodOf, prizeText, rewardText, type Said } from './report.ts';
import { catchphraseBlip, voiceBlip } from './voice.ts';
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
	forecast: { tint: { magma: 18, aqua: 21 }, atRisk: [{ id: 'route-110', name: 'Route 110', share: 0.52 }], needYou: [] },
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
	assert.equal(ls[0].host, 'reef'); // Aqua won the night
	assert.equal(ls[0].salty, false);
	const war = ls.filter((l) => l.segment === 'war');
	assert.equal(war[1].host, 'cinder');
	assert.equal(war[1].salty, true);
	assert.match(war[1].text, /Route 104/);
	assert.match(war[1].text, /Route 110, 52–48/);
});

test('segments with no data are skipped and daily reports stay short', () => {
	const quiet = report({
		you: null,
		crowd: { mvp: {}, firsts: [], newcomers: [] },
		forecast: { tint: { magma: 0, aqua: 0 }, atRisk: [], needYou: [] }
	});
	assert.deepEqual([...new Set(lines(quiet).map((l) => l.segment))], ['war', 'reward', 'signoff']);
	const full = lines(report({ crowd: { mvp: {}, firsts: [{ pib: 2, name: 'Bo', side: 'aqua', species: 359, speciesName: 'ABSOL' }], newcomers: [] } }));
	assert.deepEqual([...new Set(full.map((l) => l.segment))], ['war', 'crowd', 'you', 'reward', 'signoff']);
	assert.ok(full.length >= 5 && full.length <= 6, `${full.length} lines`);
	assert.equal(full.at(-1)?.both, true);
});

test('your day, the forecast link and the reward', () => {
	const ls = lines(report({ forecast: { tint: { magma: 1, aqua: 2 }, atRisk: [], needYou: [{ id: 'route-111', name: 'Route 111', share: 0.3 }] } }));
	const you = ls.find((l) => l.segment === 'you');
	assert.equal(you?.host, 'cinder');
	assert.match(you!.text, /41\.5 points.*Up 2 to #7/);
	assert.equal(you?.href, '/turf/route-111');
	// Forecast stands alone when the player had no points yesterday.
	const onlyFc = lines(report({ you: null, forecast: { tint: { magma: 1, aqua: 2 }, atRisk: [], needYou: [{ id: 'route-111', name: 'Route 111', share: 0.3 }] } }));
	assert.equal(onlyFc.find((l) => l.segment === 'forecast')?.href, '/turf/route-111');
	assert.equal(ls.find((l) => l.segment === 'reward')?.text, 'Day 12 of your calendar: 3× Great Ball.');
	assert.equal(ls.at(-1)?.segment, 'signoff');
	assert.equal(ls.at(-1)?.both, true);
	assert.equal(ls.at(-1)?.duet?.length, 2);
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

test('the finale is a theatrical championship broadcast with a dedicated prize reveal', () => {
	const r = report({
		finale: { season: season(), mvp: { aqua: { pib: 2, name: 'Bo', side: 'aqua', points: 310 } }, prize: { species: 251, level: 5, name: 'Celebi' } }
	});
	const ls = lines(r);
	const fin = ls.filter((l) => l.segment === 'finale');
	const prize = ls.find((l) => l.segment === 'prize');
	assert.equal(ls[0].segment, 'finale');
	assert.match(fin[0].text, /Season 2.*Magma 46%, Aqua 41%/);
	assert.equal(fin[0].host, 'cinder');
	assert.ok(fin.some((l) => /Bo for Aqua \(310\)/.test(l.text)), 'MVP callout present');
	const crown = fin.find((l) => /takes|belongs/.test(l.text));
	assert.equal(crown?.host, 'cinder');
	assert.equal(crown?.salty, false);
	const salty = fin.find((l) => l.host === 'reef' && l.salty);
	assert.ok(salty, "the loser's host is salty");
	assert.ok(prize, 'dedicated prize reveal segment present');
	assert.match(prize!.text, /Celebi Lv 5/);
	assert.match(fin.at(-1)!.text, /Season 3 starts now: the map is empty!/);
	assert.equal(ls.at(-2)?.segment, 'reward');
	assert.equal(ls.at(-1)?.segment, 'signoff');
	assert.equal(ls.at(-1)?.both, true);
});

test('day 1 of a season is a dedicated kickoff broadcast with no previous-day recap', () => {
	const r = report({
		season: {
			n: 1,
			pos: 1,
			day: 1,
			totalDays: 7,
			from: '2026-04-12T00:00:00Z',
			to: '2026-04-19T00:00:00Z',
			prized: true,
			prizeSpecies: 151,
			prizeHint: 'A playful phantom said to hold the DNA of every Pokémon.',
			jackpots: ['Route 110', 'Lilycove City']
		}
	});
	const ls = lines(r);
	assert.equal(ls[0].segment, 'season');
	assert.ok(ls.some((l) => l.segment === 'season' && /Route 110 and Lilycove City count ×10 on the map this season/.test(l.text)), 'names the ×10 zones');
	assert.match(ls[0].text, /Season 1/);
	assert.ok(ls.some((l) => l.segment === 'prize' && /playful phantom/.test(l.hint ?? '')), 'includes mystery prize clue on its own prize beat');
	assert.ok(
		ls.every((l) => l.segment === 'season' || l.segment === 'prize' || l.segment === 'reward' || l.segment === 'signoff'),
		`Day 1 skips war/you/crowd/forecast (got ${ls.map((l) => l.segment).join(', ')})`
	);
	assert.equal(ls.at(-2)?.segment, 'reward');
	assert.equal(ls.at(-1)?.segment, 'signoff');
	assert.equal(ls.at(-1)?.both, true);
	assert.ok(ls.length <= 5, `day 1 kickoff stays crisp (${ls.length} lines)`);
});

test('a draw has its own lines; a Grand Champion and the pack', () => {
	const draw = lines(report({ finale: { season: season({ winner: '' }), mvp: {}, prize: { item: 1, name: 'Master Ball' } } }));
	const fin = draw.filter((l) => l.segment === 'finale');
	const prize = draw.find((l) => l.segment === 'prize');
	assert.ok(fin.some((l) => /A draw!/.test(l.text)));
	assert.ok(fin.every((l) => !l.salty));
	assert.ok(prize && /Master Ball/.test(prize.text));
	// Past the cycle with no new one, a draw pays nothing and says so.
	const bare = lines(report({ finale: { season: season({ winner: '', prized: false }), mvp: {}, prize: null } }));
	assert.ok(bare.every((l) => !/Master Ball/.test(l.text)));
	const grand = lines(
		report({
			finale: { season: season({ n: 5, pos: 5, grand: 'aqua', winner: 'aqua' }), mvp: {}, prize: null },
			pack: { season: 5, packs: [] }
		})
	);
	assert.ok(grand.some((l) => l.text === 'And that closes the cycle: Aqua is Grand Champion!' && l.host === 'reef'));
	assert.ok(grand.some((l) => /choose your legendary pack/.test(l.text)));
	assert.ok(grand.every((l) => !/Season 6/.test(l.text)), 'Season 6 stays hidden when nextCycle is off');
	const grandNext = lines(
		report({
			finale: { season: season({ n: 5, pos: 5, grand: 'aqua', winner: 'aqua', nextCycle: true }), mvp: {}, prize: null },
			pack: { season: 5, packs: [] }
		})
	);
	assert.ok(grandNext.some((l) => /Season 6 starts now/.test(l.text)), 'Season 6 announced when PPPP_SEASON_NEW_CYCLE is on');
	// Days later the pack still waits, folded into the reward line.
	const later = lines(report({ pack: { season: 5, packs: [] } }));
	assert.match(later.find((l) => l.segment === 'reward')!.text, /pack is waiting/);
	assert.equal(prizeText({ species: 151, level: 5, name: 'Mew' }), 'Mew Lv 5');
});

test('claimError: 409 is claimed, anything else asks for a retry', () => {
	const http = (status: number, message: string) => Object.assign(new Error(message), { status });
	assert.equal(claimError(http(409, 'claimed already')), '');
	assert.equal(claimError(http(500, 'HTTP 500')), 'The claim failed: HTTP 500. Try again.');
	assert.equal(claimError(new TypeError('Failed to fetch')), 'No connection, the claim did not go through. Try again.');
});

test('formatLine highlights sides, rank changes, rewards and numbers without losing text', () => {
	const samples = [
		"Last night's count: Magma 20, Aqua 23. Aqua leads the week.",
		'You put in 41.5 points. Up 2 to #7.',
		'Your day: 10 points. Down 1 to #9.',
		'Day 7 of your calendar: 2× Rare Candy, plus a 7-tick streak bonus: 1× Nugget.',
		'Today Hoenn shows Magma red in 18 zones, Aqua blue in 21.',
		'And Route 110 and Lilycove City count ×10 on the map this season!'
	];
	for (const s of samples) {
		const toks = formatLine(s);
		assert.equal(toks.map((t) => t.text).join(''), s);
	}
	assert.deepEqual(
		formatLine('You put in 41.5 points. Up 2 to #7.').filter((t) => t.kind !== 'plain'),
		[
			{ kind: 'num', text: '41.5 points' },
			{ kind: 'up', text: 'Up 2 to #7' }
		]
	);
	assert.deepEqual(
		formatLine('Day 12 of your calendar: 3× Great Ball.').filter((t) => t.kind !== 'plain'),
		[
			{ kind: 'gold', text: 'Day 12' },
			{ kind: 'gold', text: '3× Great Ball' }
		]
	);
	assert.deepEqual(
		formatLine("Last night's count: Magma 20, Aqua 23.").filter((t) => t.kind !== 'plain'),
		[
			{ kind: 'magma', text: 'Magma 20' },
			{ kind: 'aqua', text: 'Aqua 23' }
		]
	);
});

test('moodOf maps speaker and reacting co-host expressions', () => {
	const winWar: Said = { host: 'cinder', segment: 'war', text: 'Magma holds 12 zones, Aqua 4.', salty: false };
	assert.equal(moodOf(winWar, 'cinder'), 'smug');
	assert.equal(moodOf(winWar, 'reef'), 'salty');

	const lostZones: Said = { host: 'reef', segment: 'war', text: 'Hmph. We lost Route 101.', salty: true };
	assert.equal(moodOf(lostZones, 'reef'), 'shocked');
	assert.equal(moodOf(lostZones, 'cinder'), 'smug');

	const reward: Said = { host: 'cinder', segment: 'reward', text: 'Day 2 of your calendar: 1× Revive.', salty: false };
	assert.equal(moodOf(reward, 'cinder'), 'hyped');
	assert.equal(moodOf(reward, 'reef'), 'happy');
});

test('voiceBlip gives Cinder and Reef distinct pitches and skips punctuation', () => {
	assert.equal(voiceBlip('cinder', 'happy', ' '), null);
	assert.equal(voiceBlip('reef', 'happy', '!'), null);
	const c = voiceBlip('cinder', 'happy', 'A')!;
	const r = voiceBlip('reef', 'happy', 'A')!;
	assert.ok(c.freq > r.freq, 'Cinder speaks higher than Reef');
	assert.ok(voiceBlip('cinder', 'hyped', 'A')!.freq > c.freq, 'hyped lifts pitch');
	assert.ok(voiceBlip('reef', 'salty', 'A')!.freq < r.freq, 'salty drops pitch');
});

test('catchphraseBlip lifts pitch enthusiastically with progress and adds harmonic formant', () => {
	assert.equal(catchphraseBlip('cinder', ' ', 0.5), null);
	const start = catchphraseBlip('cinder', 'D', 0)!;
	const end = catchphraseBlip('cinder', 'D', 1)!;
	const bang = catchphraseBlip('reef', '!', 1)!;
	assert.ok(end.freq > start.freq, 'pitch rises across the catchphrase');
	assert.ok(start.endFreq > start.freq, 'excited upward scoop');
	assert.ok(start.harmonicFreq > start.freq, 'includes harmonic overtone');
	assert.ok(bang.duration > 0.1, 'exclamation mark gets a punchy sustained cheer');
});

test("the turf war gauge: the shares before and after the tick, the zones, who grew; none without shares", () => {
	const war = { score: { magma: 21, aqua: 20 }, flips: [], closest: null, weekLeader: 'magma' as const };
	const g = gauge({ war: { ...war, share: { magma: 0.524, aqua: 0.476 }, prevShare: { magma: 0.5, aqua: 0.49 } } });
	assert.deepEqual(g, { from: { magma: 50, aqua: 49 }, to: { magma: 52, aqua: 48 }, zones: { magma: 21, aqua: 20 }, grew: ['magma'] });
	assert.deepEqual(gauge({ war: { ...war, share: { magma: 0.1, aqua: 0.2 } } })?.from, { magma: 0, aqua: 0 });
	assert.equal(gauge({ war }), null);
});
