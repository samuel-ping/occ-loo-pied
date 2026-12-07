<script lang="ts">
	export type Status = 'open' | 'closed' | 'needs_review' | 'cleared';

	interface Props {
		status: Status;
	}

	let { status }: Props = $props();

	const styles = {
		open: {
			label: 'Open',
			chip: 'border-open-line bg-open-soft text-glaze',
			dot: 'bg-glaze'
		},
		closed: {
			label: 'Closed',
			chip: 'border-line bg-porcelain text-muted',
			dot: 'bg-muted'
		},
		needs_review: {
			label: 'Needs review',
			chip: 'border-danger-line bg-danger-soft text-danger',
			dot: 'bg-danger'
		},
		cleared: {
			label: 'Cleared',
			chip: 'border-cleared-line bg-cleared-soft text-muted',
			dot: 'bg-muted'
		}
	} as const;

	let style = $derived(styles[status]);
</script>

<span
	class="inline-flex h-[22px] items-center gap-1.5 whitespace-nowrap rounded-full border px-[9px] text-[10.5px] font-semibold leading-[13px] {style.chip}"
>
	<span class="size-1.5 shrink-0 rounded-full {style.dot}"></span>
	{style.label}
</span>
