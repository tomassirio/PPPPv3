<script lang="ts">
	import type { StickerId } from './prefs.ts';

	interface Props {
		sticker: StickerId;
		mode: 'sp' | 'gba';
		clear?: boolean;
	}
	let { sticker, mode, clear = false }: Props = $props();
</script>

{#if mode === 'sp'}
	<svg class="shell-decal sp" class:clear viewBox="0 0 360 280" preserveAspectRatio="none" aria-hidden="true">
		{#if sticker === 'nes'}
			<!-- Authentic Classic NES controller faceplate: dark charcoal recessed deck + horizontal gray pinstripes + subtle red accents -->
			<rect x="12" y="38" width="336" height="230" rx="14" fill="#1b1d22" opacity="0.88" />
			<rect x="20" y="46" width="320" height="214" rx="10" fill="none" stroke="#8a909b" stroke-width="1.5" opacity="0.55" />
			<!-- Iconic horizontal gray NES controller stripes across the middle band -->
			<g fill="#6d7380" opacity="0.65">
				<rect x="148" y="66" width="64" height="12" rx="3" />
				<rect x="148" y="84" width="64" height="12" rx="3" />
				<rect x="148" y="102" width="64" height="12" rx="3" />
				<rect x="148" y="120" width="64" height="12" rx="3" />
			</g>
			<!-- Classic NES light-gray recess around SELECT / START -->
			<rect x="120" y="220" width="120" height="40" rx="8" fill="#c7cbd2" opacity="0.92" />
			<rect x="124" y="224" width="112" height="32" rx="6" fill="none" stroke="#5b616e" stroke-width="1.2" opacity="0.6" />
			<!-- Classic red NES micro-accent stripe -->
			<rect x="24" y="252" width="62" height="4" rx="2" fill="#d92b24" opacity="0.85" />
			<rect x="274" y="252" width="62" height="4" rx="2" fill="#d92b24" opacity="0.85" />
		{:else if sticker === 'famicom'}
			<!-- Authentic Famicom 20th Anniversary: metallic gold faceplate inlay framed by cream/burgundy -->
			<rect x="14" y="38" width="332" height="228" rx="14" fill="#c89e47" opacity="0.86" />
			<rect x="20" y="44" width="320" height="216" rx="10" fill="none" stroke="#f7e3a4" stroke-width="1.6" opacity="0.7" />
			<rect x="14" y="38" width="332" height="228" rx="14" fill="none" stroke="#6c1322" stroke-width="3" opacity="0.85" />
			<!-- Decorative Famicom burgundy accent bands -->
			<rect x="28" y="246" width="76" height="8" rx="2" fill="#7d1626" opacity="0.88" />
			<rect x="256" y="246" width="76" height="8" rx="2" fill="#7d1626" opacity="0.88" />
			<text x="294" y="64" text-anchor="middle" fill="#6c1322" font-family="sans-serif" font-size="9" font-weight="900" letter-spacing="1.6" opacity="0.78">I · 20TH</text>
		{:else if sticker === 'zelda'}
			<!-- The Legend of Zelda Minish Cap Gold SP: Royal Hyrule Crest & Triforce engraved -->
			<g fill="none" stroke="#5c4206" stroke-width="1.8" stroke-linejoin="round" opacity="0.58">
				<!-- Top flanking Triforce triangles -->
				<g transform="translate(56, 48)">
					<polygon points="0,-10 9,5 -9,5" fill="#5c4206" opacity="0.22" />
					<polygon points="0,-10 4.5,-2.5 -4.5,-2.5" />
					<polygon points="-4.5,-2.5 0,5 -9,5" />
					<polygon points="4.5,-2.5 9,5 0,5" />
				</g>
				<!-- Hyrule Winged Crest lower-right -->
				<g transform="translate(294, 232) scale(0.86)">
					<polygon points="0,-18 10,-2 -10,-2" fill="#5c4206" opacity="0.28" />
					<polygon points="-10,-2 0,14 -20,14" fill="#5c4206" opacity="0.28" />
					<polygon points="10,-2 20,14 0,14" fill="#5c4206" opacity="0.28" />
					<path d="M-36,4 C-26,-6 -16,-6 -10,4 M36,4 C26,-6 16,-6 10,4" stroke-width="2.2" />
					<path d="M-32,12 C-22,6 -16,8 -10,14 M32,12 C22,6 16,8 10,14" stroke-width="1.8" />
				</g>
				<!-- Subtle Hylian corner filigree lower-left -->
				<g transform="translate(64, 236)">
					<path d="M-26,0 L-12,-14 L0,-6 L12,-14 L26,0 L12,14 L0,6 L-12,14 Z" opacity="0.45" />
					<circle cx="0" cy="0" r="4" fill="#5c4206" opacity="0.35" />
				</g>
			</g>
		{:else if sticker === 'tribal'}
			<!-- Iconic 2004 GBA SP Tribal Edition: bold black tribal tattoo flames wrapping both sides -->
			<g fill="#121418" opacity="0.72">
				<!-- Left tribal flame wrapping around D-pad -->
				<path d="M0,44 C26,46 44,58 58,72 C42,66 28,66 18,76 C34,74 44,82 48,92 C32,88 16,96 0,114 Z" />
				<path d="M0,192 C22,202 36,216 54,224 C36,228 24,238 14,254 C36,244 58,244 82,256 C56,262 34,268 0,268 Z" />
				<path d="M88,266 C100,250 112,244 128,242 C116,252 110,260 106,272 Z" />
				<!-- Right tribal flame wrapping around B/A -->
				<path d="M360,44 C334,46 316,58 302,72 C318,66 332,66 342,76 C326,74 316,82 312,92 C328,88 344,96 360,114 Z" />
				<path d="M360,192 C338,202 324,216 306,224 C324,228 336,238 346,254 C324,244 302,244 278,256 C304,262 326,268 360,268 Z" />
				<path d="M272,266 C260,250 248,244 232,242 C244,252 250,260 254,272 Z" />
			</g>
		{:else if sticker === 'magma'}
			<!-- Team Magma SP: obsidian volcanic chevrons + horned M crest -->
			<g opacity="0.62">
				<path d="M0,52 L42,68 L22,82 L50,96 L0,112 Z" fill="#1b0608" />
				<path d="M360,52 L318,68 L338,82 L310,96 L360,112 Z" fill="#1b0608" />
				<path d="M0,226 L86,214 L74,226 L0,238 Z" fill="#1b0608" opacity="0.72" />
				<path d="M0,242 L68,232 L58,242 L0,252 Z" fill="#ffd166" opacity="0.55" />
				<g transform="translate(268, 206) scale(0.44)">
					<path d="M16 108 L26 33 L11 18 L43 35 L64 60 L85 35 L117 18 L102 33 L112 108 L85 108 L81 67 L64 90 L47 67 L43 108 Z" fill="#1b0608" stroke="#ffd166" stroke-width="5" stroke-linejoin="round" />
				</g>
			</g>
		{:else if sticker === 'aqua'}
			<!-- Team Aqua SP: pirate bandana stripes + finned A crest -->
			<g opacity="0.64">
				<g fill="none" stroke="#061838" stroke-width="4" stroke-linecap="round" opacity="0.72">
					<path d="M0,62 C24,52 44,72 68,60" />
					<path d="M0,76 C24,66 44,86 68,74" />
					<path d="M360,62 C336,52 316,72 292,60" />
					<path d="M360,76 C336,66 316,86 292,74" />
				</g>
				<path d="M0,230 C32,216 62,232 94,220 L88,232 C58,244 28,228 0,242 Z" fill="#e8fbff" opacity="0.55" />
				<g transform="translate(268, 206) scale(0.44)">
					<path d="M64 13 L103 86 L117 98 L94 107 L82 107 L74 85 L54 85 L46 107 L34 107 L11 98 L25 86 Z M64 46 L56 68 L72 68 Z" fill-rule="evenodd" fill="#061838" stroke="#c2f2ff" stroke-width="5" stroke-linejoin="round" />
				</g>
			</g>
		{:else if sticker === 'groudon'}
			<!-- Pokémon Ruby Groudon SP: black tribal magma plates + Omega (Ω) crest -->
			<g fill="#1b0608" stroke="#1b0608" opacity="0.62">
				<!-- Groudon jagged dorsal magma plates on outer edges -->
				<path d="M0,48 L36,64 L16,74 L44,88 L10,98 L0,108 Z" stroke="none" />
				<path d="M360,48 L324,64 L344,74 L316,88 L350,98 L360,108 Z" stroke="none" />
				<!-- Groudon iconic clawed silhouette / magma stripes lower-left -->
				<path d="M18,224 L56,208 L46,226 L84,216 L66,238 L102,240 L62,256 L22,252 Z" stroke="none" />
				<!-- Omega crest lower-right -->
				<g transform="translate(296, 232)" fill="none" stroke-width="4.5" stroke-linecap="round">
					<path d="M-16,14 H-7 C-15,6 -16,-14 0,-14 C16,-14 15,6 7,14 H16" />
					<circle cx="0" cy="-2" r="24" stroke-width="1.6" stroke-dasharray="6 4" opacity="0.55" />
				</g>
			</g>
		{:else if sticker === 'kyogre'}
			<!-- Pokémon Sapphire Kyogre SP: luminous crimson/navy ocean wave markings + Alpha (α) crest -->
			<g opacity="0.66">
				<!-- Kyogre red/cyan glowing dorsal markings -->
				<g fill="none" stroke="#ff3b4a" stroke-width="2.6" stroke-linecap="round" opacity="0.72">
					<path d="M12,56 C30,52 44,62 56,54 M16,66 C34,62 46,72 60,64" />
					<path d="M348,56 C330,52 316,62 304,54 M344,66 C326,62 314,72 300,64" />
				</g>
				<!-- Sweeping Kyogre fin silhouette lower-left -->
				<path d="M18,248 C34,214 68,208 102,226 C78,228 60,238 46,254 Z" fill="#061430" opacity="0.62" />
				<path d="M34,234 C54,224 72,224 88,230" fill="none" stroke="#ff3b4a" stroke-width="2.2" stroke-linecap="round" />
				<!-- Alpha crest lower-right -->
				<g transform="translate(296, 232)" fill="none" stroke="#061430" stroke-width="4.2" stroke-linecap="round">
					<path d="M16,-10 C6,14 -16,16 -16,0 C-16,-16 6,-14 16,10" />
					<circle cx="0" cy="0" r="24" stroke="#7dd3fc" stroke-width="1.5" stroke-dasharray="6 4" opacity="0.6" />
				</g>
			</g>
		{:else if sticker === 'rayquaza'}
			<!-- Pokémon Emerald Rayquaza SP: black serpent silhouette + iconic golden rings & lines -->
			<g opacity="0.76">
				<!-- Coiled dragon silhouette across lower corners -->
				<path d="M14,250 C28,214 64,208 98,224 C84,236 62,248 34,258 Z" fill="#071f11" opacity="0.58" />
				<path d="M346,250 C332,214 296,208 262,224 C276,236 298,248 326,258 Z" fill="#071f11" opacity="0.58" />
				<!-- Iconic Rayquaza gold rings & neon lines -->
				<g fill="none" stroke="#f5cb36" stroke-width="2.4" stroke-linecap="round">
					<circle cx="52" cy="54" r="7" />
					<path d="M18,54 H41 M63,54 H90" />
					<circle cx="308" cy="54" r="7" />
					<path d="M270,54 H297 M319,54 H342" />
					<circle cx="62" cy="234" r="8" />
					<path d="M26,234 H50 M74,234 H96" />
					<circle cx="298" cy="234" r="8" />
					<path d="M264,234 H286 M310,234 H334" />
				</g>
			</g>
		{:else if sticker === 'pikachu'}
			<!-- Pokémon Center Pikachu SP: rosy red cheeks, cute eyes/ears accents & lightning tail sticker -->
			<g opacity="0.88">
				<!-- Rosy Pikachu cheeks flanking the bottom corners -->
				<circle cx="48" cy="234" r="19" fill="#e53528" opacity="0.82" />
				<circle cx="312" cy="234" r="19" fill="#e53528" opacity="0.82" />
				<!-- Cute Pikachu smile/nose emblem above speaker -->
				<path d="M174,154 L180,158 L186,154" fill="none" stroke="#3b2310" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" opacity="0.55" />
				<!-- Lightning bolt tail sticker upper-right -->
				<path d="M284,42 L302,42 L294,54 L310,54 L288,74 L294,58 L280,58 Z" fill="#a8670a" stroke="#452c18" stroke-width="1.5" stroke-linejoin="round" />
				<!-- Dark brown ear tips upper-left -->
				<path d="M22,42 L54,48 L36,64 Z" fill="#3a2312" opacity="0.72" />
			</g>
		{:else if sticker === 'torchic'}
			<!-- Pokémon Center Torchic SP: warm golden crest feathers & Torchic head silhouette -->
			<g opacity="0.76">
				<!-- Golden head crest feathers upper-right -->
				<path d="M286,68 C280,50 288,40 296,52 C300,38 312,40 308,56 C318,46 326,56 314,68 Z" fill="#ffd447" stroke="#8c3305" stroke-width="1.6" stroke-linejoin="round" />
				<!-- Torchic silhouette lower-left & lower-right -->
				<g transform="translate(60, 234)" fill="#8c3305" opacity="0.55">
					<circle cx="0" cy="4" r="16" />
					<path d="M-8,-10 L-12,-24 L-2,-14 L4,-26 L8,-12 L16,-20 L10,-6 Z" fill="#ffd447" />
					<polygon points="14,2 24,6 14,10" fill="#ffd447" />
				</g>
				<g transform="translate(300, 236)" fill="none" stroke="#ffd447" stroke-width="2.2" opacity="0.72">
					<path d="M-16,8 C-8,-6 8,-6 16,8 M-10,0 C-4,-12 4,-12 10,0" stroke-linecap="round" />
				</g>
			</g>
		{:else if sticker === 'charizard'}
			<!-- Pokémon Center Charizard SP: fiery dragon wing silhouette & tail flame sticker -->
			<g opacity="0.72">
				<!-- Dragon wing silhouette lower-left -->
				<path d="M18,256 C24,220 52,206 94,214 C76,222 68,232 82,240 C64,242 54,250 48,260 Z" fill="#1b0a05" />
				<path d="M28,248 C38,228 58,218 78,220" fill="none" stroke="#22a699" stroke-width="2.4" stroke-linecap="round" opacity="0.75" />
				<!-- Tail flame sticker lower-right -->
				<g transform="translate(300, 232)">
					<path d="M0,-22 C14,-8 18,6 0,20 C-18,6 -14,-8 0,-22 Z" fill="#ffd54f" />
					<path d="M0,-10 C8,0 10,8 0,16 C-10,8 -8,0 0,-10 Z" fill="#ff5722" />
				</g>
				<!-- Subtle flame swoosh upper-right -->
				<path d="M276,58 C294,44 316,44 334,58 C316,54 298,56 276,58 Z" fill="#ffd54f" opacity="0.6" />
			</g>
		{:else if sticker === 'venusaur'}
			<!-- Pokémon Center Venusaur SP: tropical palm leaves & crimson flower petals -->
			<g opacity="0.74">
				<!-- Palm leaf silhouette lower-left -->
				<path d="M22,256 C26,224 56,210 92,222 C70,228 54,240 44,256 Z" fill="#133d1e" />
				<path d="M26,252 L74,224" stroke="#8ce09b" stroke-width="1.6" />
				<!-- Iconic Venusaur blossom lower-right -->
				<g transform="translate(298, 234)">
					<g fill="#d64259">
						<ellipse cx="0" cy="-12" rx="7" ry="11" />
						<ellipse cx="12" cy="-3" rx="11" ry="7" />
						<ellipse cx="7" cy="11" rx="8" ry="10" />
						<ellipse cx="-7" cy="11" rx="8" ry="10" />
						<ellipse cx="-12" cy="-3" rx="11" ry="7" />
					</g>
					<circle cx="0" cy="0" r="6" fill="#f5cf47" />
					<circle cx="-2" cy="-12" r="1.6" fill="#fff" opacity="0.8" />
					<circle cx="12" cy="-4" r="1.6" fill="#fff" opacity="0.8" />
					<circle cx="-11" cy="-2" r="1.6" fill="#fff" opacity="0.8" />
				</g>
			</g>
		{:else if sticker === 'celebi'}
			<!-- Pokémon Center Celebi Edition: forest fairy silhouette & time-travel sparkles -->
			<g opacity="0.72">
				<!-- Celebi onion-head & fairy wing silhouette lower-left -->
				<g transform="translate(58, 236)" fill="#2d5920">
					<path d="M0,-22 C12,-10 14,4 0,12 C-14,4 -12,-10 0,-22 Z" opacity="0.55" />
					<ellipse cx="-14" cy="2" rx="10" ry="5" transform="rotate(-24 -14 2)" opacity="0.38" />
					<ellipse cx="14" cy="2" rx="10" ry="5" transform="rotate(24 14 2)" opacity="0.38" />
				</g>
				<!-- Floating forest sparkles -->
				<g fill="#f7ffe0" opacity="0.85">
					<path d="M300,218 L303,228 L313,231 L303,234 L300,244 L297,234 L287,231 L297,228 Z" />
					<path d="M276,244 L278,249 L283,251 L278,253 L276,258 L274,253 L269,251 L274,249 Z" />
					<path d="M312,48 L314,54 L320,56 L314,58 L312,64 L310,58 L304,56 L310,54 Z" />
				</g>
			</g>
		{:else if sticker === 'suicune'}
			<!-- Pokémon Center Suicune Edition: crystal crest & flowing aurora ribbons -->
			<g opacity="0.72">
				<!-- Crystal diamond crest lower-right -->
				<g transform="translate(298, 232)" fill="none" stroke="#e0f2fe" stroke-width="2">
					<polygon points="0,-18 12,-4 6,16 -6,16 -12,-4" fill="#38bdf8" opacity="0.32" />
					<path d="M0,-18 V16 M-12,-4 H12" opacity="0.65" />
				</g>
				<!-- Flowing Suicune aurora ribbons lower-left & top-right -->
				<g fill="none" stroke="#f8fafc" stroke-width="2.4" stroke-linecap="round" opacity="0.65">
					<path d="M18,248 C38,224 64,244 92,222" />
					<path d="M22,258 C44,236 68,254 96,234" opacity="0.5" />
					<path d="M268,54 C290,42 314,62 338,48" />
				</g>
			</g>
		{:else if sticker === 'eon'}
			<!-- Pokémon Center Latios & Latias: twin Eon wing silhouettes (Latias red left, Latios blue right) -->
			<g opacity="0.76">
				<path d="M18,250 C26,216 58,208 94,226 C72,230 56,240 42,256 Z" fill="#fff" opacity="0.34" />
				<polygon points="62,226 74,234 62,242 50,234" fill="none" stroke="#fff" stroke-width="2.2" opacity="0.72" />
				<path d="M342,250 C334,216 302,208 266,226 C288,230 304,240 318,256 Z" fill="#fff" opacity="0.34" />
				<polygon points="298,226 310,234 298,242 286,234" fill="none" stroke="#fff" stroke-width="2.2" opacity="0.72" />
			</g>
		{:else if sticker === 'spongebob'}
			<!-- SpongeBob SquarePants SP: organic sponge pores + shirt collar & red tie along bottom -->
			<g opacity="0.88">
				<!-- Classic olive-gold sponge pores -->
				<g fill="#c9a812" opacity="0.55">
					<circle cx="34" cy="54" r="9" />
					<circle cx="52" cy="64" r="5" />
					<circle cx="322" cy="52" r="10" />
					<circle cx="302" cy="64" r="5" />
					<circle cx="38" cy="212" r="8" />
					<circle cx="320" cy="208" r="9" />
					<circle cx="298" cy="220" r="4.5" />
				</g>
				<!-- White shirt strip & brown pants strip at bottom edge with tiny red tie! -->
				<rect x="0" y="256" width="360" height="10" fill="#ffffff" opacity="0.92" />
				<rect x="0" y="266" width="360" height="14" fill="#8b4d1d" opacity="0.94" />
				<!-- Tiny red tie dead center -->
				<polygon points="174,256 186,256 183,262 186,272 180,277 174,272 177,262" fill="#dc2626" />
			</g>
		{:else if sticker === 'kingdom'}
			<!-- Kingdom Hearts Chain of Memories SP: etched silver crown & heart filigree -->
			<g fill="none" stroke="#363e4d" stroke-width="1.8" stroke-linejoin="round" opacity="0.52">
				<!-- Sora Crown lower-left -->
				<g transform="translate(58, 236)">
					<path d="M-16,10 L-20,-8 L-8,2 L0,-12 L8,2 L20,-8 L16,10 Z" fill="#363e4d" opacity="0.2" />
				</g>
				<!-- Kingdom Heart crest lower-right -->
				<g transform="translate(300, 234)">
					<path d="M0,14 C-18,2 -20,-14 -8,-14 C-2,-14 0,-8 0,-8 C0,-8 2,-14 8,-14 C20,-14 18,2 0,14 Z" fill="#363e4d" opacity="0.2" />
					<path d="M-8,-16 L0,-24 L8,-16" />
				</g>
				<circle cx="304" cy="54" r="9" stroke-dasharray="3 3" />
				<circle cx="56" cy="54" r="9" stroke-dasharray="3 3" />
			</g>
		{:else if sticker === 'fzero'}
			<!-- F-Zero Hot Violet: high-speed neon racing stripes & lightning emblem -->
			<g opacity="0.78">
				<path d="M0,224 L106,204 L100,214 L0,234 Z" fill="#38bdf8" opacity="0.75" />
				<path d="M0,238 L92,220 L86,228 L0,246 Z" fill="#facc15" opacity="0.72" />
				<path d="M360,224 L254,204 L260,214 L360,234 Z" fill="#38bdf8" opacity="0.75" />
				<path d="M360,238 L268,220 L274,228 L360,246 Z" fill="#facc15" opacity="0.72" />
			</g>
		{/if}
	</svg>
{:else}
	<!-- Landscape Original GBA (AGB-001): wing artwork placed cleanly on left (x: 0..176) & right (x: 664..840) -->
	<svg class="shell-decal gba" class:clear viewBox="0 0 840 390" preserveAspectRatio="xMidYMid slice" aria-hidden="true">
		{#if sticker === 'nes'}
			<rect x="10" y="42" width="160" height="334" rx="18" fill="#1b1d22" opacity="0.86" />
			<rect x="670" y="42" width="160" height="334" rx="18" fill="#1b1d22" opacity="0.86" />
			<g fill="#6d7380" opacity="0.6">
				<rect x="26" y="64" width="128" height="10" rx="3" />
				<rect x="26" y="80" width="128" height="10" rx="3" />
				<rect x="686" y="64" width="128" height="10" rx="3" />
				<rect x="686" y="80" width="128" height="10" rx="3" />
			</g>
			<rect x="684" y="318" width="132" height="44" rx="10" fill="#c7cbd2" opacity="0.9" />
			<rect x="28" y="302" width="124" height="4" rx="2" fill="#d92b24" opacity="0.88" />
		{:else if sticker === 'famicom'}
			<rect x="12" y="42" width="156" height="332" rx="18" fill="#c89e47" opacity="0.86" stroke="#6c1322" stroke-width="3" />
			<rect x="672" y="42" width="156" height="332" rx="18" fill="#c89e47" opacity="0.86" stroke="#6c1322" stroke-width="3" />
			<rect x="26" y="294" width="128" height="8" rx="2" fill="#7d1626" opacity="0.85" />
			<rect x="686" y="294" width="128" height="8" rx="2" fill="#7d1626" opacity="0.85" />
		{:else if sticker === 'zelda'}
			<g fill="none" stroke="#5c4206" stroke-width="2" stroke-linejoin="round" opacity="0.58">
				<g transform="translate(92, 82)">
					<polygon points="0,-16 14,8 -14,8" fill="#5c4206" opacity="0.24" />
					<polygon points="0,-16 7,-4 -7,-4" />
					<polygon points="-7,-4 0,8 -14,8" />
					<polygon points="7,-4 14,8 0,8" />
				</g>
				<g transform="translate(748, 86)">
					<polygon points="0,-14 12,8 -12,8" fill="#5c4206" opacity="0.24" />
					<path d="M-38,4 C-26,-8 -16,-6 -10,4 M38,4 C26,-8 16,-6 10,4" stroke-width="2.2" />
				</g>
			</g>
		{:else if sticker === 'tribal'}
			<g fill="#121418" opacity="0.72">
				<path d="M0,56 C38,58 64,74 86,94 C60,84 40,86 24,100 C46,96 62,108 68,124 C42,116 20,128 0,152 Z" />
				<path d="M0,254 C30,268 54,288 80,298 C54,302 36,314 20,334 C50,322 80,322 114,338 C76,346 42,352 0,352 Z" />
				<path d="M840,56 C802,58 776,74 754,94 C780,84 800,86 816,100 C794,96 778,108 772,124 C798,116 820,128 840,152 Z" />
				<path d="M840,254 C810,268 786,288 760,298 C786,302 804,314 820,334 C790,322 760,322 726,338 C764,346 798,352 840,352 Z" />
			</g>
		{:else if sticker === 'magma'}
			<g opacity="0.64">
				<path d="M0,58 L58,82 L30,98 L68,118 L0,140 Z" fill="#1b0608" />
				<path d="M840,58 L782,82 L810,98 L772,118 L840,140 Z" fill="#1b0608" />
				<g transform="translate(64, 260) scale(0.48)">
					<path d="M16 108 L26 33 L11 18 L43 35 L64 60 L85 35 L117 18 L102 33 L112 108 L85 108 L81 67 L64 90 L47 67 L43 108 Z" fill="#1b0608" stroke="#ffd166" stroke-width="5" stroke-linejoin="round" />
				</g>
				<g transform="translate(716, 260) scale(0.48)">
					<path d="M16 108 L26 33 L11 18 L43 35 L64 60 L85 35 L117 18 L102 33 L112 108 L85 108 L81 67 L64 90 L47 67 L43 108 Z" fill="#1b0608" stroke="#ffd166" stroke-width="5" stroke-linejoin="round" />
				</g>
			</g>
		{:else if sticker === 'aqua'}
			<g opacity="0.66">
				<g fill="none" stroke="#061838" stroke-width="4.5" stroke-linecap="round" opacity="0.72">
					<path d="M16,78 C50,64 84,92 122,74 M22,96 C56,82 90,110 128,92" />
					<path d="M824,78 C790,64 756,92 718,74 M818,96 C784,82 750,110 712,92" />
				</g>
				<g transform="translate(64, 260) scale(0.48)">
					<path d="M64 13 L103 86 L117 98 L94 107 L82 107 L74 85 L54 85 L46 107 L34 107 L11 98 L25 86 Z M64 46 L56 68 L72 68 Z" fill-rule="evenodd" fill="#061838" stroke="#c2f2ff" stroke-width="5" stroke-linejoin="round" />
				</g>
				<g transform="translate(716, 260) scale(0.48)">
					<path d="M64 13 L103 86 L117 98 L94 107 L82 107 L74 85 L54 85 L46 107 L34 107 L11 98 L25 86 Z M64 46 L56 68 L72 68 Z" fill-rule="evenodd" fill="#061838" stroke="#c2f2ff" stroke-width="5" stroke-linejoin="round" />
				</g>
			</g>
		{:else if sticker === 'groudon'}
			<g fill="#1b0608" stroke="#1b0608" opacity="0.62">
				<path d="M0,62 L54,84 L26,98 L64,116 L18,132 L0,144 Z" stroke="none" />
				<path d="M840,62 L786,84 L814,98 L776,116 L822,132 L840,144 Z" stroke="none" />
				<g transform="translate(92, 290)" fill="none" stroke-width="4.5" stroke-linecap="round">
					<path d="M-16,14 H-7 C-15,6 -16,-14 0,-14 C16,-14 15,6 7,14 H16" />
				</g>
			</g>
		{:else if sticker === 'kyogre'}
			<g opacity="0.68">
				<g fill="none" stroke="#ff3b4a" stroke-width="2.8" stroke-linecap="round">
					<path d="M22,78 C52,70 84,86 114,74 M28,92 C58,84 88,98 118,88" />
					<path d="M818,78 C788,70 756,86 726,74 M812,92 C782,84 752,98 722,88" />
				</g>
				<g transform="translate(92, 290)" fill="none" stroke="#061430" stroke-width="4.2" stroke-linecap="round">
					<path d="M16,-10 C6,14 -16,16 -16,0 C-16,-16 6,-14 16,10" />
				</g>
			</g>
		{:else if sticker === 'rayquaza'}
			<g fill="none" stroke="#f5cb36" stroke-width="2.6" stroke-linecap="round" opacity="0.78">
				<circle cx="92" cy="82" r="9" />
				<path d="M32,82 H76 M108,82 H152" />
				<circle cx="748" cy="86" r="9" />
				<path d="M688,86 H732 M764,86 H808" />
				<circle cx="92" cy="294" r="9" />
				<path d="M36,294 H76 M108,294 H148" />
			</g>
		{:else if sticker === 'pikachu'}
			<g opacity="0.86">
				<circle cx="52" cy="286" r="22" fill="#e53528" opacity="0.82" />
				<circle cx="788" cy="286" r="22" fill="#e53528" opacity="0.82" />
				<path d="M726,64 L748,64 L738,80 L758,80 L730,106 L738,86 L720,86 Z" fill="#a8670a" stroke="#452c18" stroke-width="1.6" stroke-linejoin="round" />
				<path d="M24,60 L72,70 L46,94 Z" fill="#3a2312" opacity="0.72" />
			</g>
		{:else if sticker === 'torchic'}
			<g opacity="0.76">
				<path d="M726,96 C718,74 728,60 738,76 C744,58 758,62 754,82 C768,70 778,82 762,96 Z" fill="#ffd447" stroke="#8c3305" stroke-width="1.8" stroke-linejoin="round" />
				<g transform="translate(92, 290)" fill="#8c3305" opacity="0.52">
					<circle cx="0" cy="4" r="18" />
					<polygon points="16,2 28,6 16,10" fill="#ffd447" />
				</g>
			</g>
		{:else if sticker === 'charizard'}
			<g opacity="0.76">
				<path d="M24,306 C32,268 68,256 122,268 C98,278 86,292 104,302 C82,304 68,312 60,322 Z" fill="#1b0a05" />
				<g transform="translate(748, 86)">
					<path d="M0,-24 C16,-8 20,8 0,22 C-20,8 -16,-8 0,-24 Z" fill="#ffd54f" />
					<path d="M0,-12 C9,0 11,8 0,18 C-11,8 -9,0 0,-12 Z" fill="#ff5722" />
				</g>
			</g>
		{:else if sticker === 'venusaur'}
			<g opacity="0.76">
				<path d="M24,308 C32,272 72,258 118,272 C92,280 72,294 58,312 Z" fill="#133d1e" />
				<g transform="translate(748, 88) scale(0.95)">
					<g fill="#d64259">
						<ellipse cx="0" cy="-12" rx="7" ry="11" />
						<ellipse cx="12" cy="-3" rx="11" ry="7" />
						<ellipse cx="7" cy="11" rx="8" ry="10" />
						<ellipse cx="-7" cy="11" rx="8" ry="10" />
						<ellipse cx="-12" cy="-3" rx="11" ry="7" />
					</g>
					<circle cx="0" cy="0" r="6" fill="#f5cf47" />
				</g>
			</g>
		{:else if sticker === 'celebi'}
			<g opacity="0.78">
				<g transform="translate(92, 82)" fill="#2d5920" opacity="0.58">
					<path d="M0,-22 C12,-10 14,4 0,12 C-14,4 -12,-10 0,-22 Z" />
				</g>
				<g fill="#f7ffe0" opacity="0.88">
					<path d="M748,72 L752,84 L764,88 L752,92 L748,104 L744,92 L732,88 L744,84 Z" />
					<path d="M92,276 L95,284 L103,287 L95,290 L92,298 L89,290 L81,287 L89,284 Z" />
				</g>
			</g>
		{:else if sticker === 'suicune'}
			<g opacity="0.76">
				<g transform="translate(748, 86)" fill="none" stroke="#e0f2fe" stroke-width="2">
					<polygon points="0,-18 12,-4 6,16 -6,16 -12,-4" fill="#38bdf8" opacity="0.34" />
				</g>
				<g fill="none" stroke="#f8fafc" stroke-width="2.6" stroke-linecap="round" opacity="0.65">
					<path d="M24,292 C54,268 92,294 134,272" />
					<path d="M28,306 C60,284 96,306 138,286" opacity="0.5" />
				</g>
			</g>
		{:else if sticker === 'eon'}
			<g opacity="0.78">
				<polygon points="92,70 108,82 92,94 76,82" fill="none" stroke="#fff" stroke-width="2.6" opacity="0.78" />
				<polygon points="748,74 764,86 748,98 732,86" fill="none" stroke="#fff" stroke-width="2.6" opacity="0.78" />
			</g>
		{:else if sticker === 'spongebob'}
			<g opacity="0.88">
				<g fill="#c9a812" opacity="0.56">
					<circle cx="48" cy="78" r="12" />
					<circle cx="76" cy="94" r="6" />
					<circle cx="792" cy="78" r="12" />
					<circle cx="762" cy="96" r="6" />
					<circle cx="46" cy="278" r="10" />
					<circle cx="798" cy="244" r="9" />
				</g>
				<rect x="0" y="366" width="840" height="10" fill="#ffffff" opacity="0.92" />
				<rect x="0" y="376" width="840" height="14" fill="#8b4d1d" opacity="0.94" />
			</g>
		{:else if sticker === 'kingdom'}
			<g fill="none" stroke="#363e4d" stroke-width="2" stroke-linejoin="round" opacity="0.54">
				<g transform="translate(92, 82)">
					<path d="M-18,12 L-22,-8 L-8,2 L0,-14 L8,2 L22,-8 L18,12 Z" fill="#363e4d" opacity="0.22" />
				</g>
				<g transform="translate(748, 86)">
					<path d="M0,16 C-20,2 -22,-16 -9,-16 C-2,-16 0,-9 0,-9 C0,-9 2,-16 9,-16 C22,-16 20,2 0,16 Z" fill="#363e4d" opacity="0.22" />
				</g>
			</g>
		{:else if sticker === 'fzero'}
			<g opacity="0.78">
				<path d="M0,274 L152,248 L144,260 L0,286 Z" fill="#38bdf8" opacity="0.75" />
				<path d="M0,292 L134,268 L128,278 L0,302 Z" fill="#facc15" opacity="0.72" />
				<path d="M840,274 L688,248 L696,260 L840,286 Z" fill="#38bdf8" opacity="0.75" />
				<path d="M840,292 L706,268 L712,278 L840,302 Z" fill="#facc15" opacity="0.72" />
			</g>
		{/if}
	</svg>
{/if}

<style>
	.shell-decal {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		pointer-events: none;
		z-index: 0;
	}
	.shell-decal.clear {
		opacity: 0.84;
	}
	.shell-decal.gba {
		display: none;
	}
	@media (max-height: 500px) and (max-width: 960px) {
		.shell-decal.sp {
			display: none;
		}
		.shell-decal.gba {
			display: block;
		}
	}
</style>
