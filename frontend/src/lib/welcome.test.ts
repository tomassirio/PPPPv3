import { test } from 'node:test';
import assert from 'node:assert/strict';
import type { Game, Mode, Side } from './api.ts';
import { folds, formatWelcome, welcomeLines, type WelcomeFacts } from './welcome.ts';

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
	again: false,
	...o
});
const text = (o: Partial<WelcomeFacts> = {}) => welcomeLines(facts(o)).map((l) => l.text).join('\n');
const games: Game[] = ['ruby', 'sapphire', 'emerald'];
const allModes: Mode[] = ['rookie', 'experienced', 'nuzlocke'];
const every = games.flatMap((game) => allModes.flatMap((mode) => (['magma', 'aqua'] as Side[]).map((side) => facts({ game, mode, side }))));

test('one show: hello, the season, today with its reward, and the tour question last', () => {
	const t = text();
	const at = ['Welcome to PPPPv3, tuvi!', 'Ruby', 'Experienced mode', 'Season 1 is on: 5 days left', 'Nobody holds', 'First up: play!', '5× Poké Ball', 'look around first? 6 stops'].map((w) => t.indexOf(w));
	assert.ok(at.every((x, i) => x >= 0 && x > (at[i - 1] ?? -1)), `${at}`);
	assert.equal(welcomeLines(facts())[0].host, 'reef'); // the side's host leads
	assert.equal(welcomeLines(facts({ side: 'magma' }))[0].host, 'cinder');
});

test('it stays light: eight lines at most, each a short one', () => {
	for (const f of every) {
		const ls = welcomeLines(f);
		assert.ok(ls.length <= 8, `${ls.length} lines`);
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
	const held = (magma: number, aqua: number) => welcomeLines(facts({ turf: { ...turf, held: { magma, aqua }, share: { magma: 0.5, aqua: 0.5 } } })).find((l) => l.view.kind === 'war')!;
	assert.deepEqual([held(5, 2).host, held(5, 2).text], ['cinder', 'Magma is ahead. Good luck catching up!']);
	assert.deepEqual([held(2, 5).host, held(2, 5).text], ['reef', 'Aqua is ahead. Help us keep it that way!']);
	assert.match(held(3, 3).text, /Dead even/);
	assert.match(text({ whatNow: 'Set the clock.' }), /First up: Set the clock\./);
});

test('what the brain did not send is left out; shown again, a shorter hello', () => {
	const bare = welcomeLines(facts({ turf: null, reward: null }));
	assert.equal(bare.length, 5);
	assert.doesNotMatch(bare.map((l) => l.text).join(' '), /Season|reward/);
	const again = welcomeLines(facts({ again: true, reward: null }));
	assert.match(again[0].text, /^Back for another look, tuvi/);
	assert.ok(again.length <= 5);
});

test("the welcome takes the place of a report with only a reward: not a claimed one's, a season's end or a pack", () => {
	const r = { reward, finale: null, pack: null };
	assert.equal(folds(r), true);
	assert.equal(folds(null), false);
	assert.equal(folds({ ...r, reward: { ...reward, claimed: true } }), false);
	assert.equal(folds({ ...r, pack: { season: 5, packs: [] } }), false);
	assert.equal(folds({ ...r, finale: {} as never }), false);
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
	for (const lines of [...every, facts({ again: true }), facts({ turf: null })].map(welcomeLines)) {
		lines.forEach((l, i) => {
			assert.ok(l.view.kind && l.react, l.text);
			assert.equal(l.set.seam[0], i ? lines[i - 1].set.seam[1] : 50, l.text);
			if (l.set.at === 'cinder' || l.set.at === 'reef') assert.equal(l.set.at, l.host, l.text);
		});
	}
});
