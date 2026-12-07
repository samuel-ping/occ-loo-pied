<script lang="ts">
	import { onMount } from 'svelte';

	import { ONE_SECOND } from '$lib/constants';
	import * as Utils from '$lib/utils';
	import Card from '$lib/ui/Card.svelte';
	import ErrorBanner from '$lib/ui/ErrorBanner.svelte';
	import OccupancyPill from '$lib/ui/OccupancyPill.svelte';
	import PageFooter from '$lib/ui/PageFooter.svelte';
	import PageHeader from '$lib/ui/PageHeader.svelte';
	import PageShell from '$lib/ui/PageShell.svelte';
	import SectionHeader from '$lib/ui/SectionHeader.svelte';
	import SegmentedControl from '$lib/ui/SegmentedControl.svelte';
	import DurationCard from './DurationCard.svelte';
	import HabitCard from './HabitCard.svelte';
	import Heatmap from './Heatmap.svelte';
	import RhythmCard from './RhythmCard.svelte';
	import {
		formatClock,
		formatDurationSeconds,
		formatLongDate,
		formatNumber,
		formatPerDay,
		formatRange,
		formatShortDate,
		rangeCaption
	} from './format';

	const RANGES: { value: Utils.StatsRange; label: string }[] = [
		{ value: '7d', label: '7d' },
		{ value: '30d', label: '30d' },
		{ value: '90d', label: '90d' },
		{ value: 'all', label: 'All' }
	];

	let range: Utils.StatsRange = $state('30d');
	let statsData = $state<Utils.StatsData>();
	let isLoading: boolean = $state(true);
	let errorMessage: string = $state('');
	let lastUpdated = $state<Date>();

	let occupied: boolean = $state(false);
	let occupiedStartTime: Date | undefined = $state(undefined);
	let now: Date = $state(new Date());

	let requestToken = 0;

	let timeZone = $derived(statsData?.timeZone ?? 'America/New_York');
	let initialLoading = $derived(!statsData);

	let hero = $derived.by(() => {
		if (!statsData) {
			return {
				visits: '—',
				perDay: '—',
				total: '—',
				average: '—',
				median: '—',
				longest: '—',
				shortest: '—',
				footer: '—'
			};
		}

		const hasTimedVisits = statsData.timedVisits > 0;

		return {
			visits: formatNumber(statsData.visits),
			perDay: `${formatPerDay(statsData.perDay)} per day`,
			total: hasTimedVisits ? formatDurationSeconds(statsData.totalSeconds) : '—',
			average: hasTimedVisits ? formatDurationSeconds(statsData.averageSeconds) : '—',
			median: hasTimedVisits ? formatDurationSeconds(statsData.medianSeconds) : '—',
			longest: hasTimedVisits ? formatDurationSeconds(statsData.longestSeconds) : '—',
			shortest: hasTimedVisits ? formatDurationSeconds(statsData.shortestSeconds) : '—',
			footer: hasTimedVisits
				? `Longest ${formatShortDate(statsData.longestStart)} · Shortest ${formatShortDate(statsData.shortestStart)} · ${formatNumber(statsData.timedVisits)} timed visits`
				: 'No timed visits in this range'
		};
	});

	let habitCaption = $derived(
		statsData
			? statsData.range === 'all'
				? `All time · ${formatNumber(statsData.habit.days)} days`
				: rangeCaption(range)
			: rangeCaption(range)
	);

	let habitPeriod = $derived(
		!statsData
			? '—'
			: statsData.range === 'all'
				? `since ${formatLongDate(statsData.habit.firstVisit)}`
				: `${formatNumber(statsData.habit.days)} days`
	);

	let heatmapCaption = $derived(
		statsData
			? `${rangeCaption(range)} · ${formatPerDay(statsData.heatmap.perDay)} / day`
			: rangeCaption(range)
	);

	let rhythmCaption = $derived(`Start times · ${timeZone}`);
	let headerMeta = $derived(
		`${formatRange(statsData?.rangeStart, statsData?.rangeEnd)} · ${timeZone}`
	);

	async function loadStats(target: Utils.StatsRange) {
		const token = ++requestToken;
		if (!statsData) isLoading = true;

		try {
			const data = await Utils.getStats(target);
			if (token !== requestToken) return;

			statsData = data;
			lastUpdated = new Date();
			errorMessage = '';
		} catch (error) {
			if (token !== requestToken) return;

			console.error('Failed to load stats', error);
			errorMessage = 'Could not load the latest stats.';
		} finally {
			if (token === requestToken) isLoading = false;
		}
	}

	function selectRange(next: Utils.StatsRange) {
		if (next === range) return;
		range = next;
		void loadStats(next);
	}

	onMount(() => {
		let cancelled = false;
		let pollTimer: ReturnType<typeof setTimeout> | undefined;
		let pollErrorLogged = false;

		void loadStats(range);

		async function tick() {
			if (cancelled) return;
			now = new Date();

			try {
				const data = await Utils.getOccupied();
				if (cancelled) return;

				occupied = data.occupied;
				occupiedStartTime = data.occupiedStartTime;
				pollErrorLogged = false;
			} catch (error) {
				if (!cancelled && !pollErrorLogged) {
					console.error('Failed to poll occupancy', error);
					pollErrorLogged = true;
				}
			}

			if (!cancelled) {
				pollTimer = setTimeout(tick, ONE_SECOND);
			}
		}

		void tick();

		return () => {
			cancelled = true;
			clearTimeout(pollTimer);
		};
	});
