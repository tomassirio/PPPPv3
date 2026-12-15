// node --test (npm test): no element names a class both statically and in a class: directive.
// Svelte's class:x={false} takes x off even when class="x" put it there: the /play d-pad's ▼
// (class="down", class:down for held) lost its grid area and sat beside ▲.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

const src = join(import.meta.dirname, '..');

test('no class is both static and toggled on one element', () => {
	const clashes: string[] = [];
	for (const f of readdirSync(src, { recursive: true, encoding: 'utf8' }).filter((f) => f.endsWith('.svelte'))) {
		for (const tag of readFileSync(join(src, f), 'utf8').match(/<[a-zA-Z][^<>]*>/g) ?? []) {
			const fixed = new Set(tag.match(/\sclass="([^"{}]*)"/)?.[1].split(/\s+/));
			for (const [, c] of tag.matchAll(/\sclass:([\w-]+)/g)) if (fixed.has(c)) clashes.push(`${f}: ${c}`);
		}
	}
	assert.deepEqual(clashes, []);
});
