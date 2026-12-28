// node --test (npm test): the daily report's lines.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { claimError, formatLine, lines, list, loser, moodOf, playsItself, prizeText, seam, seenKey, type Said } from './report.ts';
import { draw, script } from './reportScript.ts';
import { scenarios } from './reportScenarios.ts';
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

test('a report plays by itself until claimed or skipped, and again in the run after a Start over', () => {
	const r = report();
	const skipped = seenKey(1, r.tick);
	assert.equal(playsItself(r, 1, null), true);
	assert.equal(playsItself(r, 1, skipped), false);
	assert.equal(playsItself(r, 2, skipped), true);
	assert.equal(playsItself(report({ tick: '2026-12-09T19:00:00Z' }), 1, skipped), true);
	assert.equal(playsItself(report({ reward: { ...r.reward, claimed: true } }), 2, null), false);
});

test('the loser is the side holding fewer zones; a tie has none', () => {
	assert.equal(loser(report()), 'magma');
	assert.equal(loser(report({ war: { ...report().war, score: { magma: 5, aqua: 5 } } })), null);
});

const at = (ls: Said[], segment: Said['segment']) => ls.find((l) => l.segment === segment);

test('you come first, then the side ahead opens the war and the other answers', () => {
	const ls = lines(report());
	assert.equal(ls[0].segment, 'you');
	assert.equal(ls[0].host, 'cinder');
	assert.deepEqual(ls[0].view, { kind: 'you', points: 41.5, rank: 7, delta: 2, note: '' });
	const war = ls.filter((l) => l.segment === 'war');
	assert.deepEqual(war.map((l) => [l.host, l.salty]), [['reef', false], ['cinder', true]]); // Aqua won the night
	assert.match(war[1].text, /Route 104/);
	assert.deepEqual(war[0].view, { kind: 'war', score: { magma: 20, aqua: 23 }, moved: [{ text: 'Route 104 to Aqua', side: 'aqua' }] });
	assert.equal(war[1].view, war[0].view); // the answer adds to what is there: nothing slams in again
	assert.ok(war[1].late && !war[0].late);
});

test('segments with no data are skipped; one idea a bubble keeps the night short', () => {
	const quiet = report({
		you: null,
		crowd: { mvp: {}, firsts: [], newcomers: [] },
		forecast: { tint: { magma: 0, aqua: 0 }, atRisk: [], needYou: [] }
	});
	assert.deepEqual(lines(quiet).map((l) => l.segment), ['war', 'war', 'reward', 'signoff']);
	const full = lines(report({ crowd: { mvp: {}, firsts: [{ pib: 2, name: 'Bo', side: 'aqua', species: 359, speciesName: 'ABSOL' }], newcomers: [] } }));
	assert.deepEqual(full.map((l) => l.segment), ['you', 'war', 'war', 'crowd', 'forecast', 'reward', 'signoff']);
	assert.equal(at(full, 'crowd')?.host, 'reef'); // the catcher's own host
	assert.match(at(full, 'crowd')!.text, /Bo.*ABSOL|ABSOL.*Bo/);
	assert.equal(full.at(-1)?.both, true);
});

test('your night is told by the best of it', () => {
	const you = (over: Partial<NonNullable<Report['you']>>) => at(lines(report({ you: { points: 1, tipped: [], rank: 7, rankDelta: 0, title: '', ...over } })), 'you')!;
	assert.match(you({ title: 'Magma Ace', tipped: ['Route 104'], rankDelta: 3 }).text, /Magma Ace/);
	assert.match(you({ tipped: ['Route 104', 'Route 110'], rankDelta: 3 }).text, /Route 104 and Route 110/);
	assert.ok(script.cinder.first.includes(you({ rank: 1, rankDelta: 1 }).text));
	assert.ok(script.cinder.up.includes(you({ rankDelta: 1 }).text));
	assert.ok(script.cinder.down.includes(you({ rankDelta: -1 }).text));
	assert.ok(script.cinder.points.includes(you({ rank: 0 }).text));
	assert.equal((you({ tipped: ['Route 104'] }).view as { note: string }).note, 'You took Route 104');
	assert.equal((you({ title: 'Magma Ace', tipped: ['Route 104'] }).view as { note: string }).note, 'Magma Ace');
});

