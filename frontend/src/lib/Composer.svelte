<script lang="ts">
	// The note composer (social spec, "The composer"): a panel over the game, one list at a time, the
	// note's preview on top. Keys come from the window (keyboard) and from the page (gamepad, through
	// button); the game gets none while it is open.
	import { onMount, tick } from 'svelte';
	import { leaveNote, noteWords, type NoteWords } from '#lib/api.ts';
	import type { Button } from '#lib/input.ts';
	import { act, draft, isWordStep, options, preview, start, type Action, type Composer } from '#lib/notes.ts';

	let { onclose, onleft }: { onclose: () => void; onleft: () => void } = $props();
	let words = $state<NoteWords | null>(null);
	let c = $state<Composer>(start());
	let error = $state('');
	let sending = $state(false);
	let list: HTMLOListElement | undefined = $state();
	let field: HTMLInputElement | undefined = $state();

	const opts = $derived(words ? options(c, words) : []);
	const titles: Record<Composer['step'], string> = {
		phrase: 'Phrase',
		cat: 'Category',
		word: 'Word',
		more: 'More?',
		phrase2: 'Second phrase',
		cat2: 'Category',
		word2: 'Word',
		preview: 'Leave it here?'
	};

	onMount(() => {
		noteWords().then((w) => (words = w), () => (error = 'Could not load the words'));
		addEventListener('keydown', key);
		return () => removeEventListener('keydown', key);
	});

	async function apply(a: Action) {
		if (!words) return a === 'back' || a === 'close' ? onclose() : undefined; // the words did not come: still closable
		if (sending) return;
		const next = act(c, words, a);
		if (next === null) return onclose();
		if (next !== 'leave') {
			c = next;
			error = '';
			return;
		}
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
		const a = ({ up: 'up', down: 'down', left: 'left', right: 'right', a: 'choose', b: 'back', l: 'l', r: 'r', start: 'close' } as const)[b as string];
		if (a) apply(a);
	}

	// Keyboard: arrows, Enter or Z, Esc or X, PgUp/PgDn. On the word steps letters go to the field, so
	// Z and X type there; Enter and Esc still work.
	function key(e: KeyboardEvent) {
		if (e.metaKey || e.ctrlKey || e.altKey) return;
		if (e.target !== field && (e.target as Element).closest?.('input, textarea')) return; // typing elsewhere (the chat)
		const typing = words !== null && isWordStep(c);
		const a = (
			{
				ArrowUp: 'up',
				ArrowDown: 'down',
				ArrowLeft: typing ? undefined : 'left',
				ArrowRight: typing ? undefined : 'right',
				PageUp: 'pageUp',
				PageDown: 'pageDown',
				Enter: 'choose',
				Escape: 'back',
				KeyZ: typing ? undefined : 'choose',
				KeyX: typing ? undefined : 'back'
			} as Record<string, Action | undefined>
		)[e.code];
		if (!a) return;
		e.preventDefault();
		if (e.repeat && (a === 'choose' || a === 'back')) return; // a held Z or Enter picks once
		apply(a);
	}

	// The highlighted line stays in view; the field takes the letters on the word steps.
	$effect(() => {
		list?.children[c.cursor]?.scrollIntoView({ block: 'nearest' });
	});
	$effect(() => {
		if (isWordStep(c)) tick().then(() => field?.focus());
	});
	const tap = (i: number) => {
		c = { ...c, cursor: i };
		apply('choose');
	};
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<div
	class="composer win"
	role="dialog"
	aria-label="Leave a note"
	tabindex="-1"
	onmousedown={(e) => (e.target as Element).closest('input') || e.preventDefault()}
>
	<header>
		<button class="icon" aria-label="Back" onclick={() => apply('back')}>←</button>
		<p class="preview" aria-live="polite">{words ? preview(c, words) : '…'}</p>
		<button class="icon" aria-label="Close" onclick={onclose}>✕</button>
	</header>
	<h2>{titles[c.step]}</h2>
	{#if words && isWordStep(c)}
		<input
			bind:this={field}
			type="search"
			placeholder="Type to find"
			aria-label="Find a word"
			value={c.filter}
			oninput={(e) => (c = { ...c, filter: e.currentTarget.value, cursor: 0 })}
		/>
	{/if}
	{#if c.step === 'preview'}
		<div class="scope" role="radiogroup" aria-label="Who reads it">
			<button role="radio" aria-checked={c.scope === 'public'} onclick={() => (c = { ...c, scope: 'public' })}>Public</button>
			<button role="radio" aria-checked={c.scope === 'team'} onclick={() => (c = { ...c, scope: 'team' })}>Team</button>
		</div>
	{/if}
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<ol bind:this={list}>
		{#each opts as o, i (i)}
			<li><button class:cursor={i === c.cursor} onclick={() => tap(i)}>{o.replace('____', '___')}</button></li>
		{:else}
			<li class="empty">{words ? (c.filter ? `Nothing matches “${c.filter}”` : 'No words yet') : 'Loading…'}</li>
		{/each}
	</ol>
</div>

<style>
	.composer {
		position: absolute;
		inset: 0;
		display: flex;
		flex-direction: column;
		gap: 4px;
		border-width: 8px;
		border-image-width: 8px;
		background: #f8f8f8;
		font-size: max(12px, calc(100cqw / 240 * 7));
	}
	header {
		display: flex;
		align-items: flex-start;
		gap: 6px;
	}
	.preview {
		flex: 1;
		margin: 0;
		min-height: 2.6em;
		white-space: pre-line;
		text-align: center;
		font-family: var(--font-num);
		font-size: 1.2em;
	}
	h2 {
		margin: 0;
		font-family: var(--font-label);
		font-size: 0.85em;
	}
	button {
		padding: 2px 6px;
		border: 1px solid transparent;
		border-radius: 4px;
		background: none;
		color: inherit;
		font: inherit;
		text-align: left;
		cursor: pointer;
	}
	.icon {
		min-width: 32px;
		min-height: 32px;
		text-align: center;
	}
	input {
		font: inherit;
		padding: 2px 6px;
	}
	.scope {
		display: flex;
		gap: 6px;
	}
	.scope [aria-checked='true'],
	.cursor {
		background: #f8e8a8;
		border-color: #303030;
	}
	ol {
		flex: 1;
		min-height: 0;
		margin: 0;
		padding: 0;
		overflow-y: auto;
		list-style: none;
	}
	ol button {
		width: 100%;
	}
	.empty,
	.error {
		margin: 0;
		padding: 2px 6px;
		opacity: 0.8;
	}
	.error {
		color: var(--alert);
		opacity: 1;
	}
</style>
