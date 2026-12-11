<script lang="ts">
	// The note composer (note composer spec, take two): a GBA-style dialog over the game (a bottom sheet
	// on phones) with three bands: the sentence as slots, a grid for the open slot, Public/Team and Leave.
	// Keys come from the window (keyboard) and from the page (gamepad, through button); the game gets
	// none while it is open.
	import { onMount } from 'svelte';
	import { leaveNote, noteWords, type NoteWords } from '#lib/api.ts';
	import type { Button } from '#lib/input.ts';
	import { act, CATS, cols, complete, draft, open, options, pick, REMOVE, sentence, start, type Action, type Composer } from '#lib/notes.ts';

	let { onclose, onleft }: { onclose: () => void; onleft: () => void } = $props();
	let words = $state<NoteWords | null>(null);
	let c = $state<Composer | null>(null);
	let error = $state('');
	let sending = $state(false);
	let grid: HTMLDivElement | undefined = $state();

	const ready = $derived(words !== null && c !== null && words.phrases.length > 0);
	const wordGrid = $derived(c?.slot === 'word' || c?.slot === 'word2');

	onMount(() => {
		noteWords().then(
			(w) => {
				words = w;
				c = start(w);
			},
			() => (error = 'Could not load the words')
		);
		addEventListener('keydown', key);
		return () => removeEventListener('keydown', key);
	});

	/** Sets the state and clears an old error. */
	const set = (next: Composer) => {
		c = next;
		error = '';
	};

	async function apply(a: Action) {
		if (!ready) return a === 'back' ? onclose() : undefined; // no words: still closable
		if (sending) return;
		const next = act(c!, words!, a);
		if (next === null) return onclose();
		if (next === 'leave') return send();
		set(next);
	}

	async function send() {
		if (!c || !complete(c) || sending) return;
		sending = true;
		try {
			await leaveNote(draft(c));
			onleft();
		} catch (e) {
			error = (e as Error).message; // 409: the tile is taken, or you moved away
		} finally {
			sending = false;
		}
	}

	/** A gamepad or on-screen pad button (pressed, not released). */
	export function button(b: Button) {
		const a = ({ up: 'up', down: 'down', left: 'left', right: 'right', a: 'choose', b: 'back', l: 'l', r: 'r', start: 'start', select: 'select' } as const)[b as string];
		if (a) apply(a);
	}

	// Keyboard: arrows, Enter or Z, Esc or X, PgUp/PgDn, Tab between slots. In a word grid the other
	// keys type into the search (Z and X too), without focusing it: a phone keeps its keyboard down.
	function key(e: KeyboardEvent) {
		if (e.metaKey || e.ctrlKey || e.altKey) return;
		const field = (e.target as Element).closest?.('input, textarea');
		if (field && !field.classList.contains('find')) return; // typing elsewhere (the chat)
		const keys: Record<string, Action> = {
			ArrowUp: 'up',
			ArrowDown: 'down',
			ArrowLeft: 'left',
			ArrowRight: 'right',
			PageUp: 'pageUp',
			PageDown: 'pageDown',
			Enter: 'choose',
			Escape: 'back',
			Tab: e.shiftKey ? 'prevSlot' : 'nextSlot',
			...(wordGrid ? {} : { KeyZ: 'choose', KeyX: 'back' })
		};
		const a = keys[e.code];
		if (!a) {
			if (!wordGrid || field || !c || !(e.key.length === 1 || e.key === 'Backspace')) return;
			e.preventDefault();
			return set({ ...c, filter: e.key === 'Backspace' ? c.filter.slice(0, -1) : c.filter + e.key, cursor: 0 });
		}
		e.preventDefault();
		if (e.repeat && (a === 'choose' || a === 'back')) return; // a held Z or Enter picks once
		apply(a);
	}

	// The cursor stays in view.
	$effect(() => {
		grid?.children[c?.cursor ?? 0]?.scrollIntoView({ block: 'nearest' });
	});

	/** Splits a piece's edge spaces off, so a slot's box hugs its words. */
	const trim = (s: string) => s.match(/^(\s*)(.*?)(\s*)$/s)!.slice(1);
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<div
	class="composer"
	role="dialog"
	aria-label="Leave a note"
	tabindex="-1"
	onmousedown={(e) => (e.target as Element).closest('input') || e.preventDefault()}
