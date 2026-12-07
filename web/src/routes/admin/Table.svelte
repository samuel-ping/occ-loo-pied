<script lang="ts">
	import StatusChip from './StatusChip.svelte';
	import { formatDurationNs, formatTimestamp, PAGE_SIZE } from './format';
	import type { AdminRecord } from './types';
	import Card from '$lib/ui/Card.svelte';

	interface Props {
		records: AdminRecord[];
		totalItems: number;
		itemRangeLower: number;
		itemRangeHigher: number;
		page: number;
		totalPages: number;
		now: Date;
		loading?: boolean;
		busyId?: string;
		onPageChange: (page: number) => void;
		onReview: (record: AdminRecord) => void;
		onCloseNow: (record: AdminRecord) => void;
		onClear: (id: string) => void;
		onDelete: (id: string) => void;
	}

	let {
		records,
		totalItems,
		itemRangeLower,
		itemRangeHigher,
		page,
		totalPages,
		now,
		loading = false,
		busyId = '',
		onPageChange,
		onReview,
		onCloseNow,
		onClear,
		onDelete
	}: Props = $props();

	let confirmDeleteId: string = $state('');
	let confirmClearId: string = $state('');

	function clearConfirmations() {
		confirmDeleteId = '';
		confirmClearId = '';
	}

	function handleDelete(record: AdminRecord) {
		if (confirmDeleteId === record.id) {
			confirmDeleteId = '';
			onDelete(record.id);
			return;
		}

		confirmClearId = '';
		confirmDeleteId = record.id;
	}

	function handleClear(record: AdminRecord) {
		if (confirmClearId === record.id) {
			confirmClearId = '';
			onClear(record.id);
			return;
		}

		confirmDeleteId = '';
		confirmClearId = record.id;
	}

	const linkClass =
		'inline-flex h-6 items-center whitespace-nowrap rounded text-[10.5px] leading-[13px] transition-colors focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-glaze disabled:cursor-not-allowed disabled:opacity-50';
</script>

