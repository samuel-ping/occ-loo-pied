<script lang="ts">
	import { onMount } from 'svelte';

	import Status from './Status.svelte';
	import Toggle from '$lib/Toggle.svelte';
	import * as Utils from '$lib/utils';
	import { ONE_SECOND } from '$lib/constants';

	let isLoadingInitialState: boolean = $state(true);
	let occupied: boolean = $state(false);
	let occupiedStartTime: Date | undefined = $state(undefined);

	function applyOccupied(data: { occupied: boolean; occupiedStartTime?: Date }) {
		if (
			occupied === data.occupied &&
			occupiedStartTime?.getTime() === data.occupiedStartTime?.getTime()
		) {
			return;
		}

		occupied = data.occupied;
		occupiedStartTime = data.occupiedStartTime;
	}

	async function toggleOccupied() {
		try {
			applyOccupied(await Utils.toggleOccupied(occupied));
		} catch (error) {
			console.error('Failed to toggle occupancy', error);
		}
	}

	onMount(() => {
		let cancelled = false;
		let errorLogged = false;
		let timer: ReturnType<typeof setTimeout> | undefined;

		async function poll(isInitial: boolean) {
			try {
				let data = await Utils.getOccupied();
				if (cancelled) return;

				errorLogged = false;
				applyOccupied(data);
			} catch (error) {
				if (!cancelled && !errorLogged) {
					console.error('Failed to fetch occupancy', error);
					errorLogged = true;
				}
			} finally {
				if (isInitial && !cancelled) isLoadingInitialState = false;
			}

			if (!cancelled) {
				timer = setTimeout(() => poll(false), ONE_SECOND);
			}
		}

		poll(true);

		return () => {
			cancelled = true;
			clearTimeout(timer);
		};
	});
</script>

<div
	class="flex h-full w-full flex-col items-center justify-center {occupied
		? 'bg-red-400'
		: 'bg-emerald-500'} transition-all"
>
	{#if isLoadingInitialState}
		<span></span>
	{:else}
		<div class="flex h-full w-full flex-col items-center justify-center gap-2">
			<Status {occupied} {occupiedStartTime} />
			<Toggle disabled={true} checked={occupied} onToggle={toggleOccupied} />
		</div>
	{/if}
</div>
