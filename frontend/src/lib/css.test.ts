import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { test } from 'node:test';

// The build's minifier drops translate, rotate and scale from a rule that also sets transform: fine in dev,
// broken in production.
test('no rule sets transform beside translate, rotate or scale', () => {
	const src = new URL('../', import.meta.url);
	const bad: string[] = [];
	for (const f of readdirSync(src, { recursive: true, encoding: 'utf8' })) {
		if (!/\.(svelte|css)$/.test(f)) continue;
		const css = readFileSync(new URL(f, src), 'utf8').replace(/\/\*[^]*?\*\//g, '');
		for (const [rule] of css.matchAll(/[^{};]*\{[^{}]*\}/g))
			if (/[{;]\s*transform:/.test(rule) && /[{;]\s*(translate|rotate|scale):/.test(rule)) bad.push(`${f}: ${rule.trim().split('{')[0].trim()}`);
	}
	assert.deepEqual(bad, []);
});
