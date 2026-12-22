<script lang="ts">
	// What earns points in a zone, drawn by us (no game art) in the emblems' style: shaded, a dark outline,
	// a highlight. A ball for a catch, a trainer's cap, a ghost, and the home bonus: a volcano on land, a wave at sea.
	let { kind, size = 32 }: { kind: 'catch' | 'trainer' | 'ghost' | 'land' | 'sea'; size?: number } = $props();
	const id = $props.id();
</script>

{#snippet shade(name: string, from: string, to: string)}
	<linearGradient id="{id}{name}" x1="0" y1="0" x2="0.35" y2="1"><stop stop-color={from} /><stop offset="1" stop-color={to} /></linearGradient>
{/snippet}

<svg width={size} height={size} viewBox="0 0 32 32" stroke-linejoin="round" stroke-linecap="round" aria-hidden="true">
	{#if kind === 'catch'}
		{@render shade('a', '#ff7a5c', '#c81e1e')}
		{@render shade('b', '#ffffff', '#b4bfcc')}
		<path fill="url(#{id}a)" d="M3 16a13 13 0 0 1 26 0Z" />
		<path fill="url(#{id}b)" d="M3 16a13 13 0 0 0 26 0Z" />
		<path fill="#fff" opacity="0.6" d="M7 11.5c1.2-3 3.5-5 6.5-5.7-1.5 1.5-3.3 3.7-4 6.2-.4 1-2.9.8-2.5-.5Z" />
		<path stroke="#1a1f29" stroke-width="2.6" d="M3.5 16h25" />
		<circle cx="16" cy="16" r="13" fill="none" stroke="#1a1f29" stroke-width="1.8" />
		<circle cx="16" cy="16" r="4.3" fill="#fff" stroke="#1a1f29" stroke-width="2.2" />
		<circle cx="16" cy="16" r="1.5" fill="#cfd8e2" />
	{:else if kind === 'trainer'}
		{@render shade('a', '#ff7a5c', '#c2201f')}
		{@render shade('b', '#ffffff', '#c3ccd8')}
		{@render shade('c', '#d63a2c', '#8e1418')}
		<g stroke="#1a1f29" stroke-width="1.7">
			<path fill="url(#{id}a)" d="M4 20C3.5 11 9 5.5 16 5.5S28 11 27.5 20Z" />
			<path fill="url(#{id}b)" d="M9.5 20C9 12.5 11.5 7.5 16 7.5s7 5 6.5 12.5Z" />
			<path fill="url(#{id}c)" d="M3 21.5c3.5-3.3 8-4.7 13-4.7s9.5 1.4 13 4.7c.8 2.3-.8 4.5-3 4-6.5-2-13.5-2-20 0-2.2.5-3.8-1.7-3-4Z" />
			<circle cx="16" cy="5" r="1.5" fill="#e2412f" />
		</g>
		<path fill="none" stroke="#c81e1e" stroke-width="1.9" d="M12.8 13.5a3.2 3.2 0 0 1 6.4 0M12.8 13.5h6.4" />
		<path fill="none" stroke="#fff" stroke-width="1.3" opacity="0.5" d="M6.5 21.3c5.5-2.7 12-3.1 17-1.4M6.3 15c.4-2.6 1.5-4.5 3-5.7" />
	{:else if kind === 'ghost'}
		{@render shade('a', '#ffffff', '#8fa8e8')}
		<path fill="url(#{id}a)" stroke="#1a1f29" stroke-width="1.7" d="M5.5 27.5V15C5.5 8.5 10 4 16 4s10.5 4.5 10.5 11v12.5l-3.5-2.7-3.5 2.7-3.5-2.7-3.5 2.7-3.5-2.7Z" />
		<path fill="none" stroke="#fff" stroke-width="2" opacity="0.8" d="M9 15c0-3.5 1.7-6.2 4.5-7.3" />
		<g fill="#1a1f29"><ellipse cx="12.8" cy="15" rx="1.7" ry="2.5" /><ellipse cx="19.6" cy="15" rx="1.7" ry="2.5" /><ellipse cx="16.2" cy="20.3" rx="1.5" ry="1.2" /></g>
		<g fill="#ff8fa8" opacity="0.7"><circle cx="9.8" cy="19" r="1.3" /><circle cx="22.6" cy="19" r="1.3" /></g>
	{:else if kind === 'land'}
		{@render shade('a', '#a5614b', '#4a2229')}
		{@render shade('b', '#ffe27a', '#f0441f')}
		<g fill="#8b94a3" opacity="0.75"><circle cx="17.5" cy="5" r="2.8" /><circle cx="21.5" cy="3.7" r="2.2" /><circle cx="13.8" cy="6.5" r="1.9" /></g>
		<path fill="url(#{id}a)" stroke="#1a1f29" stroke-width="1.7" d="M2.5 28 11.5 11.5h9L29.5 28Z" />
		<path fill="#2c1419" opacity="0.45" d="m20.5 11.5 9 16.5H21c1.5-5 .8-11-.5-16.5Z" />
		<path fill="url(#{id}b)" d="M11.5 11.5h9c.4 1.9.3 3.6 1.1 5.3.7 1.7-1.7 2.6-2.2.8-.3-1-1.3-.9-1.4.1l-.3 5c-.2 2.2-3 2.2-3.2 0l-.3-3.5c-.1-1.2-1.5-1.2-1.8-.1-.6 2-3.2 1.3-2.5-.7.7-2.3 1.3-4.6 1.6-6.9Z" />
		<ellipse cx="16" cy="11.5" rx="4.7" ry="1.7" fill="#fff1ad" stroke="#1a1f29" stroke-width="1.3" />
	{:else}
		{@render shade('a', '#8deaff', '#0d6cc0')}
		{@render shade('b', '#36b9f5', '#0a4f98')}
		<path fill="url(#{id}a)" stroke="#1a1f29" stroke-width="1.7" d="M2.5 27C3 14 9.5 5.5 19 5.5c6 0 10 4 10 8.5 0 3.3-2.5 5.5-5.3 5.2-2.3-.3-3.5-2.2-2.9-4.2-4 1.5-4.5 8 1.2 12Z" />
		<path fill="none" stroke="#fff" stroke-width="2.2" d="M7 18.5C9 12.5 13.3 8.6 19 8.5c3.6 0 6 1.7 6.8 4" />
		<path fill="url(#{id}b)" stroke="#1a1f29" stroke-width="1.7" d="M2.5 28v-4.5c3-2.3 5.5-2.3 8 0s5.5 2.3 8 0 6-2.3 11 .5v4Z" />
		<g fill="#fff"><circle cx="27.5" cy="20.5" r="1.2" /><circle cx="24.8" cy="22" r=".8" /></g>
	{/if}
</svg>