>
	<button class="close" aria-label="Close" onclick={onclose}>✕</button>
	{#if ready && c && words}
		<div class="sentence" class:active={c.focus === 'slots'} aria-live="polite">
			{#each sentence(c, words) as line, i (i)}
				<!-- One line of markup: whitespace between the pieces would show (pre-wrap). -->
				<p>{#each line as p, j (j)}{#if p.slot}{@const [pre, text, post] = trim(p.text)}{pre}<button class="slot" class:open={p.slot === c.slot} class:empty={text === '___'} onclick={() => set(open(c!, words!, p.slot!))}>{text}</button>{post}{:else}{p.text}{/if}{/each}</p>
			{/each}
			{#if !c.two}
				<button class="slot more" class:open={c.slot === 'more'} onclick={() => set(open(c!, words!, 'more'))}>+ and then…</button>
			{/if}
		</div>

		<div class="picker">
			{#if wordGrid}
				<div class="words">
					<div class="tabs" role="tablist">
						{#each CATS as t (t)}
							<button role="tab" aria-selected={c.tab === t} onclick={() => set({ ...c!, tab: t, cursor: 0, focus: 'grid' })}>{t}</button>
						{/each}
					</div>
					<input
						class="find"
						type="search"
						placeholder="Type to find"
						aria-label="Find a word"
						value={c.filter}
						oninput={(e) => set({ ...c!, filter: e.currentTarget.value, cursor: 0, focus: 'grid' })}
					/>
				</div>
			{/if}
			<div class="grid" class:active={c.focus === 'grid'} style:--cols={cols(c)} bind:this={grid}>
				{#each options(c, words) as o, i (i)}
					<button class:cursor={i === c.cursor} class:remove={o === REMOVE} onclick={() => set(pick(c!, words!, i))}>{o === ',' ? ', (comma)' : o.replace('____', '___')}</button>
				{:else}
					<p class="empty">
						{c.slot === 'more' ? 'A: add a second part' : c.filter ? `Nothing matches “${c.filter}”` : 'No words yet'}
					</p>
				{/each}
			</div>
		</div>

		<footer>
			<div class="scope" role="radiogroup" aria-label="Who reads it">
				<button role="radio" aria-checked={c.scope === 'public'} onclick={() => set({ ...c!, scope: 'public' })}>Public</button>
				<button role="radio" aria-checked={c.scope === 'team'} onclick={() => set({ ...c!, scope: 'team' })}>Team</button>
			</div>
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			<button class="leave" class:cursor={c.focus === 'leave'} disabled={!complete(c) || sending} onclick={send}>Leave</button>
		</footer>
	{:else}
		<p class="empty">{error || (words ? 'No words yet' : 'Loading…')}</p>
	{/if}
</div>

<style>
	.composer {
		position: absolute;
		inset: 6px;
		z-index: 8;
		display: flex;
		flex-direction: column;
		gap: 8px;
		box-sizing: border-box;
		padding: 10px 12px;
		border: 1px solid var(--border-strong);
		border-radius: 11px;
		box-shadow: 0 16px 40px rgba(0, 0, 0, 0.78);
		background: color-mix(in srgb, var(--rail) 95%, transparent);
		backdrop-filter: blur(10px);
		color: var(--text);
		font-family: var(--font-body);
		font-size: 13px;
		line-height: 1.3;
		overflow: hidden;
	}
	button {
		min-height: 34px;
		padding: 0 10px;
		border: 1px solid var(--border);
		border-radius: 7px;
		background: var(--surface);
		color: var(--text);
		font: inherit;
		font-weight: 600;
		cursor: pointer;
		touch-action: manipulation;
		transition:
			background 100ms ease,
			border-color 100ms ease,
			color 100ms ease;
	}
	button:hover:not(:disabled, .open, .cursor, .leave, [aria-selected='true'], [aria-checked='true']) {
		border-color: var(--border-strong);
		background: var(--raised);
	}
	.close {
		position: absolute;
		top: 8px;
		right: 8px;
		min-width: 32px;
		min-height: 32px;
		padding: 0;
		border-color: transparent;
		background: transparent;
		color: var(--muted);
		font-size: 16px;
	}
	.close:hover:not(:disabled) {
		background: var(--raised);
		border-color: var(--border);
		color: var(--text);
	}

	/* 1. The sentence: the note as it will read, each slot as a pill, the open one lit. */
	.sentence {
		flex-shrink: 0;
		padding: 6px 38px 6px 8px;
		border: 1px solid var(--border);
		border-radius: 8px;
		background: var(--sunk);
		font-family: var(--font-pixel);
		font-size: 13px;
	}
	.sentence p {
		margin: 0;
		line-height: 34px;
		white-space: pre-wrap;
	}
	.slot {
		display: inline-flex;
		align-items: center;
		height: 28px;
		min-height: 0;
		padding: 0 8px;
		border: 1px solid var(--border-strong);
		border-radius: 6px;
		background: var(--raised);
		color: var(--text);
		font-family: var(--font-pixel);
		font-size: 12px;
		font-weight: 400;
		vertical-align: middle;
	}
	.slot.empty {
		border-style: dashed;
		background: transparent;
		color: var(--muted);
	}
	.slot.open {
		border-style: solid;
		border-color: var(--accent-tint);
		background: var(--accent);
		color: var(--accent-ink);
	}
	.sentence.active .slot.open {
		outline: 2px solid var(--text);
		outline-offset: 1px;
	}
	.more {
		margin: 2px 0;
		border-style: dashed;
		background: transparent;
		color: var(--muted);
		font-size: 11px;
	}
	.more:hover:not(.open) {
		color: var(--text);
	}

	/* 2. The picker: segmented tabs and dark search for words, then crisp grid tiles. */
	.picker {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.words {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
		align-items: center;
	}
	.tabs {
		flex: 3 1 18rem;
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		gap: 2px;
		padding: 3px;
		background: var(--sunk);
		border: 1px solid var(--border);
		border-radius: 8px;
	}
	.tabs button {
		min-height: 28px;
		padding: 0 4px;
		border: 1px solid transparent;
		border-radius: 6px;
		background: transparent;
		color: var(--muted);
		font-family: var(--font-label);
		font-size: 10px;
		letter-spacing: 0.04em;
		text-transform: uppercase;
	}
	.tabs button:hover:not([aria-selected='true']) {
		background: transparent;
		border-color: transparent;
		color: var(--text);
	}
	.tabs [aria-selected='true'] {
		border-color: var(--border-strong);
		background: var(--raised);
		color: var(--text);
		box-shadow: 0 1px 3px rgba(0, 0, 0, 0.35);
	}
	.find {
		flex: 1 1 8rem;
		min-width: 0;
		min-height: 34px;
		padding: 0 10px;
		border: 1px solid var(--border);
		border-radius: 8px;
		background: var(--sunk);
		color: var(--text);
		font-family: var(--font-body);
		font-size: 13px;
	}
	.find::placeholder {
		color: var(--muted);
	}
	.find:focus {
		outline: none;
		border-color: var(--accent);
	}
	.grid {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		scrollbar-width: thin;
		scrollbar-color: var(--border-strong) transparent;
		display: grid;
		grid-template-columns: repeat(var(--cols), minmax(0, 1fr));
		align-content: start;
		gap: 5px;
		padding: 2px;
	}
	.grid button {
		display: flex;
		align-items: center;
		justify-content: flex-start;
		min-height: 34px;
		padding: 4px 10px;
		font-family: var(--font-body);
		font-size: 13px;
		font-weight: 600;
		text-align: left;
	}
	.grid .cursor {
		border-color: var(--border-strong);
		background: var(--raised);
	}
	.grid.active .cursor {
		border-color: var(--accent-tint);
		background: var(--accent);
		color: var(--accent-ink);
	}
	.grid.active .cursor::before {
		content: '▶ ';
	}
	.remove {
		grid-column: 1 / -1;
		color: var(--alert);
		border-color: color-mix(in srgb, var(--alert) 40%, var(--border));
	}
	.empty {
		margin: 0;
		padding: 8px 2px;
		color: var(--muted);
	}

	/* 3. The footer: who reads it, and Leave. */
	footer {
		flex-shrink: 0;
		display: flex;
		align-items: center;
		gap: 8px;
		padding-top: 8px;
		border-top: 1px solid var(--rule);
	}
	.scope {
		display: inline-flex;
		gap: 2px;
		padding: 3px;
		background: var(--sunk);
		border: 1px solid var(--border);
		border-radius: 8px;
	}
	.scope button {
		min-height: 28px;
		padding: 0 12px;
		border: 1px solid transparent;
		border-radius: 6px;
		background: transparent;
		color: var(--muted);
		font-family: var(--font-label);
		font-size: 10px;
		letter-spacing: 0.04em;
		text-transform: uppercase;
	}
	.scope button:hover:not([aria-checked='true']) {
		background: transparent;
		border-color: transparent;
		color: var(--text);
	}
	.scope [aria-checked='true'] {
		border-color: var(--border-strong);
		background: var(--raised);
		color: var(--text);
		box-shadow: 0 1px 3px rgba(0, 0, 0, 0.35);
	}
	.error {
		flex: 1;
		margin: 0;
		color: var(--alert);
		font-size: 12px;
	}
	.leave {
		margin-left: auto;
		min-width: 6.5rem;
		border-color: transparent;
		background: var(--accent);
		color: var(--accent-ink);
		font-family: var(--font-label);
		font-size: 11px;
		letter-spacing: 0.05em;
		text-transform: uppercase;
		font-weight: 700;
		box-shadow: 0 2px 10px -3px color-mix(in srgb, var(--accent) 55%, transparent);
	}
	.leave:hover:not(:disabled) {
		background: color-mix(in srgb, var(--accent) 88%, #fff);
		border-color: transparent;
	}
	.leave.cursor {
		outline: 2px solid var(--text);
		outline-offset: 1px;
	}
	.leave.cursor::before {
		content: '▶ ';
	}
	.leave:disabled {
		border-color: var(--border);
		background: var(--surface);
		color: var(--muted);
		box-shadow: none;
		opacity: 0.65;
		cursor: default;
	}

	/* Phones: a bottom sheet over the lower half of the screen, the game still visible above. */
	@media (pointer: coarse) and (max-width: 767px), (pointer: coarse) and (max-height: 500px) {
		.composer {
			position: fixed;
			inset: auto 0 0;
			z-index: 50;
			height: max(50dvh, min(22rem, 100dvh));
			padding-bottom: max(12px, env(safe-area-inset-bottom));
			border-width: 1px 0 0;
			border-radius: 14px 14px 0 0;
		}
		button,
		.grid button {
			min-height: 44px;
		}
		.tabs button,
		.scope button {
			min-height: 36px;
		}
	}
</style>
