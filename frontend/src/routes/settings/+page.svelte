<script lang="ts">
	// Settings (spec 2026-12-22-settings): the sections in a list, one open beside it (?s=…, so an alert
	// can lead to one and Back works), straight on the place: no panel round it. Who you are is on your trainer card (EditYou). Phones: the list, then the section. Desktop never scrolls the page.
	import { page } from '$app/state';
	import * as brain from '#lib/api.ts';
	import AlertKinds, { KINDS } from '#lib/AlertKinds.svelte';
	import HostFullBody from '#lib/HostFullBody.svelte';
	import ControlsPick from '#lib/ControlsPick.svelte';
	import LookPanel from '#lib/LookPanel.svelte';
	import ModePick from '#lib/ModePick.svelte';
	import ShellPick from '#lib/ShellPick.svelte';
	import Switch from '#lib/Switch.svelte';
	import WhatsNew from '#lib/WhatsNew.svelte';
	import YourMentors from '#lib/YourMentors.svelte';
	import { icons } from '#lib/icons.ts';
	import { applyLook } from '#lib/look.ts';
	import { modes } from '#lib/modes.ts';
	import { OVERLAY_KEYS, SHELLS, loadPrefs, savePrefs, type OverlayKey, type Prefs, type VolumeChannel } from '#lib/prefs.ts';
	import { pushOn, pushable, setPush } from '#lib/push.ts';
	import { startWelcome } from '#lib/tour.svelte.ts';
	import { setVoices, voicesOn } from '#lib/voice.ts';
	import { newsDay, whatsNew } from '#lib/whatsnew.ts';

	let pib = $state<brain.Pib | null>(null);
	let run = $state<brain.Run | null>(null);
	let error = $state('');
	let prefs = $state<Prefs>(loadPrefs());
	let version = $state('');
	let mentors = $state<brain.Mentee[] | null>(null); // a Rookie's
	brain.me().then((p) => (pib = p), (e) => (error = e.message));
	brain.run().then((r) => (run = r), () => {});
	brain.status().then((s) => (version = s.version), () => {});
	let push = $state(false); // this browser gets push notifications
	pushOn().then((on) => (push = on), () => {});
	brain.mentor().then((v) => (mentors = v.mentors), () => {});

	const overlayRows: { id: OverlayKey; label: string }[] = [
		{ id: 'ghosts', label: 'Players' },
		{ id: 'buddy', label: 'Walking Pokémon' },
		{ id: 'prints', label: 'Footprints' },
		{ id: 'stains', label: 'Bloodstains' },
		{ id: 'notes', label: 'Notes' },
		{ id: 'borders', label: 'Turf borders' },
		{ id: 'bubbles', label: 'Chat bubbles' }
	];
	const channelRows: { id: VolumeChannel; label: string }[] = [
		{ id: 'game', label: 'Game' },
		{ id: 'menus', label: 'Menus' },
		{ id: 'voices', label: 'Voices' }
	];

	const volume = $derived(`${Math.round(prefs.volume * 100)}%`);
	const lookNow = $derived(
		{ auto: 'Auto', light: 'Light', dark: 'Dark' }[prefs.theme] +
			(prefs.frame ? `, frame ${prefs.frame}` : '') +
			(prefs.effects === 'calm' ? ', calm' : prefs.effects === 'low' ? ', low' : '')
	);
	const overlaysOn = $derived(
		OVERLAY_KEYS.filter((k) => prefs.overlays[k] && (k !== 'bubbles' || prefs.overlays.ghosts)).length
	);
	const sections = $derived([
		{ id: 'mode', label: 'Mode', now: modes.find((m) => m.id === pib?.mode)?.short ?? '', d: icons.mode },
		{ id: 'handheld', label: 'Handheld', now: SHELLS.find((s) => s.id === prefs.shell)?.label ?? '', d: icons.shell },
		{ id: 'controls', label: 'Controls', now: '', d: icons.keys },
		{ id: 'look', label: 'Look', now: lookNow, d: icons.look },
		{ id: 'screen', label: 'On screen', now: `${overlaysOn} of ${OVERLAY_KEYS.length}`, d: icons.watch },
		{ id: 'sound', label: 'Sound', now: prefs.muted ? 'Muted' : volume, d: prefs.muted ? icons.soundOff : icons.sound },
		{ id: 'alerts', label: 'Alerts', now: pib ? `${KINDS - (pib.alertsOff?.length ?? 0)} of ${KINDS}` : '', d: icons.bell },
		{ id: 'news', label: "What's new", now: whatsNew[0] ? newsDay(whatsNew[0].date) : '', d: icons.news }
	]);
	const asked = $derived(sections.find((s) => s.id === page.url.searchParams.get('s')));
	const open = $derived(asked ?? sections[0]);

	function update(next: Prefs) {
		prefs = next;
		savePrefs(next);
		applyLook(next);
	}
	/** A switch the brain keeps: back where it was when it says no. */
	async function keep(on: boolean, box: HTMLInputElement, set: () => Promise<unknown>) {
		error = '';
		try {
			await set();
		} catch (e) {
			error = (e as Error).message;
			box.checked = !on;
		}
	}
