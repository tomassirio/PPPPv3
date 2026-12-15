<script lang="ts">
	// The bell (canvas SlateNotifyDesk): every alert, newest first, grouped Now / Today / Earlier, each
	// row with its one action; "Load older" pages by id. Opening it marks them all read.
	import * as brain from '#lib/api.ts';
	import { live } from '#lib/live.svelte.ts';
	import { ago, card, group } from '#lib/alerts.ts';
	import { icons } from '#lib/icons.ts';
	import Empty from '#lib/Empty.svelte';

	const mark: Record<brain.Alert['kind'], string> = { dm: icons.chat, mention: icons.chat, flip: icons.turf, stain: icons.bell, achievement: icons.scores, help: icons.help, mentor: icons.gift, champion: icons.scores, tier: icons.scores };
	let list = $state<brain.Alert[]>([]);
	let more = $state(false);
	let loading = $state(true);
	let error = $state('');
	const now = Date.now();

	const groups = $derived.by(() => {
		const g: { name: string; rows: brain.Alert[] }[] = [];
		for (const a of list) {
			const name = group(a.at, now);
			if (g.at(-1)?.name !== name) g.push({ name, rows: [] });
			g.at(-1)!.rows.push(a);
		}
		return g;
	});

	// Now: how long ago; Today: the time; Earlier: the weekday this week, else the date.
	function stamp(at: string): string {
		const g = group(at, now);
		const d = new Date(at);
		if (g === 'Now') return ago(at, now);
		if (g === 'Today') return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
		return now - d.getTime() < 6 * 86_400_000 ? d.toLocaleDateString([], { weekday: 'short' }) : d.toLocaleDateString([], { day: 'numeric', month: 'short' });
	}

	async function load(before?: number) {
		loading = true;
		try {
			const p = await brain.alerts(before);
			const seen = new Set(list.map((a) => a.id));
			list = [...list, ...p.alerts.filter((a) => !seen.has(a.id))];
			more = p.alerts.length === 50;
			if (!before && p.unread > 0 && p.alerts.length) {
				await brain.readAlerts(p.alerts[0].id);
				live.unread = 0;
			}
		} catch (e) {
			error = (e as Error).message;
		} finally {
			loading = false;
		}
	}
	load();
</script>

<main>
	<h1>Alerts</h1>
	{#if error}<p class="down" role="alert">{error}</p>{/if}
	{#each groups as g (g.name)}
		<section>
			<h2 class="label">{g.name}</h2>
			<ul>
				{#each g.rows as a (a.id)}
					{@const c = card(a)}
					<li class:unread={!a.read} data-side={c.side}>
						<span class="dot" role={a.read ? undefined : 'img'} aria-label={a.read ? undefined : 'Unread'}></span>
						<span class="mark" aria-hidden="true">
							<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d={mark[a.kind]} /></svg>
						</span>
						<div class="words">
							<b>{c.title}</b>
							{#if c.line}<span>{c.line}</span>{/if}
						</div>
						<time datetime={a.at}>{stamp(a.at)}</time>
						{#if c.href}<a class="button act" href={c.href}>{c.action}</a>{:else}<span class="act"></span>{/if}
					</li>
				{/each}
			</ul>
		</section>
	{:else}
		{#if !error && !loading}
			<Empty icon={icons.bell} title="No alerts yet" line="DMs, mentions and the zones your side loses land here while you play." label="Back to Play" href="/play" />
		{/if}
	{/each}
	{#if more}<button class="older" disabled={loading} onclick={() => load(list[list.length - 1].id)}>Load older</button>{/if}
</main>

<style>
	main {
		max-width: 52rem;
	}
	h2 {
		margin: 20px 0 8px;
		font-weight: 400;
	}
	ul {
		margin: 0;
		padding: 0;
		list-style: none;
		border-radius: 14px;
		border: 1px solid var(--border);
		background: var(--panel);
		overflow: hidden;
	}
	li {
		display: flex;
		align-items: center;
		gap: 14px;
		padding: 12px 16px;
	}
	li + li {
		border-top: 1px solid var(--rule);
	}
	.dot {
		flex-shrink: 0;
		width: 8px;
		height: 8px;
		border-radius: 50%;
	}
	li.unread .dot {
		background: var(--alert);
	}
	.mark {
		flex-shrink: 0;
		width: 36px;
		height: 36px;
		box-sizing: border-box;
		border-radius: 9px;
		background: var(--accent-deep);
		border: 1px solid var(--accent);
		color: var(--accent-tint);
		display: inline-flex;
		align-items: center;
		justify-content: center;
	}
	.words {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		overflow-wrap: anywhere;
	}
	.words span {
		font-size: 14px;
		color: var(--text-2);
	}
	time {
		flex-shrink: 0;
		width: 48px;
		text-align: right;
		font-size: 12px;
		color: var(--muted);
	}
	.act {
		flex-shrink: 0;
		min-width: 110px;
	}
	.older {
		margin-top: 16px;
	}
	/* A phone: the action goes under the words. */
	@media (max-width: 600px) {
		li {
			flex-wrap: wrap;
			gap: 10px 12px;
		}
		.words {
			flex-basis: calc(100% - 140px);
		}
		.act {
			margin-left: 66px;
			min-width: 0;
		}
		span.act {
			display: none;
		}
	}
</style>
