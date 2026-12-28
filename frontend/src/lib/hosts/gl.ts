// Draws a host on a WebGL2 canvas. motion.ts says where everything is; this only uploads and paints it: the parts go
// to a texture first, so the cream sticker edge, the after-image and the fade see one whole figure.
import type { Mood } from '../report.ts';
import { build, type Motion, type Rig } from './motion.ts';
import { art } from './still.ts';
import rigJson from './art/rig.json';

export const rig = rigJson as unknown as Rig;

const VERT = `#version 300 es
in vec2 p; in vec2 u; uniform vec4 m; out vec2 v;
void main() { v = u; gl_Position = vec4(p * m.xy + m.zw, 0, 1); }`;
// ink.a > 0 paints the shape in one colour; line > 0 adds the cream edge that many pixels wide.
const FRAG = `#version 300 es
precision highp float;
in vec2 v; out vec4 o;
uniform sampler2D t; uniform vec2 px; uniform vec4 ink; uniform float line;
void main() {
	vec4 c = texture(t, v);
	if (ink.a > 0.) { o = vec4(ink.rgb, 1) * c.a * ink.a; return; }
	if (line > 0. && c.a < 1.) {
		float e = 0.;
		for (int i = 0; i < 20; i++) {
			float g = float(i) * .31416;
			vec2 r = vec2(cos(g), sin(g)) * px * line;
			e = max(e, max(texture(t, v + r).a, texture(t, v + r * .55).a));
		}
		c += vec4(1., .973, .933, 1.) * e * (1. - c.a);
	}
	o = c;
}`;

type Piece = { vao: WebGLVertexArrayObject; at: WebGLBuffer; tex: WebGLTexture };
type Drawn = { parts: (Piece & { n: number })[]; face: Record<string, Piece> };

// Nothing here may hold the page up: the game's sound passes through it and has 64 ms in hand.
let slice = 0;
/** Before each upload: at most 4 ms of them in a row, then the page gets a go. */
async function turn() {
	if (performance.now() - slice < 4) return;
	await new Promise((r) => setTimeout(r));
	slice = performance.now();
}

export class HostGL {
	private readonly gl: WebGL2RenderingContext;
	private readonly prog: WebGLProgram;
	private u: Record<string, WebGLUniformLocation | null> = {};
	private readonly quad: WebGLVertexArrayObject;
	private readonly sheet: WebGLTexture; // the whole figure, before its edge
	private readonly frame: WebGLFramebuffer;
	private readonly shade: WebGLTexture;
	private readonly pop: WebGLTexture;
	private readonly textures = new Map<string, Promise<WebGLTexture>>();
	private readonly drawn: Partial<Record<Mood, Drawn>> = {};
	private readonly canvas: HTMLCanvasElement;

