/// <reference lib="webworker" />
// Push notifications only (backend alerts/push.go): nothing is cached, the site needs the brain anyway.
import { alertHref } from '#lib/alerts.ts';
import type { Alert } from '#lib/api.ts';

const sw = self as unknown as ServiceWorkerGlobalScope;
const titles: Partial<Record<Alert['kind'], string>> = { dm: 'Direct message', mention: 'You were mentioned', flip: 'The turf war', stain: 'Your bloodstain', achievement: 'Achievement', help: 'Help me', tier: 'New title', mentor: 'Your mentor' };

sw.addEventListener('install', () => void sw.skipWaiting());
sw.addEventListener('activate', (e) => e.waitUntil(sw.clients.claim()));

sw.addEventListener('push', (e) => {
	const a = e.data?.json() as Alert;
	const show = async () => {
		await sw.registration.showNotification(titles[a.kind] ?? 'PPPPv3', {
			body: a.text,
			icon: '/icon-192.png',
			tag: a.kind === 'flip' ? 'flip' : `alert:${a.id}`, // a tick takes many zones: one notification
			data: { href: alertHref(a) ?? '/alerts' }
		});
		// The page is in sight and says it itself. Browsers want each push shown, so it is, and goes at once.
		const open = await sw.clients.matchAll({ type: 'window' });
		if (open.some((c) => c.visibilityState === 'visible')) for (const n of await sw.registration.getNotifications()) n.close();
	};
	e.waitUntil(show());
});

sw.addEventListener('notificationclick', (e) => {
	e.notification.close();
	const href = new URL(e.notification.data?.href ?? '/alerts', sw.location.origin).href;
	const go = async () => {
		const [tab] = await sw.clients.matchAll({ type: 'window' });
		if (!tab) return void (await sw.clients.openWindow(href));
		await tab.focus();
		await tab.navigate(href);
	};
	e.waitUntil(go());
});
