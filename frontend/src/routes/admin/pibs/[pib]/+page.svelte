<script lang="ts">
	// One Pib for the admin: their screen (read only) beside Help (everything an admin can do for them),
	// Player (who they are, their party) and History. One screen, phones too; nothing scrolls.
	import '#lib/admin/admin.css';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import * as brain from '#lib/api.ts';
	import type { Console, Intel, Mode, Pib, TrainerCard } from '#lib/api.ts';
	import { ask } from '#lib/confirm.ts';
	import { icons } from '#lib/icons.ts';
	import { ago } from '#lib/alerts.ts';
	import { gameName, played, sideName } from '#lib/names.ts';
	import { modes } from '#lib/modes.ts';
	import Party from '#lib/Party.svelte';
	import WatchScreen from '#lib/WatchScreen.svelte';
	import History from '#lib/admin/History.svelte';
	import MysteryGift from '#lib/admin/MysteryGift.svelte';
	import Saves from '#lib/admin/Saves.svelte';
	import Sheet from '#lib/admin/Sheet.svelte';

	type Tab = 'help' | 'player' | 'history';
	const tabs: { id: Tab; name: string }[] = [
		{ id: 'help', name: 'Help' },
		{ id: 'player', name: 'Player' },
		{ id: 'history', name: 'History' }
	];

	const id = $derived(Number(page.params.pib));
	let tab = $state<Tab>('help');
	let sheet = $state<'saves' | 'gift' | 'mute' | 'mode' | null>(null);
	let pib = $state<Pib | null>(null);
	let card = $state<TrainerCard | null>(null);
	let intel = $state<Intel | null>(null);
	let c = $state<Console | null>(null);
	let hasRun = $state(false);
	let species = $state<brain.DexEntry[]>([]);
	const names = $derived(species.map((e) => e.name));
	let now = $state(Date.now());
	let mode = $state<Mode>('experienced');

	let said = $state<{ text: string; bad: boolean } | null>(null);
	let quiet: ReturnType<typeof setTimeout> | undefined;
	function say(text: string, bad = false) {
		said = { text, bad };
		clearTimeout(quiet);
		if (!bad) quiet = setTimeout(() => (said = null), 5000);
	}
	const fail = (e: unknown) => {
		sheet = null; // over the page: under a dialog nobody reads it
		say((e as Error).message || 'That did not work.', true);
	};
	const done = (m: string) => {
		sheet = null;
		say(m);
		loadConsole();
	};

	const who = $derived(`@${pib?.handle ?? card?.handle ?? id}`);
	const playing = $derived((c?.viewers ?? 0) > 0);
	const running = $derived(!!c && c.state !== 'starting');
	const lastSeen = $derived(card?.where.at ?? null);
	const muted = $derived(!!pib?.mutedUntil && Date.parse(pib.mutedUntil) > now);

	const loadConsole = () => brain.consoles().then((cs) => (c = cs.find((x) => x.pibId === id) ?? null), fail);
	const loadPlayer = () => {
		brain.trainer(id).then((t) => (card = t), () => (card = null));
		brain.watchIntel(id).then((i) => (intel = i), () => (intel = null));
	};
	// Which side and game they play: the players' list knows, before their first report too.
	const loadRun = (p: Pib) =>
		brain.adminPibs({ q: p.handle, pageSize: 200 }).then((r) => (hasRun = !!r.items.find((x) => x.pib === id)?.side), fail);

	onMount(() => {
		brain.adminPib(id).then((p) => {
			pib = p;
			if (p.mode) mode = p.mode;
			loadRun(p);
		}, fail);
		brain.dex().then((d) => (species = d.species), () => {});
		loadConsole();
		loadPlayer();
		const poll = setInterval(() => {
			now = Date.now();
			loadConsole();
			loadPlayer();
		}, 15_000);
		return () => (clearInterval(poll), clearTimeout(quiet));
	});

	let busy = $state(false);
	async function act(text: string, fn: () => Promise<unknown>) {
		busy = true;
		try {
			await fn();
			done(text);
		} catch (e) {
			fail(e);
		} finally {
			busy = false;
		}
	}
	const mute = (length: '10m' | '1h' | '24h' | '0') =>
		act(length === '0' ? `${who} can chat again.` : `${who} is muted for ${length}.`, async () => (pib = await brain.mutePib(id, length)));
	const toggleAlpha = () => {
		if (!pib) return;
		const next = !pib.earlyAccess;
		return act(next ? `${who} has alpha access.` : `Revoked ${who}'s alpha access.`, async () => (pib = await brain.setEarlyAccess(id, next)));
	};

	async function stop() {
		if (await ask({ title: `Stop ${who}'s game?`, body: 'It is saved first. They leave the game and can come back to it.', ok: 'Stop it', danger: true }))
			act(`${who}'s game is stopped.`, () => brain.closeConsole(id));
	}
	async function restart() {
		if (await ask({ title: `Restart ${who}'s game?`, body: 'It starts again from its latest save.', ok: 'Restart it' })) act(`${who}'s game restarted.`, () => brain.restartConsole(id));
	}
	async function startOver() {
		const sure = await ask({
			title: `Delete ${who}'s progress?`,
			body: "Their game, Trainer Score, Points, Pokédex, achievements and rewards go, and they pick a cartridge again. Turf they won stays. This can't be undone.",
			ok: 'Delete and start over',
			danger: true
		});
		if (!sure) return;
		await act(`${who} starts over.`, () => brain.startPibOver(id));
		pib = await brain.adminPib(id).catch(() => pib);
		if (pib) loadRun(pib);
		loadPlayer();
	}
