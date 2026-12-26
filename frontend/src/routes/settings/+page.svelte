<script lang="ts">
	// Settings (spec 2026-12-22-settings): the sections in a list, one open beside it (?s=…, so an alert
	// can lead to one and Back works). Who you are is on your trainer card (EditYou). Phones: the list, then the section. Desktop never scrolls the page.
	import { page } from '$app/state';
	import * as brain from '#lib/api.ts';
	import AlertKinds from '#lib/AlertKinds.svelte';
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
	import { SHELLS, loadPrefs, savePrefs, type Prefs } from '#lib/prefs.ts';
	import { startWelcome } from '#lib/tour.svelte.ts';
	import { setVoices, voicesOn } from '#lib/voice.ts';

	let pib = $state<brain.Pib | null>(null);
	let run = $state<brain.Run | null>(null);
	let error = $state('');
	let prefs = $state<Prefs>(loadPrefs());
	let version = $state('');
	let mentors = $state<brain.Mentee[] | null>(null); // a Rookie's
	brain.me().then((p) => (pib = p), (e) => (error = e.message));
	brain.run().then((r) => (run = r), () => {});
	brain.status().then((s) => (version = s.version), () => {});
	brain.mentor().then((v) => (mentors = v.mentors), () => {});

	const volume = $derived(`${Math.round(prefs.volume * 100)}%`);
	const sections = $derived([
		{ id: 'mode', label: 'Mode', now: modes.find((m) => m.id === pib?.mode)?.short ?? '', d: icons.mode },
		{ id: 'handheld', label: 'Handheld', now: SHELLS.find((s) => s.id === prefs.shell)?.label ?? '', d: icons.shell },
		{ id: 'controls', label: 'Controls', now: '', d: icons.keys },
		{ id: 'look', label: 'Look', now: { auto: 'Auto', light: 'Light', dark: 'Dark' }[prefs.theme] + (prefs.frame ? `, frame ${prefs.frame}` : ''), d: icons.look },
		{ id: 'sound', label: 'Sound', now: prefs.muted ? 'Muted' : volume, d: prefs.muted ? icons.soundOff : icons.sound },
		{ id: 'alerts', label: 'Alerts', now: '', d: icons.bell },
		{ id: 'news', label: "What's new", now: '', d: icons.news }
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
				{@render icon(s.d)}<span>{s.label}</span><small class="muted">{s.now}</small>
			</a>
		{/each}
	</nav>

	<section class="win open {open.id}" aria-labelledby="open-h">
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
						<div class="ruled">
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
			{:else if open.id === 'sound'}
				<div class="volume" class:muted-now={prefs.muted}>
					<button type="button" aria-pressed={prefs.muted} aria-label="Mute" title={prefs.muted ? 'Unmute' : 'Mute'} onclick={() => update({ ...prefs, muted: !prefs.muted })}>{@render icon(prefs.muted ? icons.soundOff : icons.sound)}</button>
					<input type="range" min="0" max="100" aria-label="Volume" value={Math.round(prefs.volume * 100)} oninput={(e) => update({ ...prefs, muted: false, volume: Number(e.currentTarget.value) / 100 })} />
					<b class="num">{prefs.muted ? 'Muted' : volume}</b>
				</div>
				<div class="ruled"><Switch label="1× music in fast mode" checked={prefs.fastMusic} onchange={(on) => update({ ...prefs, fastMusic: on })} /></div>
				<div class="ruled"><Switch label="Cinder and Reef's voices" checked={voicesOn()} onchange={setVoices} /></div>
			{:else if open.id === 'alerts'}
				{#if pib}
					<div class="groups"><AlertKinds {pib} onerror={(m) => (error = m)} /></div>
					<div class="ruled">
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
					<div class="ruled tour">
						<span>Need a refresher on how the game works?</span>
						<button type="button" onclick={() => startWelcome(true)}>Show the tour again</button>
					</div>
				{/if}
			{/if}
		</div>
	</section>
</main>

<style>
	.settings {
		--title: 1.9rem;
		display: grid;
		grid-template-columns: 16rem minmax(0, 1fr);
		gap: 1.25rem;
		max-width: 1500px;
		padding: 1.25rem 1.5rem 1.5rem;
	}
	nav {
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	h1 {
		margin: 0 0 0.75rem 0.75rem;
		font-size: 1.6rem;
	}
	nav a {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		min-height: 46px;
		padding: 0 0.75rem;
		border-radius: 10px;
		color: var(--text-2);
		font-weight: 500;
		text-decoration: none;
	}
	nav svg {
		flex: none;
	}
	nav small {
		min-width: 0;
		margin-left: auto;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	nav a:hover {
		background: var(--raised);
	}
	nav a[aria-current] {
		background: color-mix(in srgb, var(--accent) 14%, transparent);
		color: var(--text);
	}
	nav a[aria-current] svg {
		color: var(--accent-tint);
	}
	.open {
		display: flex;
		flex-direction: column;
		gap: 1rem;
		min-width: 0;
	}
	.open header {
		display: flex;
		align-items: center;
		gap: 0.5rem;
	}
	h2 {
		margin: 0;
		font-size: 1.3rem;
	}
	.back {
		display: none;
	}
	.inner {
		display: flex;
		flex-direction: column;
		gap: 1rem;
	}
	.inner > p {
		margin: 0;
	}
	/* Forms read best narrow; the pictures take the room. */
	:is(.sound, .alerts, .news) .inner {
		max-width: 44rem;
	}
	.ruled {
		padding-top: 1rem;
		border-top: 1px solid var(--rule);
	}
	.volume {
		display: flex;
		align-items: center;
		gap: 1rem;
	}
	.volume button {
		width: 46px;
		min-height: 46px;
		padding: 0;
	}
	.volume input {
		flex: 1;
		min-width: 0;
		height: 44px;
		accent-color: var(--accent);
	}
	.volume b {
		min-width: 4rem;
		text-align: right;
	}
	.muted-now input {
		opacity: 0.45;
	}
	.groups {
		display: grid;
		gap: 1rem;
	}
	.tour {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem;
	}
	/* Desktop: one screen; a long section scrolls inside its panel. */
	@media (min-width: 1151px) {
		.settings {
			flex: 1;
			min-height: 0;
			grid-template-rows: minmax(0, 1fr);
		}
		.open {
			align-self: start;
			max-height: 100%;
			box-sizing: border-box;
		}
		.open.handheld {
			align-self: stretch;
		}
		.inner {
			flex: 1 1 auto;
			min-height: 0;
			overflow-y: auto;
			scrollbar-width: thin;
			scrollbar-color: var(--border-strong) transparent;
			padding: 2px;
		}
		.handheld .inner {
			overflow: hidden;
		}
		.handheld .inner > :global(*) {
			flex: 1;
			grid-template-rows: minmax(0, 1fr);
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
		nav a {
			min-height: 50px;
			background: var(--panel);
		}
		.settings:not(.inside) nav a[aria-current] {
			background: var(--panel);
			color: var(--text-2);
		}
		.back {
			display: grid;
			place-items: center;
			width: 44px;
			height: 44px;
			margin: -6px 0 -6px -10px;
			color: var(--text);
		}
	}
	@media (max-height: 500px) and (max-width: 960px) {
		.settings {
			grid-template-columns: 13.5rem minmax(0, 1fr);
			gap: 0.75rem;
			padding: 0.5rem max(0.8rem, env(safe-area-inset-right)) max(0.85rem, env(safe-area-inset-bottom)) max(0.8rem, env(safe-area-inset-left));
		}
		h1 {
			margin: 0 0 0.4rem 0.5rem;
			font-size: 1.2rem;
		}
		nav a {
			min-height: 38px;
			padding: 0 0.6rem;
			font-size: 0.85rem;
		}
		.open {
			padding: 0.85rem 1rem;
			gap: 0.7rem;
		}
	}
</style>
