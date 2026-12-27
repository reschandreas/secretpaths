<script lang="ts" module>
	export interface PaginationSettings {
		page: number;
		limit: number;
		size: number;
		amounts: number[];
	}
</script>

<script lang="ts">
	import { createEventDispatcher } from 'svelte';

	export let settings: PaginationSettings;

	const dispatch = createEventDispatcher<{ page: number }>();

	const icons = {
		first:
			'M41.4 233.4c-12.5 12.5-12.5 32.8 0 45.3l160 160c12.5 12.5 32.8 12.5 45.3 0s12.5-32.8 0-45.3L109.3 256 246.6 118.6c12.5-12.5 12.5-32.8 0-45.3s-32.8-12.5-45.3 0l-160 160zm352-160l-160 160c-12.5 12.5-12.5 32.8 0 45.3l160 160c12.5 12.5 32.8 12.5 45.3 0s12.5-32.8 0-45.3L301.3 256 438.6 118.6c12.5-12.5 12.5-32.8 0-45.3s-32.8-12.5-45.3 0z',
		previous:
			'M9.4 233.4c-12.5 12.5-12.5 32.8 0 45.3l160 160c12.5 12.5 32.8 12.5 45.3 0s12.5-32.8 0-45.3L109.2 288 416 288c17.7 0 32-14.3 32-32s-14.3-32-32-32l-306.7 0L214.6 118.6c12.5-12.5 12.5-32.8 0-45.3s-32.8-12.5-45.3 0l-160 160z',
		next: 'M438.6 278.6c12.5-12.5 12.5-32.8 0-45.3l-160-160c-12.5-12.5-32.8-12.5-45.3 0s-12.5 32.8 0 45.3L338.8 224 32 224c-17.7 0-32 14.3-32 32s14.3 32 32 32l306.7 0L233.4 393.4c-12.5 12.5-12.5 32.8 0 45.3s32.8 12.5 45.3 0l160-160z',
		last: 'M470.6 278.6c12.5-12.5 12.5-32.8 0-45.3l-160-160c-12.5-12.5-32.8-12.5-45.3 0s-12.5 32.8 0 45.3L402.7 256 265.4 393.4c-12.5 12.5-12.5 32.8 0 45.3s32.8 12.5 45.3 0l160-160zm-352 160l160-160c12.5-12.5 12.5-32.8 0-45.3l-160-160c-12.5-12.5-32.8-12.5-45.3 0s-12.5 32.8 0 45.3L210.7 256 73.4 393.4c-12.5 12.5-12.5 32.8 0 45.3s32.8 12.5 45.3 0z'
	};

	$: lastPage = Math.max(0, Math.ceil(settings.size / settings.limit) - 1);
	$: atStart = settings.page === 0;
	$: atEnd = (settings.page + 1) * settings.limit >= settings.size;

	function goto(page: number) {
		settings.page = page;
		dispatch('page', page);
	}

	$: controls = [
		{ label: 'First page', icon: icons.first, width: 512, page: 0, disabled: atStart },
		{
			label: 'Previous page',
			icon: icons.previous,
			width: 448,
			page: settings.page - 1,
			disabled: atStart
		},
		{ label: 'Next page', icon: icons.next, width: 448, page: settings.page + 1, disabled: atEnd },
		{ label: 'Last page', icon: icons.last, width: 512, page: lastPage, disabled: atEnd }
	];
</script>

<div class="flex flex-col items-center justify-between gap-4 md:flex-row">
	<label class="w-full md:w-auto">
		<select
			class="select min-w-[150px] rounded-container px-2 pr-8"
			bind:value={settings.limit}
			aria-label="Select Amount"
		>
			{#each settings.amounts as amount (amount)}
				<option value={amount}>{amount} Items</option>
			{/each}
		</select>
	</label>
	<div
		class="isolate inline-flex divide-x divide-surface-500/20 overflow-hidden rounded-base
			preset-filled"
	>
		{#each controls as control, index (control.label)}
			{#if index === 2}
				<span class="px-3 py-1.5 text-sm">
					{settings.page * settings.limit + 1}-{Math.min(
						(settings.page + 1) * settings.limit,
						settings.size
					)}&nbsp;<span class="opacity-50">of {settings.size}</span>
				</span>
			{/if}
			<button
				type="button"
				class="flex items-center px-3 py-1.5 hover:brightness-125 disabled:opacity-50"
				aria-label={control.label}
				disabled={control.disabled}
				on:click={() => goto(control.page)}
			>
				<svg
					class="h-[1em] fill-current"
					viewBox="0 0 {control.width} 512"
					xmlns="http://www.w3.org/2000/svg"
					aria-hidden="true"
				>
					<path d={control.icon} />
				</svg>
			</button>
		{/each}
	</div>
</div>