</script>

{#snippet icon(d: string)}
	<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path {d} /></svg>
{/snippet}

<main class="admin player" data-tab={tab}>
	<header class="head">
		<a class="button" href="/admin" aria-label="Back to the players">‹</a>
		<h1>{who}</h1>
		{#if card}<span class="tag" data-side={card.side}>{sideName[card.side]} · {gameName[card.game]}</span>{/if}
		{#if pib?.earlyAccess && pib.role !== 'admin'}<span class="tag ok">Alpha</span>{/if}
		{#if muted}<span class="tag bad">Muted</span>{/if}
		<span class="grow"></span>
		<span class="tag" class:ok={playing}>{playing ? 'Playing' : lastSeen ? `Seen ${ago(lastSeen, now) === 'now' ? 'just now' : `${ago(lastSeen, now)} ago`}` : 'Not playing'}</span>
	</header>

	<div class="split">
		<div class="screen-box"><div class="screen-fit"><WatchScreen pib={id} online={playing} {lastSeen} {now} /></div></div>

		<section class="panel">
			<div role="tablist" aria-label={who}>
				{#each tabs as t (t.id)}
					<button type="button" role="tab" aria-selected={tab === t.id} onclick={() => (tab = t.id)}>{t.name}</button>
				{/each}
			</div>

			{#if tab === 'help'}
				<!-- By row: the game running now, what goes in and out of it, the player. -->
				<div class="actions">
					<button type="button" disabled={busy || !running} onclick={() => act(`${who}'s game is saved.`, () => brain.saveConsole(id))}>{@render icon(icons.save)}Save now</button>
					<button type="button" disabled={busy || !running} onclick={restart}>{@render icon(icons.restart)}Restart game</button>
					<button type="button" disabled={busy || !c} onclick={stop}>{@render icon(icons.stop)}Stop game</button>
					<button type="button" disabled={busy || !hasRun} onclick={() => (sheet = 'saves')}>{@render icon(icons.rewind)}Go back to a save</button>
					{#if hasRun}<a class="button" href={brain.savUrl(id)} download>{@render icon(icons.download)}Download save</a>
					{:else}<button type="button" disabled>{@render icon(icons.download)}Download save</button>{/if}
					<button type="button" disabled={busy || !hasRun} onclick={() => (sheet = 'gift')}>{@render icon(icons.gift)}Gift</button>
					<button type="button" disabled={busy || !pib?.mode} onclick={() => (sheet = 'mode')}>{@render icon(icons.mode)}Change mode</button>
					<button type="button" disabled={busy} onclick={() => act(`${who} can invade again.`, () => brain.resetInvasionCooldown(id))}>{@render icon(icons.wait)}Clear invasion wait</button>
					<button type="button" disabled={busy || !pib} onclick={() => (muted ? mute('0') : (sheet = 'mute'))}>{@render icon(muted ? icons.sound : icons.soundOff)}{muted ? 'Unmute' : 'Mute'}</button>
					{#if pib && pib.role !== 'admin'}
						<button type="button" disabled={busy} onclick={toggleAlpha}>{@render icon(icons.user)}{pib.earlyAccess ? 'Revoke alpha' : 'Grant alpha'}</button>
					{/if}
				</div>
				<button type="button" class="danger over" disabled={busy || !pib} onclick={startOver}>Start over</button>
			{:else if tab === 'player'}
				<div class="about">
					<dl>
						<dt>Name</dt><dd><a href="/trainer/{id}">{pib?.name ?? '—'}</a></dd>
						<dt>Email</dt><dd>{pib?.email ?? '—'}</dd>
						<dt>Mode</dt><dd>{modes.find((m) => m.id === pib?.mode)?.short ?? '—'}</dd>
						<dt>Score</dt><dd>{card ? `${card.score} · ${card.title} · #${card.rank}` : '—'}</dd>
						<dt>Badges</dt><dd>{card?.badges ?? '—'}</dd>
						<dt>Pokédex</dt><dd>{card?.dex ?? '—'}</dd>
						<dt>Played</dt><dd>{card ? played(card.playSeconds) : '—'}</dd>
						<dt>Turf</dt><dd>{card ? Math.round(card.turf) : '—'}</dd>
						<dt>Is in</dt><dd>{intel?.zone?.name ?? card?.where.zone ?? '—'}</dd>
					</dl>
					<Party party={intel?.progress?.party ?? []} {species} empty="No Pokémon yet." />
				</div>
			{:else}
				{#key id}<History pib={id} onerror={fail} />{/key}
			{/if}
		</section>
	</div>

	{#if said}<button type="button" class={['said', said.bad && 'bad']} role={said.bad ? 'alert' : 'status'} onclick={() => (said = null)}>{said.text}</button>{/if}
</main>

{#if sheet === 'saves'}
	<Sheet title="Go back to a save" tall onclose={() => (sheet = null)}><Saves pib={id} {who} ondone={done} onerror={fail} /></Sheet>
{:else if sheet === 'gift'}
	<Sheet title="Gift for {who}" onclose={() => (sheet = null)}><MysteryGift pib={id} {who} {names} ondone={done} onerror={fail} /></Sheet>
{:else if sheet === 'mute'}
	<Sheet title="Mute {who}" onclose={() => (sheet = null)}>
		<div class="fields">
			<button type="button" disabled={busy} onclick={() => mute('10m')}>10 minutes</button>
			<button type="button" disabled={busy} onclick={() => mute('1h')}>1 hour</button>
			<button type="button" disabled={busy} onclick={() => mute('24h')}>24 hours</button>
		</div>
	</Sheet>
{:else if sheet === 'mode'}
	<Sheet title="Change {who}'s mode" onclose={() => (sheet = null)}>
		<form
			class="fields"
			onsubmit={(e) => (e.preventDefault(), act(`${who} plays ${modes.find((m) => m.id === mode)?.short} now.`, async () => (pib = await brain.setPibMode(id, mode))))}
		>
			<select aria-label="Mode" bind:value={mode}>
				{#each modes as m (m.id)}<option value={m.id} disabled={m.id === 'nuzlocke'}>{m.short}</option>{/each}
			</select>
			<button type="submit" class="primary" disabled={busy || mode === pib?.mode}>Change</button>
		</form>
	</Sheet>
{/if}

<style>
	.head > a {
		flex: none;
		width: 44px;
		padding: 0;
		font-size: 1.3rem;
	}
	.split {
		flex: 1;
		min-height: 0;
		display: grid;
		grid-template-columns: minmax(0, 1.1fr) minmax(0, 1fr);
		grid-template-rows: minmax(0, 1fr);
		gap: 1rem;
	}
	/* The screen: 3:2, as big as its box allows both ways. */
	.screen-box {
		container-type: size;
		min-height: 0;
	}
	.screen-fit {
		width: min(100cqw, 150cqh);
		margin: 0 auto;
	}
	.actions {
		grid-template-columns: repeat(3, minmax(0, 1fr));
	}
	.actions > * {
		min-height: 88px;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 8px;
	}
	.actions svg {
		flex: none;
		width: 24px;
		height: 24px;
		color: var(--text-2);
	}
	/* Away from the rest: the one that can't be undone. */
	.over {
		min-height: 44px;
	}
	/* Help is as tall as its buttons; Player and History fill the page. */
	.player[data-tab='help'] .panel {
		align-self: start;
	}
	.about {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
	}
	dl {
		margin: 0;
		display: grid;
		grid-template-columns: max-content minmax(0, 1fr);
		gap: 0.35rem 1rem;
		font-size: 0.875rem;
	}
	dt {
		color: var(--muted);
	}
	dd {
		margin: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	@media (max-width: 767px), (max-height: 500px) {
		.actions > * {
			min-height: 54px;
			gap: 3px;
		}
		.actions svg {
			width: 18px;
			height: 18px;
		}
	}
	@media (max-width: 767px) and (min-height: 501px) {
		.split {
			grid-template-columns: minmax(0, 1fr);
			grid-template-rows: minmax(0, 1fr) auto;
			gap: 0.5rem;
		}
		/* Player and History take the screen's room. */
		.player:not([data-tab='help']) .split {
			grid-template-rows: minmax(0, 1fr);
		}
		.player:not([data-tab='help']) .screen-box {
			display: none;
		}
	}
	@media (max-height: 500px) {
		.actions > * {
			min-height: 48px;
			gap: 1px;
		}
		.player[data-tab='help'] .panel {
			padding-block: 0.35rem;
			gap: 0.3rem;
		}
		.actions {
			gap: 4px;
		}
		.player:not([data-tab='help']) .split {
			grid-template-columns: minmax(0, 1fr);
		}
		.player:not([data-tab='help']) .screen-box {
			display: none;
		}
		.about {
			display: grid;
			grid-template-columns: 1fr 1fr;
			align-items: start;
		}
		dl {
			gap: 0.1rem 0.8rem;
			font-size: 0.8rem;
		}
	}
</style>