test('the war: a comeback, a landslide, a hair, a tie', () => {
	const war = (magma: number, aqua: number, over: Partial<Report['war']> = {}) =>
		lines(report({ war: { score: { magma, aqua }, flips: [], closest: null, weekLeader: '', ...over } })).filter((l) => l.segment === 'war');
	const back = war(24, 20, { share: { magma: 0.5, aqua: 0.4 }, prevShare: { magma: 0.4, aqua: 0.5 } });
	assert.ok(script.cinder.turned.includes(back[0].text));
	assert.deepEqual(back[0].set.seam, [44, 56]); // from the shares before to the shares after
	assert.deepEqual(back[1].set.seam, [56, 56]);
	assert.ok(script.reef.landslide.includes(war(10, 30)[0].text));
	assert.ok(script.reef.narrow.includes(war(20, 21)[0].text));
	assert.ok(script.reef.behind.includes(war(25, 20)[1].text));
	const tie = war(20, 20);
	assert.ok(draw.night.includes(tie[0].text) && draw.calm.includes(tie[1].text));
	assert.ok(tie.every((l) => !l.salty));
});

test('one thing to do today, and the reward', () => {
	const near = { id: 'route-111', name: 'Route 111', share: 0.3 };
	const attack = at(lines(report({ forecast: { tint: { magma: 1, aqua: 2 }, atRisk: [{ id: 'route-110', name: 'Route 110', share: 0.52 }], needYou: [near] } })), 'forecast');
	assert.equal(attack?.href, '/turf/route-111');
	assert.ok(script.cinder.attack('Route 111').includes(attack!.text));
	assert.deepEqual(attack!.view, { kind: 'zone', name: 'Route 111', share: { magma: 0.3, aqua: 0.7 } });
	assert.ok(script.cinder.defend('Route 110').includes(at(lines(report()), 'forecast')!.text)); // nothing to take: hold
	const reward = at(lines(report()), 'reward');
	assert.match(reward!.text, /3× Great Ball/);
	assert.equal((reward!.view as { day: number }).day, 12);
	const bonus = at(lines(report({ reward: { day: 7, item: 68, name: 'Rare Candy', qty: 2, bonus: { item: 110, name: 'Nugget', qty: 1 }, streak: 7, claimed: false, prize: null } })), 'reward');
	assert.match(bonus!.text, /7 days straight/);
	assert.deepEqual((bonus!.view as { items: { name: string }[] }).items.map((x) => x.name), ['Rare Candy', 'Nugget']);
});

test('a tick always reads the same; the next one never repeats a line', () => {
	assert.deepEqual(lines(report()), lines(report()));
	const night = (d: number) => lines(report({ tick: new Date(Date.UTC(2026, 11, d, 19)).toISOString() })).map((l) => l.text);
	for (let d = 8; d < 20; d++) night(d).forEach((t, i) => assert.notEqual(t, night(d + 1)[i]));
});