</script>

{#snippet icon(d: string)}
	<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path {d} /></svg>
{/snippet}

<svelte:head><title>Settings · PPPPv3</title></svelte:head>

<main class="settings" class:inside={!!asked}>
	<nav aria-label="Settings">
		<h1 class="poster-title">Settings</h1>
		{#each sections as s (s.id)}
			<a href="/settings?s={s.id}" aria-current={open.id === s.id ? 'page' : undefined}>
				<span>{s.label}</span><small>{s.now}</small>
			</a>
		{/each}
	</nav>

	<section class="open {open.id}" aria-labelledby="open-h">
		<header>
			<a class="back" href="/settings" aria-label="All settings">{@render icon(icons.back)}</a>
			<h2 id="open-h">{open.label}</h2>
		</header>
		{#if error}<p class="down" role="alert">{error}</p>{/if}
		<div class="inner">
			{#if open.id === 'mode'}
				{#if pib}
					<ModePick {pib} {run} onerror={(m) => (error = m)} />
					{#if pib.mode === 'rookie'}
						<div>
							<Switch
								label="Battle advice"
								checked={pib.advice}
								onchange={(on, box) => keep(on, box, () => brain.setAdvice(on).then(() => pib && (pib.advice = on)))}
							/>
						</div>
						{#if mentors}<YourMentors {mentors} side={run?.side} ondrop={(id) => (mentors = mentors?.filter((m) => m.pib !== id) ?? null)} />{/if}
					{/if}
				{/if}
			{:else if open.id === 'handheld'}
				<ShellPick {prefs} side={run?.side ?? null} onchange={update} />
			{:else if open.id === 'controls'}
				<ControlsPick {prefs} side={run?.side ?? null} onchange={update} />
			{:else if open.id === 'look'}
				<LookPanel {prefs} onchange={update} />
			{:else if open.id === 'screen'}
				{#each overlayRows as row (row.id)}
					{@const disabled = row.id === 'bubbles' && !prefs.overlays.ghosts}
					<Switch
						label={row.label}
						checked={disabled ? false : prefs.overlays[row.id]}
						{disabled}
						onchange={(on) => update({ ...prefs, overlays: { ...prefs.overlays, [row.id]: on } })}
					/>
				{/each}
			{:else if open.id === 'sound'}
				<b class="loud" aria-hidden="true">{prefs.muted ? 'Muted' : Math.round(prefs.volume * 100)}</b>
				<div class="volume" class:muted-now={prefs.muted}>
					<button type="button" aria-pressed={prefs.muted} aria-label="Mute" title={prefs.muted ? 'Unmute' : 'Mute'} onclick={() => update({ ...prefs, muted: !prefs.muted })}>{@render icon(prefs.muted ? icons.soundOff : icons.sound)}</button>
					<input type="range" min="0" max="100" aria-label="Volume" value={Math.round(prefs.volume * 100)} style:--v="{Math.round(prefs.volume * 100)}%" oninput={(e) => update({ ...prefs, muted: false, volume: Number(e.currentTarget.value) / 100 })} />
				</div>
				<div class="channels" class:muted-now={prefs.muted}>
					{#each channelRows as ch (ch.id)}
						{@const pct = Math.round(prefs.volumes[ch.id] * 100)}
						<label class="channel">
							<span>{ch.label}</span>
							<input
								type="range"
								min="0"
								max="100"
								aria-label="{ch.label} volume"
								value={pct}
								style:--v="{pct}%"
								oninput={(e) => update({ ...prefs, volumes: { ...prefs.volumes, [ch.id]: Number(e.currentTarget.value) / 100 } })}
							/>
							<b class="num">{pct}%</b>
						</label>
					{/each}
				</div>
				<Switch label="1× music in fast mode" checked={prefs.fastMusic} onchange={(on) => update({ ...prefs, fastMusic: on })} />
				{#if prefs.fastMusic}
					<Switch label="1× sound effects in fast mode" checked={prefs.fastEffects} onchange={(on) => update({ ...prefs, fastEffects: on })} />
				{/if}
				<Switch label="Cinder and Reef's voices" checked={voicesOn()} onchange={setVoices} />
				<div class="host"><HostFullBody host={run?.side === 'magma' ? 'cinder' : 'reef'} mood="hyped" /></div>
			{:else if open.id === 'alerts'}
				{#if pib}
					<div class="groups"><AlertKinds {pib} onerror={(m) => (error = m)} /></div>
					<div class="mail">
						{#if pushable()}
							<Switch label="Notify me on this device" checked={push} onchange={(on, box) => keep(on, box, () => setPush(on).then(() => (push = on)))} />
						{/if}
						<Switch
							label="Email me my unread alerts"
							checked={pib.emailAlerts}
							onchange={(on, box) => keep(on, box, () => brain.setEmailAlerts(on).then(() => pib && (pib.emailAlerts = on)))}
						/>
					</div>
				{/if}
			{:else}
				<WhatsNew {version} />
				{#if run}
					<button type="button" class="tour" onclick={() => startWelcome(true)}>Show the tour again</button>
				{/if}
				<div class="host"><HostFullBody host={run?.side === 'magma' ? 'reef' : 'cinder'} /></div>
			{/if}
		</div>
	</section>
</main>

<style>
	.settings {
		display: grid;
		grid-template-columns: 22rem minmax(0, 1fr);
		gap: 1rem 3rem;
		max-width: 1640px;
		padding: 1rem 1.6rem 1.4rem 2.4rem;
	}
	nav {
		display: grid;
		grid-template-columns: 100%;
		align-content: start;
		gap: 10px;
	}
	.settings h1.poster-title {
		--title: clamp(2.4rem, 3.7vw, 3.3rem);
		margin-bottom: 0.5em;
	}
	/* The sections as slabs, each with what it is set to; the open one cream. */
	nav a {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 0.75rem;
		width: 91%;
		box-sizing: border-box;
		padding: 0.6rem 1.5rem 0.75rem 1.1rem;
		rotate: -2.5deg;
		background: var(--black);
		color: var(--cream);
		clip-path: polygon(0 6px, 100% 0, 98.6% 100%, 1% calc(100% - 4px));
		text-decoration: none;
	}
	nav a:nth-of-type(even) {
		margin-left: 12px;
		clip-path: polygon(1% 0, 99% 5px, 100% calc(100% - 5px), 0 100%);
	}
	nav a:nth-of-type(3n) {
		margin-left: 5px;
	}
	nav span {
		font: 400 1.6rem/1.1 var(--poster);
		letter-spacing: -0.03em;
		white-space: nowrap;
	}
	nav small {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		color: var(--accent-tint);
		font-weight: 800;
		font-size: 0.86rem;
	}
	nav a:hover {
		background: var(--raised);
	}
	nav a:focus-visible {
		outline-offset: -4px;
	}
	nav a[aria-current] {
		width: 100%;
		background: var(--cream);
		color: var(--black);
	}
	nav a[aria-current] span {
		font-size: 2rem;
	}
	nav a[aria-current] small {
		color: #3b2f38;
	}
	.open,
	.inner {
		display: flex;
		flex-direction: column;
		gap: 1rem;
		min-width: 0;
	}
	/* The open section's name: the list says it, but on a phone, where the list is gone. */
	.open header {
		display: none;
	}
	.inner > p {
		margin: 0;
	}
	/* Slabs read best narrow; the pictures take the room. */
	:is(.screen, .sound, .alerts, .news) .inner {
		max-width: 54rem;
	}
	/* How loud, across the place; the slider is the staircase of bars itself. */
	.loud {
		align-self: flex-start;
		margin: 0.05em 0 0 0.1em;
		rotate: -4deg;
		font: 400 clamp(4.8rem, min(14vw, 22dvh), 10.5rem) / 0.9 var(--poster);
		letter-spacing: -0.03em;
		margin-bottom: 0.08em;
		-webkit-text-stroke: 0.16em var(--black);
		paint-order: stroke fill;
	}
	.sound:has(.muted-now) .loud {
		font-size: clamp(3.2rem, 8vw, 6.2rem);
	}
	.volume {
		display: flex;
		align-items: flex-end;
		gap: 1.4rem;
		padding: 1.1rem 1.8rem;
		background: var(--black);
		clip-path: polygon(0 6px, 100% 0, 98.6% 100%, 1% calc(100% - 4px));
	}
	.volume button {
		flex: none;
		width: 58px;
		min-height: 58px;
		padding: 0;
		border: 0;
		border-radius: 0;
		background: var(--cream);
		color: var(--black);
		clip-path: polygon(8px 0, 100% 0, calc(100% - 8px) 100%, 0 100%);
	}
	.volume button:focus-visible {
		outline-offset: -4px;
	}
	.volume input {
		appearance: none;
		flex: 1;
		min-width: 0;
		height: 82px;
		margin: 0;
		background: linear-gradient(90deg, var(--accent) var(--v), #4a3d45 0);
		clip-path: polygon(0 80%, 100% 0, 100% 100%, 0 100%);
		mask: repeating-linear-gradient(100deg, #000 0 14px, transparent 14px 20px);
		cursor: pointer;
	}
	.volume input::-webkit-slider-thumb {
		appearance: none;
		width: 20px;
		height: 82px;
		background: none;
	}
	.volume input::-moz-range-thumb {
		width: 20px;
		height: 82px;
		border: 0;
		background: none;
	}
	.volume:has(input:focus-visible) {
		outline: 3px solid var(--accent-tint);
		outline-offset: -4px;
	}
	.muted-now input {
		background: #4a3d45;
	}
	.channels {
		display: grid;
		gap: 0.65rem;
		padding: 0.9rem 1.5rem 1rem;
		background: var(--black);
		color: var(--cream);
		clip-path: polygon(1% 0, 99.2% 4px, 100% calc(100% - 4px), 0 100%);
	}
	.channel {
		display: grid;
		grid-template-columns: 5.5rem minmax(0, 1fr) 3.4rem;
		align-items: center;
		gap: 1rem;
		min-height: 36px;
	}
	.channel span {
		font: 400 1.15rem/1.1 var(--poster);
		letter-spacing: -0.02em;
	}
	.channel b {
		text-align: right;
		font-size: 0.92rem;
		font-weight: 800;
		color: var(--accent-tint);
	}
	.channels.muted-now .channel b {
		color: #8a7f86;
	}
	.channel input {
		appearance: none;
		width: 100%;
		min-width: 0;
		height: 28px;
		margin: 0;
		background: linear-gradient(90deg, var(--accent) var(--v), #4a3d45 0);
		clip-path: polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%);
		mask: repeating-linear-gradient(100deg, #000 0 12px, transparent 12px 17px);
		cursor: pointer;
	}
	.channel input::-webkit-slider-thumb {
		appearance: none;
		width: 16px;
		height: 28px;
		background: none;
	}
	.channel input::-moz-range-thumb {
		width: 16px;
		height: 28px;
		border: 0;
		background: none;
	}
	.channel:has(input:focus-visible) {
		outline: 3px solid var(--accent-tint);
		outline-offset: 2px;
	}
	.groups {
		display: grid;
		gap: 1.6rem;
	}
	.mail {
		display: grid;
		gap: 7px;
	}
	.mail > :global(label) {
		background: var(--cream);
		color: var(--black);
	}
	.tour {
		min-height: 70px;
		justify-content: flex-start;
		padding: 0 2rem;
		border: 0;
		border-radius: 0;
		background: var(--accent);
		color: var(--black);
		font: 400 1.6rem/1 var(--poster);
		clip-path: polygon(0 0, 98.8% 4px, 100% 100%, 1.2% calc(100% - 5px));
	}
	.tour:hover:not(:disabled) {
		background: var(--cream);
	}
	/* The host stands beside the open section, where there is room. */
	.host {
		display: none;
	}
	@media (min-width: 1151px) and (min-height: 601px) {
		.open {
			position: relative;
		}
		:is(.sound, .news) .inner {
			max-width: min(36rem, calc(100% - min(22vw, 52dvh) - 1.5rem));
		}
		.host {
			display: block;
			position: absolute;
			right: 0;
			bottom: 0.5rem;
			width: min(22vw, 52dvh);
			rotate: 3deg;
			pointer-events: none;
		}
	}
	/* Desktop: one screen; a long section scrolls in its own column. */
	@media (min-width: 1151px) {
		.settings {
			flex: 1;
			min-height: 0;
			grid-template-rows: minmax(0, 1fr);
		}
		.open {
			min-height: 0;
			padding-top: 1rem;
		}
		.inner {
			flex: 1 1 auto;
			min-height: 0;
			overflow-y: auto;
			scrollbar-width: thin;
			scrollbar-color: var(--border-strong) transparent;
			padding: 6px;
		}
	}
	@media (max-width: 1150px) and (min-width: 768px) {
		.settings {
			grid-template-columns: 16rem minmax(0, 1fr);
			gap: 1.5rem;
		}
		.settings h1.poster-title {
			--title: 2.2rem;
		}
		nav span,
		nav a[aria-current] span {
			font-size: 1.25rem;
		}
	}
	@media (max-width: 767px) and (min-height: 501px) {
		.settings {
			grid-template-columns: minmax(0, 1fr);
			padding: 0.65rem max(0.75rem, env(safe-area-inset-right)) max(1rem, env(safe-area-inset-bottom)) max(0.75rem, env(safe-area-inset-left));
		}
		.settings:not(.inside) .open,
		.inside nav {
			display: none;
		}
		nav a,
		nav a[aria-current] {
			width: 97%;
			align-items: center;
			min-height: 66px;
			rotate: none;
			background: var(--black);
			color: var(--cream);
		}
		nav span,
		nav a[aria-current] span {
			font-size: 1.7rem;
		}
		nav a[aria-current] small {
			color: var(--accent-tint);
		}
		.open header {
			display: flex;
			align-items: center;
			gap: 0.9rem;
		}
		h2 {
			margin: 0;
			rotate: -4deg;
			font: 400 2.5rem/1.2 var(--poster);
			letter-spacing: -0.03em;
			text-transform: uppercase;
			white-space: nowrap;
			-webkit-text-stroke: 0.2em var(--black);
			paint-order: stroke fill;
		}
		.back {
			display: grid;
			place-items: center;
			width: 44px;
			height: 44px;
			background: var(--black);
			color: var(--cream);
		}
	}
	@media (max-height: 500px) and (max-width: 960px) {
		.settings {
			grid-template-columns: 13.5rem minmax(0, 1fr);
			gap: 1rem;
			padding: 0.5rem max(0.8rem, env(safe-area-inset-right)) max(0.85rem, env(safe-area-inset-bottom)) max(0.8rem, env(safe-area-inset-left));
		}
		.settings h1.poster-title {
			--title: 1.7rem;
		}
		nav {
			gap: 5px;
		}
		nav a {
			align-items: center;
			min-height: 38px;
			padding: 0 1rem;
			rotate: none;
		}
		nav span,
		nav a[aria-current] span {
			font-size: 1.1rem;
		}
	}
</style>
