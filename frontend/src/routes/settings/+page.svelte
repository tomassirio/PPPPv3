<script lang="ts">
	// One section per setting. Email alerts: a digest of unread alerts,
	// at most one an hour, to the sign-in address. 8e's sections are components (lib/LookPanel,
	// PadPanel, AlertKinds, AvatarPick, WhatsNew): this page only places them.
	import { onMount } from 'svelte';
	import * as brain from '#lib/api.ts';
	import HandleForm from '#lib/HandleForm.svelte';
	import GoDark from '#lib/GoDark.svelte';
	import YourMentors from '#lib/YourMentors.svelte';
	import LookPanel from '#lib/LookPanel.svelte';
	import PadPanel from '#lib/PadPanel.svelte';
	import AlertKinds from '#lib/AlertKinds.svelte';
	import AvatarPick from '#lib/AvatarPick.svelte';
	import WhatsNew from '#lib/WhatsNew.svelte';
	import { applyLook } from '#lib/look.ts';
	import { me } from '#lib/mode.svelte.ts';
	import { startWelcome } from '#lib/tour.svelte.ts';
	import { championLine } from '#lib/nuzlocke.ts';
	import { modes, rank, rates } from '#lib/modes.ts';
	import {
		BUTTON_LABELS,
		BUTTON_ORDER,
		DEFAULT_KEYMAP,
		SHELLS,
		formatKeyCode,
		loadPrefs,
		rebindButton,
		resolveShell,
		savePrefs,
		type BindableButton,
		type Prefs,
		type ShellGroup
	} from '#lib/prefs.ts';

	const tabs = [
		{ id: 'account', label: 'Account & Mode' },
		{ id: 'controls', label: 'Controls' },
		{ id: 'look', label: 'Look & Audio' },
		{ id: 'alerts', label: 'Alerts & About' }
	] as const;
	type Tab = (typeof tabs)[number]['id'];
	let tab = $state<Tab>('account');

	let pib = $state<brain.Pib | null>(null);
	let run = $state<brain.Run | null>(null);
	let error = $state('');
	let prefs = $state<Prefs>(loadPrefs());
	let listening = $state<BindableButton | null>(null);
	let version = $state('');
	brain.status().then((s) => (version = s.version), () => {});

	brain.me().then((p) => (pib = p), (e) => (error = e.message));
	brain.run().then((r) => (run = r), () => {});
	let mentors = $state<brain.Mentee[] | null>(null); // a Rookie's
	brain.mentor().then((v) => (mentors = v.mentors), () => {});

	const shellPreview = $derived(resolveShell(prefs.shell, prefs.plastic, run?.side ?? null));
	let shellGroup = $state<ShellGroup>(SHELLS.find((s) => s.id === prefs.shell)?.group ?? 'classic');
	const groupShells = $derived(SHELLS.filter((s) => s.group === shellGroup));

	function update(next: Prefs) {
		prefs = next;
		savePrefs(next);
		applyLook(next);
	}

	function resetKeys() {
		listening = null;
		update({ ...prefs, keymap: { ...DEFAULT_KEYMAP } });
	}

	async function toggleEmail(e: Event) {
		const box = e.currentTarget as HTMLInputElement;
		const on = box.checked;
		error = '';
		try {
			await brain.setEmailAlerts(on);
			if (pib) pib.emailAlerts = on;
		} catch (err) {
			error = (err as Error).message;
			box.checked = !on;
		}
	}

	async function toggleAdvice(e: Event) {
		const box = e.currentTarget as HTMLInputElement;
		const on = box.checked;
		error = '';
		try {
			await brain.setAdvice(on);
			if (pib) pib.advice = on;
		} catch (err) {
			error = (err as Error).message;
			box.checked = !on;
		}
	}

	async function pickMode(mode: brain.Mode) {
		error = '';
		try {
			me.mode = (await brain.setMode(mode)).mode;
			if (pib) pib.mode = me.mode;
		} catch (err) {
			error = (err as Error).message;
		}
	}

	onMount(() => {
		const onKey = (e: KeyboardEvent) => {
			if (!listening) return;
			e.preventDefault();
			e.stopPropagation();
			if (e.code === 'Escape') {
				listening = null;
				return;
			}
			update({ ...prefs, keymap: rebindButton(prefs.keymap, listening, e.code) });
			listening = null;
		};
		addEventListener('keydown', onKey, true);
		return () => removeEventListener('keydown', onKey, true);
	});