{#snippet actions(record: AdminRecord)}
	<div class="flex items-center justify-end gap-4">
		{#if record.status === 'open'}
			<button
				type="button"
				class="{linkClass} font-semibold text-glaze hover:text-[#245a73]"
				disabled={busyId === record.id || !record.isCurrent}
				title={record.isCurrent ? undefined : 'Close the session from the occupancy controls'}
				onclick={() => {
					clearConfirmations();
					onCloseNow(record);
				}}>Close now</button
			>
		{:else if record.status === 'needs_review'}
			<button
				type="button"
				class="{linkClass} font-semibold text-danger hover:text-[#b9364c]"
				disabled={busyId === record.id}
				onclick={() => {
					clearConfirmations();
					onReview(record);
				}}>Review</button
			>
		{:else if record.status === 'closed'}
			<button
				type="button"
				class="{linkClass} text-muted hover:text-ink"
				disabled={busyId === record.id}
				onclick={() => handleClear(record)}
				>{confirmClearId === record.id ? 'Confirm clear' : 'Clear times'}</button
			>
		{/if}

		<button
			type="button"
			class="{linkClass} text-muted hover:text-ink"
			disabled={busyId === record.id || record.isCurrent}
			title={record.isCurrent ? 'Close the session before deleting it' : undefined}
			onclick={() => handleDelete(record)}
			>{confirmDeleteId === record.id ? 'Confirm delete' : 'Delete'}</button
		>
	</div>
{/snippet}

<Card class="overflow-hidden">
	<!-- Desktop table -->
	<div class="hidden min-[900px]:block">
		<table class="w-full table-fixed border-collapse">
			<thead>
				<tr class="h-12 border-b border-line">
					<th
						class="w-[300px] px-0 pl-6 text-left text-[9.5px] font-medium uppercase leading-[11px] tracking-[1.2px] text-muted"
						>Started</th
					>
					<th
						class="w-[200px] px-0 text-left text-[9.5px] font-medium uppercase leading-[11px] tracking-[1.2px] text-muted"
						>Ended</th
					>
					<th
						class="w-[150px] px-0 text-left text-[9.5px] font-medium uppercase leading-[11px] tracking-[1.2px] text-muted"
						>Duration</th
					>
					<th
						class="w-[160px] px-0 text-left text-[9.5px] font-medium uppercase leading-[11px] tracking-[1.2px] text-muted"
						>Status</th
					>
					<th
						class="px-0 pr-6 text-right text-[9.5px] font-medium uppercase leading-[11px] tracking-[1.2px] text-muted"
						>Actions</th
					>
				</tr>
			</thead>
			<tbody>
				{#if records.length === 0}
					<tr>
						<td colspan="5" class="px-6 py-12 text-center text-[11.5px] leading-[15px] text-muted">
							{loading
								? 'Loading records…'
								: totalItems === 0
									? 'No records yet.'
									: 'No records match this filter.'}
						</td>
					</tr>
				{:else}
					{#each records as record (record.id)}
						<tr class="h-14 border-b border-line last:border-b-0">
							<td class="truncate px-0 pl-6 text-[11.5px] tabular-nums leading-[15px] text-ink">
								{formatTimestamp(record.startTime)}
							</td>
							<td class="truncate px-0 text-[11.5px] tabular-nums leading-[15px] text-ink">
								{record.endTime ? formatTimestamp(record.endTime) : '—'}
							</td>
							<td class="px-0 text-[12px] font-semibold tabular-nums leading-[15px] text-ink">
								{record.status === 'open'
									? formatDurationNs(Math.max(0, now.getTime() - record.startTime.getTime()) * 1e6)
									: formatDurationNs(record.duration)}
							</td>
							<td class="px-0">
								<StatusChip status={record.status} />
							</td>
							<td class="px-0 pr-6 text-right">
								{@render actions(record)}
							</td>
						</tr>
					{/each}
				{/if}
			</tbody>
		</table>
	</div>

	<!-- Stacked cards below 900px -->
	<div class="min-[900px]:hidden">
		{#if records.length === 0}
			<p class="px-6 py-12 text-center text-[11.5px] leading-[15px] text-muted">
				{loading
					? 'Loading records…'
					: totalItems === 0
						? 'No records yet.'
						: 'No records match this filter.'}
			</p>
		{:else}
			{#each records as record (record.id)}
				<div class="border-b border-line p-5 last:border-b-0">
					<div class="flex items-start justify-between gap-4">
						<div>
							<p class="text-[11.5px] font-semibold tabular-nums leading-[15px] text-ink">
								{formatTimestamp(record.startTime)}
							</p>
							<p class="mt-1 text-[10.5px] tabular-nums leading-[13px] text-muted">
								{record.endTime ? `Ended ${formatTimestamp(record.endTime)}` : 'No end time'}
							</p>
						</div>
						<StatusChip status={record.status} />
					</div>
					<div class="mt-3 flex items-end justify-between gap-4">
						<div>
							<p
								class="text-[9.5px] font-medium uppercase leading-[11px] tracking-[1.2px] text-muted"
							>
								Duration
							</p>
							<p class="mt-1 text-[12px] font-semibold tabular-nums leading-[15px] text-ink">
								{record.status === 'open'
									? formatDurationNs(Math.max(0, now.getTime() - record.startTime.getTime()) * 1e6)
									: formatDurationNs(record.duration)}
							</p>
						</div>
						{@render actions(record)}
					</div>
				</div>
			{/each}
		{/if}
	</div>

	<div
		class="flex min-h-14 flex-col gap-2 border-t border-line px-6 py-3 text-[10.5px] leading-[13px] sm:flex-row sm:items-center sm:justify-between sm:py-0"
	>
		<p class="text-muted">
			{#if totalItems === 0}
				No records
			{:else}
				Showing {itemRangeLower}–{itemRangeHigher} of {totalItems}
			{/if}
		</p>
		<div class="flex items-center gap-3.5">
			<span class="text-muted">{PAGE_SIZE} per page</span>
			<button
				type="button"
				aria-label="Previous page"
				class="flex size-8 items-center justify-center rounded-full border border-line bg-white text-[13px] leading-4 text-muted transition-colors hover:bg-porcelain disabled:cursor-not-allowed disabled:opacity-40"
				disabled={page <= 1}
				onclick={() => onPageChange(page - 1)}>←</button
			>
			<button
				type="button"
				aria-label="Next page"
				class="flex size-8 items-center justify-center rounded-full border border-line bg-white text-[13px] font-semibold leading-4 text-ink transition-colors hover:bg-porcelain disabled:cursor-not-allowed disabled:opacity-40"
				disabled={page >= totalPages}
				onclick={() => onPageChange(page + 1)}>→</button
			>
		</div>
	</div>
</Card>
