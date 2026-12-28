<script lang="ts">
	// The daily report (4c) as a show (HostShow): last night, your reward to claim on the last line, a season's end. A
	// Grand Champion's packs are picked on their own line (4d).
	import { claimReward, pickPack, type Report } from './api.ts';
	import { claimError, lines, moodOf, songs } from './report.ts';
	import { giftCard } from './alerts.ts';
	import { live } from './live.svelte.ts';
	import HostShow from './HostShow.svelte';
	import ReportView from './ReportView.svelte';

	let {
		report,
		preview = '',
		demo = false,
		onclose
	}: { report: Report; preview?: string; demo?: boolean; onclose: () => void } = $props();

	const said = $derived(lines(report));
	const grand = $derived(Boolean(report.finale?.season.grand));
	const chip = $derived(
		report.finale ? `Season ${report.finale.season.n} finale` : report.season ? `Season ${report.season.n}, day ${report.season.day}` : 'Daily report'
	);
	const wonAt = $derived(said.findIndex((l) => l.set.party));
	const song = (i: number) => (!report.finale ? songs.daily : wonAt >= 0 && i >= wonAt ? songs.won : songs.count);
	let claiming = $state(false);
	let failed = $state(''); // the last error: shown, and Claim becomes Try again
	let picked = $state(''); // the pack picked here; a picked pack leaves the next report
	let picking = false;

	async function claim(close: () => void) {
		if (claiming) return; // not disabled: that would drop focus to the game
		if (demo || report.reward.claimed) return close();
		claiming = true;
		try {
			const w = await claimReward(preview);
			live.bubble({ kind: 'gift', ...giftCard({ item: w.name, qty: w.qty }, false) });
			if (w.bonus) live.bubble({ kind: 'gift', ...giftCard({ item: w.bonus.name, qty: w.bonus.qty }, false) });
			if (w.prize) live.bubble({ kind: 'gift', ...giftCard({ item: w.prize.name, qty: 1, level: w.prize.level }, false) });
		} catch (e) {
			if ((failed = claimError(e))) { // 409: claimed already (another tab), nothing to pay twice: it closes
				claiming = false;
				return;
			}
		}
		close();
	}

	async function pick(id: string) {
		if (picking || picked) return;
		if (demo) {
			picked = id;
			return;
		}
		picking = true;
		failed = '';
		try {
			const p = await pickPack(id);
			picked = p.id;
			for (const m of p.mons) live.bubble({ kind: 'gift', ...giftCard({ item: m.name, qty: 1, level: 5 }, false) });
		} catch (e) {
			if (!(failed = claimError(e))) picked = id; // 409: picked already (another tab)
		}
		picking = false;
	}
</script>

<HostShow
	lines={said}
	side={report.side}
	label={grand ? 'Grand Championship finale' : chip}
	{chip}
	{moodOf}
	{song}
	tease={(l) => (l.view.kind === 'won' ? [`Season ${l.view.n}`, 'goes to'] : [])}
	fanfare={report.finale ? (v) => (grand ? v.grandFanfare() : v.fanfare()) : undefined}
	onreveal={(v) => v.grandFanfare()}
	end={report.reward.claimed ? 'Done' : failed ? 'Try again' : 'Claim'}
	busy={claiming}
	bind:failed
	onend={claim}
	{onclose}
>
	{#snippet view(line, calm)}
		<ReportView view={line.view} late={line.late} packs={report.pack?.packs} {picked} onpick={pick} {calm} />
	{/snippet}
</HostShow>
