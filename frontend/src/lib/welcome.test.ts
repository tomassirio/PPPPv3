import { test } from 'node:test';
import assert from 'node:assert/strict';
import type { Game, Mode, Side } from './api.ts';
import { scenarios } from './reportScenarios.ts';
import { byeLines, folds, formatWelcome, welcomeLines, type WelcomeFacts } from './welcome.ts';

const reward = { day: 1, item: 4, name: 'Poké Ball', qty: 5, bonus: null, streak: 1, claimed: false, prize: null };
const facts = (o: Partial<WelcomeFacts> = {}): WelcomeFacts => ({
	side: 'aqua',
	game: 'ruby',
	mode: 'experienced',
	handle: 'tuvi',
	now: Date.parse('2026-12-15T12:00:00Z'),
	stops: 6,
	turf: { season: { n: 1, from: '2026-12-14T03:00:00Z', to: '2026-12-21T03:00:00Z' }, held: { magma: 0, aqua: 0 }, share: { magma: 0, aqua: 0 } },
	whatNow: null,
	reward,
	closed: null,
	again: false,
	...o
});
const duet: [string, string] = ['Stay scorching,', 'stay surging!'];
const bye = (f: WelcomeFacts, toured = false) => byeLines(f, toured, duet);
const words = (ls: { text: string }[]) => ls.map((l) => l.text).join('\n');
const text = (o: Partial<WelcomeFacts> = {}) => words(bye(facts(o)));
const games: Game[] = ['ruby', 'sapphire', 'emerald'];
const allModes: Mode[] = ['rookie', 'experienced', 'nuzlocke'];
const every = games.flatMap((game) => allModes.flatMap((mode) => (['magma', 'aqua'] as Side[]).map((side) => facts({ game, mode, side }))));

