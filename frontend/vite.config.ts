import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig, loadEnv } from 'vite';

// The brain, for `npm run dev` (go run ./cmd/pppp3 brain listens on :8080).
const backend = loadEnv('', '.', 'PPPP_').PPPP_BACKEND ?? 'http://localhost:8080';

export default defineConfig({
	plugins: [
		sveltekit({
			compilerOptions: {
				runes: ({ filename }) => (filename.split(/[/\\]/).includes('node_modules') ? undefined : true)
			},
			// Static SPA served by nginx; unknown paths fall back to index.html.
			adapter: adapter({ fallback: 'index.html' })
		})
	],
	server: {
		proxy: {
			'/api': { target: backend },
			'/ws': { target: backend, ws: true }
		}
	}
});
