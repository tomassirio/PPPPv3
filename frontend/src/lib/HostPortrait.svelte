<script lang="ts">
	// Lovable Saturday-Morning Cartoon / Comic Pop (Splatoon 1 & 2) animated broadcast portraits
	// for Cinder (Magma) and Reef (Aqua). Warm colored ink outlines, halftone ink-splatter
	// backdrops, big glossy eyes, playful expressions, and snappy squash-and-stretch animations.
	import { hostName, type Host, type Mood } from './report.ts';

	let {
		host,
		mood,
		active,
		speaking
	}: { host: Host; mood: Mood; active: boolean; speaking: boolean } = $props();

	const ink = $derived(host === 'cinder' ? '#2c1721' : '#10263d');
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
		<!-- Crisp Splatoon die-cut white sticker border + depth shadow -->
		<filter id="pop-sticker-{host}" x="-18%" y="-14%" width="136%" height="132%">
			<feMorphology in="SourceAlpha" result="dilated" operator="dilate" radius="2.6" />
			<feFlood flood-color="#fff8ee" flood-opacity="0.92" result="borderColor" />
			<feComposite in="borderColor" in2="dilated" operator="in" result="whiteBorder" />
			<feDropShadow dx="0" dy="4" stdDeviation="3.5" flood-color="#050810" flood-opacity="0.5" />
			<feMerge>
				<feMergeNode in="whiteBorder" />
				<feMergeNode in="SourceGraphic" />
			</feMerge>
		</filter>
		<!-- Comic halftone dot pattern -->
		<pattern id="dots-{host}" width="7" height="7" patternUnits="userSpaceOnUse" patternTransform="rotate(20)">
			<circle cx="3.5" cy="3.5" r="1.35" fill={host === 'cinder' ? '#ff7d54' : '#4cc9ff'} opacity="0.24" />
		</pattern>
		<linearGradient id="cinder-hood" x1="0" y1="0" x2="0.4" y2="1">
			<stop offset="0%" stop-color="#ff7a52" />
			<stop offset="100%" stop-color="#e04328" />
		</linearGradient>
		<linearGradient id="reef-cap" x1="0" y1="0" x2="0.4" y2="1">
			<stop offset="0%" stop-color="#52ceff" />
			<stop offset="100%" stop-color="#197cc4" />
		</linearGradient>
		<linearGradient id="eye-cinder" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0%" stop-color="#ff7a45" />
			<stop offset="100%" stop-color="#b8293d" />
		</linearGradient>
		<linearGradient id="eye-reef" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0%" stop-color="#4fd6ff" />
			<stop offset="100%" stop-color="#125ca1" />
		</linearGradient>
	</defs>

	<!-- Playful ink-splatter sticker backdrop -->
	<g class="splat" aria-hidden="true">
		{#if host === 'cinder'}
			<path
				d="M23 45 C16 34 27 19 41 24 C50 12 69 12 78 23 C92 16 108 26 103 41 C115 50 114 69 102 78 C108 92 94 107 80 102 C71 114 51 114 43 101 C28 106 16 92 22 77 C12 68 13 52 23 45 Z"
				fill="#ff6f47"
				opacity="0.2"
			/>
			<circle cx="109" cy="26" r="4.8" fill="#ff845e" opacity="0.55" />
			<circle cx="18" cy="84" r="3.8" fill="#ffd166" opacity="0.65" />
			<circle cx="64" cy="64" r="49" fill="url(#dots-cinder)" />
		{:else}
			<path
				d="M25 39 C17 26 33 14 47 21 C57 11 78 14 84 26 C100 21 113 36 105 51 C117 61 112 81 97 86 C101 100 85 112 72 103 C60 115 40 111 36 96 C21 98 11 82 20 68 C11 56 15 44 25 39 Z"
				fill="#38c2ff"
				opacity="0.2"
			/>
			<circle cx="19" cy="27" r="4.8" fill="#52ceff" opacity="0.55" />
			<circle cx="110" cy="83" r="3.8" fill="#ffd166" opacity="0.65" />
			<circle cx="64" cy="64" r="49" fill="url(#dots-reef)" />
		{/if}
	</g>

	<!-- Active comic emotion VFX -->
	{#if active}
		<g class="burst" aria-hidden="true">
			{#if mood === 'hyped'}
				<path d="M21 17 L23.5 23.5 L30 26 L23.5 28.5 L21 35 L18.5 28.5 L12 26 L18.5 23.5 Z" fill="#ffd166" />
				<path d="M107 16 L109 21 L114 23 L109 25 L107 30 L105 25 L100 23 L105 21 Z" fill={host === 'cinder' ? '#ff9f7a' : '#7ae0ff'} />
				<circle cx="16" cy="54" r="2.6" fill="#ffd166" />
				<circle cx="113" cy="50" r="2.4" fill="#ffffff" opacity="0.8" />
			{:else if mood === 'salty'}
				<g transform="translate(97, 16)">
					<path d="M0 4 Q4 4 4 0 M10 0 Q10 4 14 4 M0 10 Q4 10 4 14 M10 14 Q10 10 14 10" fill="none" stroke="#ff5e5e" stroke-width="2.6" stroke-linecap="round" />
				</g>
			{:else if mood === 'shocked'}
				<path d="M16 22 L25 28 M12 34 L22 36" stroke="#ffd166" stroke-width="2.6" stroke-linecap="round" />
				<path d="M112 22 L103 28 M116 34 L106 36" stroke="#ffd166" stroke-width="2.6" stroke-linecap="round" />
			{:else if mood === 'smug'}
				<path
					d="M104 30 L104 19 L113 17 L113 27"
					fill="none"
					stroke={host === 'cinder' ? '#ff9f7a' : '#7ae0ff'}
					stroke-width="2.4"
					stroke-linecap="round"
					stroke-linejoin="round"
				/>
				<circle cx="101.5" cy="30.5" r="2.6" fill={host === 'cinder' ? '#ff9f7a' : '#7ae0ff'} />
				<circle cx="110.5" cy="28" r="2.6" fill={host === 'cinder' ? '#ff9f7a' : '#7ae0ff'} />
			{/if}
		</g>
	{/if}

	<!-- Character rig with snappy Splatoon idol groove, die-cut sticker outline & squash-and-stretch -->
	<g class="rig" filter="url(#pop-sticker-{host})">
		{#if host === 'cinder'}
			<!-- Cozy popped-collar Magma studio hoodie -->
			<path
				d="M25 123 C28 95 42 87 64 87 C86 87 100 95 103 123 Z"
				fill="url(#cinder-hood)"
				stroke={ink}
				stroke-width="3.2"
				stroke-linejoin="round"
			/>
			<!-- Warm cream inner tee & rounded studio collar -->
			<path d="M47 90 Q64 103 81 90 L77 123 L51 123 Z" fill="#fff5eb" stroke={ink} stroke-width="2.6" stroke-linejoin="round" />
			<!-- Cute Magma ember-star pin on tee -->
			<path d="M64 101 L66.3 106 L71.5 106.5 L67.6 110 L68.8 115 L64 112.2 L59.2 115 L60.4 110 L56.5 106.5 L61.7 106 Z" fill="#ffd166" stroke={ink} stroke-width="1.8" stroke-linejoin="round" />
			<!-- Soft rolled hoodie rim -->
			<path d="M36 92 Q64 106 92 92 Q83 84 64 87 Q45 84 36 92 Z" fill="#ff8f6b" stroke={ink} stroke-width="2.8" stroke-linejoin="round" />

			<!-- Neck -->
			<rect x="56" y="79" width="16" height="13" rx="6" fill="#f3be96" stroke={ink} stroke-width="2.6" />

			<!-- Head group -->
			<g class="head">
				<!-- Cute rounded playful Magma hood ears (fox/cat silhouette!) -->
				<g class="accent-sway">
					<path d="M31 46 C22 30 22 18 33 17 C42 16 49 25 53 31 Z" fill="url(#cinder-hood)" stroke={ink} stroke-width="3.2" stroke-linejoin="round" />
					<path d="M97 46 C106 30 106 18 95 17 C86 16 79 25 75 31 Z" fill="url(#cinder-hood)" stroke={ink} stroke-width="3.2" stroke-linejoin="round" />
					<!-- Soft warm peach inner-ear accents -->
					<path d="M32 37 C28 29 29 24 34 23 C38 23 42 27 45 31 Z" fill="#ffb899" />
					<path d="M96 37 C100 29 99 24 94 23 C90 23 86 27 83 31 Z" fill="#ffb899" />
				</g>

				<!-- Rounded cozy hood dome -->
				<path
					d="M27 57 C27 32 42 21 64 21 C86 21 101 32 101 57 C101 77 87 88 64 88 C41 88 27 77 27 57 Z"
					fill="url(#cinder-hood)"
					stroke={ink}
					stroke-width="3.2"
				/>
				<!-- Playful gold Magma visor-crest badge on hood forehead -->
				<path d="M51 31 Q64 25 77 31 L73 36 Q64 32 55 36 Z" fill="#ffd166" stroke={ink} stroke-width="2.2" stroke-linejoin="round" />

				<!-- Soft rounded face -->
				<path
					d="M36 57 C36 40 47 34 64 34 C81 34 92 40 92 57 C92 75 80 86 64 86 C48 86 36 75 36 57 Z"
					fill="#ffe0c2"
					stroke={ink}
					stroke-width="2.8"
				/>
				<!-- Gentle warm chin shade -->
				<path d="M43 76 Q64 85 85 76 Q77 85 64 85 Q51 85 43 76 Z" fill="#f5c39c" />

				<!-- Soft wavy chestnut-auburn bangs with cute side swoop -->
				<path
					d="M35 55 C36 39 48 33 64 33 C80 33 92 39 93 55 C87 48 81 46 76 52 C71 44 62 43 56 51 C50 44 42 46 35 55 Z"
					fill="#692d2b"
					stroke={ink}
					stroke-width="2.6"
					stroke-linejoin="round"
				/>
				<!-- Glossy hair highlight arc -->
				<path d="M48 39 Q56 36 63 39" fill="none" stroke="#a65249" stroke-width="2.4" stroke-linecap="round" />

				<!-- Cute rounded broadcast mic -->
				<g class="prop">
					<line x1="97" y1="101" x2="87" y2="85" stroke="#393545" stroke-width="5.2" stroke-linecap="round" />
					<circle cx="85" cy="81" r="7.2" fill="#ff7a52" stroke={ink} stroke-width="2.8" />
					<path d="M81 78.5 Q85 76 89 78.5" fill="none" stroke="#fff0e3" stroke-width="2" stroke-linecap="round" />
				</g>
			</g>
		{:else}
			<!-- Reef: Bouncy curved Aqua bandana ribbons -->
			<g class="accent-sway">
				<path d="M88 43 Q110 33 116 47 Q105 55 90 49 Z" fill="#1878bf" stroke={ink} stroke-width="3" stroke-linejoin="round" />
				<path d="M89 49 Q112 54 112 67 Q100 63 88 56 Z" fill="#52ceff" stroke={ink} stroke-width="3" stroke-linejoin="round" />
				<path d="M96 44 Q103 43 109 46" fill="none" stroke="#b3ebff" stroke-width="2.2" stroke-linecap="round" />
			</g>

			<!-- Iconic Team Aqua open navy vest over blue-and-white horizontal sailor stripes! -->
			<path
				d="M25 123 C28 95 42 87 64 87 C86 87 100 95 103 123 Z"
				fill="#145896"
				stroke={ink}
				stroke-width="3.2"
				stroke-linejoin="round"
			/>
			<!-- Striped sailor tee in the center -->
			<path d="M45 90 L83 90 L79 123 L49 123 Z" fill="#f7fbff" stroke={ink} stroke-width="2.6" stroke-linejoin="round" />
			<line x1="48" y1="99" x2="80" y2="99" stroke="#269be8" stroke-width="4.2" />
			<line x1="49" y1="109" x2="79" y2="109" stroke="#269be8" stroke-width="4.2" />
			<line x1="50" y1="119" x2="78" y2="119" stroke="#269be8" stroke-width="4.2" />
			<!-- Open Aqua vest lapels + chunky golden anchor pin -->
			<path d="M35 90 L47 84 L51 123 L32 123 Z" fill="url(#reef-cap)" stroke={ink} stroke-width="2.8" stroke-linejoin="round" />
			<path d="M93 90 L81 84 L77 123 L96 123 Z" fill="url(#reef-cap)" stroke={ink} stroke-width="2.8" stroke-linejoin="round" />
			<!-- Golden anchor medallion on chest -->
			<g transform="translate(64, 106)">
				<circle cx="0" cy="0" r="6.5" fill="#103861" stroke="#ffd166" stroke-width="2" />
				<path d="M0 -3.5 L0 3.5 M-2.5 -1.5 L2.5 -1.5 M-3.5 1.5 Q0 5 3.5 1.5" fill="none" stroke="#ffd166" stroke-width="1.8" stroke-linecap="round" />
			</g>

			<!-- Neck -->
			<rect x="56" y="79" width="16" height="13" rx="6" fill="#efb991" stroke={ink} stroke-width="2.6" />

			<!-- Head group -->
			<g class="head">
				<!-- Cute glossy ocean-blue studio headphones with sunny yellow cushions -->
				<rect x="26" y="51" width="12" height="22" rx="6" fill="#52ceff" stroke={ink} stroke-width="3" />
				<rect x="90" y="51" width="12" height="22" rx="6" fill="#52ceff" stroke={ink} stroke-width="3" />
				<rect x="33" y="55" width="4.5" height="14" rx="2.2" fill="#ffd166" />
				<rect x="90.5" y="55" width="4.5" height="14" rx="2.2" fill="#ffd166" />

				<!-- Soft rounded face -->
				<path
					d="M36 56 C36 39 47 32 64 32 C81 32 92 39 92 56 C92 75 80 86 64 86 C48 86 36 75 36 56 Z"
					fill="#ffe0c2"
					stroke={ink}
					stroke-width="2.8"
				/>
				<!-- Gentle warm chin shade -->
				<path d="M43 76 Q64 85 85 76 Q77 85 64 85 Q51 85 43 76 Z" fill="#f2be96" />

				<!-- Soft ocean-teal hair bangs -->
				<path
					d="M34 54 C35 39 47 34 64 34 C81 34 93 39 94 54 C87 47 81 46 76 52 C70 43 60 44 54 52 C48 45 41 47 34 54 Z"
					fill="#133d63"
					stroke={ink}
					stroke-width="2.6"
					stroke-linejoin="round"
				/>
				<path d="M51 39 Q60 36 68 39" fill="none" stroke="#3d86bf" stroke-width="2.4" stroke-linecap="round" />

				<!-- Playful curling ocean-wave / shark-fin crest atop his Aqua bandana! -->
				<g class="accent-sway">
					<path
						d="M52 21 C56 8 74 7 78 19 C71 16 66 19 64 22 Z"
						fill="#52ceff"
						stroke={ink}
						stroke-width="3"
						stroke-linejoin="round"
					/>
					<path d="M58 17 Q65 11 72 15" fill="none" stroke="#e6f9ff" stroke-width="2.2" stroke-linecap="round" />
				</g>

				<!-- Iconic Team Aqua pirate bandana with bold white "A" + wave emblem -->
				<path
					d="M31 45 C33 23 48 18 65 19 C82 20 95 27 96 45 C82 39 46 39 31 45 Z"
					fill="url(#reef-cap)"
					stroke={ink}
					stroke-width="3.2"
					stroke-linejoin="round"
				/>
				<!-- Crisp white bandana trim + bold stylized Team Aqua "A" emblem -->
				<path d="M35 40 Q64 35 93 40" fill="none" stroke="#f7fbff" stroke-width="3.2" stroke-linecap="round" />
				<path d="M57 34 L64 22 L71 34 M59.5 30 L68.5 30" fill="none" stroke="#ffd166" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" />

				<!-- Sleek boom headset mic -->
				<g class="prop">
					<path d="M91 66 Q88 79 74 78" fill="none" stroke="#243a52" stroke-width="3.2" stroke-linecap="round" />
					<circle cx="73" cy="78" r="4" fill="#ffd166" stroke={ink} stroke-width="2" />
				</g>
			</g>
		{/if}

		<!-- Warm, lovable cartoon face layer -->
		<g class="head face-layer">
			<!-- Soft rosy cheeks (extra puffy when salty!) -->
			<ellipse
				cx="44"
				cy="68"
				rx={mood === 'salty' ? 6.5 : 5.5}
				ry={mood === 'salty' ? 4 : 3}
				fill="#ff8585"
				opacity={mood === 'hyped' || mood === 'salty' ? '0.58' : '0.42'}
			/>
			<ellipse
				cx="84"
				cy="68"
				rx={mood === 'salty' ? 6.5 : 5.5}
				ry={mood === 'salty' ? 4 : 3}
				fill="#ff8585"
				opacity={mood === 'hyped' || mood === 'salty' ? '0.58' : '0.42'}
			/>

			<!-- EYES (big, glossy, friendly cartoon eyes + natural blink) -->
			<g class="eyes">
				{#if mood === 'hyped'}
					<!-- Joyful bright curved ^ ^ eyes with tiny sparkles -->
					<path d="M44 61 Q51 51 58 61" fill="none" stroke={ink} stroke-width="3.4" stroke-linecap="round" />
					<path d="M70 61 Q77 51 84 61" fill="none" stroke={ink} stroke-width="3.4" stroke-linecap="round" />
					<circle cx="51" cy="52" r="2" fill="#ffd166" />
					<circle cx="77" cy="52" r="2" fill="#ffd166" />
				{:else if mood === 'shocked'}
					<!-- Cute wide startled eyes -->
					<circle cx="51" cy="59" r="6.8" fill="#ffffff" stroke={ink} stroke-width="2.6" />
					<circle cx="77" cy="59" r="6.2" fill="#ffffff" stroke={ink} stroke-width="2.6" />
					<circle cx="51.5" cy="59" r="2.6" fill={ink} />
					<circle cx="76.5" cy="59" r="2.4" fill={ink} />
					<circle cx="50" cy="57.5" r="1.2" fill="#ffffff" />
					<circle cx="75" cy="57.5" r="1.1" fill="#ffffff" />
				{:else if mood === 'salty'}
					<!-- Cute pouting side-eye glance -->
					<ellipse cx="51" cy="59.5" rx="5.8" ry="5.2" fill="#ffffff" stroke={ink} stroke-width="2.4" />
					<ellipse cx="77" cy="59.5" rx="5.8" ry="5.2" fill="#ffffff" stroke={ink} stroke-width="2.4" />
					<circle cx={host === 'cinder' ? 53.5 : 48.5} cy="60" r="3.2" fill="url(#eye-{host})" />
					<circle cx={host === 'cinder' ? 79.5 : 74.5} cy="60" r="3.2" fill="url(#eye-{host})" />
					<circle cx={host === 'cinder' ? 53.5 : 48.5} cy="60" r="1.5" fill={ink} />
					<circle cx={host === 'cinder' ? 79.5 : 74.5} cy="60" r="1.5" fill={ink} />
					<circle cx={host === 'cinder' ? 52.3 : 47.3} cy="58.6" r="1.3" fill="#ffffff" />
					<circle cx={host === 'cinder' ? 78.3 : 73.3} cy="58.6" r="1.3" fill="#ffffff" />
				{:else if mood === 'smug'}
					<!-- Playful teasing half-lidded eyes -->
					<ellipse cx="51" cy="59.5" rx="6" ry="5.5" fill="#ffffff" stroke={ink} stroke-width="2.4" />
					<ellipse cx="77" cy="59.5" rx="6" ry="5.5" fill="#ffffff" stroke={ink} stroke-width="2.4" />
					<circle cx="52" cy="60.5" r="3.6" fill="url(#eye-{host})" />
					<circle cx="78" cy="60.5" r="3.6" fill="url(#eye-{host})" />
					<circle cx="52" cy="60.5" r="1.7" fill={ink} />
					<circle cx="78" cy="60.5" r="1.7" fill={ink} />
					<circle cx="50.4" cy="58.6" r="1.6" fill="#ffffff" />
					<circle cx="76.4" cy="58.6" r="1.6" fill="#ffffff" />
					<!-- Soft playful upper lids -->
					<path d="M44 55.5 Q51 58 58 56.5" fill="none" stroke={ink} stroke-width="2.8" stroke-linecap="round" />
					<path d="M70 56.5 Q77 58 84 55.5" fill="none" stroke={ink} stroke-width="2.8" stroke-linecap="round" />
				{:else}
					<!-- Big warm glossy Splatoon-cartoon eyes -->
					<ellipse cx="51" cy="59" rx="6.2" ry="6.8" fill="#ffffff" stroke={ink} stroke-width="2.5" />
					<ellipse cx="77" cy="59" rx="6.2" ry="6.8" fill="#ffffff" stroke={ink} stroke-width="2.5" />
					<ellipse cx="51.5" cy="60" rx="4.2" ry="4.8" fill="url(#eye-{host})" />
					<ellipse cx="76.5" cy="60" rx="4.2" ry="4.8" fill="url(#eye-{host})" />
					<circle cx="51.5" cy="60.2" r="2.1" fill={ink} />
					<circle cx="76.5" cy="60.2" r="2.1" fill={ink} />
					<!-- Big friendly double catchlights -->
					<circle cx="49.5" cy="57.2" r="2.2" fill="#ffffff" />
					<circle cx="74.5" cy="57.2" r="2.2" fill="#ffffff" />
					<circle cx="53.5" cy="62.2" r="1" fill="#ffffff" />
					<circle cx="78.5" cy="62.2" r="1" fill="#ffffff" />
				{/if}
			</g>

			<!-- EXPRESSIVE EYEBROWS -->
			{#if mood === 'salty'}
				<path d="M44 50.5 L57 54" stroke={ink} stroke-width="3" stroke-linecap="round" />
				<path d="M84 50.5 L71 54" stroke={ink} stroke-width="3" stroke-linecap="round" />
			{:else if mood === 'smug'}
				<path d="M45 51 Q51 49.5 57 51.5" fill="none" stroke={ink} stroke-width="2.8" stroke-linecap="round" />
				<path d="M71 49 Q77 45 84 49" fill="none" stroke={ink} stroke-width="2.8" stroke-linecap="round" />
			{:else if mood === 'shocked'}
				<path d="M44 47.5 Q51 43.5 57 47.5" fill="none" stroke={ink} stroke-width="2.6" stroke-linecap="round" />
				<path d="M71 47.5 Q77 43.5 84 47.5" fill="none" stroke={ink} stroke-width="2.6" stroke-linecap="round" />
			{:else if mood === 'hyped'}
				<path d="M44 48 Q51 44.5 57 48" fill="none" stroke={ink} stroke-width="2.8" stroke-linecap="round" />
				<path d="M71 48 Q77 44.5 84 48" fill="none" stroke={ink} stroke-width="2.8" stroke-linecap="round" />
			{:else}
				<path d="M45 49.5 Q51 47 57 49.5" fill="none" stroke={ink} stroke-width="2.6" stroke-linecap="round" />
				<path d="M71 49.5 Q77 47 83 49.5" fill="none" stroke={ink} stroke-width="2.6" stroke-linecap="round" />
			{/if}

			<!-- FRIENDLY, EXPRESSIVE MOUTH (with snappy lip-sync) -->
			<g class="mouth">
				<g class="m-closed">
					{#if mood === 'salty'}
						<!-- Adorable puffed-cheek cartoon pout! -->
						<path d="M56 74.5 Q60 71.5 64 74 Q68 71.5 72 74.5" fill="none" stroke={ink} stroke-width="2.8" stroke-linecap="round" />
						<path d="M53 71 Q51 74 53 77 M75 71 Q77 74 75 77" fill="none" stroke="#e59a78" stroke-width="1.8" stroke-linecap="round" />
					{:else if mood === 'shocked'}
						<!-- Cute surprised round "o" -->
						<ellipse cx="64" cy="74.5" rx="4.6" ry="5.5" fill="#c94b5e" stroke={ink} stroke-width="2.5" />
					{:else if mood === 'smug'}
						<!-- Playful cheeky cat-grin / smirk -->
						<path d="M55 72.5 Q64 77.5 74 70.5" fill="none" stroke={ink} stroke-width="2.8" stroke-linecap="round" />
					{:else if mood === 'hyped'}
						<!-- Big joyful open cartoon laugh -->
						<path d="M53 70 Q64 72 75 70 Q73 83 64 83 Q55 83 53 70 Z" fill="#c94b5e" stroke={ink} stroke-width="2.5" stroke-linejoin="round" />
						<path d="M58 78.5 Q64 75.5 70 78.5 Q64 82.5 58 78.5 Z" fill="#ff96a8" />
					{:else}
						<!-- Warm cheerful smile -->
						<path d="M55 71.5 Q64 78.5 73 71.5" fill="none" stroke={ink} stroke-width="2.8" stroke-linecap="round" />
					{/if}
				</g>
				<g class="m-open">
					{#if mood === 'salty'}
						<path d="M55 75 Q64 70 73 75 Q64 79 55 75 Z" fill="#c94b5e" stroke={ink} stroke-width="2.5" stroke-linejoin="round" />
					{:else if mood === 'shocked'}
						<ellipse cx="64" cy="75" rx="5.5" ry="6.4" fill="#c94b5e" stroke={ink} stroke-width="2.5" />
					{:else}
						<path d="M54 70.5 Q64 72.5 74 70.5 Q72 82.5 64 82.5 Q56 82.5 54 70.5 Z" fill="#c94b5e" stroke={ink} stroke-width="2.5" stroke-linejoin="round" />
						<path d="M58 78 Q64 75.5 70 78 Q64 82 58 78 Z" fill="#ff96a8" />
					{/if}
				</g>
			</g>

			<!-- PLAYFUL COMIC EMOTION FX -->
			{#if mood === 'salty'}
				<!-- Cute cartoon steam puff instead of harsh anger vein -->
				<g class="steam" transform="translate(88, 38)">
					<circle cx="4" cy="8" r="3.5" fill="#ffffff" stroke={ink} stroke-width="1.8" />
					<circle cx="9" cy="4" r="4.5" fill="#ffffff" stroke={ink} stroke-width="1.8" />
					<circle cx="8" cy="7" r="3" fill="#ffffff" />
				</g>
			{:else if mood === 'shocked'}
				<!-- Cute cartoon sweatdrop -->
				<path class="sweat" d="M92 44 C92 44 97 51 97 54.5 A5 5 0 0 1 87 54.5 C87 51 92 44 92 44 Z" fill="#70d8ff" stroke={ink} stroke-width="2" />
			{:else if mood === 'smug'}
				<!-- Twinkling comic glint star -->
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

	/* Snappy idol-desk groove bob (Splatoon news vibe!) */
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
			transform: translateY(-2.5px) scaleX(0.985) scaleY(1.02);
		}
	}

	/* Punchy squash-and-stretch while talking */
	.pop.speaking .rig {
		animation: squash-talk 300ms cubic-bezier(0.34, 1.56, 0.64, 1) infinite alternate;
	}
	@keyframes squash-talk {
		from {
			transform: translateY(1px) scaleX(1.035) scaleY(0.965) rotate(-1.2deg);
		}
		to {
			transform: translateY(-3.8px) scaleX(0.972) scaleY(1.032) rotate(1.4deg);
		}
	}

	/* Bouncy hood ears / bandana ribbons when on air */
	.pop.active .accent-sway {
		transform-origin: 64px 44px;
		animation: whip 1.4s ease-in-out infinite alternate;
	}
	@keyframes whip {
		from {
			transform: rotate(-2.2deg);
		}
		to {
			transform: rotate(3deg);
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

	/* Fast comic lip-sync */
	.m-open {
		opacity: 0;
	}
	.pop.speaking .m-closed {
		animation: lip-closed 190ms steps(1) infinite;
	}
	.pop.speaking .m-open {
		animation: lip-open 190ms steps(1) infinite;
	}
	@keyframes lip-closed {
		0%,
		49% {
			opacity: 0;
		}
		50%,
		100% {
			opacity: 1;
		}
	}
	@keyframes lip-open {
		0%,
		49% {
			opacity: 1;
		}
		50%,
		100% {
			opacity: 0;
		}
	}

	/* Playful comic emotion FX animations */
	.steam {
		animation: puff 1.3s ease-out infinite;
	}
	@keyframes puff {
		0% {
			transform: translate(88px, 40px) scale(0.75);
			opacity: 0.95;
		}
		70% {
			transform: translate(92px, 31px) scale(1.08);
			opacity: 0.85;
		}
		100% {
			transform: translate(95px, 26px) scale(1.2);
			opacity: 0;
		}
	}
	.sweat {
		animation: drip 1.3s ease-in-out infinite;
	}
	@keyframes drip {
		0% {
			transform: translateY(-3px) scale(0.9);
			opacity: 0.5;
		}
		55% {
			transform: translateY(3px) scale(1.05);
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
		animation: pop-glint 900ms ease-in-out infinite alternate;
	}
	@keyframes pop-glint {
		from {
			transform: scale(0.86) rotate(-7deg);
			opacity: 0.72;
		}
		to {
			transform: scale(1.12) rotate(7deg);
			opacity: 1;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.rig,
		.accent-sway,
		.eyes,
		.m-closed,
		.m-open,
		.steam,
		.sweat,
		.glint,
		.burst {
			animation: none !important;
		}
	}
</style>

