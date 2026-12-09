// node --test (npm test): slash commands, mentions, the @ list and bubbles.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { bubbleOf, chatAt, complete, completions, namesMe, parseCommand, segments } from './chat.ts';

test('commands', () => {
	assert.deepEqual(parseCommand('hi all', 'team'), { ch: 'team', to: '', text: 'hi all' });
	assert.deepEqual(parseCommand('hey', 'dm', 'JO'), { ch: 'dm', to: 'JO', text: 'hey' });
	assert.deepEqual(parseCommand('/all  gg everyone ', 'team'), { ch: 'all', to: '', text: 'gg everyone' });
	assert.deepEqual(parseCommand('/say hello there', 'team'), { ch: 'say', to: '', text: 'hello there' });
	assert.deepEqual(parseCommand('/team back to base', 'all'), { ch: 'team', to: '', text: 'back to base' });
	assert.deepEqual(parseCommand('/dm @ana rematch at 9?', 'team'), { ch: 'dm', to: 'ana', text: 'rematch at 9?' });
	assert.deepEqual(parseCommand('/dm ana hi', 'all'), { ch: 'dm', to: 'ana', text: 'hi' });
	assert.ok('error' in parseCommand('/dm @ana', 'team'));
	assert.ok('error' in parseCommand('/dm', 'team'));
	assert.ok('error' in parseCommand('/shout hi', 'team'));
	assert.ok('error' in parseCommand('/all   ', 'team'));
	assert.ok('error' in parseCommand('   ', 'team'));
	assert.deepEqual(parseCommand('😀 /all', 'all'), { ch: 'all', to: '', text: '😀 /all' }); // only at the start
});

test('mention segments', () => {
	assert.deepEqual(segments('@JO wanna 2v2?'), [
		{ text: '@JO', at: true },
		{ text: ' wanna 2v2?', at: false }
	]);
	assert.deepEqual(segments('mail a@b.io or @x, @ok!'), [
		{ text: 'mail a@b.io or @x, ', at: false },
		{ text: '@ok', at: true },
		{ text: '!', at: false }
	]);
	assert.deepEqual(segments('plain'), [{ text: 'plain', at: false }]);
});

test('names me', () => {
	const me = { handle: 'Ana', side: 'magma' };
	assert.ok(namesMe('hey @ANA', 'aqua', me));
	assert.ok(namesMe('@all go', 'aqua', me));
	assert.ok(namesMe('@team go', 'magma', me));
	assert.ok(!namesMe('@team go', 'aqua', me));
	assert.ok(!namesMe('hey @anabel', 'magma', me));
	assert.ok(!namesMe('@team go', null, { handle: 'Ana', side: null }));
});

test('the @ list', () => {
	const people = [{ handle: 'JO' }, { handle: 'JOSE' }, { handle: 'ana' }, { handle: 'Tuvi' }];
	assert.deepEqual(completions('yes! @jo', people), [{ handle: 'JO' }, { handle: 'JOSE' }]);
	assert.deepEqual(completions('@t', people), [{ handle: 'Tuvi' }, { handle: 'team' }]);
	assert.equal(completions('@', people).length, 6);
	assert.deepEqual(completions('mail a@jo', people), []);
	assert.deepEqual(completions('@jo done', people), []);
	assert.equal(complete('yes! @jo', 'JOSE'), 'yes! @JOSE ');
});

test('bubbles', () => {
	const line = (ch: 'team' | 'all' | 'dm' | 'say', from: number, to: number | null, mentions: number[] = []) => ({
		ch,
		from: { pib: from },
		to: to === null ? null : { pib: to },
		mentions
	});
	assert.equal(bubbleOf(line('dm', 2, 1), 1), 'edge');
	assert.equal(bubbleOf(line('team', 2, null, [1]), 1), 'edge');
	assert.equal(bubbleOf(line('say', 2, null), 1), 'ghost');
	assert.equal(bubbleOf(line('all', 2, null), 1), 'ghost');
	assert.equal(bubbleOf(line('dm', 1, 2), 1), null);
	assert.equal(bubbleOf(line('all', 1, null, [1]), 1), null);
});

test('chatAt', () => {
	const at = (q: string) => chatAt(new URLSearchParams(q));
	assert.equal(at(''), null);
	assert.equal(at('chat=say'), null);
	assert.deepEqual(at('chat=team&line=42'), { tab: 'team', with: 0, line: 42 });
	assert.deepEqual(at('chat=dm&with=7'), { tab: 'dm', with: 7, line: 0 });
	assert.deepEqual(at('chat=all&line=x'), { tab: 'all', with: 0, line: 0 });
});
