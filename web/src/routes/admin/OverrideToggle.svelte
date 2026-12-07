<script lang="ts">
	interface Props {
		checked: boolean;
		disabled?: boolean;
		onToggle: () => void;
	}

	let { checked, disabled = false, onToggle }: Props = $props();
</script>

<button
	type="button"
	role="switch"
	aria-checked={checked}
	aria-label="Manual occupancy override"
	class="relative h-6 w-11 shrink-0 rounded-full p-[3px] transition-colors duration-200 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-glaze disabled:cursor-not-allowed disabled:opacity-60 {checked
		? 'bg-glaze'
		: 'bg-[#D8DEE2]'}"
	{disabled}
	onclick={onToggle}
>
	<span
		class="block size-[18px] rounded-full bg-white transition-transform duration-200 {checked
			? 'translate-x-5'
			: 'translate-x-0'}"
	></span>
</button>
