// node --test (npm test): what the party's cards show, and what they animate.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { ailment, happened, hpClass, hpPct, monKeys, type PartyMon } from './party.ts';

const mon = (o: Partial<PartyMon> = {}): PartyMon => ({ species: 1, dex: 1, level: 5, hp: 20, maxHp: 20, egg: false, ...o });

test('bar and tag', () => {
	assert.equal(hpPct(mon({ hp: 5 })), 25);
	assert.equal(hpPct(mon({ maxHp: 0 })), 0);
	assert.deepEqual([20, 10, 4, 0].map((hp) => hpClass(mon({ hp }))), ['ok', 'mid', 'low', 'low']);
	assert.equal(ailment(mon({ status: 'PSN' })), 'PSN');
	assert.equal(ailment(mon({ status: 'PSN', hp: 0 })), 'FNT');
	assert.equal(ailment(mon({ egg: true, hp: 0 })), '');
});

test('what happened', () => {
	assert.equal(happened(mon(), mon()), null);
	assert.equal(happened(mon(), mon({ hp: 9 })), 'hit');
	assert.equal(happened(mon({ hp: 9 }), mon()), 'heal');
	assert.equal(happened(mon(), mon({ status: 'PAR' })), 'ail');
	assert.equal(happened(mon({ status: 'PSN' }), mon({ status: 'PSN', hp: 18 })), 'hit'); // poison's own damage
	assert.equal(happened(mon({ status: 'PSN' }), mon()), null); // cured: the tag leaves
	assert.equal(happened(mon({ hp: 3 }), mon({ hp: 0 })), 'ail'); // fainted
	assert.equal(happened(mon(), mon({ level: 6, hp: 23, maxHp: 23 })), 'level');
});

test('keys follow the Pokémon', () => {
	assert.deepEqual(monKeys([{ personality: 7 }, { personality: 9 }, { personality: 7 }]), ['7:0', '9:0', '7:1']);
	assert.deepEqual(monKeys([{}, {}]), ['slot0', 'slot1']);
});
