import { test } from 'node:test';
import assert from 'node:assert/strict';
import { seasonLines, tickText, welcomeLines, type SeasonFacts } from './welcome.ts';

test("the side's host leads the welcome, the other teases, and it ends on the tour question", () => {
	const m = welcomeLines('magma', 'ruby', 'tuvi');
	assert.equal(m[0].host, 'cinder');
	assert.match(m[0].text, /Welcome to PPPPv3, tuvi!/);
	assert.ok(m.some((l) => l.host === 'reef'));
	assert.match(m.at(-1)!.text, /look around/);
	assert.match(m.map((l) => l.text).join(' '), /Ruby/);
	const a = welcomeLines('aqua', 'sapphire', '');
	assert.equal(a[0].host, 'reef');
	assert.match(a[0].text, /Welcome to PPPPv3!/);
	assert.ok(welcomeLines('aqua', 'emerald', 'x', true).length < a.length);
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
	rules: { points: { catch: 1, trainer: 2, badge: 10, blackout: 1, invasion: 10, ghost: 5 }, tick: '00:00', tz: 'America/Argentina/Buenos_Aires', seasonTicks: 7 },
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
