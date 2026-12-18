// node --test (npm test): the hosts' lines for toasts and small panels.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { formatLine } from './report.ts';
import { gameOverLine, invasionLine, speaker, toastLine, whatNowLine } from './hostline.ts';

test('the viewer side speaks; before a run the news side, else Cinder', () => {
	assert.equal(speaker('aqua'), 'reef');
	assert.equal(speaker('magma', 'aqua'), 'cinder');
	assert.equal(speaker(null, 'aqua'), 'reef');
	assert.equal(speaker(undefined), 'cinder');
});

test('a toast keeps its title first, adds a stop and the host tag', () => {
	const c = toastLine({ kind: 'flip', title: 'Aqua took Route 104', line: 'Your side held it until the tick.' }, 'magma');
	assert.deepEqual(c, { host: 'cinder', mood: 'salty', chip: 'Turf', text: 'Aqua took Route 104. We want it back before the tick!', small: 'Your side held it until the tick.' });
	const r = toastLine({ kind: 'flip', title: 'Magma took Route 104', line: '' }, 'aqua');
	assert.equal(r.host, 'reef');
	assert.match(r.text, /^Magma took Route 104\. /);
	assert.notEqual(c.text.slice(c.text.indexOf('. ')), r.text.slice(r.text.indexOf('. ')));
});

test('a title that already ends a sentence gets no extra stop', () => {
	assert.equal(toastLine({ kind: 'gift', title: 'Nice try!', line: '' }, 'aqua').text, 'Nice try! Fresh catch for you.');
});

test('earnings say where; a chat line says who, its text quoted under it', () => {
	assert.deepEqual(
		[toastLine({ kind: 'points', title: '+1.5 points', line: 'Route 104' }, 'aqua')].map((l) => [l.text, l.small]),
		[['1.5 points on Route 104. Smooth.', '']]
	);
	assert.equal(toastLine({ kind: 'points', title: 'Spent', line: '' }, 'aqua').text, 'Spent. Smooth.');
	const dm = toastLine({ kind: 'line', title: 'CAMI · DM', line: 'meet me?' }, 'magma');
	assert.deepEqual([dm.chip, dm.text, dm.small], ['Chat', 'CAMI sent you a DM. Go on, answer!', '“meet me?”']);
	assert.equal(toastLine({ kind: 'line', title: 'ANA · Team', line: 'hi' }, 'aqua').text, 'ANA pinged you in Team. Someone wants a word.');
	assert.equal(toastLine({ kind: 'line', title: 'ANA · nearby', line: 'hi' }, 'aqua').text, 'ANA pinged you nearby. Someone wants a word.');
	assert.equal(toastLine({ kind: 'dm', title: 'DM from ANA', line: '“hi”' }, 'aqua').small, '“hi”');
});

test('every kind has a chip, a mood and a tag for both hosts', () => {
	const kinds = ['flip', 'points', 'dm', 'mention', 'line', 'stain', 'title', 'achievement', 'help', 'mentor', 'dex', 'gift', 'champion', 'record', 'story'] as const;
	for (const kind of kinds)
		for (const side of ['magma', 'aqua'] as const) {
			const l = toastLine({ kind, title: 'News', line: '' }, side);
			assert.ok(l.chip && l.mood && l.text.length > 'News. '.length, `${kind} ${side}`);
			assert.doesNotMatch(l.text, /undefined/);
		}
});

test('the report chips light up the news in a toast', () => {
	const kinds = formatLine(toastLine({ kind: 'gift', title: '1× Rare Candy in your PC', line: '' }, 'magma').text).map((t) => t.kind);
	assert.ok(kinds.includes('gold'));
	assert.ok(formatLine(toastLine({ kind: 'points', title: '+1.5 points', line: 'Route 104' }, 'aqua').text).some((t) => t.kind === 'num'));
});

test('invasion: invaded asks, invading waits', () => {
	assert.deepEqual(invasionLine({ invaded: true, who: 'ANA', map: 'ROUTE_104' }, 'aqua'), {
		host: 'reef',
		mood: 'shocked',
		chip: 'Invasion',
		text: 'ANA invaded you on Route 104! Your call, take them on?'
	});
	assert.match(invasionLine({ invaded: true, who: '', map: 'Route 104' }, 'magma').text, /^A trainer invaded you/);
	assert.equal(invasionLine({ invaded: false, who: 'CAMI', map: '' }, 'magma').mood, 'smug');
});

test('what now: the step, with a nudge when stuck, a placeholder without one', () => {
	assert.equal(whatNowLine({ text: 'Head to Petalburg.', stuck: false }, 'magma').text, 'Head to Petalburg.');
	assert.equal(whatNowLine({ text: 'Head to Petalburg.', stuck: true }, 'aqua').text, 'No rush. Head to Petalburg.');
	assert.match(whatNowLine(null, 'aqua').text, /^Play a little/);
});

test('game over: the fallen, how far, the farewell', () => {
	assert.equal(
		gameOverLine({ badges: 1, dexOwned: 12 }, 6, 'magma').text,
		"That's the run: 6 Pokémon fell. 1 badge, 12 caught. That one hurt. Up again!"
	);
	assert.equal(gameOverLine(undefined, 1, 'aqua').text, "That's the run: 1 Pokémon fell. Rough wave. Paddle back out.");
});
