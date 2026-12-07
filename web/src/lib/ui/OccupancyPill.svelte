<script lang="ts">
	import { formatElapsed } from '$lib/format';

	interface Props {
		occupied: boolean;
		startTime?: Date;
		now?: Date;
		class?: string;
	}

	let { occupied, startTime, now, class: className = '' }: Props = $props();

	let duration = $derived.by(() => {
		if (!occupied || !startTime || !now) return '';
		return formatElapsed(now.getTime() - startTime.getTime());
	});
</script>

<span
	class="inline-flex h-[23px] items-center gap-1.5 rounded-full border border-line bg-white px-2 text-[9px] leading-[11px] lg:h-[38px] lg:gap-2 lg:px-3 lg:text-[11px] lg:leading-[13px] {className}"
	role="status"
	aria-live="polite"
>
	<span
		class="flex size-[13px] shrink-0 items-center justify-center rounded-full border-2 border-chrome/60 bg-white lg:size-5"
	>
		<span class="size-[5px] rounded-full lg:size-2 {occupied ? 'bg-danger' : 'bg-chrome'}"></span>
	</span>
	<span class="font-semibold text-ink">{occupied ? 'Occupied' : 'Available'}</span>
	{#if duration}
		<span class="tabular-nums text-muted">{duration}</span>
	{/if}
</span>
