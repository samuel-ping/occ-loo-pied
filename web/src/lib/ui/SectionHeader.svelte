<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		title: string;
		id?: string;
		caption?: string;
		meta?: string;
		count?: number;
		actions?: Snippet;
		class?: string;
	}

	let {
		title,
		id,
		caption = '',
		meta = '',
		count,
		actions,
		class: className = ''
	}: Props = $props();
</script>

<div class="flex flex-wrap items-end justify-between gap-x-4 gap-y-2.5 {className}">
	<div class="flex min-w-0 items-center gap-2.5">
		<h2
			{id}
			class="shrink-0 font-display text-[22px] font-semibold leading-[27px] text-ink lg:text-2xl lg:leading-7"
		>
			{title}
		</h2>
		{#if count !== undefined}
			<span
				class="inline-flex h-5 min-w-[26px] items-center justify-center rounded-full bg-danger-soft px-1.5 text-[10px] font-semibold leading-3 text-danger"
			>
				{count}
			</span>
		{/if}
		{#if meta}
			<p class="text-[10.5px] leading-[13px] text-muted">{meta}</p>
		{/if}
	</div>

	{#if caption || actions}
		<div class="ml-auto flex flex-wrap items-center justify-end gap-3">
			{#if caption}
				<p
					class="pb-0.5 text-right text-[9.5px] leading-[11px] text-muted lg:text-[10.5px] lg:leading-[13px]"
				>
					{caption}
				</p>
			{/if}
			{#if actions}
				{@render actions()}
			{/if}
		</div>
	{/if}
</div>
