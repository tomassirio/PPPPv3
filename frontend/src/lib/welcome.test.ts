import { test } from 'node:test';
import assert from 'node:assert/strict';
import type { Game, Mode, Side } from './api.ts';
import { cartridge, formatWelcome, seasonLines, tickText, welcomeLines, type SeasonFacts } from './welcome.ts';

test("the side's host leads the welcome, the other teases, and it ends on the tour question", () => {
	const m = welcomeLines('magma', 'sapphire', 'experienced', 'tuvi', 6);
	assert.equal(m[0].host, 'cinder');
	assert.match(m[0].text, /Welcome to PPPPv3, tuvi!/);
	assert.ok(m.some((l) => l.host === 'reef'));
	assert.match(m.at(-1)!.text, /look around first\? 6 stops/);
	assert.match(m.map((l) => l.text).join(' '), /Sapphire/);
	const a = welcomeLines('aqua', 'ruby', 'rookie', '', 7);
	assert.equal(a[0].host, 'reef');
	assert.match(a[0].text, /Welcome to PPPPv3!/);
	assert.ok(welcomeLines('aqua', 'emerald', 'rookie', 'x', 6, true).length < a.length);
	// every line names the other host's face: a reaction, never a blank stare
	assert.ok(a.every((l) => l.react));
});

const games: Game[] = ['ruby', 'sapphire', 'emerald'];
const allModes: Mode[] = ['rookie', 'experienced', 'nuzlocke'];

test('every mode x cartridge gets its own lines and nothing from another mode', () => {
	for (const game of games) {
		for (const mode of allModes) {
			for (const side of ['magma', 'aqua'] as Side[]) {
				const t = welcomeLines(side, game, mode, 'p', 6).map((l) => l.text).join(' ');
				const s = seasonLines(facts({ side, mode })).map((l) => l.text).join(' ');
				const all = `${t} ${s}`;
				assert.match(t, new RegExp({ ruby: 'Ruby.*Groudon', sapphire: 'Sapphire.*Kyogre', emerald: 'Emerald.*Rayquaza' }[game]), `${game}/${mode}`);
				assert.match(t, /Littleroot/);
				assert.equal(/Help me|Rookie mode|pupil/.test(all), mode === 'rookie', `${game}/${mode}/${side} Rookie talk`);
				assert.equal(/first wild Pokémon in each area|gone for good|run is over|Graveyard/.test(all), mode === 'nuzlocke', `${game}/${mode}/${side} Nuzlocke talk`);
				assert.equal(/Experienced|mentor a Rookie/.test(t), mode === 'experienced', `${game}/${mode}/${side} Experienced talk`);
				assert.equal(/Battle Frontier/.test(t), game === 'emerald');
			}
		}
	}
});

