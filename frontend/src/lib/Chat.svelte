<script lang="ts">
	import { inkOf } from '#lib/tones.svelte.ts';
	// The chat panel (social spec, "Chat"; canvas ChatPhone): tabs Team / Everyone / DMs, the history
	// of the open one, live lines from /ws/live, an @ list while typing a mention, delete for your own
	// lines (any line for an admin) in a line's menu (a ⋯ on hover or focus, a long press on touch).
	// The list's scroll sits at the newest line by CSS (column-reverse), never measured; scrolling up
	// to the top loads older lines.
	import { onMount, untrack } from 'svelte';
	import * as brain from '#lib/api.ts';
	import { WaitError, type Conversation, type Line, type Person } from '#lib/api.ts';
	import { live } from '#lib/live.svelte.ts';
	import { complete, completions, namesMe, parseCommand, segments, type ChatAt } from '#lib/chat.ts';

	// at: a link's place to open (an alert's DM or mention); the line it names is shown and marked.
	let { at = null }: { at?: ChatAt | null } = $props();

	type Tab = 'team' | 'all' | 'dm';
	let tab = $state<Tab>('team');
	let thread = $state<Person | null>(null); // the open DM
	let lines = $state<Line[]>([]); // the open view, newest first
	let more = $state(false); // older lines may exist
	let convs = $state<Conversation[]>([]);
	let people = $state<Person[]>([]);
	let admin = $state(false);
	let text = $state('');
	let error = $state('');
	let picked = $state(0); // the @ list's highlighted row
	let hit = $state(0); // the line a link points at
	let menu = $state(0); // the line whose menu is open
	let busy = false; // an older page is on its way
	let press: ReturnType<typeof setTimeout> | undefined; // a long press on a line
	$effect(() => () => clearTimeout(press));

	const me = $derived(live.hello?.me ?? null);
	const maxLen = $derived(live.hello?.limits.chatMaxLen ?? 300);
	const list = $derived(completions(text, people));
	const short = { magma: 'Magma', aqua: 'Aqua' } as const;

	brain.me().then((p) => (admin = p?.role === 'admin'), () => {});
	brain.people().then((p) => (people = p), () => {});

	// Loads the open view from the start; older pages come by scrolling up (or "Load older").
	async function load(older = false) {
		if (older && busy) return;
		busy = older;
		const before = older ? (lines.at(-1)?.id ?? 0) : 0;
		const [t, th] = [tab, thread]; // a slow answer for a tab left meanwhile is dropped
		error = '';
		try {
			if (t === 'dm' && !th) {
				const cs = await brain.chatDMs();
				if (tab === t && thread === th) convs = cs;
				return;
			}
			// No side check here: hello's side is from when the socket opened (a new Pib picks one
			// after); the brain answers "pick a side first".
			const page = await brain.chatHistory(t, before, th?.pib ?? 0);
			if (tab !== t || thread !== th) return;
			lines = older ? [...lines, ...page.filter((l) => !lines.some((x) => x.id === l.id))] : page;
			more = page.length === 50;
		} catch (e) {
			if (tab === t && thread === th) error = (e as Error).message;
		} finally {
			if (older) busy = false;
		}
	}
	// The "Load older" button at the top of the lines loads the next page whenever it scrolls into
	// view; it looks again after each page (lines.length), in case the button is still in view.
	function older(el: HTMLElement) {
		void lines.length;
		const io = new IntersectionObserver((es) => es.some((e) => e.isIntersecting) && load(true));
		io.observe(el);
		return () => io.disconnect();
	}
	// A line's menu: a long press (touch; scrolling cancels the pointer) opens it; Escape, a press or
	// focus elsewhere closes it.
	function hold(e: PointerEvent, id: number) {
		clearTimeout(press);
		if (e.pointerType === 'touch') press = setTimeout(() => (menu = id), 450);
	}
	const unhold = () => clearTimeout(press);
	function closeMenu(e: KeyboardEvent & { currentTarget: HTMLElement }) {
		if (e.key !== 'Escape') return;
		e.preventDefault(); // not the chat sheet's Escape
		menu = 0;
		(e.currentTarget.previousElementSibling as HTMLElement | null)?.focus(); // back to its ⋯
	}
	function outside(e: Event) {
		if (menu && !(e.target as Element).closest?.('.menu, .more')) menu = 0;
	}
	function open(t: Tab, with_: Person | null = null) {
		tab = t;
		thread = with_;
		lines = [];
		load();
	}
	// Opens where at points, or the team tab; again whenever a new link comes (same page, new query).
	$effect(() => {
		const a = at;
		untrack(() => (a ? go(a) : load()));
	});
	async function go(a: ChatAt) {
		hit = a.line;
		if (a.tab !== 'dm' || !a.with) return open(a.tab);
		let p = people.find((x) => x.pib === a.with);
		if (!p) {
			people = await brain.people().catch(() => people);
			p = people.find((x) => x.pib === a.with);
		}
		open('dm', p ?? null);
	}
	onMount(() => {
		return live.listen((m) => {
			if (m.t === 'del') {
				lines = lines.filter((l) => l.id !== m.id);
				return;
			}
			const dmWith = m.ch === 'dm' ? (m.from.pib === me?.pib ? m.to?.pib : m.from.pib) : undefined;
			const shows =
				(m.ch === 'say' && tab !== 'dm') || (m.ch === tab && (m.ch !== 'dm' || (thread !== null && dmWith === thread.pib)));
			if (shows) lines = [m, ...lines];
			if (m.ch === 'dm' && tab === 'dm' && !thread) load(); // the conversation list moves
		});
	});

	async function send(e: SubmitEvent) {
		e.preventDefault();
		const out = parseCommand(text, tab, thread?.handle ?? '');
		if ('error' in out) {
			error = out.error;
			return;
		}
		if (out.ch === 'dm' && !out.to) {
			error = 'Use /dm @handle your message'; // the DM list: plain text never falls through to Everyone
			return;
		}
		try {
			await brain.postLine(out.ch, out.to, out.text); // the line comes back on /ws/live
			text = '';
			error = '';
		} catch (err) {
			error =
				err instanceof WaitError && err.status === 403
					? `Muted until ${new Date(err.until).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}`
					: err instanceof WaitError
						? 'Slow down a second'
						: (err as Error).message;
		}
	}

	function pick(handle: string) {
		text = complete(text, handle);
		picked = 0;
	}
	function keys(e: KeyboardEvent) {
		if (!list.length) return;
		if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
			e.preventDefault();
			picked = (picked + (e.key === 'ArrowDown' ? 1 : list.length - 1)) % list.length;
		} else if (e.key === 'Tab' || (e.key === 'Enter' && list.length)) {
			e.preventDefault();
			pick(list[Math.min(picked, list.length - 1)].handle);
		}
	}

	async function remove(l: Line) {
		menu = 0;
		try {
			await brain.deleteLine(l.id); // the del comes back on /ws/live
		} catch (err) {
			error = (err as Error).message;
		}
	}
	const placeholder = $derived(
		tab === 'dm' ? (thread ? `Message @${thread.handle}` : '/dm @handle to start one') : tab === 'team' ? 'Message your team' : 'Message everyone'
	);
