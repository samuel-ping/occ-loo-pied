<script lang="ts">
	import { onMount } from 'svelte';

	import { ONE_SECOND } from '$lib/constants';
	import * as Utils from '$lib/utils';
	import DurationCard from './DurationCard.svelte';
	import HabitCard from './HabitCard.svelte';
	import Heatmap from './Heatmap.svelte';
	import RhythmCard from './RhythmCard.svelte';
	import {
		formatClock,
		formatDurationSeconds,
		formatElapsed,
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
	let liveOccupiedDuration = $derived.by(() => {
		if (!occupied || !occupiedStartTime) return '';
		return formatElapsed(now.getTime() - occupiedStartTime.getTime());
	});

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
		statsData ? `All time · ${formatNumber(statsData.habit.days)} days` : 'All time'
	);

	let heatmapCaption = $derived(
		statsData ? `Last 52 weeks · ${formatPerDay(statsData.heatmap.perDay)} / day` : 'Last 52 weeks'
	);

	let rhythmCaption = $derived(`Start times · ${timeZone}`);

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

<div class="h-screen w-full overflow-y-auto bg-porcelain font-inter text-ink antialiased">
	<main
		class="mx-auto flex w-full max-w-[1280px] flex-col gap-[22px] px-5 pb-7 pt-[22px] lg:gap-7 lg:px-16 lg:pb-12 lg:pt-12"
		aria-busy={isLoading}
	>
		<header class="flex flex-col gap-2.5">
			<div class="flex items-center justify-between gap-4">
				<p class="text-[9px] font-medium uppercase leading-[11px] tracking-[1.5px] text-muted">
					OCC-LOO-PIED
				</p>

				<div
					class="inline-flex h-[23px] items-center gap-1.5 rounded-full border border-line bg-white px-2 py-[4px] lg:h-[30px] lg:gap-2 lg:px-3"
				>
					<span
						class="flex size-[13px] shrink-0 items-center justify-center rounded-full border-2 border-chrome/60 bg-white lg:size-4"
					>
						<span class="size-[5px] rounded-full {occupied ? 'bg-danger' : 'bg-chrome'}"></span>
					</span>
					<span
						class="text-[9px] font-semibold leading-[11px] text-ink lg:text-[11px] lg:leading-[13px]"
					>
						{occupied ? 'Occupied' : 'Available'}
					</span>
					{#if occupied && liveOccupiedDuration}
						<span
							class="text-[9px] tabular-nums leading-[11px] text-muted lg:text-[11px] lg:leading-[13px]"
						>
							{liveOccupiedDuration}
						</span>
					{/if}
				</div>
			</div>

			<div class="flex items-center justify-between gap-4">
				<h1
					class="font-display text-[40px] font-semibold leading-[42px] text-ink lg:text-[46px] lg:leading-[50px]"
				>
					Stats
				</h1>

				<div
					class="inline-flex h-[25px] items-center gap-px rounded-full border border-line bg-porcelain p-[2px] lg:h-8 lg:p-0.5"
					role="group"
					aria-label="Stats range"
				>
					{#each RANGES as option (option.value)}
						<button
							type="button"
							aria-pressed={range === option.value}
							class="flex h-[19px] items-center rounded-full px-2 text-[9px] leading-[11px] transition-colors lg:h-7 lg:px-3.5 lg:text-[11px] lg:leading-[14px] {range ===
							option.value
								? 'bg-ink font-semibold text-porcelain'
								: 'font-medium text-muted hover:text-ink'}"
							onclick={() => selectRange(option.value)}
						>
							{option.label}
						</button>
					{/each}
				</div>
			</div>

			<div
				class="flex items-center justify-between gap-4 text-[9.5px] leading-[11px] text-muted lg:text-[10.5px] lg:leading-[13px]"
			>
				<p>{formatRange(statsData?.rangeStart, statsData?.rangeEnd)}</p>
				<p>{timeZone}</p>
			</div>
		</header>

		{#if errorMessage}
			<div
				class="flex flex-col gap-2 rounded-[20px] border border-line bg-white px-5 py-3 text-[11.5px] leading-[15px] text-muted sm:flex-row sm:items-center sm:justify-between"
				role="status"
			>
				<span>{errorMessage}</span>
				<button
					type="button"
					class="w-fit rounded-full border border-line px-3 py-1 text-[10.5px] font-semibold leading-[13px] text-ink transition-colors hover:bg-porcelain"
					onclick={() => loadStats(range)}>Retry</button
				>
			</div>
		{/if}

		<section aria-label="Visits summary">
			<div
				class="flex flex-col gap-3.5 rounded-[24px] border border-line bg-white p-[18px] lg:gap-5 lg:p-7"
			>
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
						<p
							class="pb-0.5 text-[11px] leading-[13px] text-muted lg:text-[13px] lg:leading-[16px]"
						>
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
			</div>
		</section>

		<div class="grid grid-cols-1 gap-[22px] lg:grid-cols-2 lg:gap-7">
			<section class="flex flex-col gap-2.5" aria-labelledby="duration-heading">
				<div class="flex items-end justify-between gap-4">
					<h2
						id="duration-heading"
						class="shrink-0 font-display text-[22px] font-semibold leading-[27px] text-ink lg:text-2xl lg:leading-7"
					>
						How long
					</h2>
					<p
						class="pb-0.5 text-right text-[9.5px] leading-[11px] text-muted lg:text-[10.5px] lg:leading-[13px]"
					>
						Timed visits
					</p>
				</div>

				<DurationCard
					buckets={statsData?.durationBuckets}
					timedVisits={statsData?.timedVisits}
					overTwoHours={statsData?.overTwoHours}
					withoutDuration={statsData?.withoutDuration}
					loading={initialLoading}
				/>
			</section>

			<section class="flex flex-col gap-2.5" aria-labelledby="rhythm-heading">
				<div class="flex items-end justify-between gap-4">
					<h2
						id="rhythm-heading"
						class="shrink-0 font-display text-[22px] font-semibold leading-[27px] text-ink lg:text-2xl lg:leading-7"
					>
						When you go
					</h2>
					<p
						class="pb-0.5 text-right text-[9.5px] leading-[11px] text-muted lg:text-[10.5px] lg:leading-[13px]"
					>
						{rhythmCaption}
					</p>
				</div>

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
			<div class="flex items-end justify-between gap-4">
				<h2
					id="habit-heading"
					class="shrink-0 font-display text-[22px] font-semibold leading-[27px] text-ink lg:text-2xl lg:leading-7"
				>
					Streaks &amp; gaps
				</h2>
				<p
					class="pb-0.5 text-right text-[9.5px] leading-[11px] text-muted lg:text-[10.5px] lg:leading-[13px]"
				>
					{habitCaption}
				</p>
			</div>

			<HabitCard habit={statsData?.habit} loading={initialLoading} />
		</section>

		<section class="flex flex-col gap-2.5" aria-labelledby="heatmap-heading">
			<div class="flex items-end justify-between gap-4">
				<h2
					id="heatmap-heading"
					class="shrink-0 font-display text-[22px] font-semibold leading-[27px] text-ink lg:text-2xl lg:leading-7"
				>
					Every day
				</h2>
				<p
					class="pb-0.5 text-right text-[9.5px] leading-[11px] text-muted lg:text-[10.5px] lg:leading-[13px]"
				>
					{heatmapCaption}
				</p>
			</div>

			<Heatmap heatmap={statsData?.heatmap} loading={initialLoading} />
		</section>

		<footer
			class="flex flex-col gap-2.5 border-t border-line pt-2.5 text-[9px] leading-[11px] text-muted lg:text-[10.5px] lg:leading-[13px]"
		>
			<div class="flex flex-col gap-1 sm:flex-row sm:items-center sm:justify-between">
				<p class="font-semibold text-ink">occ-loo-pied</p>
				<p>Updated {formatClock(lastUpdated, timeZone)} · {timeZone}</p>
			</div>
		</footer>
	</main>
</div>