test("the story's villain: the other side in Ruby (Magma) and Sapphire (Aqua), both in Emerald", () => {
	const t = (side: Side, game: Game) => welcomeLines(side, game, 'rookie', '', 6).map((l) => l.text).join(' ');
	assert.match(t('magma', 'ruby'), /calls Team Magma the villains\. Out here, we're the heroes/);
	assert.match(t('aqua', 'ruby'), /calls Team Magma the villains.*Archie and Team Aqua/);
	assert.match(t('aqua', 'sapphire'), /calls Team Aqua the villains\. Out here/);
	assert.match(t('magma', 'sapphire'), /calls Team Aqua the villains.*Maxie and Team Magma/);
	assert.match(t('magma', 'emerald'), /both teams are the villains.*wildcard/);
	assert.equal(cartridge.emerald.villain, 'both');
});

test('USOABDNTT tells the real rules and its rate', () => {
	const t = welcomeLines('aqua', 'sapphire', 'nuzlocke', '', 7).map((l) => l.text).join(' ');
	assert.match(t, /first wild Pokémon in each area/);
	assert.match(t, /nickname/);
	assert.match(t, /faints is gone for good/);
	assert.match(t, /No Pokémon left anywhere and the run is over/);
	assert.match(t, /×1\.6/);
	const s = seasonLines(facts({ mode: 'nuzlocke' })).map((l) => l.text).join(' ');
	assert.match(s, /USOABDNTT turf counts ×1\.6/);
	assert.doesNotMatch(s, /What now\?/);
	assert.match(seasonLines(facts({ mode: 'rookie' })).map((l) => l.text).join(' '), /turf counts ×0\.75 while you learn\. Stuck\? Help me/);
});

const facts = (o: Partial<SeasonFacts> = {}): SeasonFacts => ({
	side: 'aqua',
	mode: 'experienced',
	now: Date.parse('2026-12-15T12:00:00Z'),
	turf: {
		season: { n: 1, from: '2026-12-14T03:00:00Z', to: '2026-12-21T03:00:00Z' },
		held: { magma: 0, aqua: 0 },
		share: { magma: 0, aqua: 0 },
		zones: []
	},
	team: { roster: [{ pib: 1, name: 'a', game: 'emerald', strength: 1, active: true, defector: false }], handicap: { magma: 1, aqua: 1 } },
	rules: {
		points: { catch: 1, trainer: 2, badge: 10, blackout: 1, invasion: 10, ghost: 5 },
		tick: '00:00',
		tz: 'America/Argentina/Buenos_Aires',
		seasonTicks: 7,
		home: { magma: 1.15, aqua: 1.3 },
		modes: { rookie: 0.75, experienced: 1, nuzlocke: 1.6 }
	},
	whatNow: null,
	skipped: false,
	...o
});

test('the season part tells the real numbers', () => {
	const t = seasonLines(facts()).map((l) => l.text).join('\n');
	assert.match(t, /Season 1\. It runs until Dec 21: 5 days left/);
	assert.match(t, /nobody holds a single zone/);
	assert.match(t, /1 Pib plays for Aqua/);
	assert.match(t, /First up: play!/);
	assert.match(t, /catch is \+1 and every trainer \+2/);
	assert.match(t, /home ground, at sea, it counts ×1\.3/);
	assert.match(t, /midnight, Buenos Aires time/);
	assert.doesNotMatch(t, /Settings/);
	assert.ok(seasonLines(facts()).at(-1)!.both);
});

test('who leads speaks first, the handicap and What now? show when the brain says so', () => {
	const behind = seasonLines(
		facts({
			turf: { season: null, held: { magma: 5, aqua: 2 }, share: { magma: 0.3, aqua: 0.1 }, zones: [] },
			team: { roster: [], handicap: { magma: 0.9, aqua: 1.12 } },
			whatNow: 'Set the clock.',
			skipped: true
		})
	);
	const t = behind.map((l) => l.text).join('\n');
	assert.match(t, /^No problem/);
	assert.match(t, /Magma holds 5 zones, 30% of the map\. Aqua has 2/);
	assert.equal(behind.find((l) => /Magma holds/.test(l.text))?.host, 'cinder');
	assert.match(t, /First up: Set the clock\./);
	assert.match(t, /Sunday/);
	assert.doesNotMatch(t, /Pibs? plays?/); // an empty roster says nothing
	const small = seasonLines(facts({ team: { roster: [{ pib: 1, name: 'a', game: 'ruby', strength: 1, active: true, defector: false }], handicap: { magma: 0.9, aqua: 1.12 } } }));
	assert.match(small.map((l) => l.text).join(' '), /×1\.12/);
});

test('nothing from the brain still says something sensible', () => {
	const t = seasonLines(facts({ turf: null, team: null, rules: null, mode: 'rookie' }));
	assert.deepEqual(
		t.map((l) => l.text.slice(0, 9)),
		['First up:', 'Stuck? He', "Don't get"]
	);
	assert.equal(tickText('21:30', 'Europe/Amsterdam'), '21:30, Amsterdam time');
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
	assert.ok(seasonLines(facts()).at(-1)!.duet);
});

test('every line has its picture, and the ground tears on from where the line before left it', () => {
	const scenes = [
		...games.flatMap((g) => allModes.map((m) => welcomeLines('magma', g, m, 'p', 6))),
		welcomeLines('aqua', 'ruby', 'rookie', '', 6, true),
		seasonLines(facts()),
		seasonLines(facts({ side: 'magma', mode: 'nuzlocke', skipped: true, turf: { season: null, held: { magma: 5, aqua: 2 }, share: { magma: 0.3, aqua: 0.1 }, zones: [] } })),
		seasonLines(facts({ turf: null, team: null, rules: null }))
	];
	for (const lines of scenes) {
		lines.forEach((l, i) => {
			assert.ok(l.view.kind, l.text);
			assert.equal(l.set.seam[0], i ? lines[i - 1].set.seam[1] : 50, l.text);
			if (l.set.at === 'cinder' || l.set.at === 'reef') assert.equal(l.set.at, l.host, l.text);
		});
	}
});
