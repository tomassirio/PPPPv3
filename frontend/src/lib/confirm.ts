// The in-app confirm: `if (!(await ask({ title: 'Sure?' }))) return;`. Confirm.svelte (mounted once in
// the layout) registers `host.show` and renders the question. Plain .ts so node --test can run it.
export type Ask = { title: string; body?: string; ok?: string; cancel?: string; danger?: boolean };
export type Question = Ask & { done: (yes: boolean) => void };

export const host: { show?: (q: Question | null) => void; open?: Question } = {};

export function ask(opts: Ask): Promise<boolean> {
	if (!host.show) return Promise.resolve(confirm([opts.title, opts.body].filter(Boolean).join('\n\n'))); // no dialog mounted (e.g. a stale hot-reloaded module): never a dead button
	host.open?.done(false); // ponytail: one question at a time; a new one cancels the old
	return new Promise((resolve) => {
		const q: Question = {
			...opts,
			done: (yes) => {
				if (host.open !== q) return;
				host.open = undefined;
				host.show?.(null);
				resolve(yes);
			}
		};
		host.open = q;
		host.show?.(q);
	});
}
