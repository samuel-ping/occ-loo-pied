<script lang="ts">
	import { formatDate, formatDurationNs, formatOverageNs, formatTimeRange } from './format';
	import type { AdminRecord } from './types';
	import Card from '$lib/ui/Card.svelte';
	import PillButton from '$lib/ui/PillButton.svelte';

	interface Props {
		items: AdminRecord[];
		busyId?: string;
		highlightedId?: string;
		onConfirm: (id: string) => void;
		onDeny: (id: string) => void;
	}

	let { items, busyId = '', highlightedId = '', onConfirm, onDeny }: Props = $props();
</script>

<Card class="overflow-hidden">
	{#each items as item, index (item.id)}
		<div
			id="review-{item.id}"
			class="flex min-h-[72px] flex-col gap-3 px-6 py-4 transition-colors sm:flex-row sm:items-center sm:justify-between sm:gap-4 sm:py-0 {highlightedId ===
			item.id
				? 'bg-danger-soft/50'
				: ''} {index > 0 ? 'border-t border-line' : ''}"
		>
			<div class="flex min-w-0 items-center gap-3.5">
				<span
					class="flex size-7 shrink-0 items-center justify-center rounded-full bg-danger-soft text-[13px] font-semibold leading-[15px] text-danger"
					aria-hidden="true">!</span
				>
				<div class="min-w-0 sm:min-w-[170px]">
					<p class="text-[12.5px] font-semibold leading-[15px] text-ink">
						{formatDate(item.startTime)}
					</p>
					<p class="mt-px text-[11px] tabular-nums leading-[14px] text-muted">
						{formatTimeRange(item.startTime, item.endTime)}
					</p>
				</div>
				<div class="min-w-0">
					<p class="text-[17px] font-semibold tabular-nums leading-[21px] text-ink">
						{formatDurationNs(item.duration)}
					</p>
					<p class="mt-px text-[10px] leading-[12px] text-danger">
						Over 2h by {formatOverageNs(item.duration)}
					</p>
				</div>
			</div>

			<div class="flex shrink-0 items-center gap-2.5 pl-[42px] sm:pl-0">
				<PillButton
					variant="primary"
					class="w-24"
					disabled={busyId === item.id}
					onclick={() => onConfirm(item.id)}>Confirm</PillButton
				>
				<PillButton class="w-[84px]" disabled={busyId === item.id} onclick={() => onDeny(item.id)}
					>Deny</PillButton
				>
			</div>
		</div>
	{/each}

	<div
		class="flex min-h-[44px] flex-col gap-1 border-t border-line px-6 py-3 text-[10.5px] leading-[13px] sm:flex-row sm:items-center sm:justify-between sm:py-0"
	>
		<p class="text-muted">
			Confirming keeps the duration. Denying clears the end time and duration.
		</p>
		<p class="font-semibold text-muted">{items.length} pending</p>
	</div>
</Card>