	/** Throws where there is no WebGL2. */
	constructor(canvas: HTMLCanvasElement) {
		const gl = canvas.getContext('webgl2', { alpha: true, premultipliedAlpha: true, antialias: false, powerPreference: 'low-power' });
		if (!gl) throw new Error('no WebGL2');
		this.canvas = canvas;
		this.gl = gl;
		const prog = (this.prog = gl.createProgram()!);
		for (const [type, src] of [[gl.VERTEX_SHADER, VERT], [gl.FRAGMENT_SHADER, FRAG]] as const) {
			const s = gl.createShader(type)!;
			gl.shaderSource(s, src);
			gl.compileShader(s);
			gl.attachShader(prog, s);
		}
		gl.bindAttribLocation(prog, 0, 'p');
		gl.bindAttribLocation(prog, 1, 'u');
		gl.linkProgram(prog);
		gl.enable(gl.BLEND);
		gl.blendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA);
		gl.pixelStorei(gl.UNPACK_PREMULTIPLY_ALPHA_WEBGL, true);
		this.quad = this.piece(new Float32Array([-1, -1, 1, -1, -1, 1, 1, 1]), new Float32Array([0, 0, 1, 0, 0, 1, 1, 1])).vao;
		this.sheet = this.texture();
		this.frame = gl.createFramebuffer()!;
		this.shade = this.paint((x) => {
			const g = x.createRadialGradient(64, 64, 10, 64, 64, 63);
			g.addColorStop(0, '#000');
			g.addColorStop(0.55, '#000c');
			g.addColorStop(1, '#0000');
			x.fillStyle = g;
			x.fillRect(0, 0, 128, 128);
		});
		this.pop = this.paint((x) => {
			x.translate(4, 124);
			for (const [turn, l, w] of [[-1.42, 96, 5], [-0.98, 118, 7], [-0.6, 112, 7], [-0.18, 92, 5]]) {
				x.save();
				x.rotate(turn);
				x.beginPath();
				x.moveTo(44, 0);
				x.lineTo(l - 14, -w);
				x.lineTo(l, 0);
				x.lineTo(l - 14, w);
				x.fill();
				x.restore();
			}
		});
	}

	/** Resolves once the shader is built; asking for it any sooner would wait for it, and the page with it. */
	async ready() {
		const { gl, prog } = this;
		const ext = gl.getExtension('KHR_parallel_shader_compile');
		do await new Promise((r) => setTimeout(r, ext ? 16 : 200));
		while (ext && !gl.isContextLost() && !gl.getProgramParameter(prog, ext.COMPLETION_STATUS_KHR));
		if (!gl.getProgramParameter(prog, gl.LINK_STATUS)) throw new Error(gl.getProgramInfoLog(prog) ?? 'host shader');
		gl.useProgram(prog);
		this.u = Object.fromEntries(['m', 'px', 'ink', 'line'].map((n) => [n, gl.getUniformLocation(prog, n)]));
	}

	private texture(mipmaps = false): WebGLTexture {
		const { gl } = this;
		const t = gl.createTexture()!;
		gl.bindTexture(gl.TEXTURE_2D, t);
		gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, mipmaps ? gl.LINEAR_MIPMAP_LINEAR : gl.LINEAR);
		gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
		gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
		return t;
	}
	private paint(draw: (x: CanvasRenderingContext2D) => void): WebGLTexture {
		const { gl } = this;
		const c = document.createElement('canvas');
		c.width = c.height = 128;
		draw(c.getContext('2d')!);
		const t = this.texture();
		gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, c);
		return t;
	}
	private image(name: string): Promise<WebGLTexture> {
		let t = this.textures.get(name);
		if (!t) {
			t = (async () => {
				const res = await fetch(art(name));
				if (!res.ok) throw new Error(`${name}: ${res.status}`);
				const i = await createImageBitmap(await res.blob(), { premultiplyAlpha: 'premultiply' }); // off the page's thread
				await turn();
				const { gl } = this;
				const made = this.texture(true);
				gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, i);
				gl.generateMipmap(gl.TEXTURE_2D);
				i.close();
				return made;
			})();
			this.textures.set(name, t);
			t.catch(() => this.textures.delete(name)); // the next request tries again
		}
		return t;
	}
	private piece(at: Float32Array, uv: Float32Array, index?: Uint16Array): Omit<Piece, 'tex'> {
		const { gl } = this;
		const vao = gl.createVertexArray()!;
		gl.bindVertexArray(vao);
		const [a, b] = [gl.createBuffer()!, gl.createBuffer()!];
		for (const [i, buffer, data] of [[0, a, at], [1, b, uv]] as const) {
			gl.bindBuffer(gl.ARRAY_BUFFER, buffer);
			gl.bufferData(gl.ARRAY_BUFFER, data, i ? gl.STATIC_DRAW : gl.DYNAMIC_DRAW);
			gl.enableVertexAttribArray(i);
			gl.vertexAttribPointer(i, 2, gl.FLOAT, false, 0, 0);
		}
		if (index) {
			gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, gl.createBuffer());
			gl.bufferData(gl.ELEMENT_ARRAY_BUFFER, index, gl.STATIC_DRAW);
		}
		gl.bindVertexArray(null);
		return { vao, at: a };
	}

	/** Loads a mood's drawings and hands its body to the motion. */
	async load(motion: Motion, mood: Mood) {
		if (motion.bodies[mood]) return;
		const body = build(rig.poses[`${motion.host}-${mood}`]);
		const corners = new Float32Array([0, 0, 1, 0, 0, 1, 1, 1]);
		// every image at once, then the meshes
		const names = Object.keys(body.face);
		const [texs, faces] = await Promise.all([
			Promise.all(body.parts.map((p) => this.image(p.l.src))),
			Promise.all(names.map((n) => this.image(body.pose.face[n].src)))
		]);
		this.drawn[mood] = {
			parts: body.parts.map((p, i) => ({ ...this.piece(p.at, p.uv, p.index), tex: texs[i], n: p.index.length })),
			face: Object.fromEntries(names.map((n, i) => [n, { ...this.piece(body.face[n].at, corners), tex: faces[i] }]))
		};
		motion.bodies[mood] = body;
	}

	/** Clears the canvas and paints the host. */
	draw(motion: Motion) {
		const { gl, u, canvas } = this;
		const { box } = rig;
		const W = canvas.width;
		const H = canvas.height;
		const body = motion.body;
		const drawn = this.drawn[motion.mood];
		if (!W || !H || !body || !drawn) return;
		if (canvas.dataset.size !== `${W}x${H}`) {
			canvas.dataset.size = `${W}x${H}`;
			gl.bindTexture(gl.TEXTURE_2D, this.sheet);
			gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, W, H, 0, gl.RGBA, gl.UNSIGNED_BYTE, null);
			gl.bindFramebuffer(gl.FRAMEBUFFER, this.frame);
			gl.framebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.TEXTURE_2D, this.sheet, 0);
		}
		const fit = W / (box.w * (1 + 2 * box.pad));
		const ox = W / 2 - body.pose.hip[0] * fit;
		const oy = (box.foot + box.h * box.pad - body.feetY + motion.y) * fit;
		const [hx, hy] = motion.deform();
		const flat = (r = 0, g = 0, b = 0, a = 0) => gl.uniform4f(u.ink, r, g, b, a);

		gl.viewport(0, 0, W, H);
		gl.clearColor(0, 0, 0, 0);
		gl.bindFramebuffer(gl.FRAMEBUFFER, this.frame);
		gl.clear(gl.COLOR_BUFFER_BIT);
		flat();
		gl.uniform1f(u.line, 0);
		gl.uniform4f(u.m, (2 * fit) / W, (-2 * fit) / H, (2 * ox) / W - 1, 1 - (2 * oy) / H);
		const put = (p: Piece, at: Float32Array, n = 0) => {
			gl.bindVertexArray(p.vao);
			gl.bindBuffer(gl.ARRAY_BUFFER, p.at);
			gl.bufferSubData(gl.ARRAY_BUFFER, 0, at);
			gl.bindTexture(gl.TEXTURE_2D, p.tex);
			if (n) gl.drawElements(gl.TRIANGLES, n, gl.UNSIGNED_SHORT, 0);
			else gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
		};
		body.parts.forEach((p, i) => {
			put(drawn.parts[i], p.at, drawn.parts[i].n);
			if (p.l.kind === 'head') for (const n of motion.faceNow()) put(drawn.face[n], body.face[n].at);
		});

		gl.bindFramebuffer(gl.FRAMEBUFFER, null);
		gl.clear(gl.COLOR_BUFFER_BIT);
		gl.bindVertexArray(this.quad);
		const stamp = (t: WebGLTexture, x: number, y: number, w: number, h: number) => {
			gl.bindTexture(gl.TEXTURE_2D, t);
			gl.uniform4f(u.m, (w * fit) / W, (-h * fit) / H, (2 * (ox + x * fit)) / W - 1, 1 - (2 * (oy + y * fit)) / H);
			gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
		};
		const cinder = motion.host === 'cinder';
		const near = Math.max(0.35, 1 + motion.y / 160);
		flat(0.08, 0.03, 0.06, 0.5 * near);
		for (const [x, y] of body.pose.feet) stamp(this.shade, x, y + 50 - motion.y, 190 * near, 34 * near);
		if (motion.accent > 0) {
			const s = (150 + 70 * Math.min(1, (1 - motion.accent) * 5)) * 1.05;
			const d = cinder ? 1 : -1;
			if (motion.mood === 'hyped' || motion.mood === 'cheer') flat(0.95, 0.76, 0.3, Math.min(1, motion.accent * 3));
			else flat(1, 0.97, 0.93, Math.min(1, motion.accent * 3));
			stamp(this.pop, hx + d * (150 + s * 0.35), hy - 265 - s * 0.25, d * s, s);
		}
		gl.bindTexture(gl.TEXTURE_2D, this.sheet);
		if (motion.ghost > 0.02) {
			const d = cinder ? -1 : 1;
			for (const k of [2, 1]) {
				if (cinder) flat(1, 0.42, 0.2, (motion.ghost * 0.4) / k);
				else flat(0.3, 0.78, 1, (motion.ghost * 0.4) / k);
				gl.uniform4f(u.m, 1, 1, (d * k * 60 * fit * motion.ghost) / W, (-k * 36 * fit * motion.ghost) / H);
				gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
			}
		}
		flat();
		gl.uniform4f(u.m, 1, 1, 0, 0);
		gl.uniform2f(u.px, 1 / W, 1 / H);
		gl.uniform1f(u.line, Math.max(2, fit * 5.5));
		gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
	}

	/** Gives the GPU its memory back; the canvas is done after this. */
	free() {
		this.gl.getExtension('WEBGL_lose_context')?.loseContext();
	}
}
