<script lang="ts">
	// Studio-grade full-body Splatoon 1 & 2 comic-pop presenters for the Season Finale stage.
	// Cinder (Magma) and Reef (Aqua) stand in dynamic 3/4 contrapposto stances with die-cut
	// sticker outlines, halftone ink-splatter backdrops, cel-shaded streetwear, chunky high-top
	// sneakers, glossy white-sclera eyes, expressive comic VFX, and multi-part idle/talk animation.
	import type { Host, Mood } from './report.ts';

	let {
		host,
		mood = 'happy',
		active = false,
		speaking = false,
		singing = false,
		singLevel = 1
	}: {
		host: Host;
		mood?: Mood;
		active?: boolean;
		speaking?: boolean;
		singing?: boolean;
		singLevel?: number;
	} = $props();

	const ink = $derived(host === 'cinder' ? '#24111c' : '#0c1f36');
</script>

<svg
	class="full-host {host}"
	class:active
	class:speaking
	class:salty={mood === 'salty'}
	class:hyped={mood === 'hyped'}
	class:shocked={mood === 'shocked'}
	viewBox="0 0 210 280"
	aria-hidden="true"
>
	<defs>
		<!-- Crisp Splatoon die-cut white sticker border + soft stage drop shadow -->
		<filter id="fb-sticker-{host}" x="-18%" y="-12%" width="136%" height="128%">
			<feMorphology in="SourceAlpha" result="dilated" operator="dilate" radius="3.4" />
			<feFlood flood-color="#fff8ee" flood-opacity="0.92" result="borderColor" />
			<feComposite in="borderColor" in2="dilated" operator="in" result="whiteBorder" />
			<feDropShadow dx="0" dy="6" stdDeviation="5" flood-color="#050810" flood-opacity="0.55" />
			<feMerge>
				<feMergeNode in="whiteBorder" />
				<feMergeNode in="SourceGraphic" />
			</feMerge>
		</filter>

		<!-- Comic halftone dot pattern -->
		<pattern
			id="fb-dots-{host}"
			width="8"
			height="8"
			patternUnits="userSpaceOnUse"
			patternTransform="rotate(18)"
		>
			<circle
				cx="4"
				cy="4"
				r="1.5"
				fill={host === 'cinder' ? '#ff7a4d' : '#42ccff'}
				opacity="0.28"
			/>
		</pattern>

		<!-- Stage spotlight -->
		<radialGradient id="fb-spot-{host}" cx="50%" cy="50%" r="52%">
			{#if host === 'cinder'}
				<stop offset="0%" stop-color="#ff8c42" stop-opacity="0.34" />
				<stop offset="62%" stop-color="#ff5a36" stop-opacity="0.1" />
				<stop offset="100%" stop-color="#ff5a36" stop-opacity="0" />
			{:else}
				<stop offset="0%" stop-color="#38d6ff" stop-opacity="0.34" />
				<stop offset="62%" stop-color="#0284c7" stop-opacity="0.1" />
				<stop offset="100%" stop-color="#0284c7" stop-opacity="0" />
			{/if}
		</radialGradient>

		<!-- Skin gradient -->
		<linearGradient id="fb-skin-{host}" x1="0" y1="0" x2="0.25" y2="1">
			<stop offset="0%" stop-color="#ffe7d0" />
			<stop offset="78%" stop-color="#ffd7b4" />
			<stop offset="100%" stop-color="#f2ba91" />
		</linearGradient>

		<!-- Cinder gradients -->
		<linearGradient id="fb-cinder-hood" x1="0" y1="0" x2="0.3" y2="1">
			<stop offset="0%" stop-color="#ff784f" />
			<stop offset="55%" stop-color="#e83f2a" />
			<stop offset="100%" stop-color="#b82328" />
		</linearGradient>
		<linearGradient id="fb-cinder-hair" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0%" stop-color="#8c3239" />
			<stop offset="100%" stop-color="#4e1925" />
		</linearGradient>
		<linearGradient id="fb-cinder-shoe" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0%" stop-color="#ff5b3e" />
			<stop offset="100%" stop-color="#b81f29" />
		</linearGradient>
		<linearGradient id="fb-eye-cinder" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0%" stop-color="#ff8c42" />
			<stop offset="58%" stop-color="#d62d3e" />
			<stop offset="100%" stop-color="#6e1329" />
		</linearGradient>

		<!-- Reef gradients -->
		<linearGradient id="fb-reef-vest" x1="0" y1="0" x2="0.3" y2="1">
			<stop offset="0%" stop-color="#2185d0" />
			<stop offset="55%" stop-color="#115394" />
			<stop offset="100%" stop-color="#0b3566" />
		</linearGradient>
		<linearGradient id="fb-reef-cap" x1="0" y1="0" x2="0.3" y2="1">
			<stop offset="0%" stop-color="#56d2ff" />
			<stop offset="55%" stop-color="#1c84cf" />
			<stop offset="100%" stop-color="#10528f" />
		</linearGradient>
		<linearGradient id="fb-reef-hair" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0%" stop-color="#1d5685" />
			<stop offset="100%" stop-color="#0d2a47" />
		</linearGradient>
		<linearGradient id="fb-eye-reef" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0%" stop-color="#5be0ff" />
			<stop offset="58%" stop-color="#1272bd" />
			<stop offset="100%" stop-color="#0a2e5c" />
		</linearGradient>

		<!-- Metallic gold gradient -->
		<linearGradient id="fb-gold" x1="0" y1="0" x2="1" y2="1">
			<stop offset="0%" stop-color="#fff0a6" />
			<stop offset="50%" stop-color="#ffd152" />
			<stop offset="100%" stop-color="#d4891c" />
		</linearGradient>
	</defs>

	<!-- Stage spotlight + halftone comic splatter backdrop -->
	<ellipse cx="105" cy="148" rx="92" ry="110" fill="url(#fb-spot-{host})" />
	<g class="splat" aria-hidden="true">
		{#if host === 'cinder'}
			<path
				d="M34 116 C22 92 42 64 68 70 C82 46 122 44 138 68 C166 56 188 82 176 112 C194 134 186 172 160 184 C168 210 140 232 114 222 C96 242 58 238 48 214 C22 216 14 186 28 162 C14 146 20 126 34 116 Z"
				fill="#ff6a3d"
				opacity="0.16"
			/>
			<circle cx="105" cy="144" r="78" fill="url(#fb-dots-cinder)" />
			<circle cx="176" cy="58" r="5.5" fill="#ff895c" opacity="0.55" />
			<circle cx="28" cy="196" r="4.5" fill="#ffd166" opacity="0.65" />
		{:else}
			<path
				d="M36 110 C22 86 48 60 74 68 C90 44 130 48 142 74 C170 64 190 92 176 122 C192 144 180 182 154 190 C160 216 130 236 106 222 C86 242 48 234 42 208 C18 208 12 178 28 156 C16 138 22 120 36 110 Z"
				fill="#32c5ff"
				opacity="0.16"
			/>
			<circle cx="105" cy="144" r="78" fill="url(#fb-dots-reef)" />
			<circle cx="32" cy="58" r="5.5" fill="#52ceff" opacity="0.55" />
			<circle cx="180" cy="196" r="4.5" fill="#ffd166" opacity="0.65" />
		{/if}
	</g>

	<!-- Grounded stage shadow -->
	<ellipse cx="105" cy="262" rx="56" ry="9" fill="#050810" opacity="0.56" />
	<ellipse
		cx="105"
		cy="262"
		rx="42"
		ry="5"
		fill={host === 'cinder' ? '#ff6f47' : '#38c8ff'}
		opacity="0.18"
	/>

	<!-- Main animated character rig with die-cut sticker outline -->
	<g class="character" filter="url(#fb-sticker-{host})">
		{#if host === 'cinder'}
			<!-- ==================== CINDER (TEAM MAGMA) ==================== -->

			<!-- Flowing back auburn hair peeking below hood -->
			<path
				d="M64 84 C52 110 50 132 58 144 L152 144 C158 130 156 108 144 84 Z"
				fill="url(#fb-cinder-hair)"
				stroke={ink}
				stroke-width="3.6"
				stroke-linejoin="round"
			/>

			<!-- LEGS (3/4 contrapposto stance) -->
			<!-- Left leg (weight-bearing, slightly forward) -->
			<path
				d="M78 194 L72 232 L92 232 L97 194 Z"
				fill="url(#fb-skin-cinder)"
				stroke={ink}
				stroke-width="3.2"
				stroke-linejoin="round"
			/>
			<!-- Left knee-high dark athletic sock + ember stripes -->
			<path
				d="M73 212 L94 212 L92 234 L71 234 Z"
				fill="#2e1925"
				stroke={ink}
				stroke-width="3"
				stroke-linejoin="round"
			/>
			<path d="M74 217 L93 217" stroke="#ff7a4d" stroke-width="2.6" />
			<path d="M73 222 L93 222" stroke="#ffd152" stroke-width="2" />

			<!-- Right leg (angled out casually) -->
			<path
				d="M112 194 L118 232 L138 232 L131 194 Z"
				fill="url(#fb-skin-cinder)"
				stroke={ink}
				stroke-width="3.2"
				stroke-linejoin="round"
			/>
			<!-- Right knee-high sock + ember stripes -->
			<path
				d="M115 212 L135 212 L138 234 L117 234 Z"
				fill="#2e1925"
				stroke={ink}
				stroke-width="3"
				stroke-linejoin="round"
			/>
			<path d="M116 217 L135 217" stroke="#ff7a4d" stroke-width="2.6" />
			<path d="M117 222 L136 222" stroke="#ffd152" stroke-width="2" />

			<!-- CHUNKY SPLATOON HIGH-TOP SNEAKERS -->
			<!-- Left sneaker -->
			<g>
				<path
					d="M66 228 L94 228 L97 249 C97 255 88 258 68 258 C53 258 49 253 51 245 C53 236 60 231 66 228 Z"
					fill="url(#fb-cinder-shoe)"
					stroke={ink}
					stroke-width="3.4"
					stroke-linejoin="round"
				/>
				<!-- Thick sculpted white rubber sole + toe cap -->
				<path
					d="M50 248 C56 249 78 249 97 248 L97 254 C88 258 62 259 52 255 C49 253 49 250 50 248 Z"
					fill="#fff8ee"
					stroke={ink}
					stroke-width="2.8"
					stroke-linejoin="round"
				/>
				<path
					d="M51 247 C52 240 58 236 65 237 C63 242 62 246 62 248 Z"
					fill="#fff8ee"
					stroke={ink}
					stroke-width="2.2"
					stroke-linejoin="round"
				/>
				<!-- Gold laces & collar stripe -->
				<path d="M67 233 L88 233" stroke="#ffd152" stroke-width="2.8" stroke-linecap="round" />
				<path d="M65 239 L78 239" stroke="#fff8ee" stroke-width="2.4" stroke-linecap="round" />
			</g>
			<!-- Right sneaker -->
			<g>
				<path
					d="M115 228 L143 228 C149 231 156 236 158 245 C160 253 156 258 141 258 C121 258 112 255 112 249 Z"
					fill="url(#fb-cinder-shoe)"
					stroke={ink}
					stroke-width="3.4"
					stroke-linejoin="round"
				/>
				<!-- Thick white sole + toe cap -->
				<path
					d="M112 248 C131 249 153 249 159 248 C160 250 160 253 157 255 C147 259 121 258 112 254 Z"
					fill="#fff8ee"
					stroke={ink}
					stroke-width="2.8"
					stroke-linejoin="round"
				/>
				<path
					d="M158 247 C157 240 151 236 144 237 C146 242 147 246 147 248 Z"
					fill="#fff8ee"
					stroke={ink}
					stroke-width="2.2"
					stroke-linejoin="round"
				/>
				<path d="M121 233 L142 233" stroke="#ffd152" stroke-width="2.8" stroke-linecap="round" />
				<path d="M131 239 L144 239" stroke="#fff8ee" stroke-width="2.4" stroke-linecap="round" />
			</g>

			<!-- PLEATED CARGO SHORTS + UTILITY BELT -->
			<path
				d="M73 175 L137 175 L143 202 C133 206 116 205 108 199 L105 194 L102 199 C94 205 77 206 67 202 Z"
				fill="#331c29"
				stroke={ink}
				stroke-width="3.4"
				stroke-linejoin="round"
			/>
			<!-- Cel shadow & pocket stitch on shorts -->
			<path d="M105 182 L105 194" stroke="#1e0f17" stroke-width="2.2" stroke-linecap="round" />
			<path d="M74 195 L93 195 M117 195 L136 195" stroke="#593245" stroke-width="2" stroke-linecap="round" />
			<!-- Ember belt + gold buckle + side hip pouch -->
			<rect x="72" y="170" width="66" height="10" rx="4" fill="#ff6e40" stroke={ink} stroke-width="3" />
			<rect x="97" y="168" width="16" height="14" rx="3.5" fill="url(#fb-gold)" stroke={ink} stroke-width="2.6" />
			<rect x="102" y="172" width="6" height="6" rx="1.5" fill="#331c29" />
			<rect x="132" y="174" width="11" height="15" rx="3.5" fill="#e83f2a" stroke={ink} stroke-width="2.6" />

			<!-- LEFT ARM (back/side arm: energetic fist pump, or sassy hand on hip when salty) -->
			<g class="arm-left">
				{#if mood === 'salty'}
					<!-- Sculpted jacket sleeve bent to hip -->
					<path
						d="M71 130 C52 136 44 150 50 162 C55 170 66 173 76 171 L76 159 C68 159 63 157 62 153 C61 148 66 144 74 142 Z"
						fill="url(#fb-cinder-hood)"
						stroke={ink}
						stroke-width="3.2"
						stroke-linejoin="round"
					/>
					<!-- Hand resting on hip -->
					<ellipse cx="75" cy="166" rx="7" ry="6" fill="url(#fb-skin-cinder)" stroke={ink} stroke-width="2.8" />
				{:else}
					<!-- Sculpted raised sleeve + flared cuff -->
					<path
						d="M72 130 C54 126 42 114 38 97 L53 93 C56 104 63 111 76 116 Z"
						fill="url(#fb-cinder-hood)"
						stroke={ink}
						stroke-width="3.2"
						stroke-linejoin="round"
					/>
					<!-- Dark sleeve cuff -->
					<path
						d="M36 99 L54 94 L52 87 L35 92 Z"
						fill="#331c29"
						stroke={ink}
						stroke-width="2.6"
						stroke-linejoin="round"
					/>
					<!-- Stylized cartoon fist (knuckles + tucked thumb) -->
					<path
						d="M34 90 C31 82 36 74 44 74 C51 74 55 79 53 86 L49 91 L36 92 Z"
						fill="url(#fb-skin-cinder)"
						stroke={ink}
						stroke-width="3"
						stroke-linejoin="round"
					/>
					<path d="M40 81 Q45 80 49 82" fill="none" stroke={ink} stroke-width="2" stroke-linecap="round" />
				{/if}
			</g>

			<!-- TORSO: Oversized cropped Magma hoodie over cream ember-star tee -->
			<path
				d="M68 122 C82 114 128 114 142 122 L138 172 L72 172 Z"
				fill="url(#fb-cinder-hood)"
				stroke={ink}
				stroke-width="3.6"
				stroke-linejoin="round"
			/>
			<!-- Hoodie cel-shadow fold on right side -->
			<path d="M126 121 L139 124 L136 170 L124 170 Z" fill="#9c1c26" opacity="0.45" />
			<!-- Cream graphic inner tee -->
			<path
				d="M88 120 Q105 133 122 120 L119 170 L91 170 Z"
				fill="#fff5eb"
				stroke={ink}
				stroke-width="2.8"
				stroke-linejoin="round"
			/>
			<!-- Golden Magma ember-star pin on tee (matches portrait!) -->
			<path
				d="M105 138 L108.2 145 L115.5 145.8 L110 150.6 L111.6 157.8 L105 154 L98.4 157.8 L100 150.6 L94.5 145.8 L101.8 145 Z"
				fill="url(#fb-gold)"
				stroke={ink}
				stroke-width="2.2"
				stroke-linejoin="round"
			/>
			<!-- Soft rolled hoodie collar + drawstrings with gold tips -->
			<path
				d="M78 122 Q105 137 132 122 Q122 114 105 117 Q88 114 78 122 Z"
				fill="#ff8f6b"
				stroke={ink}
				stroke-width="3"
				stroke-linejoin="round"
			/>
			<path d="M94 129 Q91 142 93 153" fill="none" stroke="#fff5eb" stroke-width="2.6" stroke-linecap="round" />
			<path d="M116 129 Q119 142 117 153" fill="none" stroke="#fff5eb" stroke-width="2.6" stroke-linecap="round" />
			<circle cx="93" cy="154" r="2.6" fill="#ffd152" stroke={ink} stroke-width="1.6" />
			<circle cx="117" cy="154" r="2.6" fill="#ffd152" stroke={ink} stroke-width="1.6" />

			<!-- RIGHT ARM: Holding detailed Magma broadcast microphone -->
			<g class="arm-right">
				<!-- Sculpted bent sleeve -->
				<path
					d="M138 128 C156 132 167 140 164 151 C161 158 153 159 146 150 L150 138 C144 139 140 140 136 142 Z"
					fill="url(#fb-cinder-hood)"
					stroke={ink}
					stroke-width="3.2"
					stroke-linejoin="round"
				/>
				<!-- Forearm angled up with cuff -->
				<path
					d="M150 146 L160 124 L172 129 L163 151 Z"
					fill="url(#fb-cinder-hood)"
					stroke={ink}
					stroke-width="3.2"
					stroke-linejoin="round"
				/>
				<path
					d="M158 126 L173 131 L175 124 L161 119 Z"
					fill="#331c29"
					stroke={ink}
					stroke-width="2.6"
					stroke-linejoin="round"
				/>
				<!-- Studio broadcast mic (angled toward face) -->
				<g>
					<!-- Mic handle -->
					<path d="M167 121 L176 102" stroke="#393545" stroke-width="6.5" stroke-linecap="round" />
					<path d="M167 121 L176 102" stroke={ink} stroke-width="2" stroke-linecap="round" opacity="0.35" />
					<!-- Magma accent ring -->
					<line x1="171" y1="110" x2="177" y2="112.5" stroke="#ff7a4d" stroke-width="3.2" stroke-linecap="round" />
					<circle class="mic-led" cx="174" cy="111.2" r="2.6" fill={speaking ? '#ff3b30' : '#ffd152'} />
					<!-- Chrome/gold mesh capsule -->
					<circle cx="179" cy="96" r="9.5" fill="url(#fb-gold)" stroke={ink} stroke-width="3" />
					<path d="M171 95 Q179 92 187 95" fill="none" stroke={ink} stroke-width="1.8" opacity="0.55" />
					<path d="M174 90 Q179 88 184 90" fill="none" stroke="#fff9e6" stroke-width="2" stroke-linecap="round" />
				</g>
				<!-- Hand gripping mic handle -->
				<ellipse cx="168" cy="119" rx="8.5" ry="7.5" fill="url(#fb-skin-cinder)" stroke={ink} stroke-width="3" />
				<path d="M164 117 Q168 119 172 117" fill="none" stroke={ink} stroke-width="1.8" stroke-linecap="round" />
			</g>

			<!-- Neck with cast chin shadow -->
			<rect x="96" y="108" width="18" height="14" rx="7" fill="#efb890" stroke={ink} stroke-width="2.8" />
			<path d="M97 111 Q105 117 113 111 L113 116 Q105 121 97 116 Z" fill="#d9976c" opacity="0.6" />

			<!-- HEAD + FOX-EAR MAGMA HOOD -->
			<g class="head">
				<!-- Playful rounded fox-cat hood ears (matches portrait!) -->
				<g class="accent-sway">
					<path
						d="M66 58 C53 38 54 23 68 22 C79 21 88 32 93 40 Z"
						fill="url(#fb-cinder-hood)"
						stroke={ink}
						stroke-width="3.6"
						stroke-linejoin="round"
					/>
					<path
						d="M144 58 C157 38 156 23 142 22 C131 21 122 32 117 40 Z"
						fill="url(#fb-cinder-hood)"
						stroke={ink}
						stroke-width="3.6"
						stroke-linejoin="round"
					/>
					<path d="M67 48 C62 38 63 31 69 30 C74 30 80 35 83 40 Z" fill="#ffbe9e" />
					<path d="M143 48 C148 38 147 31 141 30 C136 30 130 35 127 40 Z" fill="#ffbe9e" />
				</g>

				<!-- Cozy rounded hood dome -->
				<path
					d="M60 72 C60 40 78 28 105 28 C132 28 150 40 150 72 C150 98 134 114 105 114 C76 114 60 98 60 72 Z"
					fill="url(#fb-cinder-hood)"
					stroke={ink}
					stroke-width="3.6"
				/>
				<!-- Rim highlight on top of hood -->
				<path d="M78 35 Q105 27 132 35" fill="none" stroke="#ffab8a" stroke-width="3" stroke-linecap="round" opacity="0.7" />
				<!-- Gold Magma visor-crest badge -->
				<path
					d="M89 40 Q105 33 121 40 L116 46 Q105 41 94 46 Z"
					fill="url(#fb-gold)"
					stroke={ink}
					stroke-width="2.4"
					stroke-linejoin="round"
				/>

				<!-- Sculpted anime-cartoon face (soft tapered jaw & cheeks) -->
				<path
					d="M71 73 C71 52 84 44 105 44 C126 44 139 52 139 73 C139 94 125 109 105 111 C85 109 71 94 71 73 Z"
					fill="url(#fb-skin-cinder)"
					stroke={ink}
					stroke-width="3.2"
				/>
				<!-- Soft cel-shade under bangs + chin -->
				<path d="M76 66 Q105 58 134 66 Q120 71 105 68 Q90 71 76 66 Z" fill="#e8ab82" opacity="0.55" />

				<!-- Wavy auburn bangs with glossy specular highlight -->
				<path
					d="M69 70 C71 50 84 43 105 43 C126 43 139 50 141 70 C133 61 126 60 120 67 C113 56 102 56 96 66 C88 57 78 59 69 70 Z"
					fill="url(#fb-cinder-hair)"
					stroke={ink}
					stroke-width="3"
					stroke-linejoin="round"
				/>
				<path d="M84 51 Q95 47 104 51" fill="none" stroke="#c46662" stroke-width="2.8" stroke-linecap="round" />
				<path d="M114 50 Q121 48 126 52" fill="none" stroke="#c46662" stroke-width="2.2" stroke-linecap="round" />
				<!-- Framing side hair locks -->
				<path d="M70 68 C67 80 70 92 76 98 C75 88 75 79 77 71 Z" fill="url(#fb-cinder-hair)" stroke={ink} stroke-width="2.4" stroke-linejoin="round" />
				<path d="M140 68 C143 80 140 92 134 98 C135 88 135 79 133 71 Z" fill="url(#fb-cinder-hair)" stroke={ink} stroke-width="2.4" stroke-linejoin="round" />
			</g>
		{:else}
			<!-- ==================== REEF (TEAM AQUA) ==================== -->

			<!-- LEGS (relaxed surfer contrapposto stance) -->
			<path
				d="M78 194 L72 232 L92 232 L97 194 Z"
				fill="url(#fb-skin-reef)"
				stroke={ink}
				stroke-width="3.2"
				stroke-linejoin="round"
			/>
			<path
				d="M112 194 L118 232 L138 232 L131 194 Z"
				fill="url(#fb-skin-reef)"
				stroke={ink}
				stroke-width="3.2"
				stroke-linejoin="round"
			/>
			<!-- Short white athletic socks -->
			<path d="M72 221 L93 221 L92 234 L71 234 Z" fill="#f2fbff" stroke={ink} stroke-width="2.8" />
			<path d="M73 225 L92 225" stroke="#38c8ff" stroke-width="2.4" />
			<path d="M116 221 L136 221 L138 234 L117 234 Z" fill="#f2fbff" stroke={ink} stroke-width="2.8" />
			<path d="M117 225 L136 225" stroke="#38c8ff" stroke-width="2.4" />

			<!-- CHUNKY SPLATOON AQUA HIGH-TOP SNEAKERS -->
			<!-- Left sneaker -->
			<g>
				<path
					d="M66 228 L94 228 L97 249 C97 255 88 258 68 258 C53 258 49 253 51 245 C53 236 60 231 66 228 Z"
					fill="url(#fb-reef-vest)"
					stroke={ink}
					stroke-width="3.4"
					stroke-linejoin="round"
				/>
				<path
					d="M50 248 C56 249 78 249 97 248 L97 254 C88 258 62 259 52 255 C49 253 49 250 50 248 Z"
					fill="#f5fcff"
					stroke={ink}
					stroke-width="2.8"
					stroke-linejoin="round"
				/>
				<path
					d="M51 247 C52 240 58 236 65 237 C63 242 62 246 62 248 Z"
					fill="#f5fcff"
					stroke={ink}
					stroke-width="2.2"
					stroke-linejoin="round"
				/>
				<path d="M67 233 L88 233" stroke="#52d6ff" stroke-width="3" stroke-linecap="round" />
				<path d="M65 239 L78 239" stroke="#ffd152" stroke-width="2.4" stroke-linecap="round" />
			</g>
			<!-- Right sneaker -->
			<g>
				<path
					d="M115 228 L143 228 C149 231 156 236 158 245 C160 253 156 258 141 258 C121 258 112 255 112 249 Z"
					fill="url(#fb-reef-vest)"
					stroke={ink}
					stroke-width="3.4"
					stroke-linejoin="round"
				/>
				<path
					d="M112 248 C131 249 153 249 159 248 C160 250 160 253 157 255 C147 259 121 258 112 254 Z"
					fill="#f5fcff"
					stroke={ink}
					stroke-width="2.8"
					stroke-linejoin="round"
				/>
				<path
					d="M158 247 C157 240 151 236 144 237 C146 242 147 246 147 248 Z"
					fill="#f5fcff"
					stroke={ink}
					stroke-width="2.2"
					stroke-linejoin="round"
				/>
				<path d="M121 233 L142 233" stroke="#52d6ff" stroke-width="3" stroke-linecap="round" />
				<path d="M131 239 L144 239" stroke="#ffd152" stroke-width="2.4" stroke-linecap="round" />
			</g>

			<!-- BAGGY NAVY SURF CARGO SHORTS -->
			<path
				d="M71 174 L139 174 L145 204 C133 208 116 207 108 200 L105 194 L102 200 C94 207 77 208 65 204 Z"
				fill="#0f345c"
				stroke={ink}
				stroke-width="3.4"
				stroke-linejoin="round"
			/>
			<!-- Cyan wave-trim hem + drawstrings -->
			<path d="M68 197 Q82 194 96 197 M114 197 Q128 194 142 197" fill="none" stroke="#42d4ff" stroke-width="3" stroke-linecap="round" />
			<path d="M101 175 L98 186 M109 175 L112 186" stroke="#f5fcff" stroke-width="2.4" stroke-linecap="round" />

			<!-- LEFT ARM (stage-center arm: holding Aqua mic or gesturing) -->
			<g class="arm-left">
				<!-- Sculpted short sleeve + tanned forearm angled up -->
				<path
					d="M72 128 C54 132 43 140 46 151 C49 158 57 159 64 150 L60 138 C66 139 70 140 74 142 Z"
					fill="url(#fb-skin-reef)"
					stroke={ink}
					stroke-width="3.2"
					stroke-linejoin="round"
				/>
				<path
					d="M60 146 L50 124 L38 129 L47 151 Z"
					fill="url(#fb-skin-reef)"
					stroke={ink}
					stroke-width="3.2"
					stroke-linejoin="round"
				/>
				<!-- Aqua wristband -->
				<path
					d="M52 126 L37 131 L35 124 L49 119 Z"
					fill="#38c8ff"
					stroke={ink}
					stroke-width="2.6"
					stroke-linejoin="round"
				/>
				<!-- Studio broadcast mic -->
				<g>
					<path d="M43 121 L34 102" stroke="#243a52" stroke-width="6.5" stroke-linecap="round" />
					<line x1="39" y1="110" x2="33" y2="112.5" stroke="#52d6ff" stroke-width="3.2" stroke-linecap="round" />
					<circle cx="31" cy="96" r="9.5" fill="url(#fb-reef-cap)" stroke={ink} stroke-width="3" />
					<path d="M23 95 Q31 92 39 95" fill="none" stroke={ink} stroke-width="1.8" opacity="0.5" />
					<path d="M26 90 Q31 88 36 90" fill="none" stroke="#e6f9ff" stroke-width="2" stroke-linecap="round" />
				</g>
				<!-- Hand gripping mic -->
				<ellipse cx="42" cy="119" rx="8.5" ry="7.5" fill="url(#fb-skin-reef)" stroke={ink} stroke-width="3" />
			</g>

			<!-- TORSO: Sailor-stripe tee + open Team Aqua utility vest -->
			<path
				d="M69 121 C82 114 128 114 141 121 L137 174 L73 174 Z"
				fill="#f5fbff"
				stroke={ink}
				stroke-width="3.6"
				stroke-linejoin="round"
			/>
			<!-- Crisp cerulean sailor stripes -->
			<line x1="73" y1="133" x2="137" y2="133" stroke="#2299e6" stroke-width="5" />
			<line x1="74" y1="146" x2="136" y2="146" stroke="#2299e6" stroke-width="5" />
			<line x1="75" y1="159" x2="135" y2="159" stroke="#2299e6" stroke-width="5" />
			<!-- Open Aqua vest panels with cyan lapel highlights -->
			<path
				d="M67 120 L89 116 L86 175 L70 175 Z"
				fill="url(#fb-reef-vest)"
				stroke={ink}
				stroke-width="3.4"
				stroke-linejoin="round"
			/>
			<path
				d="M143 120 L121 116 L124 175 L140 175 Z"
				fill="url(#fb-reef-vest)"
				stroke={ink}
				stroke-width="3.4"
				stroke-linejoin="round"
			/>
			<path d="M87 121 L84 171 M123 121 L126 171" stroke="#4fd6ff" stroke-width="2.4" stroke-linecap="round" />
			<!-- Golden anchor medallion on chest (matches portrait!) -->
			<g transform="translate(105, 140)">
				<circle cx="0" cy="0" r="8" fill="#103861" stroke="url(#fb-gold)" stroke-width="2.6" />
				<path
					d="M0 -4.5 L0 4.5 M-3 -1.8 L3 -1.8 M-4.2 1.8 Q0 6 4.2 1.8"
					fill="none"
					stroke="#ffd152"
					stroke-width="2.2"
					stroke-linecap="round"
				/>
			</g>

			<!-- RIGHT ARM: Breezy surf-salute wave (or hand on hip when salty — properly drawn!) -->
			<g class="arm-right">
				{#if mood === 'salty'}
					<path
						d="M139 130 C158 136 166 150 160 162 C155 170 144 173 134 171 L134 159 C142 159 147 157 148 153 C149 148 144 144 136 142 Z"
						fill="url(#fb-skin-reef)"
						stroke={ink}
						stroke-width="3.2"
						stroke-linejoin="round"
					/>
					<ellipse cx="135" cy="166" rx="7" ry="6" fill="url(#fb-skin-reef)" stroke={ink} stroke-width="2.8" />
				{:else}
					<!-- Sculpted raised arm with Aqua wristband -->
					<path
						d="M138 130 C156 126 168 114 172 97 L157 93 C154 104 147 111 134 116 Z"
						fill="url(#fb-skin-reef)"
						stroke={ink}
						stroke-width="3.2"
						stroke-linejoin="round"
					/>
					<path
						d="M174 99 L156 94 L158 87 L175 92 Z"
						fill="#38c8ff"
						stroke={ink}
						stroke-width="2.6"
						stroke-linejoin="round"
					/>
					<!-- Open friendly wave / shaka hand -->
					<path
						d="M176 90 C179 82 174 74 166 74 C159 74 155 79 157 86 L161 91 L174 92 Z"
						fill="url(#fb-skin-reef)"
						stroke={ink}
						stroke-width="3"
						stroke-linejoin="round"
					/>
					<path d="M161 81 Q166 80 170 82" fill="none" stroke={ink} stroke-width="2" stroke-linecap="round" />
				{/if}
			</g>

			<!-- Neck with cast shadow -->
			<rect x="96" y="108" width="18" height="14" rx="7" fill="#ebb48c" stroke={ink} stroke-width="2.8" />
			<path d="M97 111 Q105 117 113 111 L113 116 Q105 121 97 116 Z" fill="#d49166" opacity="0.6" />

			<!-- HEAD + AQUA BANDANA, WAVE CREST & STUDIO HEADPHONES -->
			<g class="head">
				<!-- Bouncy dual-tone Aqua bandana ribbons (matches portrait!) -->
				<g class="accent-sway">
					<path
						d="M133 58 Q161 46 168 62 Q155 72 135 66 Z"
						fill="#166fb5"
						stroke={ink}
						stroke-width="3.2"
						stroke-linejoin="round"
					/>
					<path
						d="M134 65 Q162 72 162 87 Q148 82 133 73 Z"
						fill="#52ceff"
						stroke={ink}
						stroke-width="3.2"
						stroke-linejoin="round"
					/>
					<path d="M143 59 Q152 58 159 61" fill="none" stroke="#c2f0ff" stroke-width="2.4" stroke-linecap="round" />
				</g>

				<!-- Ocean-blue studio headphones with sunny yellow cushions (matches portrait!) -->
				<rect x="59" y="65" width="14" height="26" rx="7" fill="#52ceff" stroke={ink} stroke-width="3.2" />
				<rect x="137" y="65" width="14" height="26" rx="7" fill="#52ceff" stroke={ink} stroke-width="3.2" />
				<rect x="67" y="70" width="5" height="16" rx="2.5" fill="#ffd152" />
				<rect x="138" y="70" width="5" height="16" rx="2.5" fill="#ffd152" />
				<circle class="mic-led" cx="144" cy="83" r="2.6" fill={speaking ? '#38f2ff' : '#ffd152'} />

				<!-- Sculpted face -->
				<path
					d="M71 72 C71 51 84 43 105 43 C126 43 139 51 139 72 C139 94 125 109 105 111 C85 109 71 94 71 72 Z"
					fill="url(#fb-skin-reef)"
					stroke={ink}
					stroke-width="3.2"
				/>
				<path d="M76 66 Q105 58 134 66 Q120 71 105 68 Q90 71 76 66 Z" fill="#e5a67c" opacity="0.55" />

				<!-- Deep ocean-teal hair bangs -->
				<path
					d="M69 69 C71 50 84 44 105 44 C126 44 139 50 141 69 C133 61 126 59 120 67 C113 56 101 57 94 67 C87 58 78 60 69 69 Z"
					fill="url(#fb-reef-hair)"
					stroke={ink}
					stroke-width="3"
					stroke-linejoin="round"
				/>
				<path d="M88 51 Q99 47 110 51" fill="none" stroke="#4396d6" stroke-width="2.8" stroke-linecap="round" />
				<!-- Framing side tufts -->
				<path d="M70 67 C68 77 70 86 75 92 C75 84 75 76 76 70 Z" fill="url(#fb-reef-hair)" stroke={ink} stroke-width="2.2" stroke-linejoin="round" />
				<path d="M140 67 C142 77 140 86 135 92 C135 84 135 76 134 70 Z" fill="url(#fb-reef-hair)" stroke={ink} stroke-width="2.2" stroke-linejoin="round" />

				<!-- Curling ocean-wave / shark-fin crest atop bandana -->
				<g class="accent-sway">
					<path
						d="M90 30 C95 14 118 13 123 28 C114 24 108 28 105 32 Z"
						fill="#52ceff"
						stroke={ink}
						stroke-width="3.4"
						stroke-linejoin="round"
					/>
					<path d="M97 25 Q106 18 115 23" fill="none" stroke="#ebfbff" stroke-width="2.4" stroke-linecap="round" />
				</g>

				<!-- Iconic Team Aqua pirate bandana with white trim & gold "A" -->
				<path
					d="M65 59 C68 32 85 26 106 27 C127 28 142 36 144 59 C127 52 83 52 65 59 Z"
					fill="url(#fb-reef-cap)"
					stroke={ink}
					stroke-width="3.6"
					stroke-linejoin="round"
				/>
				<path d="M70 53 Q105 47 140 53" fill="none" stroke="#f5fbff" stroke-width="3.4" stroke-linecap="round" />
				<path
					d="M97 46 L105 32 L113 46 M100 41 L110 41"
					fill="none"
					stroke="#ffd152"
					stroke-width="3.2"
					stroke-linecap="round"
					stroke-linejoin="round"
				/>

				<!-- Sleek boom headset mic -->
				<path d="M138 83 Q135 98 118 97" fill="none" stroke="#1e354d" stroke-width="3.4" stroke-linecap="round" />
				<circle cx="117" cy="97" r="4.5" fill="#ffd152" stroke={ink} stroke-width="2.2" />
			</g>
		{/if}

		<!-- ==================== SHARED EXPRESSIVE CARTOON FACE LAYER ==================== -->
		<g class="head face-layer">
			<!-- Soft rosy cheeks -->
			<ellipse
				cx="81"
				cy="86"
				rx={mood === 'salty' ? 7.5 : 6.5}
				ry={mood === 'salty' ? 4.5 : 3.5}
				fill="#ff8585"
				opacity={mood === 'hyped' || mood === 'salty' ? '0.62' : '0.45'}
			/>
			<ellipse
				cx="129"
				cy="86"
				rx={mood === 'salty' ? 7.5 : 6.5}
				ry={mood === 'salty' ? 4.5 : 3.5}
				fill="#ff8585"
				opacity={mood === 'hyped' || mood === 'salty' ? '0.62' : '0.45'}
			/>
			<!-- Cute subtle anime nose dot + cheek highlight -->
			<path d="M104 82 Q105 84.5 107 83.5" fill="none" stroke="#c98b68" stroke-width="2" stroke-linecap="round" />

			<!-- BIG GLOSSY WHITE-SCLERA SPLATOON EYES -->
			<g class="eyes">
				{#if mood === 'hyped'}
					<path d="M81 78 Q89 66 97 78" fill="none" stroke={ink} stroke-width="4" stroke-linecap="round" />
					<path d="M113 78 Q121 66 129 78" fill="none" stroke={ink} stroke-width="4" stroke-linecap="round" />
					<path d="M89 63 L90.4 66.2 L93.6 67.4 L90.4 68.6 L89 71.8 L87.6 68.6 L84.4 67.4 L87.6 66.2 Z" fill="#ffd152" />
					<path d="M121 63 L122.4 66.2 L125.6 67.4 L122.4 68.6 L121 71.8 L119.6 68.6 L116.4 67.4 L119.6 66.2 Z" fill="#ffd152" />
				{:else if mood === 'shocked'}
					<circle cx="89" cy="76" r="8.2" fill="#ffffff" stroke={ink} stroke-width="3" />
					<circle cx="121" cy="76" r="7.5" fill="#ffffff" stroke={ink} stroke-width="3" />
					<circle cx="90" cy="76" r="3" fill={ink} />
					<circle cx="120" cy="76" r="2.8" fill={ink} />
					<circle cx="88" cy="74" r="1.5" fill="#ffffff" />
					<circle cx="118" cy="74" r="1.4" fill="#ffffff" />
				{:else if mood === 'salty'}
					<ellipse cx="89" cy="76.5" rx="7.2" ry="6.4" fill="#ffffff" stroke={ink} stroke-width="2.8" />
					<ellipse cx="121" cy="76.5" rx="7.2" ry="6.4" fill="#ffffff" stroke={ink} stroke-width="2.8" />
					<circle cx={host === 'cinder' ? 92 : 86} cy="77" r="4" fill="url(#fb-eye-{host})" />
					<circle cx={host === 'cinder' ? 124 : 118} cy="77" r="4" fill="url(#fb-eye-{host})" />
					<circle cx={host === 'cinder' ? 92 : 86} cy="77" r="1.9" fill={ink} />
					<circle cx={host === 'cinder' ? 124 : 118} cy="77" r="1.9" fill={ink} />
					<circle cx={host === 'cinder' ? 90.5 : 84.5} cy="75.2" r="1.6" fill="#ffffff" />
					<circle cx={host === 'cinder' ? 122.5 : 116.5} cy="75.2" r="1.6" fill="#ffffff" />
				{:else if mood === 'smug'}
					<ellipse cx="89" cy="76.5" rx="7.4" ry="6.8" fill="#ffffff" stroke={ink} stroke-width="2.8" />
					<ellipse cx="121" cy="76.5" rx="7.4" ry="6.8" fill="#ffffff" stroke={ink} stroke-width="2.8" />
					<circle cx="90.5" cy="77.8" r="4.4" fill="url(#fb-eye-{host})" />
					<circle cx="122.5" cy="77.8" r="4.4" fill="url(#fb-eye-{host})" />
					<circle cx="90.5" cy="77.8" r="2.1" fill={ink} />
					<circle cx="122.5" cy="77.8" r="2.1" fill={ink} />
					<circle cx="88.5" cy="75.5" r="2" fill="#ffffff" />
					<circle cx="120.5" cy="75.5" r="2" fill="#ffffff" />
					<!-- Playful upper lids -->
					<path d="M80 71.5 Q89 75 98 73" fill="none" stroke={ink} stroke-width="3.4" stroke-linecap="round" />
					<path d="M112 73 Q121 75 130 71.5" fill="none" stroke={ink} stroke-width="3.4" stroke-linecap="round" />
				{:else}
					<ellipse cx="89" cy="76" rx="7.6" ry="8.4" fill="#ffffff" stroke={ink} stroke-width="2.8" />
					<ellipse cx="121" cy="76" rx="7.6" ry="8.4" fill="#ffffff" stroke={ink} stroke-width="2.8" />
					<ellipse cx="90" cy="77" rx="5.2" ry="6" fill="url(#fb-eye-{host})" />
					<ellipse cx="120" cy="77" rx="5.2" ry="6" fill="url(#fb-eye-{host})" />
					<circle cx="90" cy="77.2" r="2.6" fill={ink} />
					<circle cx="120" cy="77.2" r="2.6" fill={ink} />
					<!-- Thick curved upper lash accent -->
					<path d="M81 71 Q89 66 97 71" fill="none" stroke={ink} stroke-width="3.4" stroke-linecap="round" />
					<path d="M113 71 Q121 66 129 71" fill="none" stroke={ink} stroke-width="3.4" stroke-linecap="round" />
					<!-- Glossy double catchlights -->
					<circle cx="87.5" cy="73.5" r="2.6" fill="#ffffff" />
					<circle cx="117.5" cy="73.5" r="2.6" fill="#ffffff" />
					<circle cx="92.5" cy="80" r="1.2" fill="#ffffff" />
					<circle cx="122.5" cy="80" r="1.2" fill="#ffffff" />
				{/if}
			</g>

			<!-- EXPRESSIVE EYEBROWS -->
			{#if mood === 'salty'}
				<path d="M80 65 L96 69.5" stroke={ink} stroke-width="3.6" stroke-linecap="round" />
				<path d="M130 65 L114 69.5" stroke={ink} stroke-width="3.6" stroke-linecap="round" />
			{:else if mood === 'smug'}
				<path d="M81 66 Q89 64 97 66.5" fill="none" stroke={ink} stroke-width="3.2" stroke-linecap="round" />
				<path d="M113 63.5 Q121 59 130 63.5" fill="none" stroke={ink} stroke-width="3.2" stroke-linecap="round" />
			{:else if mood === 'shocked'}
				<path d="M80 62 Q89 57 97 62" fill="none" stroke={ink} stroke-width="3" stroke-linecap="round" />
				<path d="M113 62 Q121 57 130 62" fill="none" stroke={ink} stroke-width="3" stroke-linecap="round" />
			{:else}
				<path d="M81 64 Q89 61 96 64" fill="none" stroke={ink} stroke-width="3" stroke-linecap="round" />
				<path d="M114 64 Q121 61 129 64" fill="none" stroke={ink} stroke-width="3" stroke-linecap="round" />
			{/if}

			<!-- EXPRESSIVE MOUTH (with snappy 2-frame lip-sync) -->
			<g class="mouth">
				{#if speaking}
					<g class="m-open">
						<path
							d="M94 92 Q105 107 116 92 Q105 90 94 92 Z"
							fill="#a8243c"
							stroke={ink}
							stroke-width="2.8"
							stroke-linejoin="round"
						/>
						<!-- Cute little tongue & upper tooth shine -->
						<path d="M98 92.5 L112 92.5" stroke="#ffffff" stroke-width="2.6" stroke-linecap="round" />
						<ellipse cx="105" cy="99" rx="5.5" ry="3.2" fill="#ff7d8d" />
					</g>
					<path
						class="m-mid"
						d="M97 93 Q105 100 113 93"
						fill="none"
						stroke={ink}
						stroke-width="3.4"
						stroke-linecap="round"
					/>
				{:else if mood === 'salty'}
					<!-- Puffed-cheek cartoon pout -->
					<path d="M96 95.5 Q101 92 105 94.8 Q109 92 114 95.5" fill="none" stroke={ink} stroke-width="3.2" stroke-linecap="round" />
					<path d="M92 91 Q90 95 92 98 M118 91 Q120 95 118 98" fill="none" stroke="#e29674" stroke-width="2" stroke-linecap="round" />
				{:else if mood === 'shocked'}
					<ellipse cx="105" cy="95" rx="6" ry="7.2" fill="#b8374d" stroke={ink} stroke-width="2.8" />
				{:else if mood === 'smug'}
					<path d="M96 93 Q106 99 116 90" fill="none" stroke={ink} stroke-width="3.4" stroke-linecap="round" />
				{:else}
					<path d="M94 92 Q105 104 116 92" fill="none" stroke={ink} stroke-width="3.4" stroke-linecap="round" />
				{/if}
			</g>
		</g>
	</g>

	<!-- Floating comic musical notes when singing the menu theme -->
	{#if singing}
		{@const noteColor = host === 'cinder' ? '#ff9f7a' : '#7ae0ff'}
		<g class="sing-notes" style:opacity={Math.min(1, Math.max(0.35, singLevel))} aria-hidden="true">
			<!-- Double eighth note ♫ near the microphone -->
			<g class="note-a" transform={host === 'cinder' ? 'translate(168, 52)' : 'translate(18, 52)'}>
				<path
					d="M0 15 L0 2 L12 -1 L12 11"
					fill="none"
					stroke={noteColor}
					stroke-width="3"
					stroke-linecap="round"
					stroke-linejoin="round"
				/>
				<circle cx="-3" cy="16" r="3.6" fill={noteColor} />
				<circle cx="9" cy="12" r="3.6" fill={noteColor} />
			</g>
			<!-- Single gold eighth note ♪ drifting above -->
			<g class="note-b" transform={host === 'cinder' ? 'translate(184, 24)' : 'translate(34, 24)'}>
				<path
					d="M0 13 L0 0 Q6 1 9 5"
					fill="none"
					stroke="#ffd152"
					stroke-width="2.8"
					stroke-linecap="round"
					stroke-linejoin="round"
				/>
				<circle cx="-3" cy="14" r="3.2" fill="#ffd152" />
			</g>
		</g>
	{/if}

	<!-- COMIC EMOTION VFX (floating outside sticker border for extra pop!) -->
	{#if active}
		<g class="vfx" aria-hidden="true">
			{#if mood === 'hyped'}
				<path d="M36 30 L39.5 39 L48.5 42.5 L39.5 46 L36 55 L32.5 46 L23.5 42.5 L32.5 39 Z" fill="#ffd152" />
				<path
					d="M174 28 L176.5 34.5 L183 37 L176.5 39.5 L174 46 L171.5 39.5 L165 37 L171.5 34.5 Z"
					fill={host === 'cinder' ? '#ff9f7a' : '#7ae0ff'}
				/>
				<circle cx="28" cy="76" r="3.2" fill="#ffd152" />
			{:else if mood === 'salty'}
				<!-- Cute anime comic anger-pop / sweat drop -->
				<g transform="translate(154, 34)">
					<path d="M0 6 Q6 6 6 0 M14 0 Q14 6 20 6 M0 14 Q6 14 6 20 M14 20 Q14 14 20 14" fill="none" stroke="#ff5e5e" stroke-width="3.2" stroke-linecap="round" />
				</g>
			{:else if mood === 'shocked'}
				<path d="M32 38 L46 48 M26 56 L42 58" stroke="#ffd152" stroke-width="3.4" stroke-linecap="round" />
				<path d="M178 38 L164 48 M184 56 L168 58" stroke="#ffd152" stroke-width="3.4" stroke-linecap="round" />
			{:else if mood === 'smug'}
				<path
					d="M168 48 L168 32 L180 29 L180 44"
					fill="none"
					stroke={host === 'cinder' ? '#ff9f7a' : '#7ae0ff'}
					stroke-width="3"
					stroke-linecap="round"
					stroke-linejoin="round"
				/>
				<circle cx="164.5" cy="49" r="3.8" fill={host === 'cinder' ? '#ff9f7a' : '#7ae0ff'} />
				<circle cx="176.5" cy="45" r="3.8" fill={host === 'cinder' ? '#ff9f7a' : '#7ae0ff'} />
			{/if}
		</g>
	{/if}
</svg>

<style>
	.full-host {
		width: 100%;
		height: auto;
		display: block;
		overflow: visible;
	}
	.character {
		transform-origin: 105px 258px;
		animation: groove 2.5s ease-in-out infinite;
	}
	.reef .character {
		animation-delay: -1.25s;
	}
	.head {
		transform-origin: 105px 108px;
		animation: head-bob 2.5s ease-in-out infinite;
	}
	.reef .head {
		animation-delay: -1.25s;
	}
	.accent-sway {
		transform-origin: 105px 46px;
		animation: sway 2.8s ease-in-out infinite;
	}
	.full-host.speaking .character {
		animation: talk-bounce 250ms cubic-bezier(0.34, 1.56, 0.64, 1) infinite alternate;
	}
	.full-host.hyped .character {
		animation: hype-jump 480ms cubic-bezier(0.22, 1, 0.36, 1) infinite alternate;
	}
	.eyes {
		transform-origin: 105px 76px;
		animation: blink 4.4s infinite;
	}
	.reef .eyes {
		animation-delay: -2.1s;
	}
	.m-open {
		animation: lip-a 160ms steps(2) infinite;
	}
	.m-mid {
		animation: lip-b 160ms steps(2) infinite;
	}
	.full-host.speaking .mic-led {
		animation: led-blink 420ms ease-in-out infinite alternate;
	}
	@keyframes led-blink {
		from {
			opacity: 0.45;
		}
		to {
			opacity: 1;
		}
	}
	.full-host.hyped .arm-left,
	.full-host.hyped .arm-right {
		transform-box: fill-box;
		transform-origin: center;
		animation: arm-cheer 420ms ease-in-out infinite alternate;
	}
	@keyframes arm-cheer {
		from {
			transform: rotate(-3deg);
		}
		to {
			transform: rotate(4deg);
		}
	}
	.vfx {
		transform-origin: 105px 44px;
		animation: vfx-pop 900ms ease-in-out infinite alternate;
	}
	.sing-notes .note-a {
		animation: note-float 1.15s ease-in-out infinite alternate;
	}
	.sing-notes .note-b {
		animation: note-float 1.35s ease-in-out -0.55s infinite alternate;
	}
	@keyframes note-float {
		from {
			translate: 0 3px;
			scale: 0.94;
		}
		to {
			translate: 0 -6px;
			scale: 1.08;
		}
	}

	@keyframes groove {
		0%,
		100% {
			transform: translateY(0) rotate(-0.7deg);
		}
		50% {
			transform: translateY(-4px) rotate(0.7deg);
		}
	}
	@keyframes head-bob {
		0%,
		100% {
			transform: rotate(-1.2deg);
		}
		50% {
			transform: rotate(1.2deg);
		}
	}
	@keyframes sway {
		0%,
		100% {
			transform: rotate(-2deg);
		}
		50% {
			transform: rotate(2.4deg);
		}
	}
	@keyframes talk-bounce {
		from {
			transform: scale(1, 1) translateY(0);
		}
		to {
			transform: scale(1.035, 0.96) translateY(-5px);
		}
	}
	@keyframes hype-jump {
		from {
			transform: translateY(0) scale(1);
		}
		to {
			transform: translateY(-10px) scale(1.045, 0.965);
		}
	}
	@keyframes blink {
		0%,
		92%,
		100% {
			transform: scaleY(1);
		}
		96% {
			transform: scaleY(0.08);
		}
	}
	@keyframes lip-a {
		0% {
			opacity: 1;
		}
		50% {
			opacity: 0;
		}
	}
	@keyframes lip-b {
		0% {
			opacity: 0;
		}
		50% {
			opacity: 1;
		}
	}
	@keyframes vfx-pop {
		from {
			transform: translateY(0) scale(0.95);
		}
		to {
			transform: translateY(-4px) scale(1.06);
		}
	}
	.full-host.speaking .mic-led {
		animation: led-blink 420ms ease-in-out infinite alternate;
	}
	@keyframes led-blink {
		from {
			opacity: 0.45;
		}
		to {
			opacity: 1;
		}
	}
	.full-host.hyped .arm-left,
	.full-host.hyped .arm-right {
		transform-box: fill-box;
		transform-origin: center;
		animation: arm-cheer 420ms ease-in-out infinite alternate;
	}
	@keyframes arm-cheer {
		from {
			transform: rotate(-3deg);
		}
		to {
			transform: rotate(4deg);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.character,
		.head,
		.accent-sway,
		.eyes,
		.m-open,
		.m-mid,
		.full-host.speaking .mic-led,
		.full-host.hyped .arm-left,
		.full-host.hyped .arm-right,
		.sing-notes .note-a,
		.sing-notes .note-b,
		.vfx {
			animation: none;
		}
	}
</style>
