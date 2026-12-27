<script lang="ts">
	import '../app.css';
	import LightSwitch from '../lib/components/LightSwitch.svelte';
	import { onMount } from 'svelte';

	let information: { vaultAddress?: string; kvEngine?: string } | undefined;

	async function loadInformation() {
		try {
			const res = await fetch(`/v1/info`);
			information = await res.json();
		} catch (err) {
			console.error(err);
		}
	}

	onMount(() => {
		loadInformation();
	});
</script>

<!-- App Shell -->
<div class="flex h-full w-full flex-col overflow-hidden">
	<header class="z-10 flex-none">
		<!-- App Bar -->
		<div class="bg-surface-100 p-4 dark:bg-surface-800" role="toolbar">
			<div class="grid grid-cols-[auto_1fr_auto] items-center gap-4">
				<div class="flex items-center justify-between">
					<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
					<a href="/"><strong class="text-xl uppercase">Secretpaths</strong></a>
					{#if information && information.vaultAddress}
						<div class="text-gray-400">&nbsp;of&nbsp;</div>
						<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
						<a class="text-gray-400" target="_blank" href={information.vaultAddress}>
							{information.vaultAddress}
						</a>
						{#if true}
							<div class="text-gray-400">&nbsp; - secret engine: {information.kvEngine}</div>
						{/if}
					{/if}
				</div>
				<div></div>
				<div class="flex items-center space-x-4">
					<LightSwitch />
					<a
						class="btn btn-sm bg-surface-500/20 ring-1 ring-surface-500 ring-inset"
						href="https://github.com/reschandreas/secretpaths"
						target="_blank"
						rel="noreferrer"
					>
						GitHub
					</a>
				</div>
			</div>
		</div>
	</header>
	<!-- Page Route Content -->
	<div class="flex w-full flex-auto flex-col overflow-x-hidden overflow-y-auto">
		<main class="flex-auto">
			<slot />
		</main>
	</div>
</div>
