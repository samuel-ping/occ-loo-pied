<script lang="ts">
	import type { StatsBucket } from '$lib/utils';
	import Card from '$lib/ui/Card.svelte';
	import { formatNumber } from './format';

	interface Props {
		buckets?: StatsBucket[];
		timedVisits?: number;
		overTwoHours?: number;
		withoutDuration?: number;
		loading?: boolean;
	}

	let {
		buckets = [],
		timedVisits,
		overTwoHours,
		withoutDuration,
		loading = false
	}: Props = $props();

	const FALLBACK_BUCKETS: StatsBucket[] = [
		{ label: '0–1m', count: 0 },
		{ label: '1–2m', count: 0 },
		{ label: '2–5m', count: 0 },
		{ label: '5–10m', count: 0 },
		{ label: '10–20m', count: 0 },
		{ label: '20–40m', count: 0 },
		{ label: '40m+', count: 0 }
	];

	let displayBuckets = $derived(buckets.length > 0 ? buckets : FALLBACK_BUCKETS);
	let maxCount = $derived(Math.max(1, ...displayBuckets.map((bucket) => bucket.count)));

	function barWidth(count: number): string {
		if (count <= 0) return '0%';
		return `${Math.max(1.5, (count / maxCount) * 100)}%`;
	}
</script>

<Card class="flex flex-col gap-2.5 p-3.5 lg:p-5">
	<div class="flex items-center justify-between gap-4">
		<p class="text-[9px] font-medium uppercase leading-[11px] tracking-[1.1px] text-muted">
			Duration distribution
		</p>
		<p class="text-[9px] leading-[11px] text-muted">
			{loading ? '—' : `${formatNumber(timedVisits)} visits`}
		</p>
	</div>

	<div class="flex flex-col gap-2.5">
		{#each displayBuckets as bucket (bucket.label)}
			<div class="flex items-center gap-2">
				<p class="w-10 shrink-0 text-[9.5px] leading-[11px] text-muted lg:w-16 lg:text-[11px]">
					{bucket.label}
				</p>
				<div class="h-2 min-w-0 flex-1 overflow-hidden rounded-full bg-[#F3EEE7] lg:h-2.5">
					<div
						class="h-full rounded-full bg-glaze transition-[width] duration-300"
						style:width={loading ? '0%' : barWidth(bucket.count)}
					></div>
				</div>
				<p
					class="w-[26px] shrink-0 text-right text-[9.5px] font-semibold leading-[11px] text-ink lg:w-10 lg:text-[11px]"
				>
					{loading ? '—' : formatNumber(bucket.count)}
				</p>
			</div>
		{:else}
			<p class="py-10 text-center text-[10px] leading-3 text-muted">Loading distribution…</p>
		{/each}
	</div>

	<div class="h-px w-full bg-line"></div>

	<div class="flex items-center justify-between gap-4 text-[9px] leading-[11px]">
		{#if loading || overTwoHours == null}
			<span class="text-muted">—</span>
		{:else if overTwoHours > 0}
			<span class="inline-flex items-center gap-1.5 font-medium text-danger">
				<span class="size-[5px] rounded-full bg-danger"></span>
				{overTwoHours}
				{overTwoHours === 1 ? 'visit' : 'visits'} over 2 hours
			</span>
		{:else}
			<span class="text-muted">No visits over 2 hours</span>
		{/if}
		<span class="text-muted">
			{loading ? '—' : `${formatNumber(withoutDuration)} without duration`}
		</span>
	</div>
</Card>
