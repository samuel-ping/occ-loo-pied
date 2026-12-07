<script lang="ts">
	import { formatPerDay } from './format';

	interface Props {
		byHour?: number[];
		byWeekday?: number[];
		peakHour?: number;
		peakHourCount?: number;
		peakWeekday?: number;
		peakWeekdayCount?: number;
		weekdayPerDay?: number;
		weekendPerDay?: number;
		visits?: number;
		loading?: boolean;
	}

	let {
		byHour = [],
		byWeekday = [],
		peakHour = 0,
		peakHourCount = 0,
		peakWeekday = 0,
		peakWeekdayCount = 0,
		weekdayPerDay,
		weekendPerDay,
		visits = 0,
		loading = false
	}: Props = $props();

	const WEEKDAYS = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'] as const;
	const HOUR_TICKS = [0, 3, 6, 9, 12, 15, 18, 21] as const;

	let hourMax = $derived(Math.max(1, ...byHour));
	let weekdayMax = $derived(Math.max(1, ...byWeekday));
	let hourPeakLabel = $derived(
		loading || visits === 0 ? '—' : `${String(peakHour).padStart(2, '0')}:00 · ${peakHourCount}`
	);
	let weekdayPeakLabel = $derived(
		loading || visits === 0 ? '—' : `${WEEKDAYS[peakWeekday]} · ${peakWeekdayCount}`
	);

	function barHeight(count: number, max: number): string {
		if (count <= 0) return '0%';
		return `${Math.max(5, (count / max) * 85)}%`;
	}

	function barOpacity(count: number, max: number): number {
		if (count <= 0) return 0;
		return 0.35 + 0.65 * (count / max);
	}
</script>

<div class="flex flex-col gap-2.5 rounded-[20px] border border-line bg-white p-3.5 lg:p-5">
	<div class="flex items-center justify-between gap-4">
		<p class="text-[9px] font-medium uppercase leading-[11px] tracking-[1.1px] text-muted">
			By hour
		</p>
		<p class="text-[9px] leading-[11px] text-muted">peak {hourPeakLabel}</p>
	</div>

	<div>
		<div class="flex h-10 items-end gap-[2px] lg:h-14 lg:gap-1">
			{#each Array.from({ length: 24 }, (_, hour) => hour) as hour (hour)}
				<div class="flex h-full min-w-0 flex-1 items-end justify-center">
					<div
						class="w-[7px] max-w-[55%] rounded-t-[2px] bg-glaze transition-all duration-300"
						style:height={loading ? '0%' : barHeight(byHour[hour] ?? 0, hourMax)}
						style:opacity={loading ? 0 : barOpacity(byHour[hour] ?? 0, hourMax)}
						title="{String(hour).padStart(2, '0')}:00 · {byHour[hour] ?? 0}"
					></div>
				</div>
			{/each}
		</div>
		<div class="mt-1.5 grid grid-cols-8 text-[7px] leading-none text-muted lg:text-[9px]">
			{#each HOUR_TICKS as hour (hour)}
				<span class="tabular-nums">{String(hour).padStart(2, '0')}</span>
			{/each}
		</div>
	</div>

	<div class="h-px w-full bg-line"></div>

	<div class="flex items-center justify-between gap-4">
		<p class="text-[9px] font-medium uppercase leading-[11px] tracking-[1.1px] text-muted">
			By weekday
		</p>
		<p class="text-[9px] leading-[11px] text-muted">peak {weekdayPeakLabel}</p>
	</div>

	<div>
		<div class="flex h-[38px] items-end gap-[2px] lg:h-12 lg:gap-2">
			{#each WEEKDAYS as day, index (day)}
				<div class="flex h-full min-w-0 flex-1 items-end justify-center">
					<div
						class="w-full max-w-[24px] rounded-t-[2px] bg-glaze transition-all duration-300 lg:max-w-[32px]"
						style:height={loading ? '0%' : barHeight(byWeekday[index] ?? 0, weekdayMax)}
						style:opacity={loading ? 0 : barOpacity(byWeekday[index] ?? 0, weekdayMax)}
						title="{day} · {byWeekday[index] ?? 0}"
					></div>
				</div>
			{/each}
		</div>
		<div
			class="mt-1.5 grid grid-cols-7 text-center text-[7.5px] leading-none text-muted lg:text-[9.5px]"
		>
			{#each WEEKDAYS as day (day)}
				<span>{day}</span>
			{/each}
		</div>
	</div>

	<div class="h-px w-full bg-line"></div>

	<p class="text-[9px] leading-[11px] text-muted">
		{loading
			? '—'
			: `Weekdays ${formatPerDay(weekdayPerDay)} / day · Weekends ${formatPerDay(weekendPerDay)} / day`}
	</p>
</div>
