<script lang="ts">
	import type { VetTag } from './api.ts';
	import { tagParts } from './veterans.ts';

	// The veterans' mark of honour: PPPPv2 with the v2 Trainer Tier, PPPPv1. Scoreboard rows, trainer
	// cards, the account menu.
	let { tag }: { tag: VetTag | undefined | null } = $props();
</script>

{#each tagParts(tag) as p (p.key)}
	<span class="vt {p.key}" title={p.key === 'v2' ? `Played PPPPv2${p.tier ? `: ${p.tier}` : ''}` : 'Played PPPPv1'}>
		<b>{p.name}</b>{#if p.tier}<span>{p.tier}</span>{/if}
	</span>
{/each}

<style>
	.vt {
		--c: var(--gold);
		display: inline-flex;
		align-items: stretch;
		vertical-align: middle;
		margin-left: 0.4rem;
		border: 1px solid color-mix(in srgb, var(--c) 55%, transparent);
		border-radius: 5px;
		overflow: hidden;
		font-size: 0.62rem;
		line-height: 1;
		white-space: nowrap;
		background: color-mix(in srgb, var(--c) 10%, var(--sunk));
		box-shadow: 0 0 10px -4px color-mix(in srgb, var(--c) 70%, transparent);
	}
	.vt.v1 {
		--c: #c9d3da;
	}
	b {
		padding: 0.22rem 0.35rem 0.2rem;
		font-family: var(--font-label);
		font-weight: 400;
		letter-spacing: 0.04em;
		color: #15130c;
		background: linear-gradient(180deg, color-mix(in srgb, var(--c) 70%, #fff), var(--c));
	}
	span > span {
		padding: 0.22rem 0.4rem 0.2rem;
		font-weight: 700;
		color: color-mix(in srgb, var(--c) 80%, #fff);
	}
</style>
