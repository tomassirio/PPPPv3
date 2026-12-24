// WarInk's shaders, in the site's own ink: the flat colours, stripes and dots of WarBar, with the square
// pixels and pale borders of the turf map. Everything is in CSS pixels from the top left.
export const VERT = 'attribute vec2 a;void main(){gl_Position=vec4(a,0.,1.);}';

export const FRAG = `
precision highp float;
uniform vec2 size, front, cold, hit, flow; // front: each side's share; hit: seconds since the slam, 1 for the lead; flow: each ink's drift
uniform float dpr, time, side, edge, cell, quiet;

float hash(vec2 p) { p = fract(p * vec2(123.34, 456.21)); p += dot(p, p + 45.32); return fract(p.x * p.y); }
float noise(vec2 p) {
	vec2 i = floor(p), f = fract(p);
	f = f * f * (3. - 2. * f);
	return mix(mix(hash(i), hash(i + vec2(1, 0)), f.x), mix(hash(i + vec2(0, 1)), hash(i + vec2(1, 1)), f.x), f.y);
}

// Which squares take the next tone where two meet: the 4x4 checker of a Game Boy's gradients, 0 to 1.
float two(vec2 a) { a = floor(mod(a, 2.)); return mod(2. * a.x + 3. * a.y, 4.); }
float dither(vec2 q) { vec2 c = floor(q / cell); return (4. * two(c) + two(floor(c / 2.)) + .5) / 16.; }

// One side's ink. d: pixels behind its front; x: 1 when it runs right, -1 left; q: the pixel's square.
vec3 ink(vec2 p, vec2 q, float x, float d, float drift, vec3 deep, vec3 mid, vec3 pale, float c) {
	// Five flat tones, dark at the home end and light at the front.
	float near = 1. - clamp(d / (size.x * .5), 0., 1.);
	near *= near;
	float tone = floor(near * 4. + dither(q)) / 4.;
	vec3 col = mix(deep, mid, mix(near, tone, cell > 2.5 ? 1. : .5)); // small squares: a quieter checker
	col = mix(col, pale, .42 * step(dither(q), 1. - d / (edge * 3.2)));
	// WarBar's stripes, drifting to the front.
	float stripe = abs(fract((p.x * x - drift + p.y * .5) / 22.) - .5) * 22.;
	col += .06 * smoothstep(5. + .5 / dpr, 5. - .5 / dpr, stripe);
	// The map's border.
	col = mix(col, mix(pale, vec3(1.), .35), step(d, cell * 1.01));
	// Cold: the colour drains to slate.
	vec3 slate = mix(vec3(.13, .16, .20), vec3(.34, .39, .45), dot(col, vec3(.3, .55, .15)));
	return mix(col, mix(slate, col, .14), c);
}

void main() {
	vec2 p = vec2(gl_FragCoord.x / dpr, size.y - gl_FragCoord.y / dpr);
	vec2 q = (floor(p / cell) + .5) * cell;

	// The fronts, in squares: a slow swell and quick teeth.
	float swell = noise(vec2(q.y / 15., time * .5)) - .5;
	float teeth = noise(vec2(q.y / (cell * 1.7), time * 1.1 + 9.)) - .5;
	float bite = edge * (1.1 * swell + .9 * teeth) * (1. + 1.4 * exp(-hit.x * 3.));
	float xm = front.x * size.x + bite;
	float xa = size.x - front.y * size.x + edge * (noise(vec2(q.y / (cell * 1.8), time * .9 + 40.)) - .5) * 1.8;
	float gap = size.x * (1. - front.x - front.y);
	float meet = step(gap, max(edge * .8, 5.));
	xa = mix(xa, xm, meet);
	if (front.x <= .002) xm = -99.;
	if (front.y <= .002) xa = size.x + 99.;
	float dm = xm - q.x, da = q.x - xa;

	// Land nobody holds: the map's dotted dark.
	vec3 col = vec3(.082, .106, .129);
	col += .085 * (1. - smoothstep(1., 1.7, length(mod(p, 9.) - 4.5)));

	vec3 mDeep = vec3(.74, .22, .14), mMid = vec3(.93, .40, .27), mPale = vec3(1., .66, .54);
	vec3 aDeep = vec3(.09, .40, .68), aMid = vec3(.22, .67, .96), aPale = vec3(.62, .88, 1.);
	float ahead = smoothstep(-.1, .1, front.x - front.y);
	if (da >= 0.) col = ink(p, q, -1., da, flow.y, aDeep, aMid, aPale, cold.y) * mix(1.06, .88, ahead);
	if (dm > 0.) col = ink(p, q, 1., dm, flow.x, mDeep, mMid, mPale, cold.x) * mix(.88, 1.06, ahead);

	// Where they meet: WarBar's gold spark.
	float seam = abs(p.x - xm);
	float beat = .8 + .2 * sin(time * 4.5);
	float alive = 1. - .6 * max(cold.x, cold.y);
	col = mix(col, vec3(1., .85, .45), meet * step(abs(q.x - xm), cell * .75) * alive);
	col += meet * alive * beat * vec3(1., .72, .25) * exp(-seam / (edge * .8)) * .38;

	// A slam: the front flashes, bands of light run back through your ink, square sparks fly at them.
	if (hit.x >= 0. && hit.x < 1.6) {
		float mine = side < .5 ? dm : da;
		float dir = side < .5 ? 1. : -1.;
		float x0 = side < .5 ? front.x * size.x : size.x * (1. - front.y);
		vec3 tint = side < .5 ? mPale : aPale;
		float e = exp(-hit.x * 3.2);
		if (mine > 0.) {
			// The bands lean like the stripes.
			float lean = dir * (x0 - p.x) + (size.y * .5 - p.y) * .5;
			float run = hit.x * (460. + size.x * .4), fade = exp(-hit.x * 1.4);
			float w = 14. + 34. * hit.x;
			float band = step(abs(lean - run), w) * .35 + step(abs(lean - run + w * 1.7), w * .3) * .35;
			if (hit.y > .5) band += step(.28, hit.x) * step(abs(lean - run + 130. + size.x * .11), w * .8) * .35;
			col = mix(col, mix(tint, vec3(1.), .4), band * fade);
			col = mix(col, tint, e * .30);
			col = mix(col, vec3(1., .985, .95), step(mine, edge * (.4 + 1.5 * e) * (.7 + .6 * dither(q))) * min(1., e * 1.7));
		}
		// Sparks: single squares, each with a fading tail.
		for (int i = 0; i < 22; i++) {
			float f = float(i);
			vec2 r = vec2(hash(vec2(f, 1.7)), hash(vec2(f, 9.1)));
			float life = 1. - hit.x / (.45 + .75 * r.x);
			vec2 at = vec2(x0 + dir * edge * (1.5 + 14. * r.y) * (1. - exp(-hit.x * 3.6)), size.y * (.5 + (hash(vec2(f, 4.4)) - .5) * (.8 + hit.x * 1.2)) + 20. * hit.x * hit.x);
			vec2 off = q - (floor(at / cell) + .5) * cell;
			float behind = -off.x * dir / cell;
			float tail = 1. + 4. * exp(-hit.x * 5.) * r.y;
			if (life > 0. && abs(off.y) < cell * .5 && behind > -.5 && behind < tail)
				col = mix(col, mix(tint, vec3(1.), .5 * life), clamp(1. - behind / (tail + .5), 0., 1.) * min(1., life * 3.));
		}
	}

	// WarBar's wet light on top and shade at the foot; round the game the ink is quieter.
	if (quiet < .5) {
		col += .11 * (1. - smoothstep(0., size.y * .46, p.y));
		col += .16 * step(p.y, 1.);
		col *= 1. - .22 * step(size.y - 1.5, p.y);
	} else col *= .74;
	gl_FragColor = vec4(clamp(col, 0., 1.), 1.);
}`;
