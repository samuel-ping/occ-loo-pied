<script lang="ts">
	import Card from './Card.svelte';
	import PillButton from './PillButton.svelte';

	interface Props {
		message: string;
		onRetry: () => void;
		class?: string;
	}

	let { message, onRetry, class: className = '' }: Props = $props();
</script>

<Card
	role="status"
	class="flex flex-col gap-2 px-5 py-3 text-[11.5px] leading-[15px] text-muted sm:flex-row sm:items-center sm:justify-between {className}"
>
	<span>{message}</span>
	<PillButton size="sm" onclick={onRetry}>Retry</PillButton>
</Card>
