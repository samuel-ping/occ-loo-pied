<script lang="ts">
	import { onDestroy, onMount } from 'svelte';

	import * as Utils from '$lib/utils';
	import { ONE_SECOND } from '$lib/constants';
	import {
		formatDurationNs,
		formatRelativeTime,
		formatShortDate,
		formatTime,
		formatUpdated,
		PAGE_SIZE,
		TWO_HOURS_NS,
		timeZoneLabel
	} from './format';
	import OverrideToggle from './OverrideToggle.svelte';
	import ReviewQueue from './ReviewQueue.svelte';
	import Table from './Table.svelte';
	import type { AdminRecord, DerivedStatus, RecordFilter } from './types';

	const METRICS_BATCH_SIZE = 500;

	let occupied: boolean = $state(false);
	let occupiedStartTime: Date | undefined = $state(undefined);
	let rawMetrics: Utils.metric[] = $state([]);
	let totalRecords: number = $state(0);
	let now: Date = $state(new Date());
	let lastUpdated: Date | undefined = $state(undefined);
	let timeZone: string = $state('America/New_York');

	let isLoading: boolean = $state(true);
	let refreshing: boolean = $state(false);
	let toggling: boolean = $state(false);
	let busyId: string = $state('');
	let errorMessage: string = $state('');
	let filter: RecordFilter = $state('all');
	let page: number = $state(1);
	let highlightedId: string = $state('');

	let highlightTimer: ReturnType<typeof setTimeout> | undefined;

	function resolveStatus(metric: Utils.metric): DerivedStatus {
		if (metric.status === 'cleared') return 'cleared';

		if (!metric.endTime) {
			if (metric.status === 'open') return 'open';
			if (metric.duration != null && metric.duration > 0) return 'open';
			return 'cleared';
		}

		if (metric.status === 'open') return 'open';
		if ((metric.duration ?? 0) > TWO_HOURS_NS && !metric.reviewedAt) return 'needs_review';
		return 'closed';
	}

	function applyOccupied(data: { occupied: boolean; occupiedStartTime?: Date }) {
		if (
			occupied === data.occupied &&
			occupiedStartTime?.getTime() === data.occupiedStartTime?.getTime()
		) {
			return;
		}

		occupied = data.occupied;
		occupiedStartTime = data.occupiedStartTime;
	}

	let persistedOpen = $derived(
		rawMetrics
			.map((metric) => ({ metric, status: resolveStatus(metric) }))
			.filter((entry) => entry.status === 'open')
	);

	let currentSession: AdminRecord | undefined = $derived.by(() => {
		if (!occupied || !occupiedStartTime) return undefined;

		const alreadyPersisted = persistedOpen.some(
			(entry) => Math.abs(entry.metric.startTime.getTime() - occupiedStartTime!.getTime()) < 5000
		);
		if (alreadyPersisted) return undefined;

		return {
			id: 'current',
			startTime: occupiedStartTime,
			status: 'open',
			isCurrent: true
		};
	});

	let records: AdminRecord[] = $derived.by(() => {
		const resolved: AdminRecord[] = rawMetrics.map((metric) => ({
			id: metric.id,
			startTime: metric.startTime,
			endTime: metric.endTime,
			duration: metric.duration,
			status: resolveStatus(metric),
			reviewedAt: metric.reviewedAt
		}));

		if (currentSession) resolved.push(currentSession);

		return resolved.sort((a, b) => b.startTime.getTime() - a.startTime.getTime());
	});

	let reviewRecords = $derived(records.filter((record) => record.status === 'needs_review'));
	let openRecords = $derived(records.filter((record) => record.status === 'open'));
	let recordsTotal = $derived(totalRecords + (currentSession ? 1 : 0));

	let filteredRecords = $derived.by(() => {
		if (filter === 'needs_review') {
			return records.filter((record) => record.status === 'needs_review');
		}
		if (filter === 'open') {
			return records.filter((record) => record.status === 'open');
		}
		return records;
	});

	let totalPages = $derived(Math.max(1, Math.ceil(filteredRecords.length / PAGE_SIZE)));
	let pageRecords = $derived(
		filteredRecords.slice((page - 1) * PAGE_SIZE, (page - 1) * PAGE_SIZE + PAGE_SIZE)
	);
	let itemRangeLower = $derived(filteredRecords.length === 0 ? 0 : (page - 1) * PAGE_SIZE + 1);
	let itemRangeHigher = $derived(
		filteredRecords.length === 0 ? 0 : Math.min(page * PAGE_SIZE, filteredRecords.length)
	);
	let lastEntry = $derived(records[0]);
	let liveOccupiedDuration = $derived.by(() => {
		const start = occupiedStartTime;
		if (!occupied || !start) return '';
		return formatDurationNs(Math.max(0, now.getTime() - start.getTime()) * 1e6);
	});

	$effect(() => {
		if (page > totalPages) {
			page = totalPages;
		}
	});

	function setFilter(next: RecordFilter) {
		filter = next;
		page = 1;
	}

	function changePage(next: number) {
		if (next < 1 || next > totalPages) return;
		page = next;
	}

	async function loadMetrics() {
		const first = await Utils.getMetrics(1, METRICS_BATCH_SIZE);
		const allMetrics = [...first.metrics];

		if (first.pagination.totalPages > 1) {
			const additionalPages = await Promise.all(
				Array.from({ length: first.pagination.totalPages - 1 }, (_, index) =>
					Utils.getMetrics(index + 2, METRICS_BATCH_SIZE)
				)
			);
			for (const result of additionalPages) {
				allMetrics.push(...result.metrics);
			}
		}

		rawMetrics = allMetrics;
		totalRecords = first.pagination.totalItems;
	}

	async function refreshAll(showLoading = false) {
		if (showLoading) isLoading = true;
		refreshing = true;

		try {
			const [occupiedData] = await Promise.all([Utils.getOccupied(), loadMetrics()]);
			applyOccupied(occupiedData);
			lastUpdated = new Date();
			now = new Date();
			errorMessage = '';
		} catch (error) {
			console.error('Failed to load admin data', error);
			errorMessage = 'Could not load the latest occupancy data.';
		} finally {
			isLoading = false;
			refreshing = false;
		}
	}

	async function handleToggle() {
		if (toggling) return;

		toggling = true;
		try {
			const data = await Utils.setOccupied(!occupied);
			applyOccupied(data);
			lastUpdated = new Date();
			await loadMetrics();
			errorMessage = '';
		} catch (error) {
			console.error('Failed to update occupancy', error);
			errorMessage = 'Could not update the occupancy override.';
		} finally {
			toggling = false;
		}
	}

	async function handleReview(id: string, confirmed: boolean) {
		busyId = id;
		try {
			await Utils.reviewMetric(id, confirmed);
			await loadMetrics();
			lastUpdated = new Date();
			errorMessage = '';
		} catch (error) {
			console.error('Failed to review metric', error);
			errorMessage = 'Could not save the review decision.';
		} finally {
			busyId = '';
		}
	}

	async function handleCloseNow(record: AdminRecord) {
		if (!record.isCurrent) return;

		busyId = record.id;
		try {
			const data = await Utils.setOccupied(false);
			applyOccupied(data);
			lastUpdated = new Date();
			await loadMetrics();
			errorMessage = '';
		} catch (error) {
			console.error('Failed to close the open session', error);
			errorMessage = 'Could not close the open session.';
		} finally {
			busyId = '';
		}
	}

	async function handleClear(id: string) {
		busyId = id;
		try {
			await Utils.clearMetricEndTimeAndDuration(id);
			await loadMetrics();
			lastUpdated = new Date();
			errorMessage = '';
		} catch (error) {
			console.error('Failed to clear metric times', error);
			errorMessage = 'Could not clear this record.';
		} finally {
			busyId = '';
		}
	}

	async function handleDelete(id: string) {
		busyId = id;
		try {
			await Utils.deleteMetric(id);
			await loadMetrics();
			lastUpdated = new Date();
			errorMessage = '';
		} catch (error) {
			console.error('Failed to delete metric', error);
			errorMessage = 'Could not delete this record.';
		} finally {
			busyId = '';
		}
	}

	function focusReview(record: AdminRecord) {
		highlightedId = record.id;
		clearTimeout(highlightTimer);

		document
			.getElementById(`review-${record.id}`)
			?.scrollIntoView({ behavior: 'smooth', block: 'center' });

		highlightTimer = setTimeout(() => {
			if (highlightedId === record.id) highlightedId = '';
		}, 2400);
	}

	onMount(() => {
		let cancelled = false;
		let pollTimer: ReturnType<typeof setTimeout> | undefined;
		let pollErrorLogged = false;
		let wasOccupied = false;

		timeZone = timeZoneLabel();

		async function tick() {
			if (cancelled) return;
			now = new Date();

			if (!toggling) {
				try {
					const data = await Utils.getOccupied();
					if (cancelled) return;

					const closedSinceLastPoll = wasOccupied && !data.occupied;
					applyOccupied(data);
					lastUpdated = new Date();
					wasOccupied = data.occupied;
					pollErrorLogged = false;

					if (closedSinceLastPoll) {
						try {
							await loadMetrics();
						} catch (error) {
							console.error('Failed to refresh metrics after a session closed', error);
						}
					}
				} catch (error) {
					if (!cancelled && !pollErrorLogged) {
						console.error('Failed to poll occupancy', error);
						pollErrorLogged = true;
					}
				}
			}

			if (!cancelled) {
				pollTimer = setTimeout(tick, ONE_SECOND);
			}
		}

		async function start() {
			await refreshAll(true);
			if (cancelled) return;

			now = new Date();
			wasOccupied = occupied;
			pollTimer = setTimeout(tick, ONE_SECOND);
		}

		void start();

		return () => {
			cancelled = true;
			clearTimeout(pollTimer);
		};
	});

	onDestroy(() => {
		clearTimeout(highlightTimer);
	});
