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
		--ink: #283038;
		--line: #c8d0d8;
		position: absolute;
		inset: 0;
		z-index: 2;
		display: flex;
		flex-direction: column;
		gap: 6px;
		box-sizing: border-box;
		padding: 8px 10px 10px;
		border: 4px solid var(--ink);
		border-radius: 10px;
		/* The GBA dialog's double frame: dark outside, a pale ring inside. */
		box-shadow:
			inset 0 0 0 3px #9fb3c8,
			0 12px 32px -12px rgba(0, 0, 0, 0.8);
		background: #f8f8f8;
		color: var(--ink);
		font-family: var(--font-pixel);
		font-size: 14px;
		line-height: 1.3;
		overflow: hidden;
	}
	button {
		min-height: 44px;
		padding: 0 10px;
		border: 2px solid var(--line);
		border-radius: 6px;
		background: #fff;
		color: inherit;
		font: inherit;
		cursor: pointer;
		touch-action: manipulation;
	}
	/* Hover only outlines: the app's dark hover must not reach this white panel. */
	button:hover:not(:disabled, .open, .cursor, .leave, [aria-selected='true'], [aria-checked='true']) {
		border-color: var(--ink);
		background: #fff;
	}
	.close {
		position: absolute;
		top: 6px;
		right: 6px;
		min-width: 44px;
		border-color: transparent;
		background: none;
		font-family: var(--font-body);
		font-size: 22px;
	}

	/* 1. The sentence: the note as it will read, each slot underlined, the open one lit. Two lines high
	   always: the second part, or "+ and then…" in its place. */
	.sentence {
		flex-shrink: 0;
		padding: 0 44px 6px 2px;
		border-bottom: 2px dashed var(--line);
		font-size: 16px;
	}
	.sentence p {
		margin: 0;
		line-height: 40px;
		white-space: pre-wrap;
	}
	.slot {
		display: inline-flex;
		align-items: center;
		height: 34px;
		min-height: 0;
		padding: 0 6px;
		border: 0;
		border-bottom: 3px solid #98a8b8;
		border-radius: 4px 4px 0 0;
		background: #e4eaf0;
		font-weight: inherit;
		vertical-align: middle;
	}
	.slot.empty {
		color: #8898a8;
	}
	.slot.open {
		border-bottom-color: var(--accent-shade);
		background: var(--accent);
		color: var(--accent-ink);
	}
	.sentence.active .slot.open {
		outline: 3px solid var(--ink);
		outline-offset: 1px;
	}
	.more {
		margin: 3px 0;
		border-bottom-style: dashed;
		background: none;
		font-size: 13px;
	}

	/* 2. The picker: tabs and search for words, then big buttons. */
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
	}
	.tabs {
		flex: 3 1 18rem;
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		gap: 4px;
	}
	.tabs button {
		min-height: 36px;
		padding: 0 4px;
		font-size: 12px;
	}
	.tabs [aria-selected='true'] {
		border-color: var(--ink);
		background: var(--ink);
		color: #fff;
	}
	.find {
		flex: 1 1 8rem;
		min-width: 0;
		min-height: 36px;
		padding: 0 10px;
		border: 2px solid var(--line);
		border-radius: 6px;
		background: #fff;
		color: inherit;
		font-family: var(--font-body);
		font-size: 15px;
	}
	.grid {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		display: grid;
		grid-template-columns: repeat(var(--cols), minmax(0, 1fr));
		align-content: start;
		gap: 6px;
		padding: 3px;
	}
	.grid button {
		display: flex;
		align-items: center;
		justify-content: flex-start;
		padding: 4px 10px;
		font-family: var(--font-body);
		font-size: 15px;
		font-weight: 600;
		text-align: left;
	}
	.grid .cursor {
		border-color: var(--ink);
		background: #fff;
	}
	.grid.active .cursor {
		border-color: var(--accent-shade);
		background: var(--accent);
		color: var(--accent-ink);
	}
	.grid.active .cursor::before {
		content: '▶ ';
	}
	.remove {
		grid-column: 1 / -1;
		color: #b03020;
	}
	.empty {
		margin: 0;
		padding: 8px 2px;
		color: #687888;
	}

	/* 3. The footer: who reads it, and Leave. */
	footer {
		flex-shrink: 0;
		display: flex;
		align-items: center;
		gap: 8px;
		padding-top: 8px;
		border-top: 2px dashed var(--line);
	}
	.scope {
		display: flex;
	}
	.scope button:first-child {
		border-radius: 6px 0 0 6px;
	}
	.scope button:last-child {
		margin-left: -2px;
		border-radius: 0 6px 6px 0;
	}
	.scope [aria-checked='true'] {
		position: relative;
		border-color: var(--ink);
		background: var(--ink);
		color: #fff;
	}
	.error {
		flex: 1;
		margin: 0;
		color: #b03020;
		font-family: var(--font-body);
		font-size: 13px;
	}
	.leave {
		margin-left: auto;
		min-width: 7rem;
		border-color: var(--accent-shade);
		background: var(--accent);
		color: var(--accent-ink);
	}
	.leave:hover:not(:disabled) {
		border-color: var(--ink);
		background: var(--accent);
	}
	.leave.cursor {
		outline: 3px solid var(--ink);
		outline-offset: 1px;
	}
	.leave.cursor::before {
		content: '▶ ';
	}
	.leave:disabled {
		border-color: var(--line);
		background: #e8ecf0;
		color: #98a4b0;
		opacity: 1;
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
			border-width: 4px 0 0;
			border-radius: 14px 14px 0 0;
		}
	}
</style>
