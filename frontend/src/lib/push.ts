// Push notifications for this browser (service-worker.ts shows them, the brain's alerts/push.go sends them).
import { addPush, dropPush, pushKey } from './api.ts';

/** Whether this browser can: an iPhone only in the installed app. */
export const pushable = () => typeof window !== 'undefined' && 'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window;

const mine = async () => (await (await navigator.serviceWorker.getRegistration())?.pushManager.getSubscription()) ?? null;

export const pushOn = async () => pushable() && Notification.permission === 'granted' && !!(await mine());

/** Call it from a tap: the browser asks the player only then. */
export async function setPush(on: boolean): Promise<void> {
	if (!on) {
		const sub = await mine();
		if (!sub) return;
		await dropPush(sub.endpoint);
		await sub.unsubscribe();
		return;
	}
	if ((await Notification.requestPermission()) !== 'granted') throw new Error('Notifications are blocked for PPPPv3 on this device.');
	const reg = await navigator.serviceWorker.ready;
	const { key } = await pushKey();
	const raw = atob(key.replaceAll('-', '+').replaceAll('_', '/'));
	await (await mine())?.unsubscribe(); // an old one may be another key's
	const sub = await reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: Uint8Array.from(raw, (c) => c.charCodeAt(0)) });
	try {
		await addPush(sub.toJSON());
	} catch (e) {
		await sub.unsubscribe();
		throw e;
	}
}
