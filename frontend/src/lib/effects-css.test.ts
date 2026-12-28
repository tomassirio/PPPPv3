import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { test } from 'node:test';
import { rewriteCondition, rewriteSheet, type MediaRuleLike, type SheetLike } from './effects-css.ts';

test('rewriteCondition turns reduce always-on, no-preference always-off, and leaves other queries alone', () => {
	assert.equal(rewriteCondition('(prefers-reduced-motion: reduce)'), '(min-width: 0px)');
	assert.equal(rewriteCondition('(prefers-reduced-motion: no-preference)'), '(min-width: 999999px)');
	assert.equal(
		rewriteCondition('(prefers-reduced-motion: no-preference) and (hover: hover)'),
		'(min-width: 999999px) and (hover: hover)'
	);
	assert.equal(
		rewriteCondition('(max-width: 767px) and (prefers-reduced-motion: reduce)'),
		'(max-width: 767px) and (min-width: 0px)'
	);
	assert.equal(rewriteCondition('(max-width: 767px)'), '(max-width: 767px)');
});

test('rewriteSheet rewrites top-level and nested media rules and restores originals for Auto', () => {
	const topReduce: MediaRuleLike = { type: 4, media: { mediaText: '(prefers-reduced-motion: reduce)' } };
	const topNoPref: MediaRuleLike = {
		type: 4,
		media: { mediaText: '(prefers-reduced-motion: no-preference) and (hover: hover)' }
	};
	const nestedReduce: MediaRuleLike = { type: 4, media: { mediaText: '(prefers-reduced-motion: reduce)' } };
	const outerMedia: MediaRuleLike = { type: 4, media: { mediaText: '(max-width: 767px)' }, cssRules: [nestedReduce] };
	const styleNest: MediaRuleLike = { type: 1, cssRules: [{ type: 4, media: { mediaText: '(prefers-reduced-motion: reduce)' } }] };
	const importRule: MediaRuleLike = { type: 3, media: { mediaText: '(prefers-reduced-motion: reduce)' }, styleSheet: null };

	const sheet: SheetLike = { cssRules: [topReduce, topNoPref, outerMedia, styleNest, importRule] };

	// Calm on
	rewriteSheet(sheet, true);
	assert.equal(topReduce.media!.mediaText, '(min-width: 0px)');
	assert.equal(topNoPref.media!.mediaText, '(min-width: 999999px) and (hover: hover)');
	assert.equal(outerMedia.media!.mediaText, '(max-width: 767px)');
	assert.equal(nestedReduce.media!.mediaText, '(min-width: 0px)');
	assert.equal(styleNest.cssRules![0].media!.mediaText, '(min-width: 0px)');
	// Import rule is not rewritten as a media rule
	assert.equal(importRule.media!.mediaText, '(prefers-reduced-motion: reduce)');

	// Back to Auto restores exact original conditions
	rewriteSheet(sheet, false);
	assert.equal(topReduce.media!.mediaText, '(prefers-reduced-motion: reduce)');
	assert.equal(topNoPref.media!.mediaText, '(prefers-reduced-motion: no-preference) and (hover: hover)');
	assert.equal(nestedReduce.media!.mediaText, '(prefers-reduced-motion: reduce)');
	assert.equal(styleNest.cssRules![0].media!.mediaText, '(prefers-reduced-motion: reduce)');

	// Calm on a second time re-applies cleanly
	rewriteSheet(sheet, true);
	assert.equal(topReduce.media!.mediaText, '(min-width: 0px)');
	assert.equal(topNoPref.media!.mediaText, '(min-width: 999999px) and (hover: hover)');
	assert.equal(nestedReduce.media!.mediaText, '(min-width: 0px)');
});

test('rewriteSheet skips cross-origin sheets whose cssRules throws', () => {
	const crossOrigin: SheetLike = {
		get cssRules() {
			throw new DOMException('Blocked cross-origin cssRules', 'SecurityError');
		}
	};
	assert.doesNotThrow(() => rewriteSheet(crossOrigin, true));
	assert.doesNotThrow(() => rewriteSheet(crossOrigin, false));
});

test('only calm.svelte.ts queries prefers-reduced-motion in JS', () => {
	const src = new URL('../', import.meta.url);
	const queries: string[] = [];
	const mentions: string[] = [];
	for (const f of readdirSync(src, { recursive: true, encoding: 'utf8' })) {
		if (!/\.(ts|svelte)$/.test(f) || /\.test\.ts$/.test(f)) continue;
		let text = readFileSync(new URL(f, src), 'utf8');
		if (f.endsWith('.svelte')) text = text.replace(/<style\b[^>]*>[\s\S]*?<\/style>/g, '');
		if (/prefersReducedMotion|matchMedia\s*\([^)]*prefers-reduced-motion/.test(text)) queries.push(f);
		if (/prefers-reduced-motion|prefersReducedMotion/.test(text)) mentions.push(f);
	}
	assert.deepEqual(queries.sort(), ['lib/calm.svelte.ts']);
	assert.deepEqual(mentions.sort(), ['lib/calm.svelte.ts', 'lib/effects-css.ts']);
});
