<script lang="ts">
	export interface Segment {
		value: string;
		label: string;
		count?: number;
		countTone?: 'danger' | 'glaze' | 'muted';
	}

	interface Props {
		items: Segment[];
		value: string;
		ariaLabel: string;
		onSelect: (value: string) => void;
		class?: string;
	}

	let { items, value, ariaLabel, onSelect, class: className = '' }: Props = $props();

	function countToneClass(tone: Segment['countTone'] = 'muted'): string {
		if (tone === 'danger') return 'text-danger';
		if (tone === 'glaze') return 'text-glaze';
		return 'text-muted';
	}
</script>

<div
	class="inline-flex h-7 items-center gap-px rounded-full border border-line bg-porcelain p-0.5 lg:h-8 {className}"
	role="group"
	aria-label={ariaLabel}
>
	{#each items as item (item.value)}
		<button
			type="button"
			aria-pressed={value === item.value}
			class="inline-flex h-6 items-center gap-1.5 rounded-full px-2 text-[9px] leading-[11px] transition-colors focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-glaze lg:h-7 lg:px-3.5 lg:text-[11px] lg:leading-[14px] {value ===
			item.value
				? 'bg-ink font-semibold text-porcelain'
				: 'font-medium text-muted hover:text-ink'}"
			onclick={() => onSelect(item.value)}
		>
			<span>{item.label}</span>
			{#if item.count !== undefined}
				<span
					class="text-[9px] font-semibold leading-[11px] lg:text-[10.5px] lg:leading-[13px] {value ===
					item.value
						? 'text-porcelain/70'
						: countToneClass(item.countTone)}">{item.count}</span
				>
			{/if}
		</button>
	{/each}
</div>
