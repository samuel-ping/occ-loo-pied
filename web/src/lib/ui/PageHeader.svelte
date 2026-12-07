<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		eyebrow: string;
		title: string;
		subtitle?: string;
		meta?: string;
		actions?: Snippet;
	}

	let { eyebrow, title, subtitle = '', meta = '', actions }: Props = $props();
</script>

<header class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
	<div class="min-w-0">
		<p
			class="text-[9px] font-medium uppercase leading-[11px] tracking-[1.5px] text-muted lg:text-[10px] lg:leading-3 lg:tracking-[1.6px]"
		>
			{eyebrow}
		</p>
		<h1
			class="mt-1.5 font-display text-[40px] font-semibold leading-[42px] text-ink lg:text-[46px] lg:leading-[50px]"
		>
			{title}
		</h1>
		{#if subtitle}
			<p class="mt-1.5 max-w-xl text-[12px] leading-4 text-muted lg:text-[13px] lg:leading-[17px]">
				{subtitle}
			</p>
		{/if}
	</div>

	{#if actions || meta}
		<div class="flex shrink-0 flex-col items-start gap-2 sm:items-end">
			{#if actions}
				{@render actions()}
			{/if}
			{#if meta}
				<p class="text-[10.5px] leading-[13px] text-muted sm:text-right">{meta}</p>
			{/if}
		</div>
	{/if}
</header>
