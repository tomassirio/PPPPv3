<script lang="ts">
	// The note composer (souls marks spec, "The composer"): over the game (a bottom sheet on phones),
	// one step at a time as a souls message is written: the phrase, the word for its blank (sprites for
	// Pokémon and items, type chips for moves), maybe a conjunction and a second part, then a review.
	// The message so far reads at the top in the caption's serif. Keys come from the window (keyboard,
	// through the Pib's own key map) and from the page (gamepad, through button); the game gets none
	// while it is open. Typing reaches only the search field, and only once the Pib goes there.
	import { onMount, tick } from 'svelte';
	import { dexShadow, leaveNote, noteItemIcon, noteWords, type NoteWords } from '#lib/api.ts';
	import { keyboard, type Button } from '#lib/input.ts';
	import { typeColor } from '#lib/advice.ts';
	import { act, CATS, complete, draft, go, isWord, options, pick, REVIEW, sentence, start, steps, type Action, type Composer, type Step } from '#lib/notes.ts';

	let { onclose, onleft, keys = keyboard }: { onclose: () => void; onleft: () => void; keys?: Record<string, Button> } = $props();
	let words = $state<NoteWords | null>(null);
	let c = $state<Composer>(start());
	let error = $state('');
	let sending = $state(false);
	let root: HTMLDivElement | undefined = $state();
	let grid: HTMLDivElement | undefined = $state();
	let find: HTMLInputElement | undefined = $state();
	let cols = $state(1);

	const ready = $derived(words !== null && words.phrases.length > 0);
	const list = $derived(words ? options(c, words) : []);
	const order = $derived(steps(c));
	// A step can be visited once every step before it holds something.
	const reach = $derived(order.findIndex((s) => s !== 'review' && (s === 'phrase' ? c.phrase === null : s === 'word' ? !c.word : s === 'conj' ? c.conj === null : s === 'phrase2' ? c.phrase2 === null : !c.word2)));
	const reachable = (s: Step) => reach < 0 || order.indexOf(s) <= reach;
	const LABEL: Record<Step, string> = { phrase: 'Phrase', word: 'Word', conj: 'Join', phrase2: 'Phrase', word2: 'Word', review: 'Leave' };
	const ASK: Record<Step, string> = {
		phrase: 'Choose a phrase',
		word: 'Choose a word for the blank',
		conj: 'Choose how to join a second part',
		phrase2: 'Choose the second phrase',
		word2: 'Choose a word for its blank',
		review: 'Your message'
	};

	onMount(() => {
		root?.focus({ preventScroll: true }); // the dialog itself: keys reach the list, never the search
		noteWords().then(
			(w) => (words = w),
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

	/** One action; typed: from the keyboard, so the search field may take focus. */
	async function apply(a: Action, typed = false) {
		if (!ready) return a === 'back' ? onclose() : undefined; // no words: still closable
		if (sending) return;
		const next = act(c, words!, a, cols);
		if (next === null) return onclose();
		if (next === 'leave') return send();
		if (next.find && !c.find && !typed) return; // a pad cannot type: the search is for keyboards and taps
		set(next);
		await tick();
		if (next.find) find?.focus();
		else if (document.activeElement === find) root?.focus({ preventScroll: true });
	}

	async function send() {
		if (!complete(c) || sending) return;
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

	const BUTTON: Partial<Record<Button, Action>> = { up: 'up', down: 'down', left: 'left', right: 'right', a: 'choose', b: 'back', l: 'l', r: 'r', start: 'start', select: 'select' };
	const MOVES: Action[] = ['up', 'down', 'left', 'right', 'pageUp', 'pageDown'];

	/** A gamepad or on-screen pad button (pressed, not released). */
	export function button(b: Button) {
		const a = BUTTON[b];
		if (a) apply(a);
	}

	// Keyboard: arrows, PgUp/PgDn, Enter, Esc, "/" for the search, and the Pib's own A/B/L/R/Start/Select
	// keys. A held key repeats only the moves: the A that opened the composer (still down) does nothing,
	// and its key-up never reaches here.
	function key(e: KeyboardEvent) {
		if (e.metaKey || e.ctrlKey || e.altKey) return;
		const field = (e.target as Element).closest?.('input, textarea');
		if (field && field !== find) return; // typing elsewhere (the chat)
		if (field) {
			// In the search: the letters type; Down, Enter or Esc go back to the grid.
			if (e.key === 'ArrowDown' || e.key === 'Enter' || e.key === 'Escape') {
				e.preventDefault();
				apply('down', true);
			}
			return;
		}
		const fixed: Record<string, Action> = { ArrowUp: 'up', ArrowDown: 'down', ArrowLeft: 'left', ArrowRight: 'right', PageUp: 'pageUp', PageDown: 'pageDown', Enter: 'choose', Escape: 'back', Slash: 'find' };
		const mapped = keys[e.code];
		const a = fixed[e.code] ?? (mapped && BUTTON[mapped]);
		if (!a) return;
		e.preventDefault();
		if (e.repeat && !MOVES.includes(a)) return;
		apply(a, true);
	}

	// The grid's column count, for up and down: CSS lays the tiles out to fit.
	$effect(() => {
		if (!grid) return;
		const g = grid;
		const measure = () => (cols = Math.max(1, getComputedStyle(g).gridTemplateColumns.split(' ').length));
		const o = new ResizeObserver(measure);
		o.observe(g);
		measure();
		return () => o.disconnect();
	});

	// The cursor stays in view.
	$effect(() => {
		void c.step;
		void c.tab;
		grid?.children[c.cursor]?.scrollIntoView({ block: 'nearest' });
	});

	/** Splits a piece's edge spaces off, so a blank's box hugs its words. */
	const trim = (s: string) => s.match(/^(\s*)(.*?)(\s*)$/s)!.slice(1);
	const blank = (s: string) => s.replace('____', '___');
	const dexOf = (name: string) => (words?.words['Pokémon'] ?? []).indexOf(name) + 1;
	const typeOf = (name: string) => words?.moveTypes?.[(words.words['Moves'] ?? []).indexOf(name)] ?? '';
	// Pictures the brain refused (items off Emerald; an unseen species comes as its silhouette): a dim ball instead.
	let missing = $state<Record<string, true>>({});
	const KIND = { Pokémon: 'mon', Items: 'item', Moves: 'move', Things: 'thing' } as const;
	const kind = $derived(isWord(c.step) ? KIND[c.tab] : c.step === 'conj' ? 'conj' : 'phrase');
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<div
	class="composer"
	role="dialog"
	aria-label="Write a message"
	tabindex="-1"
	bind:this={root}
	onmousedown={(e) => (e.target as Element).closest('input') || e.preventDefault()}
>
	<header>
		<ol class="steps" aria-label="Steps">
			{#each order as s, i (i)}
				<li>
					<button aria-current={s === c.step ? 'step' : undefined} class:done={s !== c.step && i < (reach < 0 ? order.length : reach)} disabled={!ready || !reachable(s)} onclick={() => set(go(c, words!, s))}>
						<span class="n">{i + 1}</span><span class="l">{LABEL[s]}</span>
					</button>
				</li>
			{/each}
		</ol>
		<button class="close" aria-label="Close" onclick={onclose}>✕</button>
	</header>

	{#if ready && words}
		<div class="message" class:big={c.step === 'review'} aria-live="polite">
			{#each sentence(c, words) as line, i (i)}
				<!-- One line of markup: whitespace between the pieces would show (pre-wrap). -->
				<p>{#each line as p, j (j)}{#if p.step}{@const [pre, text, post] = trim(p.text)}{pre}<button class="piece" class:here={p.step === c.step} class:empty={text === '___'} disabled={!reachable(p.step)} onclick={() => set(go(c, words!, p.step!))}>{text}</button>{post}{:else}{p.text}{/if}{/each}</p>
			{/each}
		</div>
		<span class="rule" aria-hidden="true"></span>
		<p class="ask" id="composer-ask">{ASK[c.step]}</p>

		{#if c.step === 'review'}
			<div class="review" role="menu" aria-labelledby="composer-ask">
				{#each REVIEW as row, i (row)}
					{#if row === 'leave'}
						<button role="menuitem" class="row leave" class:cursor={c.cursor === i} disabled={!complete(c) || sending} onclick={() => {
								set({ ...c, cursor: i });
								send();
							}}>Leave the message</button>
					{:else if row === 'second'}
						<button role="menuitem" class="row" class:cursor={c.cursor === i} onclick={() => {
								c = { ...c, cursor: i };
								apply('choose');
							}}>{c.two ? 'Remove the second part' : 'Add a second part…'}</button>
					{:else}
						<div class="row scope" class:cursor={c.cursor === i} role="radiogroup" aria-label="Who reads it">
							<span>Read by</span>
							<button role="radio" aria-checked={c.scope === 'public'} onclick={() => set({ ...c, cursor: i, scope: 'public' })}>Everyone</button>
							<button role="radio" aria-checked={c.scope === 'team'} onclick={() => set({ ...c, cursor: i, scope: 'team' })}>My team</button>
						</div>
					{/if}
				{/each}
			</div>
			{#if error}<p class="error" role="alert">{error}</p>{/if}
		{:else}
			{#if isWord(c.step)}
				<div class="words">
					<div class="tabs" role="tablist" aria-label="Kind of word">
						{#each CATS as t (t)}
							<button role="tab" aria-selected={c.tab === t} onclick={() => set({ ...c, tab: t, cursor: 0, filter: '', find: false })}>{t}</button>
						{/each}
					</div>
					<input
						class="find"
						class:on={c.find}
						type="search"
						placeholder="Search"
						aria-label="Search the words"
						bind:this={find}
						value={c.filter}
						onfocus={() => (c = { ...c, find: true })}
						onblur={() => (c = { ...c, find: false })}
						oninput={(e) => set({ ...c, filter: e.currentTarget.value, cursor: 0, find: true })}
					/>
				</div>
			{/if}
			<div class="grid {kind}" class:active={!c.find} role="listbox" aria-labelledby="composer-ask" bind:this={grid}>
				{#each list as o, i (o + i)}
					<button role="option" aria-selected={i === c.cursor} class:cursor={i === c.cursor} onclick={() => set(pick({ ...c, cursor: i }, words!, i))}>
						{#if kind === 'mon' || kind === 'item'}
							{@const src = kind === 'mon' ? dexShadow(dexOf(o)) : noteItemIcon(o)}
							<span class="art" class:none={missing[src]}>
								{#if !missing[src]}<img {src} alt="" width={kind === 'mon' ? 64 : 48} height={kind === 'mon' ? 64 : 48} loading="lazy" onerror={() => (missing[src] = true)} />{/if}
							</span>
						{:else if kind === 'move' && typeOf(o)}
							<span class="type" style:--type={typeColor(typeOf(o))}>{typeOf(o)}</span>
						{/if}
						<span class="name">{o === ',' ? ', (comma)' : o === '____' ? '___ (word only)' : blank(o)}</span>
					</button>
				{:else}
					<p class="empty">{c.filter ? `Nothing matches “${c.filter}”` : 'No words here yet'}</p>
				{/each}
			</div>
		{/if}

		<footer aria-hidden="true">
			<span><kbd>A</kbd> choose</span>
			<span><kbd>B</kbd> {c.step === 'phrase' ? 'close' : 'back'}</span>
			{#if isWord(c.step)}<span><kbd>L</kbd><kbd>R</kbd> kind</span><span><kbd>/</kbd> search</span>{/if}
			{#if complete(c)}<span><kbd>Start</kbd> leave</span>{/if}
		</footer>
	{:else}
		<p class="empty">{error || (words ? 'No words yet' : 'Loading…')}</p>
	{/if}
</div>

<style>
	/* A souls message window over the game: warm black, gold hairlines, the message in the caption's
	   serif (souls-marks spec). Lists are plain rows with a gold diamond cursor; Pokémon and items are
	   sprite tiles. */
	.composer {
		--serif: 'Iowan Old Style', 'Palatino Linotype', Palatino, 'Book Antiqua', Georgia, serif;
		--ink: #efe6d2;
		--ink-dim: #a99f8c;
		--ink-faint: #6f675a;
		--gold: #e8b65c;
		--line: rgb(232 182 92 / 0.22);
		--well: rgb(255 240 210 / 0.04);
		position: absolute;
		inset: 6px;
		z-index: 8;
		display: flex;
		flex-direction: column;
		gap: 6px;
		box-sizing: border-box;
		padding: 8px 12px 6px;
		border: 1px solid var(--line);
		border-radius: 4px;
		box-shadow:
			0 16px 40px rgb(0 0 0 / 0.78),
			inset 0 0 0 1px rgb(0 0 0 / 0.6);
		background: radial-gradient(120% 80% at 50% 0%, rgb(38 30 22 / 0.97), rgb(10 8 6 / 0.97));
		color: var(--ink);
		font-family: var(--font-body);
		font-size: 13px;
		line-height: 1.3;
		overflow: hidden;
		outline: none;
		animation: rise 200ms ease-out both;
	}
	@keyframes rise {
		from {
			opacity: 0;
			transform: translateY(4px);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.composer {
			animation: none;
		}
	}
	button {
		min-height: 0;
		font: inherit;
		color: inherit;
		background: none;
		border: 0;
		border-radius: 0;
		padding: 0;
		cursor: pointer;
		touch-action: manipulation;
	}
	button:disabled {
		cursor: default;
	}
	button:focus-visible,
	.find:focus-visible {
		outline: 2px solid var(--gold);
		outline-offset: 1px;
	}

	/* The steps: small labels, the one you are on gold, the ones done dim ink. */
	header {
		display: flex;
		align-items: center;
		gap: 8px;
		flex-shrink: 0;
	}
	.steps {
		flex: 1;
		display: flex;
		flex-wrap: wrap;
		gap: 2px 14px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.steps button {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		min-height: 26px;
		color: var(--ink-faint);
		font-family: var(--font-label);
		font-size: 10px;
		letter-spacing: 0.06em;
		text-transform: uppercase;
	}
	.steps .n {
		position: relative;
		display: inline-grid;
		place-items: center;
		width: 15px;
		height: 15px;
		font-size: 8px;
		line-height: 1;
	}
	.steps .n::before {
		content: '';
		position: absolute;
		inset: 2px;
		border: 1px solid currentColor;
		rotate: 45deg;
	}
	.steps button.done {
		color: var(--ink-dim);
	}
	.steps button[aria-current='step'] {
		color: var(--gold);
		text-shadow: 0 0 8px rgb(232 182 92 / 0.45);
	}
	.steps button:not(:disabled):hover {
		color: var(--ink);
	}
	.close {
		min-width: 30px;
		min-height: 30px;
		color: var(--ink-dim);
		font-size: 15px;
	}
	.close:hover {
		color: var(--ink);
	}

	/* The message so far, as the caption will show it; the blank being chosen glows. */
	.message {
		flex-shrink: 0;
		padding: 2px 30px 0;
		font-family: var(--serif);
		font-size: 19px;
		line-height: 1.25;
		text-align: center;
		text-shadow: 0 1px 1px rgb(0 0 0 / 0.9);
	}
	.message.big {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
		justify-content: center;
		font-size: 24px;
	}
	.message p {
		margin: 0;
		white-space: pre-wrap;
	}
	.piece {
		border-bottom: 1px solid transparent;
		transition:
			color 120ms ease,
			border-color 120ms ease;
	}
	.piece:not(:disabled):hover {
		border-bottom-color: var(--ink-dim);
	}
	.piece.empty {
		color: var(--ink-faint);
		letter-spacing: 0.08em;
	}
	.piece.here {
		color: var(--gold);
		border-bottom-color: var(--gold);
		text-shadow: 0 0 10px rgb(232 182 92 / 0.5);
	}
	.message.big .piece.here {
		color: inherit;
		border-bottom-color: transparent;
		text-shadow: inherit;
	}
	.rule {
		position: relative;
		display: block;
		flex-shrink: 0;
		width: min(70%, 320px);
		height: 7px;
		margin: 0 auto;
		background: linear-gradient(to right, transparent, color-mix(in srgb, var(--gold) 70%, transparent) 30% 70%, transparent) center / 100% 1px no-repeat;
	}
	.rule::after {
		content: '';
		position: absolute;
		left: 50%;
		top: 50%;
		width: 5px;
		height: 5px;
		translate: -50% -50%;
		rotate: 45deg;
		border: 1px solid var(--gold);
		background: rgb(16 12 9);
	}
	.ask {
		flex-shrink: 0;
		margin: 0;
		color: var(--ink-dim);
		font-family: var(--serif);
		font-variant: small-caps;
		letter-spacing: 0.06em;
		text-align: center;
	}

	/* Kinds of word, and the search: quiet until chosen. */
	.words {
		flex-shrink: 0;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 4px 12px;
		border-bottom: 1px solid var(--line);
	}
	.tabs {
		flex: 1 1 auto;
		display: flex;
		gap: 14px;
	}
	.tabs button {
		min-height: 30px;
		border-bottom: 2px solid transparent;
		margin-bottom: -1px;
		color: var(--ink-dim);
		font-family: var(--serif);
		font-size: 14px;
		font-variant: small-caps;
		letter-spacing: 0.05em;
	}
	.tabs button:hover {
		color: var(--ink);
	}
	.tabs [aria-selected='true'] {
		color: var(--gold);
		border-bottom-color: var(--gold);
	}
	.find {
		box-sizing: border-box;
		flex: 0 1 11rem;
		min-width: 0;
		min-height: 26px;
		margin: 2px 0;
		padding: 0 8px;
		border: 1px solid var(--line);
		border-radius: 3px;
		background: var(--well);
		color: var(--ink);
		font: inherit;
	}
	.find::placeholder {
		color: var(--ink-faint);
	}
	.find.on {
		border-color: var(--gold);
	}

	/* The choices. */
	.grid {
		--min: 150px;
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		scrollbar-width: thin;
		scrollbar-color: var(--line) transparent;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(var(--min), 1fr));
		align-content: start;
		gap: 2px 10px;
		padding: 2px;
	}
	.grid.phrase {
		--min: 190px;
	}
	.grid.conj {
		--min: 120px;
	}
	.grid button {
		position: relative;
		display: flex;
		align-items: center;
		gap: 6px;
		min-height: 30px;
		padding: 2px 6px 2px 18px;
		justify-content: flex-start;
		border-radius: 3px;
		color: var(--ink-dim);
		font-family: var(--serif);
		font-size: 15px;
		text-align: left;
	}
	.grid button:hover {
		color: var(--ink);
		background: var(--well);
	}
	.grid button.cursor {
		color: var(--ink);
	}
	.grid.active button.cursor {
		color: var(--gold);
		background: linear-gradient(to right, rgb(232 182 92 / 0.16), transparent 85%);
	}
	.grid.active button.cursor::before {
		content: '';
		position: absolute;
		left: 6px;
		top: 50%;
		width: 5px;
		height: 5px;
		translate: 0 -50%;
		rotate: 45deg;
		background: var(--gold);
		box-shadow: 0 0 6px var(--gold);
	}
	.grid.move button,
	.grid.thing button {
		font-size: 14px;
	}

	/* Sprite tiles: the picture over its name; the cursor is a gold frame. */
	.grid.mon,
	.grid.item {
		--min: 76px;
		gap: 4px;
	}
	.grid.mon button,
	.grid.item button {
		flex-direction: column;
		justify-content: flex-start;
		gap: 0;
		height: 86px; /* buttons in a scrolling grid shrank to min-height: a fixed tile */
		padding: 2px 2px 4px;
		border: 1px solid transparent;
		font-family: var(--font-body);
		font-size: 11px;
		text-align: center;
	}
	.grid.mon button::before,
	.grid.item button::before {
		display: none;
	}
	.grid.active.mon button.cursor,
	.grid.active.item button.cursor {
		border-color: var(--gold);
		background: radial-gradient(circle at 50% 40%, rgb(232 182 92 / 0.2), transparent 70%);
		box-shadow: 0 0 10px -2px rgb(232 182 92 / 0.6);
	}
	.art {
		flex-shrink: 0;
		position: relative;
		display: grid;
		place-items: center;
		width: 64px;
		height: 64px;
	}
	.grid.item button {
		height: 74px;
	}
	.grid.item .art {
		height: 52px;
	}
	.art img {
		image-rendering: pixelated;
	}
	/* No picture (a Ruby/Sapphire cartridge's items): a dim ball. */
	.art.none::after {
		content: '';
		width: 22px;
		height: 22px;
		border: 2px solid var(--ink-faint);
		border-radius: 50%;
		background: linear-gradient(transparent calc(50% - 1px), var(--ink-faint) calc(50% - 1px) calc(50% + 1px), transparent calc(50% + 1px));
		opacity: 0.6;
	}
	.name {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		max-width: 100%;
	}
	.type {
		flex-shrink: 0;
		min-width: 4.4em;
		padding: 1px 4px;
		border-radius: 2px;
		background: color-mix(in srgb, var(--type) 70%, #000);
		color: #fff;
		font-family: var(--font-label);
		font-size: 8px;
		letter-spacing: 0.04em;
		text-align: center;
		text-transform: uppercase;
	}

	/* The review: three rows under the message. */
	.review {
		flex-shrink: 0;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 2px;
		padding-bottom: 4px;
	}
	.row {
		position: relative;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 12px;
		min-width: 15rem;
		min-height: 32px;
		padding: 0 22px;
		color: var(--ink-dim);
		font-family: var(--serif);
		font-size: 16px;
		font-variant: small-caps;
		letter-spacing: 0.05em;
	}
	.row.cursor {
		color: var(--gold);
		background: linear-gradient(to right, transparent, rgb(232 182 92 / 0.14), transparent);
	}
	.row.cursor::before {
		content: '';
		position: absolute;
		left: 8px;
		top: 50%;
		width: 5px;
		height: 5px;
		translate: 0 -50%;
		rotate: 45deg;
		background: var(--gold);
		box-shadow: 0 0 6px var(--gold);
	}
	.row.leave:disabled {
		color: var(--ink-faint);
	}
	.scope span {
		color: var(--ink-faint);
	}
	.scope button {
		min-height: 28px;
		color: var(--ink-faint);
		border-bottom: 1px solid transparent;
	}
	.scope [aria-checked='true'] {
		color: var(--ink);
		border-bottom-color: currentColor;
	}
	.scope.cursor [aria-checked='true'] {
		color: var(--gold);
	}
	.error {
		margin: 0;
		color: #ff8a7a;
		font-size: 12px;
		text-align: center;
	}
	.empty {
		grid-column: 1 / -1;
		margin: 0;
		padding: 10px 2px;
		color: var(--ink-dim);
		font-family: var(--serif);
		text-align: center;
	}

	/* What the keys do. */
	footer {
		flex-shrink: 0;
		display: flex;
		flex-wrap: wrap;
		justify-content: flex-end;
		gap: 2px 14px;
		padding-top: 4px;
		border-top: 1px solid var(--line);
		color: var(--ink-faint);
		font-size: 11px;
	}
	kbd {
		display: inline-block;
		min-width: 13px;
		margin-right: 3px;
		padding: 0 3px;
		border: 1px solid var(--ink-faint);
		border-radius: 3px;
		color: var(--ink-dim);
		font-family: var(--font-label);
		font-size: 9px;
		text-align: center;
	}

	/* Phones & touch tablets: a bottom sheet over the lower part of the screen, the game still visible above. */
	@media (max-width: 767px), (pointer: coarse) and (max-width: 1024px), (max-height: 500px) and (max-width: 960px) {
		.composer {
			position: fixed;
			inset: auto 0 0;
			z-index: 50;
			height: max(58dvh, min(24rem, 85dvh));
			padding-left: max(12px, env(safe-area-inset-left));
			padding-right: max(12px, env(safe-area-inset-right));
			padding-bottom: max(10px, env(safe-area-inset-bottom));
			border-width: 1px 0 0;
			border-radius: 10px 10px 0 0;
		}
		.message {
			font-size: 17px;
		}
		.close {
			width: 44px;
			height: 44px;
			min-height: 44px;
		}
		.grid button,
		.row,
		.tabs button,
		.steps button,
		.scope button {
			min-height: 44px;
		}
		.grid.mon,
		.grid.item {
			--min: 70px;
		}
		.find {
			flex-basis: 100%;
			min-height: 44px;
			margin-bottom: 4px;
			font-size: 16px; /* under 16px iOS zooms into the field */
		}
		footer {
			display: none;
		}
		/* Only the step you are on is named: six labels do not fit one line. */
		.steps {
			gap: 2px 10px;
		}
		.steps button:not([aria-current='step']) .l {
			display: none;
		}
	}
	@media (max-height: 500px) and (max-width: 960px) {
		.composer {
			height: min(84dvh, 22rem);
			gap: 4px;
			padding-top: 6px;
		}
		.message {
			font-size: 15px;
		}
		.message.big {
			font-size: 19px;
		}
		.close {
			width: 36px;
			height: 36px;
			min-height: 36px;
		}
		.grid button,
		.row,
		.tabs button,
		.steps button,
		.scope button {
			min-height: 36px;
		}
		.find {
			min-height: 36px;
		}
	}
</style>
