<script lang="ts">
	interface Props {
		label: string;
		meta?: string;
		class?: string;
	}

	let { label, meta = '', class: className = '' }: Props = $props();
</script>

<footer
	class="flex flex-col gap-1 border-t border-line pt-2.5 text-[10.5px] leading-[13px] text-muted sm:flex-row sm:items-center sm:justify-between {className}"
>
	<p class="text-[9.5px] font-medium uppercase leading-3 tracking-[1.2px]">{label}</p>
	{#if meta}
		<p>{meta}</p>
	{/if}
</footer>