</script>

{#snippet statsActions()}
	<div class="flex flex-wrap items-center gap-2 sm:justify-end">
		<OccupancyPill {occupied} startTime={occupiedStartTime} {now} />
		<SegmentedControl
			items={RANGES}
			value={range}
			ariaLabel="Stats range"
			onSelect={(value) => selectRange(value as Utils.StatsRange)}
		/>
	</div>
{/snippet}

<PageShell class="flex flex-col gap-[22px] lg:gap-7" busy={isLoading}>
	<PageHeader
		eyebrow="OCC-LOO-PIED · STATS"
		title="Stats"
		subtitle="Visits, durations, and habits."
		meta={headerMeta}
		actions={statsActions}
	/>

	{#if errorMessage}
		<ErrorBanner message={errorMessage} onRetry={() => loadStats(range)} />
	{/if}

	<section aria-label="Visits summary">
		<Card radius={24} class="flex flex-col gap-3.5 p-[18px] lg:gap-5 lg:p-7">
			<div class="flex items-center justify-between gap-4">
				<p class="text-[9px] font-medium uppercase leading-[11px] tracking-[1.2px] text-muted">
					Visits · {rangeCaption(range)}
				</p>
				<p class="text-[9.5px] leading-[11px] text-muted lg:text-[11px]">
					{hero.perDay}
				</p>
			</div>

			<div class="flex items-end justify-between gap-4">
				<div class="flex items-baseline gap-2">
					<p
						class="font-display text-[64px] font-semibold leading-[60px] text-ink lg:text-[84px] lg:leading-[76px]"
					>
						{hero.visits}
					</p>
					<p class="pb-0.5 text-[11px] leading-[13px] text-muted lg:text-[13px] lg:leading-[16px]">
						visits
					</p>
				</div>

				<div class="text-right">
					<p
						class="text-[20px] font-semibold leading-[24px] text-ink lg:text-[28px] lg:leading-[32px]"
					>
						{hero.total}
					</p>
					<p class="mt-0.5 text-[9px] leading-[11px] text-muted lg:text-[11px]">total time</p>
				</div>
			</div>

			<div class="h-px w-full bg-line"></div>

			<div class="flex items-center gap-2 lg:gap-4">
				{#each [{ label: 'Average', value: hero.average }, { label: 'Median', value: hero.median }, { label: 'Longest', value: hero.longest }, { label: 'Shortest', value: hero.shortest }] as item, index (item.label)}
					{#if index > 0}
						<span class="h-[26px] w-px shrink-0 bg-line" aria-hidden="true"></span>
					{/if}
					<div class="flex min-w-0 flex-1 flex-col gap-[3px]">
						<p
							class="whitespace-nowrap text-[15px] font-semibold leading-[18px] text-ink lg:text-[18px] lg:leading-[22px]"
						>
							{item.value}
						</p>
						<p class="text-[8.5px] leading-[10px] text-muted">{item.label}</p>
					</div>
				{/each}
			</div>

			<p class="text-[8.5px] leading-[10px] text-muted">{hero.footer}</p>
		</Card>
	</section>

	<div class="grid grid-cols-1 gap-[22px] lg:grid-cols-2 lg:gap-7">
		<section class="flex flex-col gap-2.5" aria-labelledby="duration-heading">
			<SectionHeader id="duration-heading" title="How long" caption="Timed visits" />

			<DurationCard
				buckets={statsData?.durationBuckets}
				timedVisits={statsData?.timedVisits}
				overTwoHours={statsData?.overTwoHours}
				withoutDuration={statsData?.withoutDuration}
				loading={initialLoading}
			/>
		</section>

		<section class="flex flex-col gap-2.5" aria-labelledby="rhythm-heading">
			<SectionHeader id="rhythm-heading" title="When you go" caption={rhythmCaption} />

			<RhythmCard
				byHour={statsData?.byHour}
				byWeekday={statsData?.byWeekday}
				peakHour={statsData?.peakHour}
				peakHourCount={statsData?.peakHourCount}
				peakWeekday={statsData?.peakWeekday}
				peakWeekdayCount={statsData?.peakWeekdayCount}
				weekdayPerDay={statsData?.weekdayPerDay}
				weekendPerDay={statsData?.weekendPerDay}
				visits={statsData?.visits}
				loading={initialLoading}
			/>
		</section>
	</div>

	<section class="flex flex-col gap-2.5" aria-labelledby="habit-heading">
		<SectionHeader id="habit-heading" title="Streaks & gaps" caption={habitCaption} />

		<HabitCard habit={statsData?.habit} loading={initialLoading} period={habitPeriod} />
	</section>

	<section class="flex flex-col gap-2.5" aria-labelledby="heatmap-heading">
		<SectionHeader id="heatmap-heading" title="Every day" caption={heatmapCaption} />

		<Heatmap heatmap={statsData?.heatmap} loading={initialLoading} />
	</section>

	<PageFooter
		label="OCC-LOO-PIED · STATS"
		meta={`Updated ${formatClock(lastUpdated, timeZone)} · ${timeZone}`}
	/>
</PageShell>
