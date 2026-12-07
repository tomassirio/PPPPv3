export type Pib = { id: number; email: string; name: string; role: 'pib' | 'admin' };

/** Calls the brain; throws the server's {"error"} message on a non-2xx answer. */
export async function api<T>(method: string, path: string): Promise<T> {
	const r = await fetch(path, { method });
	if (!r.ok) throw new Error((await r.json().catch(() => null))?.error ?? `HTTP ${r.status}`);
	return r.status === 204 ? (undefined as T) : r.json();
}

/** The signed-in Pib, or null. */
export async function me(): Promise<Pib | null> {
	const r = await fetch('/api/v1/me');
	return r.ok ? r.json() : null;
}
