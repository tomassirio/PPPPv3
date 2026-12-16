<script lang="ts">
	// Upgraded Broadcast Idol / Anime-Pop animated portraits for Cinder (Magma) and Reef (Aqua).
	// Layered cel-shading, rim lighting, sculpted framing hair, glowing ON-AIR studio mic LEDs,
	// dynamic hand gestures, multi-stage lip-sync, and expressive mood VFX.
	import { hostName, type Host, type Mood } from './report.ts';

	let {
		host,
		mood,
		active,
		speaking
	}: { host: Host; mood: Mood; active: boolean; speaking: boolean } = $props();

	const ink = $derived(host === 'cinder' ? '#240f19' : '#0b1e33');
	// Unique gradient/filter prefix per instance so multiple portraits on screen never collide.
	const uid = Math.random().toString(36).slice(2, 7);
	const p = $derived(`${host}-${uid}`);
</script>

<svg
	class="pop"
	class:active
	class:speaking
	data-host={host}
	data-mood={mood}
	viewBox="0 0 128 128"
	role="img"
	aria-label={hostName[host]}
>
	<defs>
		<!-- Crisp die-cut sticker outline + depth shadow -->
		<filter id="sticker-{p}" x="-18%" y="-14%" width="136%" height="132%">
			<feMorphology in="SourceAlpha" result="dilated" operator="dilate" radius="2.4" />
			<feFlood flood-color={host === 'cinder' ? '#fff7ed' : '#f0faff'} flood-opacity="0.94" result="borderColor" />
			<feComposite in="borderColor" in2="dilated" operator="in" result="whiteBorder" />
			<feDropShadow dx="0" dy="4" stdDeviation="3.2" flood-color="#050810" flood-opacity="0.52" />
			<feMerge>
				<feMergeNode in="whiteBorder" />
				<feMergeNode in="SourceGraphic" />
			</feMerge>
		</filter>

		<!-- Comic halftone dot pattern -->
		<pattern id="dots-{p}" width="6.5" height="6.5" patternUnits="userSpaceOnUse" patternTransform="rotate(20)">
			<circle cx="3.2" cy="3.2" r="1.25" fill={host === 'cinder' ? '#ff7d54' : '#4cc9ff'} opacity="0.26" />
		</pattern>

		<!-- Studio backlight aura -->
		<radialGradient id="aura-{p}" cx="50%" cy="48%" r="52%">
			{#if host === 'cinder'}
				<stop offset="0%" stop-color="#ff8c42" stop-opacity="0.42" />
				<stop offset="65%" stop-color="#ff4d2e" stop-opacity="0.14" />
				<stop offset="100%" stop-color="#ff4d2e" stop-opacity="0" />
			{:else}
				<stop offset="0%" stop-color="#4fd8ff" stop-opacity="0.42" />
				<stop offset="65%" stop-color="#0ea5e9" stop-opacity="0.14" />
				<stop offset="100%" stop-color="#0ea5e9" stop-opacity="0" />
			{/if}
		</radialGradient>

		<!-- Layered cel-shaded skin -->
		<linearGradient id="skin-{p}" x1="0.1" y1="0" x2="0.2" y2="1">
			<stop offset="0%" stop-color="#ffebd6" />
			<stop offset="72%" stop-color="#ffd9b8" />
			<stop offset="100%" stop-color="#f2ba92" />
		</linearGradient>

		<!-- Metallic gold gradient -->
		<linearGradient id="gold-{p}" x1="0" y1="0" x2="1" y2="1">
			<stop offset="0%" stop-color="#fff4b8" />
			<stop offset="48%" stop-color="#ffd152" />
			<stop offset="100%" stop-color="#d48418" />
		</linearGradient>

		<!-- Cinder gradients -->
		<linearGradient id="cinder-hood-{p}" x1="0" y1="0" x2="0.35" y2="1">
			<stop offset="0%" stop-color="#ff8459" />
			<stop offset="52%" stop-color="#eb4429" />
			<stop offset="100%" stop-color="#b81e2a" />
		</linearGradient>
		<linearGradient id="cinder-hair-{p}" x1="0" y1="0" x2="0.15" y2="1">
			<stop offset="0%" stop-color="#8c3239" />
			<stop offset="60%" stop-color="#61202b" />
			<stop offset="100%" stop-color="#401320" />
		</linearGradient>
		<linearGradient id="eye-cinder-{p}" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0%" stop-color="#ff9947" />
			<stop offset="52%" stop-color="#e03140" />
			<stop offset="100%" stop-color="#6e1129" />
		</linearGradient>

		<!-- Reef gradients -->
		<linearGradient id="reef-cap-{p}" x1="0" y1="0" x2="0.35" y2="1">
			<stop offset="0%" stop-color="#66ddff" />
			<stop offset="52%" stop-color="#1e8ee0" />
			<stop offset="100%" stop-color="#0f5396" />
		</linearGradient>
		<linearGradient id="reef-vest-{p}" x1="0" y1="0" x2="0.2" y2="1">
			<stop offset="0%" stop-color="#2286d4" />
			<stop offset="60%" stop-color="#115191" />
			<stop offset="100%" stop-color="#0a2e59" />
		</linearGradient>
		<linearGradient id="reef-hair-{p}" x1="0" y1="0" x2="0.15" y2="1">
			<stop offset="0%" stop-color="#205d8f" />
			<stop offset="60%" stop-color="#123a61" />
			<stop offset="100%" stop-color="#0a213d" />
		</linearGradient>
		<linearGradient id="eye-reef-{p}" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0%" stop-color="#69e6ff" />
			<stop offset="52%" stop-color="#1479c9" />
			<stop offset="100%" stop-color="#0a2c5c" />
		</linearGradient>
	</defs>

	<!-- Studio backlight & comic ink-splatter backdrop -->
	<circle cx="64" cy="64" r="56" fill="url(#aura-{p})" />
	<g class="splat" aria-hidden="true">
		{#if host === 'cinder'}
			<path
				d="M23 45 C16 34 27 19 41 24 C50 12 69 12 78 23 C92 16 108 26 103 41 C115 50 114 69 102 78 C108 92 94 107 80 102 C71 114 51 114 43 101 C28 106 16 92 22 77 C12 68 13 52 23 45 Z"
				fill="#ff6f47"
				opacity="0.22"
			/>
			<circle cx="110" cy="24" r="4.5" fill="#ff8a61" opacity="0.6" />
			<circle cx="17" cy="84" r="3.6" fill="#ffd166" opacity="0.7" />
			<circle cx="64" cy="64" r="50" fill="url(#dots-{p})" />
		{:else}
			<path
				d="M25 39 C17 26 33 14 47 21 C57 11 78 14 84 26 C100 21 113 36 105 51 C117 61 112 81 97 86 C101 100 85 112 72 103 C60 115 40 111 36 96 C21 98 11 82 20 68 C11 56 15 44 25 39 Z"
				fill="#38c2ff"
				opacity="0.22"
			/>
			<circle cx="18" cy="25" r="4.5" fill="#5cd6ff" opacity="0.6" />
			<circle cx="111" cy="83" r="3.6" fill="#ffd166" opacity="0.7" />
			<circle cx="64" cy="64" r="50" fill="url(#dots-{p})" />
		{/if}
	</g>

	<!-- Active comic emotion backdrop VFX -->
	{#if active}
		<g class="burst" aria-hidden="true">
			{#if mood === 'hyped'}
				<!-- Radiating hype speed-lines + twinkling stars -->
				<g stroke={host === 'cinder' ? '#ffd166' : '#7ae8ff'} stroke-width="2.2" stroke-linecap="round" opacity="0.78">
					<line x1="12" y1="22" x2="21" y2="29" />
					<line x1="116" y1="22" x2="107" y2="29" />
					<line x1="9" y1="62" x2="18" y2="62" />
					<line x1="119" y1="62" x2="110" y2="62" />
				</g>
				<path d="M21 14 L23.4 20.4 L29.8 22.8 L23.4 25.2 L21 31.6 L18.6 25.2 L12.2 22.8 L18.6 20.4 Z" fill="#ffd166" />
				<path d="M107 14 L109 19 L114 21 L109 23 L107 28 L105 23 L100 21 L105 19 Z" fill={host === 'cinder' ? '#ff9f7a' : '#7ae8ff'} />
				<circle cx="16" cy="48" r="2.4" fill="#fff5cc" />
				<circle cx="113" cy="46" r="2.4" fill="#ffffff" opacity="0.88" />
			{:else if mood === 'salty'}
				<g transform="translate(97, 14)">
					<path d="M0 4 Q4 4 4 0 M10 0 Q10 4 14 4 M0 10 Q4 10 4 14 M10 14 Q10 10 14 10" fill="none" stroke="#ff5e5e" stroke-width="2.5" stroke-linecap="round" />
				</g>
			{:else if mood === 'shocked'}
				<path d="M14 20 L24 27 M10 34 L21 36" stroke="#ffd166" stroke-width="2.6" stroke-linecap="round" />
				<path d="M114 20 L104 27 M118 34 L107 36" stroke="#ffd166" stroke-width="2.6" stroke-linecap="round" />
			{:else if mood === 'smug'}
				<path
					d="M104 29 L104 18 L113 16 L113 26"
					fill="none"
					stroke={host === 'cinder' ? '#ff9f7a' : '#7ae0ff'}
					stroke-width="2.4"
					stroke-linecap="round"
					stroke-linejoin="round"
				/>
				<circle cx="101.5" cy="29.5" r="2.5" fill={host === 'cinder' ? '#ff9f7a' : '#7ae0ff'} />
				<circle cx="110.5" cy="27" r="2.5" fill={host === 'cinder' ? '#ff9f7a' : '#7ae0ff'} />
			{/if}
		</g>
	{/if}

	<!-- Main character rig with die-cut sticker border & dynamic animation -->
	<g class="rig" filter="url(#sticker-{p})">
		{#if host === 'cinder'}
			<!-- ==================== CINDER (TEAM MAGMA) ==================== -->

			<!-- Flowing back hair peeking behind collar -->
			<path
				d="M34 68 C29 84 31 99 39 107 L89 107 C97 99 99 84 94 68 Z"
				fill="url(#cinder-hair-{p})"
				stroke={ink}
				stroke-width="2.8"
				stroke-linejoin="round"
			/>

			<!-- Cropped Magma studio hoodie shoulders + cel shading -->
			<path
				d="M24 124 C27 95 41 86 64 86 C87 86 101 95 104 124 Z"
				fill="url(#cinder-hood-{p})"
				stroke={ink}
				stroke-width="3"
				stroke-linejoin="round"
			/>
			<!-- Shoulder cel-shadow & warm rim highlight -->
			<path d="M84 90 C94 94 99 104 102 122 L88 122 C87 107 84 97 80 91 Z" fill="#8f1722" opacity="0.4" />
			<path d="M31 116 C33 101 40 93 49 90" fill="none" stroke="#ffad8a" stroke-width="2.4" stroke-linecap="round" opacity="0.72" />

			<!-- Cream inner graphic tee + collar -->
			<path d="M47 90 Q64 103 81 90 L77 124 L51 124 Z" fill="#fff7f0" stroke={ink} stroke-width="2.4" stroke-linejoin="round" />
			<!-- Metallic gold Magma ember-star pin -->
			<path
				d="M64 102 L66.3 107 L71.6 107.6 L67.6 111.1 L68.8 116.2 L64 113.3 L59.2 116.2 L60.4 111.1 L56.4 107.6 L61.7 107 Z"
				fill="url(#gold-{p})"
				stroke={ink}
				stroke-width="1.6"
				stroke-linejoin="round"
			/>
			<!-- Rolled hoodie collar + drawstrings with gold tips -->
			<path d="M36 92 Q64 106 92 92 Q83 83 64 86 Q45 83 36 92 Z" fill="#ff9470" stroke={ink} stroke-width="2.6" stroke-linejoin="round" />
			<path d="M53 98 Q51 107 52 114 M75 98 Q77 107 76 114" fill="none" stroke="#fff7f0" stroke-width="2.1" stroke-linecap="round" />
			<circle cx="52" cy="115" r="2" fill="#ffd152" stroke={ink} stroke-width="1.3" />
			<circle cx="76" cy="115" r="2" fill="#ffd152" stroke={ink} stroke-width="1.3" />

			<!-- Neck with cast chin shadow -->
			<rect x="56" y="79" width="16" height="13" rx="6" fill="url(#skin-{p})" stroke={ink} stroke-width="2.4" />
			<path d="M57 82 Q64 87 71 82 L71 86 Q64 90 57 86 Z" fill="#d9966c" opacity="0.55" />

			<!-- Head group -->
			<g class="head">
				<!-- Sculpted playful fox-cat Magma hood ears -->
				<g class="accent-sway">
					<path d="M31 46 C21 29 22 17 34 16 C43 15 50 24 54 31 Z" fill="url(#cinder-hood-{p})" stroke={ink} stroke-width="3" stroke-linejoin="round" />
					<path d="M97 46 C107 29 106 17 94 16 C85 15 78 24 74 31 Z" fill="url(#cinder-hood-{p})" stroke={ink} stroke-width="3" stroke-linejoin="round" />
					<path d="M32 37 C28 29 29 23 35 22 C39 22 43 26 46 31 Z" fill="#ffc2a3" />
					<path d="M96 37 C100 29 99 23 93 22 C89 22 85 26 82 31 Z" fill="#ffc2a3" />
				</g>

				<!-- Rounded cozy hood dome + top rim light -->
				<path
					d="M27 57 C27 31 42 20 64 20 C86 20 101 31 101 57 C101 77 87 89 64 89 C41 89 27 77 27 57 Z"
					fill="url(#cinder-hood-{p})"
					stroke={ink}
					stroke-width="3"
				/>
				<path d="M43 25 Q64 19 85 25" fill="none" stroke="#ffba99" stroke-width="2.4" stroke-linecap="round" opacity="0.72" />

				<!-- Metallic gold Magma visor-crest badge -->
				<path d="M50 30 Q64 23 78 30 L74 36 Q64 31 54 36 Z" fill="url(#gold-{p})" stroke={ink} stroke-width="2.1" stroke-linejoin="round" />
				<path d="M59 32 L61.5 28 L64 31.5 L66.5 28 L69 32" fill="none" stroke={ink} stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" />

				<!-- Sculpted anime-cartoon face -->
				<path
					d="M36 57 C36 40 47 33 64 33 C81 33 92 40 92 57 C92 75 79 86 64 87 C49 86 36 75 36 57 Z"
					fill="url(#skin-{p})"
					stroke={ink}
					stroke-width="2.6"
				/>
				<!-- Soft cel-shade under bangs & chin -->
				<path d="M40 52 Q64 46 88 52 Q76 56 64 54 Q52 56 40 52 Z" fill="#e6a67d" opacity="0.45" />
				<path d="M46 78 Q64 86 82 78 Q74 86 64 86 Q54 86 46 78 Z" fill="#eba981" opacity="0.5" />

				<!-- Layered wavy auburn bangs + cheek-framing side locks -->
				<path
					d="M34 55 C35 38 48 32 64 32 C80 32 93 38 94 55 C88 47 82 46 77 52 C71 43 62 43 56 51 C50 43 42 46 34 55 Z"
					fill="url(#cinder-hair-{p})"
					stroke={ink}
					stroke-width="2.4"
					stroke-linejoin="round"
				/>
				<!-- Framing side hair locks -->
				<path d="M35 53 C33 63 35 72 40 77 C39 69 39 62 41 56 Z" fill="url(#cinder-hair-{p})" stroke={ink} stroke-width="2" stroke-linejoin="round" />
				<path d="M93 53 C95 63 93 72 88 77 C89 69 89 62 87 56 Z" fill="url(#cinder-hair-{p})" stroke={ink} stroke-width="2" stroke-linejoin="round" />
				<!-- Glossy hair specular arcs -->
				<path d="M46 39 Q55 35 63 39" fill="none" stroke="#c96b63" stroke-width="2.3" stroke-linecap="round" />
				<path d="M72 38 Q78 36 82 40" fill="none" stroke="#c96b63" stroke-width="1.8" stroke-linecap="round" />

				<!-- Studio broadcast mic with glowing ON-AIR LED -->
				<g class="prop">
					<line x1="99" y1="104" x2="88" y2="85" stroke="#2d2938" stroke-width="5.2" stroke-linecap="round" />
					<line x1="92" y1="92" x2="96" y2="90" stroke="#ff7a52" stroke-width="2.4" stroke-linecap="round" />
					<circle cx="85" cy="80" r="7.4" fill="url(#gold-{p})" stroke={ink} stroke-width="2.5" />
					<path d="M79 80 Q85 77.5 91 80" fill="none" stroke={ink} stroke-width="1.4" opacity="0.5" />
					<path d="M81 76 Q85 74 89 76" fill="none" stroke="#fff8e3" stroke-width="1.8" stroke-linecap="round" />
					<!-- Pulsing ON-AIR LED on mic collar -->
					<circle class="mic-led" cx="92" cy="91" r="2.2" fill={speaking ? '#ff3b30' : '#ff9f43'} />
				</g>

				<!-- Energetic hype fist peeking up when hyped & active! -->
				{#if active && mood === 'hyped'}
					<g class="gesture-pop" transform="translate(17, 90)">
						<path d="M2 14 C0 7 4 1 11 1 C17 1 20 5 18 11 L15 16 L4 16 Z" fill="url(#skin-{p})" stroke={ink} stroke-width="2.4" stroke-linejoin="round" />
						<path d="M7 7 Q11 6 14 8" fill="none" stroke={ink} stroke-width="1.6" stroke-linecap="round" />
					</g>
				{/if}
			</g>
		{:else}
			<!-- ==================== REEF (TEAM AQUA) ==================== -->

			<!-- Fluttering dual-tone Aqua bandana ribbons -->
			<g class="accent-sway">
				<path d="M88 43 Q111 32 117 47 Q105 56 90 49 Z" fill="#1570b8" stroke={ink} stroke-width="2.8" stroke-linejoin="round" />
				<path d="M89 49 Q113 54 113 68 Q100 64 88 56 Z" fill="#56d4ff" stroke={ink} stroke-width="2.8" stroke-linejoin="round" />
				<path d="M96 44 Q104 42 110 46" fill="none" stroke="#c7f2ff" stroke-width="2" stroke-linecap="round" />
			</g>

			<!-- Team Aqua open utility vest over striped sailor tee -->
			<path
				d="M24 124 C27 95 41 86 64 86 C87 86 101 95 104 124 Z"
				fill="url(#reef-vest-{p})"
				stroke={ink}
				stroke-width="3"
				stroke-linejoin="round"
			/>
			<!-- Striped sailor tee center -->
			<path d="M45 90 L83 90 L79 124 L49 124 Z" fill="#f7fcff" stroke={ink} stroke-width="2.4" stroke-linejoin="round" />
			<line x1="48" y1="99" x2="80" y2="99" stroke="#2299e6" stroke-width="4" />
			<line x1="49" y1="109" x2="79" y2="109" stroke="#2299e6" stroke-width="4" />
			<line x1="50" y1="119" x2="78" y2="119" stroke="#2299e6" stroke-width="4" />
			<!-- Open Aqua vest lapels with cyan trim -->
			<path d="M35 90 L47 84 L51 124 L31 124 Z" fill="url(#reef-cap-{p})" stroke={ink} stroke-width="2.6" stroke-linejoin="round" />
			<path d="M93 90 L81 84 L77 124 L97 124 Z" fill="url(#reef-cap-{p})" stroke={ink} stroke-width="2.6" stroke-linejoin="round" />
			<path d="M46 89 L49 121 M82 89 L79 121" stroke="#8ae6ff" stroke-width="1.6" stroke-linecap="round" opacity="0.85" />
			<!-- Golden anchor medallion on chest -->
			<g transform="translate(64, 106)">
				<circle cx="0" cy="0" r="6.8" fill="#0d355e" stroke="url(#gold-{p})" stroke-width="2.2" />
				<path d="M0 -3.5 L0 3.5 M-2.5 -1.5 L2.5 -1.5 M-3.6 1.5 Q0 5.2 3.6 1.5" fill="none" stroke="#ffd152" stroke-width="1.8" stroke-linecap="round" />
			</g>

			<!-- Neck with cast chin shadow -->
			<rect x="56" y="79" width="16" height="13" rx="6" fill="url(#skin-{p})" stroke={ink} stroke-width="2.4" />
			<path d="M57 82 Q64 87 71 82 L71 86 Q64 90 57 86 Z" fill="#d49268" opacity="0.55" />

			<!-- Head group -->
			<g class="head">
				<!-- Glossy ocean-blue studio headphones with gold cushions + LED -->
				<rect x="25" y="50" width="13" height="23" rx="6.5" fill="url(#reef-cap-{p})" stroke={ink} stroke-width="2.8" />
				<rect x="90" y="50" width="13" height="23" rx="6.5" fill="url(#reef-cap-{p})" stroke={ink} stroke-width="2.8" />
				<rect x="33" y="54" width="4.5" height="15" rx="2.2" fill="url(#gold-{p})" />
				<rect x="90.5" y="54" width="4.5" height="15" rx="2.2" fill="url(#gold-{p})" />
				<!-- Headphone specular shine + ON-AIR LED -->
				<line x1="29" y1="54" x2="29" y2="62" stroke="#c7f2ff" stroke-width="1.8" stroke-linecap="round" opacity="0.8" />
				<circle class="mic-led" cx="96.5" cy="66" r="2.2" fill={speaking ? '#38f2ff' : '#ffd152'} />

				<!-- Sculpted anime-cartoon face -->
				<path
					d="M36 56 C36 39 47 32 64 32 C81 32 92 39 92 56 C92 75 79 86 64 87 C49 86 36 75 36 56 Z"
					fill="url(#skin-{p})"
					stroke={ink}
					stroke-width="2.6"
				/>
				<path d="M40 52 Q64 46 88 52 Q76 56 64 54 Q52 56 40 52 Z" fill="#e0a27b" opacity="0.45" />
				<path d="M46 78 Q64 86 82 78 Q74 86 64 86 Q54 86 46 78 Z" fill="#e8a67e" opacity="0.5" />

				<!-- Breezy layered ocean-teal bangs + side tufts -->
				<path
					d="M34 54 C35 38 47 33 64 33 C81 33 93 38 94 54 C87 47 81 46 76 52 C70 42 60 44 54 52 C48 44 41 47 34 54 Z"
					fill="url(#reef-hair-{p})"
					stroke={ink}
					stroke-width="2.4"
					stroke-linejoin="round"
				/>
				<path d="M35 53 C34 61 36 68 39 73 C39 66 39 60 40 55 Z" fill="url(#reef-hair-{p})" stroke={ink} stroke-width="1.9" stroke-linejoin="round" />
				<path d="M93 53 C94 61 92 68 89 73 C89 66 89 60 88 55 Z" fill="url(#reef-hair-{p})" stroke={ink} stroke-width="1.9" stroke-linejoin="round" />
				<path d="M49 39 Q59 35 68 39" fill="none" stroke="#4ba3e3" stroke-width="2.3" stroke-linecap="round" />

				<!-- Curling ocean-wave / shark-fin crest atop bandana -->
				<g class="accent-sway">
					<path
						d="M51 21 C55 7 74 6 79 19 C71 15 66 18 64 22 Z"
						fill="#5cd6ff"
						stroke={ink}
						stroke-width="2.8"
						stroke-linejoin="round"
					/>
					<path d="M58 17 Q65 10 73 15" fill="none" stroke="#ebfbff" stroke-width="2.1" stroke-linecap="round" />
				</g>

				<!-- Iconic Team Aqua pirate bandana with white trim & gold "A" -->
				<path
					d="M31 45 C33 22 48 17 65 18 C82 19 95 26 96 45 C82 39 46 39 31 45 Z"
					fill="url(#reef-cap-{p})"
					stroke={ink}
					stroke-width="3"
					stroke-linejoin="round"
				/>
				<path d="M43 24 Q64 19 85 25" fill="none" stroke="#b8f0ff" stroke-width="2.2" stroke-linecap="round" opacity="0.65" />
				<path d="M35 40 Q64 35 93 40" fill="none" stroke="#f7fcff" stroke-width="3" stroke-linecap="round" />
				<path d="M57 34 L64 22 L71 34 M59.5 30 L68.5 30" fill="none" stroke="url(#gold-{p})" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" />

				<!-- Sleek boom headset mic -->
				<g class="prop">
					<path d="M92 66 Q89 79 74 78" fill="none" stroke="#1e354d" stroke-width="3" stroke-linecap="round" />
					<circle cx="73" cy="78" r="4" fill="url(#gold-{p})" stroke={ink} stroke-width="1.9" />
				</g>

				<!-- Friendly wave / shaka hand peeking in when hyped & active! -->
				{#if active && mood === 'hyped'}
					<g class="gesture-pop" transform="translate(94, 88)">
						<path d="M16 14 C18 7 14 1 7 1 C1 1 -2 5 0 11 L3 16 L14 16 Z" fill="url(#skin-{p})" stroke={ink} stroke-width="2.4" stroke-linejoin="round" />
						<path d="M4 7 Q8 6 11 8" fill="none" stroke={ink} stroke-width="1.6" stroke-linecap="round" />
					</g>
				{/if}
			</g>
		{/if}

		<!-- ==================== EXPRESSIVE FACE LAYER ==================== -->
		<g class="head face-layer">
			<!-- Soft rosy cheeks with warm blush highlight -->
			<ellipse
				cx="44"
				cy="68"
				rx={mood === 'salty' ? 6.8 : 5.6}
				ry={mood === 'salty' ? 4.2 : 3.1}
				fill="#ff7a85"
				opacity={mood === 'hyped' || mood === 'salty' ? '0.62' : '0.44'}
			/>
			<ellipse
				cx="84"
				cy="68"
				rx={mood === 'salty' ? 6.8 : 5.6}
				ry={mood === 'salty' ? 4.2 : 3.1}
				fill="#ff7a85"
				opacity={mood === 'hyped' || mood === 'salty' ? '0.62' : '0.44'}
			/>
			<!-- Cute subtle nose accent -->
			<path d="M63.2 65 Q64 66.8 65.4 66" fill="none" stroke="#c98965" stroke-width="1.7" stroke-linecap="round" />

			<!-- BIG GLOSSY ANIME-POP EYES -->
			<g class="eyes">
				{#if mood === 'hyped'}
					<!-- Joyful bright curved ^ ^ eyes with golden sparkles -->
					<path d="M44 61 Q51 50 58 61" fill="none" stroke={ink} stroke-width="3.5" stroke-linecap="round" />
					<path d="M70 61 Q77 50 84 61" fill="none" stroke={ink} stroke-width="3.5" stroke-linecap="round" />
					<path d="M51 49 L52.1 51.6 L54.8 52.5 L52.1 53.4 L51 56 L49.9 53.4 L47.2 52.5 L49.9 51.6 Z" fill="#ffd166" />
					<path d="M77 49 L78.1 51.6 L80.8 52.5 L78.1 53.4 L77 56 L75.9 53.4 L73.2 52.5 L75.9 51.6 Z" fill="#ffd166" />
				{:else if mood === 'shocked'}
					<!-- Wide startled eyes with bright highlight -->
					<circle cx="51" cy="59" r="6.8" fill="#ffffff" stroke={ink} stroke-width="2.5" />
					<circle cx="77" cy="59" r="6.3" fill="#ffffff" stroke={ink} stroke-width="2.5" />
					<circle cx="51.5" cy="59" r="2.7" fill="url(#eye-{host}-{p})" stroke={ink} stroke-width="1.2" />
					<circle cx="76.5" cy="59" r="2.5" fill="url(#eye-{host}-{p})" stroke={ink} stroke-width="1.2" />
					<circle cx="50" cy="57.4" r="1.3" fill="#ffffff" />
					<circle cx="75" cy="57.4" r="1.2" fill="#ffffff" />
				{:else if mood === 'salty'}
					<!-- Expressive pouting side-eye glance -->
					<ellipse cx="51" cy="59.5" rx="5.9" ry="5.2" fill="#ffffff" stroke={ink} stroke-width="2.3" />
					<ellipse cx="77" cy="59.5" rx="5.9" ry="5.2" fill="#ffffff" stroke={ink} stroke-width="2.3" />
					<circle cx={host === 'cinder' ? 53.5 : 48.5} cy="60" r="3.4" fill="url(#eye-{host}-{p})" />
					<circle cx={host === 'cinder' ? 79.5 : 74.5} cy="60" r="3.4" fill="url(#eye-{host}-{p})" />
					<circle cx={host === 'cinder' ? 53.5 : 48.5} cy="60" r="1.6" fill={ink} />
					<circle cx={host === 'cinder' ? 79.5 : 74.5} cy="60" r="1.6" fill={ink} />
					<circle cx={host === 'cinder' ? 52.2 : 47.2} cy="58.5" r="1.4" fill="#ffffff" />
					<circle cx={host === 'cinder' ? 78.2 : 73.2} cy="58.5" r="1.4" fill="#ffffff" />
				{:else if mood === 'smug'}
					<!-- Playful teasing half-lidded eyes with thick upper lash -->
					<ellipse cx="51" cy="59.5" rx="6.1" ry="5.5" fill="#ffffff" stroke={ink} stroke-width="2.3" />
					<ellipse cx="77" cy="59.5" rx="6.1" ry="5.5" fill="#ffffff" stroke={ink} stroke-width="2.3" />
					<circle cx="52" cy="60.5" r="3.8" fill="url(#eye-{host}-{p})" />
					<circle cx="78" cy="60.5" r="3.8" fill="url(#eye-{host}-{p})" />
					<circle cx="52" cy="60.5" r="1.7" fill={ink} />
					<circle cx="78" cy="60.5" r="1.7" fill={ink} />
					<circle cx="50.3" cy="58.5" r="1.6" fill="#ffffff" />
					<circle cx="76.3" cy="58.5" r="1.6" fill="#ffffff" />
					<path d="M43.5 55.2 Q51 58.2 58.5 56.4" fill="none" stroke={ink} stroke-width="3" stroke-linecap="round" />
					<path d="M69.5 56.4 Q77 58.2 84.5 55.2" fill="none" stroke={ink} stroke-width="3" stroke-linecap="round" />
				{:else}
					<!-- Big warm glossy broadcast-idol eyes with thick upper lash & double catchlights -->
					<ellipse cx="51" cy="59" rx="6.3" ry="6.9" fill="#ffffff" stroke={ink} stroke-width="2.4" />
					<ellipse cx="77" cy="59" rx="6.3" ry="6.9" fill="#ffffff" stroke={ink} stroke-width="2.4" />
					<ellipse cx="51.5" cy="60" rx="4.4" ry="5" fill="url(#eye-{host}-{p})" />
					<ellipse cx="76.5" cy="60" rx="4.4" ry="5" fill="url(#eye-{host}-{p})" />
					<circle cx="51.5" cy="60.3" r="2.1" fill={ink} />
					<circle cx="76.5" cy="60.3" r="2.1" fill={ink} />
					<!-- Glossy upper lash arc -->
					<path d="M44.5 55 Q51 51.2 57.5 55" fill="none" stroke={ink} stroke-width="2.6" stroke-linecap="round" />
					<path d="M70.5 55 Q77 51.2 83.5 55" fill="none" stroke={ink} stroke-width="2.6" stroke-linecap="round" />
					<!-- Bright double catchlights -->
					<circle cx="49.4" cy="57.1" r="2.2" fill="#ffffff" />
					<circle cx="74.4" cy="57.1" r="2.2" fill="#ffffff" />
					<circle cx="53.6" cy="62.4" r="1.1" fill="#ffffff" />
					<circle cx="78.6" cy="62.4" r="1.1" fill="#ffffff" />
				{/if}
			</g>

			<!-- EXPRESSIVE EYEBROWS -->
			{#if mood === 'salty'}
				<path d="M44 50.5 L57 54" stroke={ink} stroke-width="3" stroke-linecap="round" />
				<path d="M84 50.5 L71 54" stroke={ink} stroke-width="3" stroke-linecap="round" />
			{:else if mood === 'smug'}
				<path d="M45 51 Q51 49.5 57 51.5" fill="none" stroke={ink} stroke-width="2.8" stroke-linecap="round" />
				<path d="M71 48.8 Q77 44.5 84 48.8" fill="none" stroke={ink} stroke-width="2.8" stroke-linecap="round" />
			{:else if mood === 'shocked'}
				<path d="M44 47.2 Q51 43 57 47.2" fill="none" stroke={ink} stroke-width="2.6" stroke-linecap="round" />
				<path d="M71 47.2 Q77 43 84 47.2" fill="none" stroke={ink} stroke-width="2.6" stroke-linecap="round" />
			{:else if mood === 'hyped'}
				<path d="M44 47.5 Q51 44 57 47.5" fill="none" stroke={ink} stroke-width="2.8" stroke-linecap="round" />
				<path d="M71 47.5 Q77 44 84 47.5" fill="none" stroke={ink} stroke-width="2.8" stroke-linecap="round" />
			{:else}
				<path d="M45 49.2 Q51 46.6 57 49.2" fill="none" stroke={ink} stroke-width="2.5" stroke-linecap="round" />
				<path d="M71 49.2 Q77 46.6 83 49.2" fill="none" stroke={ink} stroke-width="2.5" stroke-linecap="round" />
			{/if}

			<!-- MULTI-STAGE LIP-SYNC MOUTH -->
			<g class="mouth">
				<g class="m-closed">
					{#if mood === 'salty'}
						<path d="M56 74.5 Q60 71.5 64 74 Q68 71.5 72 74.5" fill="none" stroke={ink} stroke-width="2.8" stroke-linecap="round" />
						<path d="M53 71 Q51 74 53 77 M75 71 Q77 74 75 77" fill="none" stroke="#e59a78" stroke-width="1.8" stroke-linecap="round" />
					{:else if mood === 'shocked'}
						<ellipse cx="64" cy="74.5" rx="4.5" ry="5.4" fill="#c9445b" stroke={ink} stroke-width="2.4" />
					{:else if mood === 'smug'}
						<path d="M55 72.5 Q64 77.8 74 70.2" fill="none" stroke={ink} stroke-width="2.8" stroke-linecap="round" />
					{:else if mood === 'hyped'}
						<path d="M53 70 Q64 72 75 70 Q73 83 64 83 Q55 83 53 70 Z" fill="#c9445b" stroke={ink} stroke-width="2.4" stroke-linejoin="round" />
						<path d="M56 71.5 L72 71.5" stroke="#ffffff" stroke-width="2.2" stroke-linecap="round" />
						<path d="M58 78.5 Q64 75.5 70 78.5 Q64 82.5 58 78.5 Z" fill="#ff96a8" />
					{:else}
						<path d="M55 71.5 Q64 78.5 73 71.5" fill="none" stroke={ink} stroke-width="2.8" stroke-linecap="round" />
					{/if}
				</g>
				<g class="m-mid">
					{#if mood === 'salty'}
						<path d="M57 74.5 Q64 71.5 71 74.5 Q64 77.5 57 74.5 Z" fill="#c9445b" stroke={ink} stroke-width="2.3" stroke-linejoin="round" />
					{:else if mood === 'shocked'}
						<ellipse cx="64" cy="74.8" rx="4.2" ry="5" fill="#c9445b" stroke={ink} stroke-width="2.3" />
					{:else}
						<path d="M56 71.5 Q64 73 72 71.5 Q70.5 78.5 64 78.5 Q57.5 78.5 56 71.5 Z" fill="#c9445b" stroke={ink} stroke-width="2.3" stroke-linejoin="round" />
						<path d="M59.5 76 Q64 74.5 68.5 76 Q64 78.2 59.5 76 Z" fill="#ff96a8" />
					{/if}
				</g>
				<g class="m-open">
					{#if mood === 'salty'}
						<path d="M55 75 Q64 70 73 75 Q64 79.5 55 75 Z" fill="#c9445b" stroke={ink} stroke-width="2.4" stroke-linejoin="round" />
					{:else if mood === 'shocked'}
						<ellipse cx="64" cy="75" rx="5.6" ry="6.5" fill="#c9445b" stroke={ink} stroke-width="2.4" />
					{:else}
						<path d="M53.5 70.5 Q64 72.5 74.5 70.5 Q72.5 83 64 83 Q55.5 83 53.5 70.5 Z" fill="#c9445b" stroke={ink} stroke-width="2.4" stroke-linejoin="round" />
						<path d="M56.5 72 L71.5 72" stroke="#ffffff" stroke-width="2" stroke-linecap="round" />
						<path d="M58 78.5 Q64 75.8 70 78.5 Q64 82.5 58 78.5 Z" fill="#ff96a8" />
					{/if}
				</g>
			</g>

			<!-- PLAYFUL COMIC EMOTION FX -->
			{#if mood === 'salty'}
				<g class="steam" transform="translate(88, 38)">
					<circle cx="4" cy="8" r="3.5" fill="#ffffff" stroke={ink} stroke-width="1.8" />
					<circle cx="9" cy="4" r="4.5" fill="#ffffff" stroke={ink} stroke-width="1.8" />
					<circle cx="8" cy="7" r="3" fill="#ffffff" />
				</g>
			{:else if mood === 'shocked'}
				<path class="sweat" d="M92 44 C92 44 97 51 97 54.5 A5 5 0 0 1 87 54.5 C87 51 92 44 92 44 Z" fill="#70d8ff" stroke={ink} stroke-width="2" />
			{:else if mood === 'smug'}
				<path class="glint" d="M94 37 L96 42.5 L101.5 44.5 L96 46.5 L94 52 L92 46.5 L86.5 44.5 L92 42.5 Z" fill="#ffd166" stroke={ink} stroke-width="1.5" stroke-linejoin="round" />
			{/if}
		</g>
	</g>
</svg>

<style>
	.pop {
		width: 100%;
		height: 100%;
		overflow: visible;
		display: block;
	}

	/* Snappy broadcast-desk idol groove bob */
	.rig {
		transform-origin: 64px 118px;
		animation: groove 1.9s cubic-bezier(0.36, 0, 0.2, 1) infinite;
	}
	.pop[data-host='reef'] .rig {
		animation-delay: -0.95s;
	}
	@keyframes groove {
		0%,
		100% {
			transform: translateY(0) scaleX(1) scaleY(1);
		}
		50% {
			transform: translateY(-2.8px) scaleX(0.985) scaleY(1.022);
		}
	}

	/* Lively squash-and-stretch while talking */
	.pop.speaking .rig {
		animation: squash-talk 280ms cubic-bezier(0.34, 1.56, 0.64, 1) infinite alternate;
	}
	.pop[data-mood='hyped'].active .rig {
		animation: hyped-bounce 340ms cubic-bezier(0.34, 1.56, 0.64, 1) infinite alternate;
	}
	.pop[data-mood='salty'].active .rig {
		animation: salty-huff 520ms ease-in-out infinite alternate;
	}
	@keyframes squash-talk {
		from {
			transform: translateY(1.2px) scaleX(1.038) scaleY(0.962) rotate(-1.3deg);
		}
		to {
			transform: translateY(-4px) scaleX(0.97) scaleY(1.035) rotate(1.5deg);
		}
	}
	@keyframes hyped-bounce {
		from {
			transform: translateY(1.5px) scaleX(1.045) scaleY(0.955) rotate(-1.8deg);
		}
		to {
			transform: translateY(-5.5px) scaleX(0.965) scaleY(1.042) rotate(1.8deg);
		}
	}
	@keyframes salty-huff {
		from {
			transform: translateY(0) rotate(-0.8deg);
		}
		to {
			transform: translateY(-1.5px) rotate(0.8deg);
		}
	}

	/* Bouncy hood ears / bandana ribbons when on air */
	.pop.active .accent-sway {
		transform-origin: 64px 44px;
		animation: whip 1.3s ease-in-out infinite alternate;
	}
	@keyframes whip {
		from {
			transform: rotate(-2.6deg);
		}
		to {
			transform: rotate(3.4deg);
		}
	}

	/* Pulsing ON-AIR mic LED while speaking */
	.pop.speaking .mic-led {
		animation: led-pulse 420ms ease-in-out infinite alternate;
	}
	@keyframes led-pulse {
		from {
			opacity: 0.45;
		}
		to {
			opacity: 1;
		}
	}

	/* Hype hand gesture pop-in */
	.gesture-pop {
		transform-box: fill-box;
		transform-origin: bottom center;
		animation: gesture-wave 380ms cubic-bezier(0.34, 1.56, 0.64, 1) infinite alternate;
	}
	@keyframes gesture-wave {
		from {
			transform: translateY(2px) rotate(-6deg);
		}
		to {
			transform: translateY(-2.5px) rotate(7deg);
		}
	}

	/* Staggered cartoon blinking */
	.eyes {
		transform-origin: 64px 59px;
		animation: blink 3.8s infinite;
	}
	.pop[data-host='reef'] .eyes {
		animation-delay: -1.9s;
	}
	.pop[data-mood='hyped'] .eyes,
	.pop[data-mood='shocked'] .eyes {
		animation: none;
	}
	@keyframes blink {
		0%,
		92%,
		100% {
			transform: scaleY(1);
		}
		96% {
			transform: scaleY(0.06);
		}
	}

	/* 3-stage natural comic lip-sync */
	.m-mid,
	.m-open {
		opacity: 0;
	}
	.pop.speaking .m-closed {
		animation: lip-c 270ms steps(1) infinite;
	}
	.pop.speaking .m-mid {
		animation: lip-m 270ms steps(1) infinite;
	}
	.pop.speaking .m-open {
		animation: lip-o 270ms steps(1) infinite;
	}
	@keyframes lip-c {
		0%,
		24% {
			opacity: 1;
		}
		25%,
		100% {
			opacity: 0;
		}
	}
	@keyframes lip-m {
		0%,
		24%,
		50%,
		74% {
			opacity: 0;
		}
		25%,
		49%,
		75%,
		100% {
			opacity: 1;
		}
	}
	@keyframes lip-o {
		0%,
		49%,
		75%,
		100% {
			opacity: 0;
		}
		50%,
		74% {
			opacity: 1;
		}
	}

	/* Playful comic emotion FX animations */
	.steam {
		animation: puff 1.25s ease-out infinite;
	}
	@keyframes puff {
		0% {
			transform: translate(88px, 40px) scale(0.75);
			opacity: 0.95;
		}
		70% {
			transform: translate(92px, 31px) scale(1.1);
			opacity: 0.85;
		}
		100% {
			transform: translate(95px, 25px) scale(1.22);
			opacity: 0;
		}
	}
	.sweat {
		animation: drip 1.25s ease-in-out infinite;
	}
	@keyframes drip {
		0% {
			transform: translateY(-3px) scale(0.9);
			opacity: 0.5;
		}
		55% {
			transform: translateY(3px) scale(1.06);
			opacity: 1;
		}
		100% {
			transform: translateY(8px) scale(0.85);
			opacity: 0.25;
		}
	}
	.glint,
	.burst {
		transform-box: fill-box;
		transform-origin: center;
		animation: pop-glint 850ms ease-in-out infinite alternate;
	}
	@keyframes pop-glint {
		from {
			transform: scale(0.88) rotate(-6deg);
			opacity: 0.78;
		}
		to {
			transform: scale(1.1) rotate(6deg);
			opacity: 1;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.rig,
		.accent-sway,
		.eyes,
		.m-closed,
		.m-mid,
		.m-open,
		.mic-led,
		.gesture-pop,
		.steam,
		.sweat,
		.glint,
		.burst {
			animation: none !important;
		}
	}
</style>
