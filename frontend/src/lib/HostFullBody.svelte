<script lang="ts">
	// Cinder or Reef, full body and alive (hosts/HostStage). While they sing the menu's song their mouth follows the
	// notes and two notes float beside them, brighter the louder they are.
	import HostStage from './hosts/HostStage.svelte';
	import { music } from './music.svelte.ts';
	import type { Host, Mood } from './report.ts';

	let {
		host,
		mood = 'happy',
		speaking = false,
		said,
		singing = false,
		singLevel = 1
	}: {
		host: Host;
		mood?: Mood;
		speaking?: boolean;
		said?: string; // what is typed of the line so far, for the lips
		singing?: boolean;
		singLevel?: number;
	} = $props();

	const mouth = $derived(singing ? () => music.mouthOf(host) : undefined);
	const color = $derived(host === 'cinder' ? '#ff9f7a' : '#7ae0ff');
</script>

<div class="full-host" aria-hidden="true">
	<HostStage {host} {mood} speaking={speaking && !singing} {said} {mouth} />
	{#if singing}
		<svg viewBox="0 0 210 280" style:opacity={Math.min(1, Math.max(0.35, singLevel))}>
			<g class="note-a">
				<path d="M168 67 L168 54 L180 51 L180 63" fill="none" stroke={color} stroke-width="3" stroke-linecap="round" stroke-linejoin="round" />
				<circle cx="165" cy="68" r="3.6" fill={color} />
				<circle cx="177" cy="64" r="3.6" fill={color} />
			</g>
			<g class="note-b" fill="#ffd152">
				<path d="M184 37 L184 24 Q190 25 193 29" fill="none" stroke="#ffd152" stroke-width="2.8" stroke-linecap="round" stroke-linejoin="round" />
				<circle cx="181" cy="38" r="3.2" />
			</g>
		</svg>
	{/if}
</div>

<style>
	.full-host {
		position: relative;
		width: 100%;
	}
	svg {
		position: absolute;
		inset: 0;
		overflow: visible;
	}
	g {
		animation: note-float 1.15s ease-in-out infinite alternate;
	}
	.note-b {
		animation-duration: 1.35s;
		animation-delay: -0.55s;
	}
	@keyframes note-float {
		from {
			translate: 0 3px;
		}
		to {
			translate: 0 -6px;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		g {
			animation: none;
		}
	}
</style>
