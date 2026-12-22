<script lang="ts">
	import { inkOf } from '#lib/tones.svelte.ts';
	// The chat panel (spec 2026-12-22-play-panels): one log of team, everyone, your DMs, what is said
	// nearby and events; the DM list and one conversation open over it. What you type goes to your team
	// unless a command (or Shift+Enter: everyone) says otherwise; the label in the box says who reads it.
	// Live lines from /ws/live, an @ list while typing a mention, delete for your own lines (any line for an admin) in a line's menu (a ⋯ on hover or focus, a long press on touch).
	// The list's scroll sits at the newest line by CSS (column-reverse), never measured; scrolling up
	// to the top loads older lines.
	import { onMount, untrack } from 'svelte';
	import * as brain from '#lib/api.ts';
	import { WaitError, type Conversation, type Line, type Person } from '#lib/api.ts';
	import { live } from '#lib/live.svelte.ts';
	import { aim, bare, complete, completions, namesMe, parseCommand, segments, timeline, type Channel, type ChatAt, type ChatEvent } from '#lib/chat.ts';

	// at: a link's place to open (an alert's DM or mention); the line it names is shown and marked.
	// events: news to mix into the log by time.
	let { at = null, events = [] }: { at?: ChatAt | null; events?: ChatEvent[] } = $props();

	let tab = $state<'log' | 'dm'>('log');
	let thread = $state<Person | null>(null); // the open DM
	let lines = $state<Line[]>([]); // the open view, newest first
	let more = $state(false); // older lines may exist
	let convs = $state<Conversation[]>([]);
	let people = $state<Person[]>([]);
	let admin = $state(false);
	let text = $state('');
	let error = $state('');
	let picked = $state(0); // the @ list's highlighted row
	let arrived = $state(0); // the newest live line: it pops in
	let box: HTMLInputElement | undefined = $state();
	let hit = $state(0); // the line a link points at
	let menu = $state(0); // the line whose menu is open
	let busy = false; // an older page is on its way
	let press: ReturnType<typeof setTimeout> | undefined; // a long press on a line
	$effect(() => () => clearTimeout(press));

	const me = $derived(live.hello?.me ?? null);
	const maxLen = $derived(live.hello?.limits.chatMaxLen ?? 300);
	const list = $derived(completions(text, people));
	const items = $derived(tab === 'log' ? timeline(lines, events, more) : lines.map((line) => ({ line, event: undefined })));
	// Where a plain line goes, and who reads the one being typed.
	const home = $derived<Channel>(thread ? 'dm' : me?.side ? 'team' : 'all');
	const to = $derived(aim(text, home, thread?.handle));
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
	function open(t: typeof tab, with_: Person | null = null) {
		tab = t;
		thread = with_;
		lines = [];
		load();
	}
	// Opens where at points, or the log; again whenever a new link comes (same page, new query).
	$effect(() => {
		const a = at;
		untrack(() => (a ? go(a) : load()));
	});
	async function go(a: ChatAt) {
		hit = a.line;
		if (a.tab !== 'dm') {
			open('log');
			// ponytail: 5 pages back at most; a line older than that opens the log unmarked.
			for (let i = 0; a.line && i < 5 && more && !lines.some((l) => l.id === a.line); i++) await load(true);
			return;
		}
		if (!a.with) return open('dm');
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
			if (tab === 'log' || (thread && dmWith === thread.pib)) {
				lines = [m, ...lines];
				arrived = m.id;
			}
			if (m.ch === 'dm' && tab === 'dm' && !thread) load(); // the conversation list moves
		});
	});

	/** Sends what is typed; everyone: to everyone, unless a command says where. */
	async function send(everyone = false) {
		const out = parseCommand(text, everyone ? 'all' : home, thread?.handle ?? '');
		if ('error' in out) {
			error = out.error;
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

	/** Puts a line's start in the box, ready to go on typing. */
	function start(t: string) {
		text = t;
		box?.focus();
	}
	function swap() {
		const next = to.ch !== 'team' && me?.side ? 'team' : 'all';
		start((next === home ? '' : `/${next} `) + bare(text));
	}

	function pick(handle: string) {
		text = complete(text, handle);
		picked = 0;
	}
	function keys(e: KeyboardEvent) {
		if (e.isComposing) return;
		if (e.key === 'Enter' && e.shiftKey) {
			e.preventDefault();
			send(true);
			return;
		}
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
	const reader = $derived(to.ch === 'dm' ? `To ${to.to}` : to.ch === 'all' ? 'Everyone' : to.ch === 'say' ? 'Nearby' : me?.side ? short[me.side] : 'Team');
	const placeholder = $derived(thread ? `Message @${thread.handle}` : me?.side ? 'Message your team, or /all, /dm' : 'Message everyone, or /dm');

	/** A line's time: the hour today, else the day too. */
	function when(iso: string) {
		const d = new Date(iso);
		const hour = d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', hour12: false });
		return d.toDateString() === new Date().toDateString() ? hour : `${d.toLocaleDateString([], { day: 'numeric', month: 'short' })} ${hour}`;
	}
</script>

<svelte:window onpointerdown={outside} onfocusin={outside} />

<section class="framed chat" aria-label="Chat">
	<div class="head">
		<h2>Chat</h2>
		<button class="dms" aria-pressed={tab === 'dm'} onclick={() => open(tab === 'dm' ? 'log' : 'dm')}>DMs</button>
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
			{#each items as item (item.line?.id ?? item.event!.key)}
				{#if item.event}
					{@const e = item.event}
					<p class="event" class:arrived={Date.now() - Date.parse(e.at) < 8000}>
						<time datetime={e.at}>{when(e.at)}</time>
						{#if e.side}<img src="/ui/{e.side}-emblem.svg" alt="" width="16" height="16" />{:else}<span class="spark" aria-hidden="true">◆</span>{/if}
						{#if e.href}<a href={e.href}>{e.text}</a>{:else}{e.text}{/if}
					</p>
				{:else}
				{@const l = item.line!}
				{@const mine = l.from.pib === me?.pib}
				{@const who = mine && l.to ? l.to : l.from}
				<!-- svelte-ignore a11y_no_static_element_interactions (the long press; the ⋯ button is the accessible way) -->
				<div
					class="line"
					class:say={l.ch === 'say'}
					class:dm={l.ch === 'dm' && !thread}
					class:arrived={l.id === arrived}
					class:me={me && namesMe(l.text, l.from.side, me)}
					class:hit={l.id === hit}
					{@attach l.id === hit && ((el: HTMLElement) => el.scrollIntoView({ block: 'center' }))}
					onpointerdown={(e) => (admin || (l.from.pib === me?.pib && !l.system)) && hold(e, l.id)}
					onpointerup={unhold}
					onpointercancel={unhold}
					oncontextmenu={(e) => menu === l.id && e.preventDefault()}
				>
					<time datetime={l.at}>{when(l.at)}</time>
					{#if l.system}
						<!-- The daily spy's line leads to the Watch tab, where the target's screen is. -->
						{#if l.ch === 'team' && l.text.startsWith("Today's spy target")}<a class="sys" href="/team/watch">★ {l.text}</a>{:else}<span class="sys">★ {l.text}</span>{/if}
					{:else}
						{#if l.ch === 'all'}<span class="ch">All</span>{:else if l.ch === 'say'}<span class="ch">Nearby</span>{:else if l.ch === 'dm' && !thread}<span class="ch">{mine ? 'To' : 'DM'}</span>{/if}
						{#if mine && !(l.to && !thread)}<b class="ink" data-side={l.from.side} style:color={inkOf(l.from)}>{l.from.handle}</b>:
						{:else if thread}<b class="ink" data-side={l.from.side} style:color={inkOf(l.from)}>{l.from.handle}</b>:
						{:else}<button class="name" title="Message {who.handle}" onclick={() => start(`/dm ${who.handle} `)}><b class="ink" data-side={'side' in who ? who.side : undefined} style:color={inkOf(who)}>{who.handle}</b></button>:{/if}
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
				{/if}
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
	<form data-to={to.ch} onsubmit={(e) => (e.preventDefault(), send())}>
		<button type="button" class="to" aria-label="Goes to: {reader}. Switch between your team and everyone" title="Switch between your team and everyone" onclick={swap}>{reader}</button>
		<input type="text" bind:this={box} bind:value={text} onkeydown={keys} {placeholder} aria-label={placeholder} enterkeyhint="send" />
		<button class="primary go" aria-label="Send" disabled={!text.trim()}>
			<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12h14M13 6l6 6-6 6" /></svg>
		</button>
	</form>
</section>

<style>
	.chat {
		--dm: #b48cff;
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
	.dms {
		min-height: 28px;
		padding: 0 10px;
		border-radius: 7px;
		font-size: 0.75rem;
		color: var(--text-2);
	}
	.dms[aria-pressed='true'] {
		background: var(--raised);
		color: var(--text);
	}
	@media (pointer: coarse) {
		.dms {
			min-height: 40px;
			padding: 0 14px;
		}
	}
	/* Newest first in the DOM, shown bottom up: the scroll starts at the newest line. */
	.lines {
		flex: 1;
		min-height: 1.5rem;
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
	time {
		margin-right: 4px;
		color: var(--muted);
		font-size: 0.72rem;
		font-variant-numeric: tabular-nums;
	}
	.ch {
		padding: 1px 6px;
		border-radius: 5px;
		background: var(--raised);
		color: var(--text-2);
		font-size: 0.7rem;
		font-weight: 700;
	}
	.line.dm {
		padding: 4px 6px;
		border-radius: 6px;
		background: color-mix(in srgb, var(--dm) 14%, transparent);
	}
	.dm .ch {
		background: var(--dm);
		color: #170d28;
	}
	.name {
		display: inline;
		min-height: 0;
		padding: 0;
		border: 0;
		border-radius: 3px;
		background: none;
		font-size: inherit;
	}
	.name:hover:not(:disabled) {
		background: none;
		text-decoration: underline;
	}
	.event {
		color: var(--muted);
	}
	.event a {
		color: var(--text-2);
		text-decoration: none;
	}
	.event a:hover {
		text-decoration: underline;
	}
	.event img {
		vertical-align: -3px;
	}
	.spark {
		color: var(--gold);
		font-size: 0.7rem;
	}
	.arrived {
		animation: arrive 0.42s cubic-bezier(0.3, 1.35, 0.5, 1);
	}
	/* News glows as it lands: this line is all that says it. */
	.event.arrived {
		border-radius: 8px;
		animation:
			arrive 0.42s cubic-bezier(0.3, 1.35, 0.5, 1),
			glow 3.2s ease-out;
	}
	@keyframes glow {
		0%,
		35% {
			color: var(--text);
			background: color-mix(in srgb, var(--gold) 24%, transparent);
		}
	}
	@keyframes arrive {
		from {
			opacity: 0;
			transform: translateY(14px) scale(0.98);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.arrived,
		.event.arrived {
			animation: none;
		}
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
	/* One box: who reads it, the words, send. Its edge takes the reader's colour. */
	form {
		--to: var(--accent);
		display: flex;
		align-items: center;
		gap: 6px;
		padding: 5px;
		border-radius: 12px;
		border: 1px solid var(--border);
		background: var(--sunk);
	}
	form:is([data-to='all'], [data-to='say']) {
		--to: var(--text-2);
	}
	form[data-to='dm'] {
		--to: var(--dm);
	}
	form:focus-within {
		border-color: var(--to);
	}
	.to {
		flex: none;
		max-width: 45%;
		min-height: 32px;
		padding: 0 10px;
		border: 0;
		border-radius: 8px;
		background: var(--to);
		color: var(--accent-ink);
		font-size: 0.78rem;
		font-weight: 700;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	form:not([data-to='team']) .to {
		color: var(--bg);
	}
	form[data-to='dm'] .to {
		color: #170d28;
	}
	.to:hover:not(:disabled) {
		background: color-mix(in srgb, var(--to) 88%, #fff);
	}
	.go {
		flex: none;
		min-height: 32px;
		width: 36px;
		padding: 0;
		border-radius: 8px;
	}
	input {
		flex: 1;
		min-width: 0;
		height: 32px;
		box-sizing: border-box;
		padding: 0 6px;
		border: 0;
		background: none;
		color: var(--text);
		font: inherit;
		font-size: 0.875rem;
	}
	input:focus-visible {
		outline: none; /* the box's edge shows it */
	}
	@media (pointer: coarse) {
		.to,
		.go,
		input {
			min-height: 40px;
			font-size: 16px; /* under it, iOS zooms in */
		}
		.go {
			width: 44px;
		}
	}
</style>
