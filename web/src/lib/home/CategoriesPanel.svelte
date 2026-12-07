<script lang="ts">
	import { duration } from '#lib/format.ts';
	import type { Named } from '#lib/types.ts';
	import Panel from '#lib/components/Panel.svelte';

	let { categories, selected = '' }: { categories: Named[]; selected?: string } = $props();
	const rows = $derived(selected ? categories.filter((item) => item.name === selected) : categories.slice(0, 7));
	const max = $derived(Math.max(1, ...rows.map((item) => item.seconds)));
</script>

<Panel title="Categories" meta="time breakdown">
	{#if rows.length === 0}
		<p class="mute">No category time in this range.</p>
	{:else}
		<div class="rows">
			{#each rows as row (row.name)}
				<div class="row">
					<div class="labels">
						<span class="name">{row.name || 'Uncategorized'}</span>
						<span class="mono time">{duration(row.seconds)}</span>
					</div>
					<div class="track" aria-label="{row.name}: {duration(row.seconds)}" title="{row.name}: {duration(row.seconds)}">
						<span style:width="{(row.seconds / max) * 100}%"></span>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</Panel>

<style>
	.rows { display: grid; gap: 15px; }
	.row { display: grid; gap: 7px; }
	.labels { display: flex; justify-content: space-between; gap: 12px; min-width: 0; }
	.name { overflow: hidden; color: var(--color-ink-2); text-overflow: ellipsis; white-space: nowrap; }
	.time { flex: none; color: var(--color-ink-3); font-size: 12px; }
	.track { height: 12px; overflow: hidden; border-radius: 999px; background: #272835; }
	.track span { display: block; height: 100%; min-width: 2px; border-radius: inherit; background: #eb6b98; }
</style>
