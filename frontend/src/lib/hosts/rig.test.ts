import test from 'node:test';
import assert from 'node:assert/strict';
import { existsSync, readFileSync } from 'node:fs';

const art = new URL('./art/', import.meta.url);
const rig = JSON.parse(readFileSync(new URL('rig.json', art), 'utf8'));

test('both hosts have the six moods, each with its parts, blinks, mouths and stills on disk', () => {
	for (const host of ['cinder', 'reef'])
		for (const mood of ['happy', 'hyped', 'smug', 'salty', 'shocked', 'cheer']) {
			const key = `${host}-${mood}`;
			const pose = rig.poses[key];
			assert.ok(pose, key);
			assert.equal(pose.layers.filter((l: { kind: string }) => l.kind === 'head').length, 1, `${key}: one head`);
			for (const patch of ['blink', 'half', 'closed', 'mid', 'open', 'o']) assert.ok(pose.face[patch], `${key}: ${patch}`);
			for (const patch of [pose.eyes, pose.rest]) if (patch) assert.ok(pose.face[patch], `${key}: ${patch}`);
			const files = [...pose.layers, ...Object.values(pose.face)].map((p) => (p as { src: string }).src);
			for (const f of [...files, `still-${key}.webp`, `bust-${key}.webp`]) assert.ok(existsSync(new URL(f, art)), f);
		}
});
