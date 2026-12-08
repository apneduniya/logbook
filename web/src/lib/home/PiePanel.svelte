<!--
  A breakdown pie with its legend. Hovering a slice or a legend row shows a
  tooltip; selecting a legend row selects that slice (bind:selected), and
  selecting it again clears it. The pie's label and the legend carry the
  numbers for screen readers.
-->
<script lang="ts">
	import { breakdownDuration, percent } from '#lib/format.ts';
	import type { Named } from '#lib/types.ts';
	import { pieRows, pieSectorPath, tooltipPosition, type PieRow } from './dashboard.ts';
	import { portal } from './portal.ts';
	import DashPanel from './DashPanel.svelte';

	interface Props {
		title: string;
		meta?: string;
		items: Named[];
		/** The selected slice's name, or ''. */
		selected?: string;
		class?: string;
		/** How a name reads (operating systems: "darwin" is macOS). */
		formatName?: (name: string) => string;
	}
	let {
		title,
		meta,
		items,
		selected = $bindable(''),
		class: cls = '',
		formatName = (name: string) => name
	}: Props = $props();

	const pie = $derived(pieRows(items, selected));
	const total = $derived(pie.rows.reduce((sum, row) => sum + row.seconds, 0));
	let hovered = $state<{ row: PieRow; left: number; top: number } | null>(null);

	function show(event: PointerEvent, row: PieRow) {
		hovered = { row, ...tooltipPosition(event.clientX, event.clientY, 250, 64) };
	}

	function label(row: PieRow): string {
		if (row.rest) return `Combined smaller categories, ${breakdownDuration(row.seconds)}`;
		return selected === row.name
			? `${formatName(row.name)} ${breakdownDuration(row.seconds)}, selected`
			: `Filter by ${formatName(row.name)}, ${breakdownDuration(row.seconds)}`;
	}
</script>

<DashPanel {title} {meta} class={cls}>
	{#if pie.rows.length === 0}
		<p class="rd-muted">No time in this range.</p>
	{:else}
		<div class="rd-pie-layout">
			<div class="rd-pie-cell">
				<div
					class="rd-pie"
					role="img"
					aria-label={pie.rows
						.map((row) => `${formatName(row.name)} ${percent(row.seconds, total)}%`)
						.join(', ')}
					style:background={pie.background}
				>
					<svg class="rd-pie-hit-targets" viewBox="0 0 220 220" aria-hidden="true">
						{#each pie.rows as row (row.key)}
							<path
								d={pieSectorPath(row.start, row.end)}
								fill="transparent"
								role="presentation"
								onpointerenter={(event) => show(event, row)}
								onpointermove={(event) => show(event, row)}
								onpointerleave={() => (hovered = null)}
							/>
						{/each}
					</svg>
				</div>
			</div>
			<div class="rd-legend">
				{#each pie.rows as row (row.key)}
					<button
						class="rd-legend-row rd-legend-button"
						type="button"
						disabled={row.rest}
						aria-pressed={selected === row.name}
						style:opacity={selected && selected !== row.name ? 0.55 : 1}
						aria-label={label(row)}
						onpointerenter={(event) => show(event, row)}
						onpointermove={(event) => show(event, row)}
						onpointerleave={() => (hovered = null)}
						onclick={() => {
							if (!row.rest) selected = selected === row.name ? '' : row.name;
						}}
					>
						<i style:background={row.color}></i>
						<span>{formatName(row.name)}</span>
						<b>{breakdownDuration(row.seconds)}</b>
					</button>
				{/each}
			</div>
		</div>
	{/if}
	{#if hovered}
		<div
			use:portal
			class="rd-chart-tooltip rd-pie-tooltip"
			role="tooltip"
			style:left="{hovered.left}px"
			style:top="{hovered.top}px"
		>
			<i style:background={hovered.row.color}></i>
			<strong>{formatName(hovered.row.name)}</strong>
			<span>{breakdownDuration(hovered.row.seconds)}</span>
			<small>{percent(hovered.row.seconds, total)}% of total</small>
		</div>
	{/if}
</DashPanel>