</script>

<svelte:window onpointerdown={outside} onfocusin={outside} />

<section class="chat" aria-label="Chat">
	<div class="head">
		<h2>Chat</h2>
		<div class="tabs" role="tablist">
			<button role="tab" aria-selected={tab === 'team'} onclick={() => open('team')}>{me?.side ? short[me.side] : 'Team'}</button>
			<button role="tab" aria-selected={tab === 'all'} onclick={() => open('all')}>Everyone</button>
			<button role="tab" aria-selected={tab === 'dm'} onclick={() => open('dm')}>DMs</button>
		</div>
	</div>

	{#if tab === 'dm' && !thread}
		<div class="lines">
			{#each convs as c (c.with.pib)}
				<button class="conv" onclick={() => open('dm', c.with)}>
					<b class="ink" data-side={c.with.side} style:color={inkOf(c.with)}>{c.with.handle}</b>{#if c.with.online}<i class="on" aria-label="online"></i>{/if}
					<span class="muted">{c.last.text}</span>
				</button>
			{:else}
				<p class="muted">No DMs yet. Write <code>/dm @handle hi</code> to start one.</p>
			{/each}
		</div>
	{:else}
		{#if thread}<button class="back" onclick={() => open('dm')}>‹ DMs · <b class="ink" data-side={thread.side} style:color={inkOf(thread)}>{thread.handle}</b></button>{/if}
		<div class="lines" aria-live="polite">
			{#each lines as l (l.id)}
				<!-- svelte-ignore a11y_no_static_element_interactions (the long press; the ⋯ button is the accessible way) -->
				<div
					class="line"
					class:say={l.ch === 'say'}
					class:me={me && namesMe(l.text, l.from.side, me)}
					class:hit={l.id === hit}
					{@attach l.id === hit && ((el: HTMLElement) => el.scrollIntoView({ block: 'center' }))}
					onpointerdown={(e) => (admin || (l.from.pib === me?.pib && !l.system)) && hold(e, l.id)}
					onpointerup={unhold}
					onpointercancel={unhold}
					oncontextmenu={(e) => menu === l.id && e.preventDefault()}
				>
					{#if l.system}
						<!-- The daily spy's line leads to the Watch tab, where the target's screen is. -->
						{#if l.ch === 'team' && l.text.startsWith("Today's spy target")}<a class="sys" href="/team/watch">★ {l.text}</a>{:else}<span class="sys">★ {l.text}</span>{/if}
					{:else}
						<b class="ink" data-side={l.from.side} style:color={inkOf(l.from)}>{l.from.handle}</b>
						{#if l.ch === 'say'}<span class="muted">nearby</span>{/if}
						{#each segments(l.text) as s, i (i)}{#if s.at}<span class="at">{s.text}</span>{:else}{s.text}{/if}{/each}
					{/if}
					{#if admin || (l.from.pib === me?.pib && !l.system)}
						<button class="more" aria-label="Line menu" aria-haspopup="menu" aria-expanded={menu === l.id} onclick={() => (menu = menu === l.id ? 0 : l.id)}>⋯</button>
						{#if menu === l.id}
							<div class="menu" role="menu" tabindex="-1" onkeydown={closeMenu} {@attach (el) => el.querySelector('button')?.focus()}>
								<button role="menuitem" onclick={() => remove(l)}>Delete line</button>
							</div>
						{/if}
					{/if}
				</div>
			{:else}
				<p class="muted">Nothing said yet.</p>
			{/each}
			{#if more}<button class="older" onclick={() => load(true)} {@attach older}>Load older</button>{/if}
		</div>
	{/if}

	{#if list.length}
		<div class="at-list" role="listbox" aria-label="Mention">
			{#each list as p, i (p.handle)}
				<button role="option" aria-selected={i === picked} onclick={() => pick(p.handle)}>
					@{p.handle}
					{#if 'pib' in p}<span class="muted">· {p.side ? short[p.side] : 'no side'}{p.online ? ' · online' : ''}</span>{/if}
				</button>
			{/each}
		</div>
	{/if}
	{#if error}<p class="down" role="alert">{error}</p>{/if}
	{#if [...text].length > maxLen * 0.8}<p class="muted" class:down={[...text].length > maxLen}>{[...text].length} / {maxLen}</p>{/if}
	<form onsubmit={send}>
		<input type="text" bind:value={text} onkeydown={keys} {placeholder} aria-label={placeholder} enterkeyhint="send" />
		<button class="primary" disabled={!text.trim()}>Send</button>
	</form>
</section>

<style>
	.chat {
		flex: 1;
		min-height: 0;
		padding: 12px 14px;
		border-radius: 12px;
		background: var(--panel);
		border: 1px solid var(--border);
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.head {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.head h2 {
		flex: 1;
		font-size: 0.9rem;
		font-weight: 700;
	}
	.tabs {
		display: flex;
		gap: 2px;
		padding: 3px;
		border-radius: 8px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.tabs button {
		min-height: 26px;
		padding: 0 9px;
		border: 0;
		background: transparent;
		border-radius: 6px;
		color: var(--muted);
		font-size: 0.75rem;
	}
	@media (pointer: coarse) {
		.tabs button {
			min-height: 40px;
			padding: 0 12px;
			font-size: 0.82rem;
		}
	}
	.tabs button[aria-selected='true'] {
		background: var(--panel);
		color: var(--text);
		box-shadow: 0 1px 2px rgba(0, 0, 0, 0.35);
	}
	/* Newest first in the DOM, shown bottom up: the scroll starts at the newest line. */
	.lines {
		flex: 1;
		min-height: 4rem;
		overflow-y: auto;
		display: flex;
		flex-direction: column-reverse;
		gap: 7px;
		font-size: 0.85rem;
		line-height: 1.4;
		overflow-wrap: anywhere;
	}
	.lines p {
		margin: 0;
	}
	.line {
		position: relative;
		padding-right: 24px;
	}
	.line.me {
		padding: 8px 24px 8px 10px;
		border-radius: 10px;
		background: color-mix(in srgb, var(--accent) 14%, transparent);
	}
	.line.hit {
		border-radius: 10px;
		outline: 2px solid var(--accent);
		outline-offset: -2px;
	}
	.sys {
		color: var(--gold);
		font-style: italic;
	}
	.line.say {
		color: var(--muted);
		font-size: 13px;
	}
	/* Handles show uppercase, like the ghosts' tags (@JO). */
	.chat b {
		text-transform: uppercase;
	}
	.at {
		color: var(--accent-tint);
		font-weight: 700;
	}
	.more {
		position: absolute;
		top: 0;
		right: 0;
		min-height: 24px;
		width: 24px;
		padding: 0;
		border: 0;
		color: var(--muted);
		opacity: 0;
	}
	.line:hover .more,
	.more:focus-visible,
	.more[aria-expanded='true'] {
		opacity: 1;
	}
	@media (pointer: coarse) {
		.line {
			padding-right: 38px;
			-webkit-touch-callout: none;
		}
		.line.me {
			padding-right: 38px;
		}
		.more {
			opacity: 0.75;
			width: 36px;
			min-height: 36px;
		}
	}
	/* In the flow under the line's words, so the list's edge never clips it. */
	.menu {
		display: flex;
		justify-content: flex-end;
		margin-top: 4px;
	}
	.menu button {
		border-color: var(--border);
		background: var(--raised);
		color: var(--alert);
		font-size: 14px;
	}
	.conv,
	.back,
	.older {
		justify-content: flex-start;
		border: 0;
		padding: 0 4px;
		text-align: left;
	}
	.conv {
		flex-shrink: 0;
		overflow: hidden;
		white-space: nowrap;
	}
	.conv .muted {
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.on {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--ok);
	}
	.older {
		align-self: center;
		color: var(--muted);
	}
	.at-list {
		padding: 6px;
		border-radius: 12px;
		background: var(--bg);
		border: 1px solid var(--border);
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.at-list button {
		justify-content: flex-start;
		border: 0;
		border-radius: 8px;
		padding: 0 10px;
		font-size: 14px;
	}
	.at-list button[aria-selected='true'] {
		background: color-mix(in srgb, var(--accent) 14%, transparent);
	}
	.chat > p {
		margin: 0;
		font-size: 13px;
	}
	form {
		display: flex;
		gap: 6px;
	}
	input {
		flex: 1;
		min-width: 0;
		height: 44px;
		box-sizing: border-box;
		padding: 0 12px;
		border-radius: 12px;
		border: 1px solid var(--border);
		background: var(--bg);
		color: var(--text);
		font: inherit;
		font-size: 16px;
	}
	input:focus {
		outline: none;
		border-color: var(--accent);
	}
</style>
