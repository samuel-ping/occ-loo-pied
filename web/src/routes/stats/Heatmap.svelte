<script lang="ts">
	import type { StatsHeatmap } from '$lib/utils';
	import { formatLongDate, formatMonthRange, formatNumber, parseDateOnly } from './format';

	interface Props {
		heatmap?: StatsHeatmap;
		loading?: boolean;
	}

	let { heatmap, loading = false }: Props = $props();

	const MONTHS = [
		'Jan',
		'Feb',
		'Mar',
		'Apr',
		'May',
		'Jun',
		'Jul',
		'Aug',
		'Sep',
		'Oct',
		'Nov',
		'Dec'
	] as const;

	const LEVEL_CLASSES = [
		'bg-[#F3EEE7]',
		'bg-[#D9E9F1]',
		'bg-[#B7D9E7]',
		'bg-[#8FC4DA]',
		'bg-[#5E9FBD]',
		'bg-glaze'
	] as const;

	const LEGEND_LEVELS = [1, 2, 3, 4, 5] as const;

	interface HeatCell {
		date: string;
		count: number;
		level: number;
		title: string;
	}

	interface HeatWeek {
		key: string;
		monthLabel: string;
		cells: HeatCell[];
	}

	function dateKey(date: Date): string {
		return `${date.getUTCFullYear()}-${String(date.getUTCMonth() + 1).padStart(2, '0')}-${String(
			date.getUTCDate()
		).padStart(2, '0')}`;
	}

	function levelClass(level: number): string {
		return LEVEL_CLASSES[level] ?? LEVEL_CLASSES[0];
	}

	let maxCount = $derived(Math.max(1, ...(heatmap?.counts ?? [])));

	let weeks = $derived.by(() => {
		if (!heatmap) return [] as HeatWeek[];

		const start = parseDateOnly(heatmap.start);
		const result: HeatWeek[] = [];
		let previousMonth = -1;

		for (let weekIndex = 0; weekIndex < 52; weekIndex++) {
			const weekStart = new Date(start.getTime() + weekIndex * 7 * 86_400_000);
			const month = weekStart.getUTCMonth();
			const monthLabel = month === previousMonth ? '' : MONTHS[month];
			previousMonth = month;

			const cells: HeatCell[] = [];
			for (let dayIndex = 0; dayIndex < 7; dayIndex++) {
				const index = weekIndex * 7 + dayIndex;
				const date = new Date(start.getTime() + index * 86_400_000);
				const count = heatmap.counts[index] ?? 0;
				const level = count <= 0 ? 0 : Math.min(5, Math.max(1, Math.ceil((count / maxCount) * 5)));

				cells.push({
					date: dateKey(date),
					count,
					level,
					title: `${formatLongDate(dateKey(date))} · ${count} ${count === 1 ? 'visit' : 'visits'}`
				});
			}

			result.push({
				key: weekStart.toISOString(),
				monthLabel,
				cells
			});
		}

		return result;
	});

	let visitLabel = $derived(
		loading
			? '—'
			: heatmap
				? `${formatNumber(heatmap.visits)} visits · ${formatMonthRange(heatmap.start, heatmap.end)}`
				: '—'
	);
</script>

<div class="rounded-[20px] border border-line bg-white p-3.5 lg:p-5">
	{#if weeks.length > 0}
		<div
			class="ml-[20px] flex gap-px text-[7px] leading-none text-muted lg:ml-[36px] lg:gap-[3px] lg:text-[9px]"
		>
			{#each weeks as week (week.key)}
				<span class="min-w-0 flex-1 whitespace-nowrap">{week.monthLabel}</span>
			{/each}
		</div>

		<div class="mt-2 flex gap-1">
			<div
				class="grid w-4 shrink-0 grid-rows-7 gap-[0.55px] text-[7px] leading-none text-muted lg:w-7 lg:gap-[3px] lg:text-[9px]"
			>
				<span></span>
				<span class="flex items-center">Mon</span>
				<span></span>
				<span class="flex items-center">Wed</span>
				<span></span>
				<span class="flex items-center">Fri</span>
				<span></span>
			</div>

			<div class="flex min-w-0 flex-1 gap-[0.55px] lg:gap-[3px]">
				{#each weeks as week (week.key)}
					<div class="flex min-w-0 flex-1 flex-col gap-[0.55px] lg:gap-[3px]">
						{#each week.cells as cell (cell.date)}
							<div
								class="aspect-square w-full rounded-[1.5px] {levelClass(
									cell.level
								)} lg:rounded-[2px]"
								title={cell.title}
								aria-label={cell.title}
							></div>
						{/each}
					</div>
				{/each}
			</div>
		</div>

		<div
			class="mt-3 flex flex-wrap items-center justify-between gap-2 text-[8px] leading-[10px] text-muted lg:text-[10px]"
		>
			<div class="flex items-center gap-1.5">
				<span>Less</span>
				{#each LEGEND_LEVELS as level (level)}
					<span class="size-2 rounded-[2px] lg:size-2.5 {levelClass(level)}"></span>
				{/each}
				<span>More</span>
			</div>
			<p>{visitLabel}</p>
		</div>
	{:else}
		<div class="h-[72px] animate-pulse rounded-[14px] bg-porcelain"></div>
	{/if}
</div>
