<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		radius?: 20 | 24;
		class?: string;
		role?: string;
		children: Snippet;
	}

	let { radius = 20, class: className = '', role, children }: Props = $props();
</script>

<div
	class="{radius === 24
		? 'rounded-[24px]'
		: 'rounded-[20px]'} border border-line bg-white {className}"
	{role}
>
	{@render children()}
</div>