test("every line is short, and the hosts never share one", () => {
	const z = { text: 'Route 104', many: false };
	const all = (h: 'cinder' | 'reef') =>
		Object.values(script[h]).flatMap((v) => (typeof v === 'function' ? (v as (a: never, b: never) => string[])((/\.text/.test(String(v)) ? z : 'Ana') as never, 'ABSOL' as never) : v));
	for (const t of [...all('cinder'), ...all('reef'), ...Object.values(draw).flat()]) assert.ok(t.split(' ').length <= 16, t);
	assert.deepEqual(all('cinder').filter((t) => all('reef').includes(t)), []);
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
	assert.match(fin[0].text, /Season 2/);
	assert.equal(fin[0].host, 'cinder');
	assert.match(fin[1].text, /Bo/); // the beaten side's host gives credit
	assert.deepEqual(fin[1].view, { kind: 'mvps', who: [{ name: 'Bo', points: 310, side: 'aqua' }] });
	assert.equal(fin[2].set.at, 'cinder-won');
	assert.equal(fin[3].view, fin[2].view);
	assert.ok(script.cinder.won(2).includes(fin[2].text));
	assert.ok(fin[3].host === 'reef' && fin[3].salty, "the loser's host is salty");
	assert.match(prize!.text, /Celebi Lv 5/);
	assert.match(fin.at(-1)!.text, /Season 3 starts now/);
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
	assert.ok(ls.some((l) => l.segment === 'season' && /Route 110 and Lilycove City are worth ×10 this season/.test(l.text)), 'names the ×10 zones');
	assert.match(ls[0].text, /Season 1/);
	assert.ok(ls.some((l) => l.segment === 'prize' && l.view.kind === 'tease' && /playful phantom/.test(l.view.hint)), 'includes mystery prize clue on its own prize beat');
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
	assert.ok(fin.some((l) => /A DRAW/.test(l.text)));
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
	assert.ok(grand.some((l) => /Aqua is Grand Champion/.test(l.text) && l.host === 'reef'));
	assert.ok(grand.some((l) => script.cinder.pack.includes(l.text)));
	assert.ok(grand.every((l) => !/Season 6/.test(l.text)), 'Season 6 stays hidden when nextCycle is off');
	const grandNext = lines(
		report({
			finale: { season: season({ n: 5, pos: 5, grand: 'aqua', winner: 'aqua', nextCycle: true }), mvp: {}, prize: null },
			pack: { season: 5, packs: [] }
		})
	);
	assert.ok(grandNext.some((l) => /Season 6 starts now/.test(l.text)), 'Season 6 announced when PPPP_SEASON_NEW_CYCLE is on');
	// Days later the pack still waits, right before the sign-off that shows it.
	const later = lines(report({ pack: { season: 5, packs: [] } }));
	assert.ok(script.cinder.pack.includes(later.at(-2)!.text));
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
		'7 days straight? Respect. 1× Nugget.',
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
	const winWar: Omit<Said, 'view' | 'set'> = { host: 'cinder', segment: 'war', text: 'Magma holds 12 zones, Aqua 4.', salty: false };
	assert.equal(moodOf(winWar, 'cinder'), 'smug');
	assert.equal(moodOf(winWar, 'reef'), 'salty');

	const lostZones: Omit<Said, 'view' | 'set'> = { host: 'reef', segment: 'war', text: 'Hmph. We lost Route 101.', salty: true };
	assert.equal(moodOf(lostZones, 'reef'), 'shocked');
	assert.equal(moodOf(lostZones, 'cinder'), 'smug');

	const reward: Omit<Said, 'view' | 'set'> = { host: 'cinder', segment: 'reward', text: 'Day 2 of your calendar: 1× Revive.', salty: false };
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

test('the seam: the shares, never so far that a host has nothing to stand on', () => {
	assert.equal(seam({ magma: 0.31, aqua: 0.31 }), 50);
	assert.equal(seam({ magma: 0, aqua: 0 }), 50);
	assert.equal(seam({ magma: 1, aqua: 0 }), 80);
	assert.equal(seam({ magma: 0, aqua: 0.4 }), 20);
});

test('every line of every report has its picture, on ground that fits it', () => {
	const shown = new Set<string>();
	for (const { id, report: r } of scenarios) {
		const ls = lines(r);
		for (const [n, l] of ls.entries()) {
			assert.ok(l.view && l.set, `${id} ${n}`);
			shown.add(l.view.kind);
			// alone on stage: the speaker, on their own colour
			if (l.set.at === 'cinder' || l.set.at === 'reef') {
				assert.equal(l.set.at, l.host, `${id} ${n}`);
				if (!l.set.ground) assert.equal(l.set.seam[1] > 100, l.host === 'cinder', `${id} ${n}`);
			}
			// a seam that slides starts where the last one like it was
			if (n && ls[n - 1].view === l.view) assert.equal(l.set.seam[0], ls[n - 1].set.seam[1], `${id} ${n}`);
		}
		const end = ls.at(-1)!;
		assert.ok(end.duet && end.set.at === 'both' && end.view.kind === 'phrase' && end.view.duet === end.duet, id); // Cinder's half is the first
	}
	assert.deepEqual([...shown].sort(), ['drawn', 'farewell', 'first', 'gift', 'grand', 'hello', 'mvp', 'mvps', 'open', 'over', 'packs', 'phrase', 'prize', 'tease', 'ten', 'war', 'won', 'you', 'zone']);
});

test('formatLine: a prize stops at the end of its sentence', () => {
	const gold = (s: string) => formatLine(s).filter((t) => t.kind === 'gold').map((t) => t.text);
	assert.deepEqual(gold('For you: 5× Poké Ball! Go make some noise!'), ['5× Poké Ball']);
	assert.deepEqual(gold('3× Ultra Ball? Mine.'), ['3× Ultra Ball']);
});