</script>

<div class="h-screen w-full overflow-y-auto bg-porcelain font-inter text-ink antialiased">
	<main class="mx-auto w-full max-w-[1280px] px-6 pb-12 pt-12 lg:px-16">
		<header class="flex flex-col gap-5 sm:flex-row sm:items-start sm:justify-between">
			<div>
				<p class="text-[10px] font-medium uppercase leading-3 tracking-[1.6px] text-muted">
					OCC-LOO-PIED · ADMIN
				</p>
				<h1 class="mt-1.5 font-display text-[46px] font-semibold leading-[50px] text-ink">Admin</h1>
				<p class="mt-1.5 text-[13px] leading-[17px] text-muted">Occupancy records and review.</p>
			</div>

			<div class="flex flex-col items-start gap-2 sm:items-end">
				<div
					class="inline-flex h-[38px] items-center gap-2 rounded-full border border-line bg-white px-3 py-2"
				>
					<span
						class="flex size-5 items-center justify-center rounded-full {occupied
							? 'bg-danger-soft'
							: 'bg-cleared-soft'}"
					>
						<span class="size-2 rounded-full {occupied ? 'bg-danger' : 'bg-muted'}"></span>
					</span>
					<span class="text-[11px] font-semibold leading-[13px] text-ink">
						{occupied ? 'Occupied' : 'Available'}
					</span>
					{#if occupied && liveOccupiedDuration}
						<span class="text-[11px] tabular-nums leading-[13px] text-muted">
							{liveOccupiedDuration}
						</span>
					{/if}
				</div>
				<p class="text-[10.5px] leading-[13px] text-muted">
					Updated {formatUpdated(lastUpdated)} · {timeZone}
				</p>
			</div>
		</header>

		{#if errorMessage}
			<div
				class="mt-4 flex flex-col gap-2 rounded-[20px] border border-line bg-white px-5 py-3 text-[11.5px] leading-[15px] text-muted sm:flex-row sm:items-center sm:justify-between"
				role="status"
			>
				<span>{errorMessage}</span>
				<button
					type="button"
					class="w-fit rounded-full border border-line px-3 py-1 text-[10.5px] font-semibold leading-[13px] text-ink transition-colors hover:bg-porcelain"
					onclick={() => refreshAll(false)}>Retry</button
				>
			</div>
		{/if}

		<section
			aria-label="Occupancy override"
			class="mt-6 flex min-h-[88px] flex-col gap-4 rounded-[20px] border border-line bg-white px-6 py-4 sm:flex-row sm:items-center sm:justify-between sm:py-0"
		>
			<div class="flex items-center gap-3.5">
				<span
					class="flex size-8 shrink-0 items-center justify-center rounded-full {occupied
						? 'bg-danger-soft'
						: 'bg-cleared-soft'}"
				>
					<span class="size-2.5 rounded-full {occupied ? 'bg-danger' : 'bg-muted'}"></span>
				</span>
				<div>
					<p class="text-[9.5px] font-medium uppercase leading-[11px] tracking-[1.4px] text-muted">
						Bathroom
					</p>
					<div class="mt-0.5 flex items-center gap-2">
						<p class="text-[18px] font-semibold leading-[22px] text-ink">
							{occupied ? 'Occupied' : 'Available'}
						</p>
						{#if occupied && liveOccupiedDuration}
							<p class="text-[12px] tabular-nums leading-4 text-muted">{liveOccupiedDuration}</p>
						{/if}
					</div>
					<p class="mt-0.5 text-[10.5px] leading-[13px] text-muted">
						{occupied && occupiedStartTime
							? `Door closed since ${formatTime(occupiedStartTime)}`
							: 'No active session'}
					</p>
				</div>
			</div>

			<div class="flex items-center gap-5 sm:justify-end">
				<span class="hidden h-10 w-px bg-line sm:block"></span>
				<div class="text-left sm:text-right">
					<p class="text-[11.5px] font-semibold leading-[14px] text-ink">Manual override</p>
					<p class="mt-0.5 text-[10.5px] leading-[13px] text-muted">
						Overrides the physical button
					</p>
				</div>
				<OverrideToggle checked={occupied} disabled={toggling} onToggle={handleToggle} />
			</div>
		</section>

		<section
			aria-label="Summary"
			class="mt-6 grid grid-cols-2 overflow-hidden rounded-[20px] border border-line bg-white md:flex"
		>
			<div class="px-6 py-6 md:flex-1">
				<p class="text-[9.5px] font-medium uppercase leading-[11px] tracking-[1.4px] text-muted">
					Needs review
				</p>
				<p
					class="mt-0.5 whitespace-nowrap font-display text-[28px] font-semibold leading-8 min-[900px]:text-[32px] min-[900px]:leading-9 {reviewRecords.length >
					0
						? 'text-danger'
						: 'text-ink'}"
				>
					{isLoading ? '—' : reviewRecords.length}
				</p>
				<p class="mt-0.5 text-[10.5px] leading-[13px] text-muted">Sessions over 2 hours</p>
			</div>
			<div class="border-l border-line px-6 py-6 md:flex-1">
				<p class="text-[9.5px] font-medium uppercase leading-[11px] tracking-[1.4px] text-muted">
					Open sessions
				</p>
				<p
					class="mt-0.5 whitespace-nowrap font-display text-[28px] font-semibold leading-8 text-ink min-[900px]:text-[32px] min-[900px]:leading-9"
				>
					{isLoading ? '—' : openRecords.length}
				</p>
				<p class="mt-0.5 text-[10.5px] leading-[13px] text-muted">Occupied now</p>
			</div>
			<div class="border-t border-line px-6 py-6 md:flex-1 md:border-l md:border-t-0">
				<p class="text-[9.5px] font-medium uppercase leading-[11px] tracking-[1.4px] text-muted">
					Records
				</p>
				<p
					class="mt-0.5 whitespace-nowrap font-display text-[28px] font-semibold leading-8 text-ink min-[900px]:text-[32px] min-[900px]:leading-9"
				>
					{isLoading ? '—' : recordsTotal}
				</p>
				<p class="mt-0.5 text-[10.5px] leading-[13px] text-muted">All time</p>
			</div>
			<div class="border-l border-t border-line px-6 py-6 md:flex-1 md:border-t-0">
				<p class="text-[9.5px] font-medium uppercase leading-[11px] tracking-[1.4px] text-muted">
					Last entry
				</p>
				<p
					class="mt-0.5 whitespace-nowrap font-display text-[28px] font-semibold leading-8 text-ink min-[900px]:text-[32px] min-[900px]:leading-9"
				>
					{lastEntry ? formatRelativeTime(lastEntry.startTime, now) : '—'}
				</p>
				<p class="mt-0.5 text-[10.5px] leading-[13px] text-muted">
					{lastEntry
						? `${formatShortDate(lastEntry.startTime)} · ${formatTime(lastEntry.startTime)}`
						: 'No records'}
				</p>
			</div>
		</section>

		{#if reviewRecords.length > 0}
			<section class="mt-7" aria-labelledby="review-heading">
				<div class="flex items-end justify-between gap-4">
					<div class="flex items-center gap-2.5">
						<h2 id="review-heading" class="font-display text-2xl font-semibold leading-7 text-ink">
							Needs review
						</h2>
						<span
							class="inline-flex h-5 min-w-[26px] items-center justify-center rounded-full bg-danger-soft px-1.5 text-[10px] font-semibold leading-3 text-danger"
						>
							{reviewRecords.length}
						</span>
					</div>
					<p class="hidden text-[10.5px] leading-[13px] text-muted sm:block">
						Sessions longer than 2 hours
					</p>
				</div>

				<div class="mt-2">
					<ReviewQueue
						items={reviewRecords}
						{busyId}
						{highlightedId}
						onConfirm={(id) => handleReview(id, true)}
						onDeny={(id) => handleReview(id, false)}
					/>
				</div>
			</section>
		{/if}

		<section class="mt-7" aria-labelledby="records-heading">
			<div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
				<div class="flex items-baseline gap-2.5">
					<h2 id="records-heading" class="font-display text-2xl font-semibold leading-7 text-ink">
						Records
					</h2>
					<p class="text-[10.5px] leading-[13px] text-muted">
						{isLoading ? '—' : recordsTotal} total
					</p>
				</div>

				<div class="flex flex-wrap items-center gap-3">
					<div
						class="inline-flex h-8 items-center gap-px rounded-full border border-line bg-porcelain p-0.5"
						role="group"
						aria-label="Filter records"
					>
						<button
							type="button"
							aria-pressed={filter === 'all'}
							class="h-7 rounded-full px-4 text-[11px] leading-[14px] transition-colors {filter ===
							'all'
								? 'bg-ink font-semibold text-white'
								: 'text-muted hover:text-ink'}"
							onclick={() => setFilter('all')}>All</button
						>
						<button
							type="button"
							aria-pressed={filter === 'needs_review'}
							class="inline-flex h-7 items-center gap-1.5 rounded-full px-3.5 text-[11px] leading-[14px] transition-colors {filter ===
							'needs_review'
								? 'bg-ink font-semibold text-white'
								: 'text-muted hover:text-ink'}"
							onclick={() => setFilter('needs_review')}
						>
							<span>Needs review</span>
							<span
								class="text-[10.5px] font-semibold leading-[13px] {filter === 'needs_review'
									? 'text-white/70'
									: 'text-danger'}">{reviewRecords.length}</span
							>
						</button>
						<button
							type="button"
							aria-pressed={filter === 'open'}
							class="inline-flex h-7 items-center gap-1.5 rounded-full px-3.5 text-[11px] leading-[14px] transition-colors {filter ===
							'open'
								? 'bg-ink font-semibold text-white'
								: 'text-muted hover:text-ink'}"
							onclick={() => setFilter('open')}
						>
							<span>Open</span>
							<span
								class="text-[10.5px] font-semibold leading-[13px] {filter === 'open'
									? 'text-white/70'
									: 'text-glaze'}">{openRecords.length}</span
							>
						</button>
					</div>

					<button
						type="button"
						class="inline-flex h-8 items-center rounded-full border border-line bg-white px-3.5 text-[10.5px] font-semibold leading-[13px] text-ink transition-colors hover:bg-porcelain disabled:cursor-not-allowed disabled:opacity-60"
						disabled={refreshing}
						onclick={() => refreshAll(false)}>Refresh</button
					>
				</div>
			</div>

			<div class="mt-2">
				<Table
					records={pageRecords}
					totalItems={filteredRecords.length}
					{itemRangeLower}
					{itemRangeHigher}
					{page}
					{totalPages}
					{now}
					loading={isLoading}
					{busyId}
					onPageChange={changePage}
					onReview={focusReview}
					onCloseNow={handleCloseNow}
					onClear={handleClear}
					onDelete={handleDelete}
				/>
			</div>
		</section>

		<footer
			class="mt-8 flex flex-col gap-1 border-t border-line pt-2.5 text-[10.5px] leading-[13px] text-muted sm:flex-row sm:items-center sm:justify-between"
		>
			<p class="text-[9.5px] font-medium uppercase leading-3 tracking-[1.2px]">
				OCC-LOO-PIED · ADMIN
			</p>
			<p>{timeZone} · Updated {formatUpdated(lastUpdated)}</p>
		</footer>
	</main>
</div>
