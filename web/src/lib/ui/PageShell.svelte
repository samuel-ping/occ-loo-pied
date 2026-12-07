<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		class?: string;
		busy?: boolean;
		children: Snippet;
	}

	let { class: className = '', busy = false, children }: Props = $props();
</script>

<div class="h-screen w-full overflow-y-auto bg-porcelain font-inter text-ink antialiased">
	<main
		class="mx-auto w-full max-w-[1280px] px-5 pb-7 pt-[22px] sm:px-6 sm:pb-12 sm:pt-12 lg:px-16 {className}"
		aria-busy={busy}
	>
		{@render children()}
	</main>
</div>
