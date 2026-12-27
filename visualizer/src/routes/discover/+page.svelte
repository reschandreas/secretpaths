<script lang="ts">
	import type { CompressedGraphEntry, Information } from '../../types';
	import SubwayChart from './SubwayChart.svelte';
	import { onMount } from 'svelte';

	/** @type {import('../$types').PageData} */
	export let data;

	let newData: CompressedGraphEntry | undefined = data.graph;

	let information: Information;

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

	interface SubwayStation {
		id: string;
		name: string;
		level: number;
		parent?: string;
	}

	const paths: SubwayStation[][] = [];
	paths[0] = [{ id: '/', name: '/', level: 0, parent: '' }];
	const compressedToSubway = (entry: CompressedGraphEntry, path: string): SubwayStation[] => {
		const children = entry.children;
		if (!children) {
			return [];
		}
		const stations: SubwayStation[] = [];
		children.forEach((child) => {
			let wholePath = '/' + child.prefix;
			if (path !== '/') {
				wholePath = path + wholePath;
			}
			const level = wholePath.split('/').length - 1;
			const station: SubwayStation = {
				id: wholePath,
				name: child.prefix,
				level: level,
				parent: path
			};
			stations.push(station);
			if (paths[level] === undefined) {
				paths[level] = [];
			}
			paths[level].push(station);
			stations.push(...compressedToSubway(child, wholePath));
		});
		return stations;
	};

	if (newData) {
		compressedToSubway(newData, newData.prefix);
	}
</script>

<div class="p-5 w-full h-full">
	<div class="container h-full w-full mx-auto flex-col justify-center">
		<div class="flex flex-col">
			<h2 class="h2 mt-2 font-thin">check out your secretpaths</h2>
		</div>
		{#if !data.graph}
			<div class="card p-8 text-center text-error-500 max-w-xl mx-auto mt-10">
				<p>Failed to load secret paths. Is the backend reachable?</p>
				<button class="btn variant-filled mt-4" on:click={() => location.reload()}>Retry</button>
			</div>
		{:else if (data.graph.children?.length ?? 0) === 0}
			<div class="card p-8 text-center opacity-70 max-w-xl mx-auto mt-10">
				<p class="mb-2">No secrets found in this Vault.</p>
				<p class="text-sm">
					Make sure <code>VAULT_KV_ENGINE</code> points at a populated engine and the
					<code>secretpaths</code> policy can list it.
				</p>
			</div>
		{:else}
			<SubwayChart data={paths} {information} />
		{/if}
	</div>
</div>
