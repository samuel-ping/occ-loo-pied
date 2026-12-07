<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		variant?: 'primary' | 'secondary';
		size?: 'sm' | 'md';
		disabled?: boolean;
		onclick?: (event: MouseEvent) => void;
		class?: string;
		children: Snippet;
	}

	let {
		variant = 'secondary',
		size = 'md',
		disabled = false,
		onclick,
		class: className = '',
		children
	}: Props = $props();
</script>

<button
	type="button"
	{disabled}
	{onclick}
	class="inline-flex items-center justify-center whitespace-nowrap rounded-full font-semibold transition-colors focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-glaze disabled:cursor-not-allowed disabled:opacity-60 {size ===
	'sm'
		? 'h-8 px-3.5 text-[10.5px] leading-[13px]'
		: 'h-[34px] px-4 text-[11.5px] leading-[14px]'} {variant === 'primary'
		? 'bg-glaze text-white hover:bg-[#28617c]'
		: 'border border-line bg-white text-ink hover:bg-porcelain'} {className}"
>
	{@render children()}
</button>