</script>

<main class="settings">
	<header class="page-head">
		<h1>Settings</h1>
		<div class="seg tabs" role="tablist" aria-label="Settings sections">
			{#each tabs as t (t.id)}
				<button
					type="button"
					role="tab"
					aria-selected={tab === t.id}
					onclick={() => {
						tab = t.id;
						listening = null;
					}}
				>
					{t.label}
				</button>
			{/each}
		</div>
	</header>
	{#if error}<p class="down" role="alert">{error}</p>{/if}

	<div class="grid" role="tabpanel">
		{#if tab === 'account'}
			<div class="col">
				<section class="win you">
					<HandleForm />
					{#if pib}<AvatarPick {pib} onchange={(p) => (pib = p)} onerror={(m) => (error = m)} />{/if}
					{#if pib}<p class="muted hint">Signed in as {pib.email}</p>{/if}
				</section>

				<section class="win dark"><GoDark /></section>
			</div>

			<div class="col">
				{#if pib}
					<section class="win mode">
						<h2>Play mode</h2>
						{#each modes as m (m.id)}
							<label class="check">
								<input type="radio" name="mode" checked={pib.mode === m.id} disabled={pib.mode !== '' && rank(m.id) > rank(pib.mode)} onchange={() => pickMode(m.id)} />
								{m.name} <span class="muted">{rates(m)}</span>
							</label>
						{/each}
						<p class="muted hint">{modes.find((m) => m.id === pib?.mode)?.tag ?? ''}</p>
						{#if championLine(run)}<p class="hint">{championLine(run)}</p>{/if}
						<p class="muted hint">Modes only go down: Nuzlocke to Experienced to Rookie, never back up.</p>
						{#if pib.mode === 'rookie'}
							<label class="check">
								<input type="checkbox" checked={pib.advice} onchange={toggleAdvice} />
								Battle advice
							</label>
							<p class="muted hint">In a battle, how well each of your moves works, and when a wild Pokémon is new for your Pokédex.</p>
						{/if}
					</section>
					{#if pib.mode === 'rookie' && mentors}
						<YourMentors {mentors} side={run?.side} ondrop={(id) => (mentors = mentors?.filter((m) => m.pib !== id) ?? null)} />
					{/if}
				{/if}
			</div>
		{:else if tab === 'controls'}
			<div class="col">
				<section class="win keyboard">
					<div class="head">
						<h2>Keyboard controls</h2>
						<button type="button" class="reset" onclick={resetKeys}>Reset defaults</button>
					</div>
					<p class="muted hint">Click any button to rebind. Press Escape to cancel. Space toggles 4× fast mode.</p>
					<div class="keys">
						{#each BUTTON_ORDER as btn (btn)}
							<button
								type="button"
								class="key-row"
								class:listening={listening === btn}
								onclick={() => (listening = listening === btn ? null : btn)}
							>
								<span>{BUTTON_LABELS[btn]}</span>
								<kbd>{listening === btn ? 'Press key…' : formatKeyCode(prefs.keymap[btn])}</kbd>
							</button>
						{/each}
					</div>
				</section>

				<section class="win pad"><PadPanel {prefs} onchange={update} /></section>
			</div>

			<div class="col">
				<section class="win shell">
					<h2>Phone controller shell</h2>
					<p class="muted hint">Themes the handheld thumb controller on touch screens (desktop plays bezel-free).</p>
					<div class="preview" style:--shell={shellPreview.body} style:--shell2={shellPreview.body2} style:--shade={shellPreview.shade}>
						<div class="mini-gba" class:clear={shellPreview.clear} class:dual={!!shellPreview.body2}>
							<span class="mini-dpad" aria-hidden="true"></span>
							<span class="mini-screen" aria-hidden="true"></span>
							<span class="mini-ab" aria-hidden="true"><span></span><span></span></span>
						</div>
					</div>

					<div class="plastic" role="tablist" aria-label="Shell edition categories">
						{#each [['classic', 'Classic'], ['pokemon', 'Pokémon'], ['special', 'Special']] as [gid, glabel] (gid)}
							<button
								type="button"
								role="tab"
								aria-selected={shellGroup === gid}
								class:primary={shellGroup === gid}
								onclick={() => (shellGroup = gid as ShellGroup)}
							>
								{glabel}
							</button>
						{/each}
					</div>

					<div class="swatches" role="radiogroup" aria-label="Shell edition">
						{#each groupShells as s (s.id)}
							{@const bg = s.body2 ? `linear-gradient(135deg, ${s.body} 50%, ${s.body2} 50%)` : s.body}
							<button
								type="button"
								role="radio"
								aria-checked={prefs.shell === s.id}
								class="swatch"
								class:on={prefs.shell === s.id}
								onclick={() => update({ ...prefs, shell: s.id })}
							>
								<span class="chip" style:background={bg}></span>
								<span>{s.label}</span>
							</button>
						{/each}
					</div>

					<div class="plastic" role="radiogroup" aria-label="Plastic finish">
						<button
							type="button"
							role="radio"
							aria-checked={prefs.plastic === 'solid'}
							class:primary={prefs.plastic === 'solid'}
							onclick={() => update({ ...prefs, plastic: 'solid' })}
						>
							Solid
						</button>
						<button
							type="button"
							role="radio"
							aria-checked={prefs.plastic === 'clear'}
							class:primary={prefs.plastic === 'clear'}
							onclick={() => update({ ...prefs, plastic: 'clear' })}
						>
							Clear
						</button>
					</div>
				</section>
			</div>
		{:else if tab === 'look'}
			<div class="col">
				<section class="win look"><LookPanel {prefs} onchange={update} /></section>
			</div>

			<div class="col">
				<section class="win sound">
					<h2>Sound</h2>
					<div class="setting-row">
						<span>Console audio</span>
						<button
							type="button"
							role="switch"
							aria-label="Console audio"
							aria-checked={!prefs.muted}
							class="toggle"
							class:on={!prefs.muted}
							onclick={() => update({ ...prefs, muted: !prefs.muted })}
						>
							<span class="knob"></span>
						</button>
					</div>
					<div class="setting-row">
						<label for="vol">Volume</label>
						<div class="vol-wrap">
							<input
								id="vol"
								type="range"
								min="0"
								max="100"
								value={Math.round(prefs.volume * 100)}
								disabled={prefs.muted}
								oninput={(e) =>
									update({
										...prefs,
										volume: Number((e.currentTarget as HTMLInputElement).value) / 100
									})}
							/>
							<span class="num">{prefs.muted ? 'OFF' : `${Math.round(prefs.volume * 100)}%`}</span>
						</div>
					</div>
				</section>
			</div>
		{:else}
			<div class="col">
				{#if pib}
					<section class="win alerts">
						<h2>Alerts</h2>
						<AlertKinds {pib} onerror={(m) => (error = m)} />
						<label class="check">
							<input type="checkbox" checked={pib.emailAlerts} onchange={toggleEmail} />
							Email me my unread alerts
						</label>
						<p class="muted hint">At most once an hour. Alerts you read within 5 minutes are never mailed.</p>
					</section>
				{/if}
			</div>

			<div class="col">
				<section class="win news">
					<WhatsNew {version} />
					{#if run}
						<div class="tour-row">
							<span class="muted hint">Need a refresher on how the game works?</span>
							<button type="button" class="tour-again" onclick={() => startWelcome(true)}>Show the tour again</button>
						</div>
					{/if}
				</section>
			</div>
		{/if}
	</div>
</main>

<style>
	.settings {
		display: flex;
		flex-direction: column;
		gap: 1.5rem;
	}
	.page-head {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem 1rem;
	}
	.tabs {
		flex-wrap: wrap;
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 1.5rem;
		align-items: start;
	}
	.col {
		display: flex;
		flex-direction: column;
		gap: 1.5rem;
		min-width: 0;
	}
	.settings :global(.win) {
		display: flex;
		flex-direction: column;
		gap: 0.85rem;
	}
	.tour-row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem;
		padding-top: 0.85rem;
		border-top: 1px solid var(--rule);
	}
	.tour-again {
		flex-shrink: 0;
	}
	.head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem;
	}
	.reset {
		min-height: 34px;
		padding: 0 0.75rem;
		font-size: 0.8rem;
		color: var(--text-2);
	}
	@media (pointer: coarse) {
		.reset {
			min-height: 44px;
			padding: 0 0.9rem;
		}
	}
	.hint {
		margin: 0;
		font-size: 0.85rem;
		line-height: 1.45;
	}
	.keys {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 0.5rem;
	}
	.key-row {
		justify-content: space-between;
		padding: 0 0.85rem;
		background: var(--raised);
		border-color: var(--border);
		font-size: 0.85rem;
	}
	.key-row.listening {
		border-color: var(--accent);
		background: color-mix(in srgb, var(--accent) 15%, var(--raised));
	}
	kbd {
		font-family: var(--font-label);
		font-size: 0.75rem;
		padding: 0.2rem 0.45rem;
		border-radius: 6px;
		background: var(--bg);
		border: 1px solid var(--border);
		color: var(--text);
	}
	.preview {
		display: grid;
		place-items: center;
		padding: 1.25rem;
		border-radius: 14px;
		background: var(--bg);
		border: 1px solid var(--rule);
	}
	.mini-gba {
		width: 220px;
		height: 108px;
		padding: 0 18px;
		box-sizing: border-box;
		border-radius: 26px 26px 46px 46px / 22px 22px 46px 46px;
		background: var(--shell);
		box-shadow: inset 0 -6px 0 var(--shade);
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
	}
	.mini-gba.dual {
		background: linear-gradient(90deg, var(--shell) 0 48%, var(--shell2, var(--shell)) 52% 100%);
	}
	.mini-gba.clear {
		background: color-mix(in srgb, var(--shell) 72%, transparent);
		box-shadow:
			inset 0 0 0 2px color-mix(in srgb, var(--shell) 90%, #fff),
			inset 0 -6px 0 color-mix(in srgb, var(--shade) 75%, transparent);
	}
	.mini-dpad {
		width: 28px;
		height: 28px;
		background:
			linear-gradient(var(--raised) 0 0) center / 9px 100% no-repeat,
			linear-gradient(var(--raised) 0 0) center / 100% 9px no-repeat;
	}
	.mini-screen {
		flex: 1;
		height: 68px;
		border-radius: 6px;
		background: var(--bg);
		border: 5px solid var(--raised);
		box-sizing: border-box;
	}
	.mini-ab {
		display: flex;
		gap: 6px;
		transform: rotate(-18deg);
	}
	.mini-ab span {
		width: 14px;
		height: 14px;
		border-radius: 50%;
		background: var(--raised);
	}
	.swatches {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 0.5rem;
	}
	.swatch {
		justify-content: flex-start;
		padding: 0 0.75rem;
		font-size: 0.85rem;
		background: var(--raised);
	}
	.swatch.on {
		border-color: var(--accent);
		box-shadow: inset 0 0 0 1px var(--accent);
	}
	.chip {
		width: 16px;
		height: 16px;
		border-radius: 50%;
		flex-shrink: 0;
		border: 1px solid rgb(255 255 255 / 0.25);
	}
	.plastic {
		display: grid;
		grid-template-columns: repeat(2, 1fr);
		gap: 0.5rem;
	}
	.setting-row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
		min-height: 40px;
	}
	.toggle {
		position: relative;
		width: 52px;
		min-height: 30px;
		height: 30px;
		padding: 3px;
		border-radius: 999px;
		background: var(--raised);
		justify-content: flex-start;
	}
	@media (pointer: coarse) {
		.toggle::after {
			content: '';
			position: absolute;
			inset: -7px -4px;
		}
	}
	.toggle.on {
		background: var(--accent);
		border-color: transparent;
		justify-content: flex-end;
	}
	.knob {
		width: 22px;
		height: 22px;
		border-radius: 50%;
		background: var(--text);
	}
	.vol-wrap {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		flex: 1;
		max-width: 220px;
	}
	input[type='range'] {
		flex: 1;
		accent-color: var(--accent);
	}
	.check {
		min-height: 44px;
		display: flex;
		align-items: center;
		gap: 10px;
	}
	input[type='checkbox'],
	input[type='radio'] {
		width: 20px;
		height: 20px;
		accent-color: var(--accent);
	}
	@media not (pointer: fine) {
		.keyboard {
			display: none !important;
		}
	}
	@media (max-width: 860px) {
		.grid {
			grid-template-columns: minmax(0, 1fr);
		}
		.keys {
			grid-template-columns: minmax(0, 1fr);
		}
	}
</style>