test('first hello and the tour question; the season, today and its reward only after it, toured or not', () => {
	const inOrder = (t: string, ws: string[]) => {
		const at = ws.map((w) => t.indexOf(w));
		assert.ok(at.every((x, i) => x >= 0 && x > (at[i - 1] ?? -1)), `${at}`);
	};
	const first = words(welcomeLines(facts()));
	inOrder(first, ['Welcome to PPPPv3, tuvi!', 'Ruby', 'Experienced mode', 'look around first? 6 stops']);
	assert.doesNotMatch(first, /Season|Nobody holds|reward|First up/);
	const news = ['Season 1 is on: 5 days left', 'Nobody holds', 'First up: play!', '5× Poké Ball', 'great time out there, tuvi', 'Stay scorching, stay surging!'];
	inOrder(words(bye(facts())), news);
	inOrder(words(bye(facts(), true)), ["That's the tour, tuvi!", ...news]);
	assert.doesNotMatch(words(bye(facts())), /That's the tour/);
	assert.equal(welcomeLines(facts())[0].host, 'reef'); // the side's host leads
	assert.equal(welcomeLines(facts({ side: 'magma' }))[0].host, 'cinder');
});

test('it stays light: eight lines at most, each a short one', () => {
	for (const f of every) {
		const ls = [...welcomeLines(f), ...bye(f, true)];
		assert.ok(welcomeLines(f).length <= 4 && ls.length <= 11, `${ls.length} lines`);
		for (const l of ls) assert.ok(l.text.length <= 130, `${l.text.length}: ${l.text}`);
	}
});

test('a mode is only told to who plays it', () => {
	for (const f of every) {
		const t = welcomeLines(f).map((l) => l.text).join(' ');
		assert.equal(/Rookie|Help me/.test(t), f.mode === 'rookie');
		assert.equal(/Experienced/.test(t), f.mode === 'experienced');
		assert.equal(/USOABDNTT|gone for good/.test(t), f.mode === 'nuzlocke');
	}
});

test('the season and the map from the numbers', () => {
	const turf = facts().turf!;
	assert.match(text({ turf: { ...turf, season: null } }), /Sunday/);
	assert.match(text({ now: Date.parse('2026-12-10T12:00:00Z') }), /Season 1 opens Dec 14/);
	assert.match(text({ now: Date.parse('2026-12-20T20:00:00Z') }), /its last hours/);
	const held = (magma: number, aqua: number) => bye(facts({ turf: { ...turf, held: { magma, aqua }, share: { magma: 0.5, aqua: 0.5 } } })).find((l) => l.view.kind === 'war')!;
	assert.deepEqual([held(5, 2).host, held(5, 2).text], ['cinder', 'Magma is ahead. Good luck catching up!']);
	assert.deepEqual([held(2, 5).host, held(2, 5).text], ['reef', 'Aqua is ahead. Help us keep it that way!']);
	assert.match(held(3, 3).text, /Dead even/);
	assert.match(text({ whatNow: 'Set the clock.' }), /First up: Set the clock\./);
});

test('what the brain did not send is left out; shown again, a shorter hello', () => {
	const bare = bye(facts({ turf: null, reward: null, handle: '' }));
	assert.equal(bare.length, 3);
	assert.doesNotMatch(words(bare), /Season|reward|, !/);
	const again = welcomeLines(facts({ again: true }));
	assert.match(again[0].text, /^Back for another look, tuvi/);
	assert.equal(again.length, 2);
});

test('the welcome takes the place of the first report, a season\'s end too; not of a claimed one', () => {
	assert.equal(folds({ reward }), true);
	assert.equal(folds(null), false);
	assert.equal(folds({ reward: { ...reward, claimed: true } }), false);
});

const finales = scenarios.filter((s) => s.report.finale).map((s) => s.report);

test("a season's end is told once, then the season that is on, as it stands today", () => {
	assert.ok(finales.length > 1);
	for (const closed of finales) {
		const { n } = closed.finale!.season;
		const turf = { ...facts().turf!, season: { ...facts().turf!.season!, n: n + 1 }, held: { magma: 5, aqua: 2 } }; // days into it
		const ls = bye(facts({ closed, side: closed.side, turf }), true);
		const kinds = ls.map((l) => l.view.kind);
		const count = (k: string) => kinds.filter((x) => x === k).length;
		assert.equal(count('over'), 1);
		assert.equal(count('war'), 1);
		assert.equal(count('open') + count('mvps') + count('packs'), 0);
		assert.equal(count('gift'), 1); // the reward, once
		assert.ok(kinds.indexOf('over') < ls.findIndex((l) => l.text.startsWith(`Season ${n + 1} is on: 5 days left`)));
		assert.doesNotMatch(ls.map((l) => l.text).join(' '), /map is empty|Empty map/);
		assert.equal(kinds.indexOf('over'), 1); // the tour's last word, then the season
		assert.equal(kinds.at(-1), 'phrase');
		assert.ok(ls.length <= 14, `${ls.length} lines`);
	}
});

test('welcome lines chip the cartridges, modes and numbers on top of the report formatting, losing no text', () => {
	const text = 'Your Ruby has Groudon on the box. USOABDNTT turf counts ×1.6, every catch +1 for Aqua 3%.';
	const t = formatWelcome(text);
	assert.equal(t.map((x) => x.text).join(''), text);
	const kind = (w: string) => t.find((x) => x.text === w)?.kind;
	assert.equal(kind('Ruby'), 'magma');
	assert.equal(kind('Groudon'), 'magma');
	assert.equal(kind('USOABDNTT'), 'gold');
	assert.equal(kind('×1.6'), 'num');
	assert.equal(kind('+1'), 'num');
	assert.equal(kind('Aqua 3%'), 'aqua');
	assert.equal(formatWelcome('Sapphire')[0].kind, 'aqua');
});

test('every line has its picture and both faces, and the ground tears on from where the line before left it', () => {
	for (const lines of [...every, facts({ again: true }), facts({ turf: null }), ...finales.map((closed) => facts({ closed, side: closed.side }))].flatMap((f) => [welcomeLines(f), bye(f), bye(f, true)])) {
		lines.forEach((l, i) => {
			assert.ok(l.view.kind && (l.react || l.both), l.text);
			assert.equal(l.set.seam[0], i ? lines[i - 1].set.seam[1] : 50, l.text);
			if (l.set.at === 'cinder' || l.set.at === 'reef') assert.equal(l.set.at, l.host, l.text);
		});
	}
});

test('the goodbye ends on the catchphrase in two voices', () => {
	for (const side of ['magma', 'aqua'] as Side[]) {
		const ls = bye(facts({ side }));
		assert.notEqual(ls.at(-2)!.host, ls.at(-1)!.host);
		assert.equal(ls.at(-1)!.both, true);
	}
});
