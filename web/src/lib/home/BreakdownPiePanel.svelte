<script lang="ts">
	import { breakdownDuration, percent } from '#lib/format.ts';
	import type { Named } from '#lib/types.ts';
	import Panel from '#lib/components/Panel.svelte';

	let {
		title,
		meta,
		items,
		selected = '',
		formatName = (name: string) => name
	}: {
		title: string;
		meta: string;
		items: Named[];
		selected?: string;
		formatName?: (name: string) => string;
	} = $props();
	type PieRow = {
		key: string;
		name: string;
		seconds: number;
		color: string;
		share: number;
		pc: number;
	};

	const palette = [
		'#713da0',
		'#e94e27',
		'#f2dd53',
		'#3784d1',
		'#184eaa',
		'#377fa2',
		'#eb6b98',
		'#4aaf88'
	];
	const rows: PieRow[] = $derived.by(() => {
		const visible = selected ? items.filter((item) => item.name === selected) : items;
		const head = visible.slice(0, 7).map((item, index) => ({
			key: item.name || `item-${index}`,
			name: formatName(item.name?.trim() || 'Unknown'),
			seconds: item.seconds,
			color: palette[index % palette.length]
		}));
		const rest = visible.slice(7).reduce((sum, item) => sum + item.seconds, 0);
		if (rest) head.push({ key: 'other', name: 'Other', seconds: rest, color: '#667085' });
		const total = head.reduce((sum, item) => sum + item.seconds, 0);
		return head.map((item) => {
			const share = total > 0 ? (item.seconds / total) * 100 : 0;
			const row = {
				...item,
				share,
				pc: percent(item.seconds, total)
			};
			return row;
		});
	});
	const chart = $derived.by(() => {
		let stop = 0;
		const arcs = rows.map((row) => {
			const start = stop;
			stop += row.share;
			return `${row.color} ${start}% ${stop}%`;
		});
		return `conic-gradient(${arcs.length ? arcs.join(', ') : '#292a35 0% 100%'})`;
	});
</script>

<Panel {title} {meta}>
	{#if rows.length === 0}
		<p class="mute">No time in this range.</p>
	{:else}
		<div class="layout">
			<div class="pie-wrap">
				<div
					class="pie"
					role="img"
					aria-label={rows.map((row) => `${row.name} ${row.pc}%`).join(', ')}
					style:background={chart}
				>
				</div>
			</div>
			<div class="legend">
				{#each rows as row (row.key)}
					<div class="legend-row">
						<span class="dot" style:background={row.color}></span>
						<span class="name">{row.name}</span>
						<span class="mono time">{breakdownDuration(row.seconds)}</span>
					</div>
				{/each}
			</div>
		</div>
	{/if}
</Panel>

<style>
	.layout {
		display: grid;
		grid-template-columns: minmax(150px, 1fr) minmax(145px, 1.1fr);
		align-items: center;
		gap: 18px;
		min-height: 270px;
	}
	.pie-wrap {
		position: relative;
		width: min(100%, 220px);
		aspect-ratio: 1;
		justify-self: center;
	}
	.pie {
		width: 100%;
		height: 100%;
		border-radius: 50%;
		box-shadow: inset 0 0 0 1px #ffffff12;
	}
	.legend {
		display: grid;
		gap: 9px;
		min-width: 0;
	}
	.legend-row {
		display: grid;
		grid-template-columns: 10px minmax(0, 1fr) auto;
		align-items: center;
		gap: 8px;
		min-width: 0;
	}
	.dot {
		width: 10px;
		height: 10px;
		border-radius: 50%;
	}
	.name {
		overflow: hidden;
		color: var(--color-ink-2);
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.time {
		color: var(--color-ink-3);
		font-size: 11px;
		white-space: nowrap;
	}
	@media (max-width: 540px) {
		.layout {
			grid-template-columns: 1fr;
		}
		.pie-wrap {
			width: min(62vw, 200px);
		}
	}
</style>
