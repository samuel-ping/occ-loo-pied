<script lang="ts">
	import type { StatsHabit } from '$lib/utils';
	import Card from '$lib/ui/Card.svelte';
	import { formatDays, formatLongDate, formatNumber, formatPerDay } from './format';

	interface Props {
		habit?: StatsHabit;
		loading?: boolean;
	}

	let { habit, loading = false }: Props = $props();

	let items = $derived([
		{
			label: 'Current streak',
			value: loading || !habit ? '—' : formatDays(habit.currentStreakDays)
		},
		{
			label: 'Longest streak',
			value: loading || !habit ? '—' : formatDays(habit.longestStreakDays)
		},
		{ label: 'Longest gap', value: loading || !habit ? '—' : formatDays(habit.longestGapDays) },
		{ label: 'Average gap', value: loading || !habit ? '—' : formatDays(habit.averageGapDays) }
	]);

	let visitsCaption = $derived(
		loading || !habit
			? '—'
			: `${formatNumber(habit.visits)} visits · ${formatPerDay(habit.perDay)} per day`
	);

	let sinceCaption = $derived(
		loading || !habit ? '—' : `since ${formatLongDate(habit.firstVisit)}`
	);
</script>

<Card class="flex flex-col gap-3 p-3.5 lg:p-5">
	<div class="flex items-center gap-2">
		{#each items as item, index (item.label)}
			{#if index > 0}
				<span class="h-[30px] w-px shrink-0 bg-line" aria-hidden="true"></span>
			{/if}
			<div class="flex min-w-0 flex-1 flex-col gap-[3px]">
				<p class="text-[22px] font-semibold leading-[27px] text-ink">{item.value}</p>
				<p class="text-[8.5px] leading-[10px] text-muted">{item.label}</p>
			</div>
		{/each}
	</div>

	<div class="h-px w-full bg-line"></div>

	<div
		class="flex flex-wrap items-center justify-between gap-2 text-[9px] leading-[11px] text-muted"
	>
		<p>{visitsCaption}</p>
		<p>{sinceCaption}</p>
	</div>
</Card>
