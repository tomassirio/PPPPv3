// node --test (npm test): the words of the notices and the small panels.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { gameOverLine, invasionLine, inviteLine, noticeIcon, noticeLine, speaker, whatNowLine } from './hostline.ts';

test('the viewer side speaks; before a run the news side, else Cinder', () => {
	assert.equal(speaker('aqua'), 'reef');
	assert.equal(speaker('magma', 'aqua'), 'cinder');
	assert.equal(speaker(null, 'aqua'), 'reef');
	assert.equal(speaker(undefined), 'cinder');
});

test('a notice says only the news, the card line under it', () => {
	assert.deepEqual(noticeLine({ kind: 'flip', title: 'Aqua took Route 104', line: 'Your side held it until the tick.' }, 'magma'), {
		host: 'cinder', mood: 'salty', chip: 'Turf', text: 'Aqua took Route 104', small: 'Your side held it until the tick.'
	});
	const story = noticeLine({ kind: 'story', title: 'Meteor Falls', line: '', chip: 'Friendly fire', mood: 'smug' }, 'aqua');
	assert.deepEqual([story.host, story.mood, story.chip], ['reef', 'smug', 'Friendly fire']);
});

test('a chat line says who, its text quoted under it', () => {
	const dm = noticeLine({ kind: 'line', title: 'CAMI · DM', line: 'meet me?' }, 'magma');
	assert.deepEqual([dm.chip, dm.text, dm.small], ['Chat', 'CAMI sent you a DM', '“meet me?”']);
	assert.equal(noticeLine({ kind: 'line', title: 'ANA · Team', line: 'hi' }, 'aqua').text, 'ANA pinged you in Team');
	assert.equal(noticeLine({ kind: 'line', title: 'ANA · nearby', line: 'hi' }, 'aqua').text, 'ANA pinged you nearby');
	assert.equal(noticeLine({ kind: 'dm', title: 'DM from ANA', line: '“hi”' }, 'aqua').small, '“hi”');
});

test('every notice has an icon; a note by what it talks about', () => {
	assert.equal(noticeIcon({ kind: 'flip', title: 'Aqua took Route 104' }), 'turf');
	const note = (title: string) => noticeIcon({ kind: 'note', title });
	assert.equal(note('Mr. Slave (Lv. 1 Shiny Ditto) was placed in your PC to handle HMs!'), 'dex');
	assert.equal(note('Your v2 Pokédex: 80 species brought over'), 'dex');
	assert.equal(note('Your party is gone: 3 Pokémon came from the PC'), 'nuzlocke');
	assert.equal(note('2 gifts waiting: close your menus to receive them'), 'gift');
	assert.equal(note('Live PvP Invasion vs ANA!'), 'battle');
	assert.equal(note('Invited ANA to a Single Battle'), 'link');
	assert.equal(note('ANA said no to your Trade'), 'link');
	assert.equal(note('Note left'), 'write');
	assert.equal(note('Game Boy restarted'), 'restart');
	assert.equal(note('Finish your dialogue or menu first'), 'news');
});

test('an invite says who, where and how full', () => {
	const l = inviteLine({ from: 'ANA', room: 'Multi Battle', seats: 2, max: 4 }, 'aqua');
	assert.deepEqual([l.text, l.small], ['ANA invites you to a Multi Battle (2/4)', "Meet at a Pokémon Center's 2F."]);
	assert.equal(inviteLine({ from: '', room: 'Trade', seats: 1, max: 2 }, 'magma').text, 'A trainer invites you to a Trade');
});

test('invasion: invaded asks, invading waits', () => {
	assert.deepEqual(invasionLine({ invaded: true, who: 'ANA', map: 'ROUTE_104' }, 'aqua'), {
		host: 'reef', mood: 'shocked', chip: 'Invasion', text: 'ANA invaded you on Route 104!'
	});
	assert.match(invasionLine({ invaded: true, who: '', map: 'Route 104' }, 'magma').text, /^A trainer invaded you/);
	assert.equal(invasionLine({ invaded: false, who: 'CAMI', map: '' }, 'magma').text, 'Waiting for CAMI to answer');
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
