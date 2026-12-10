import { redirect } from '@sveltejs/kit';

// Watch lives in the Team page (/team/watch); the old link still leads there.
export function load() {
	redirect(307, '/team/watch');
}
