<script lang="ts">
	import { duration, parseDate } from '#lib/format.ts';
	import type { Summary } from '#lib/types.ts';
	import Panel from '#lib/components/Panel.svelte';

	type Week = { start: string; end: string; projects: Summary['projects'] };
	type TimelineValue = { name: string; color: string; seconds: number };
	type TimelineRow = Week & { values: TimelineValue[]; total: number };
	let { weeks }: { weeks: Week[] } = $props();
	const projectSeconds = (project: Week['projects'][number]) =>
		(project.credited_seconds ?? project.seconds) + project.ai_seconds;
	const colors = [
		'#61a5fa',
		'#ec6b9a',
		'#fd9b42',
		'#f4c629',
		'#40c988',
		'#33c8dd',
		'#bb78e9',
		'#9aa5b1'
	];
	const projectNames = $derived.by(() => {
		const totals = new Map<string, number>();
		for (const week of weeks)
			for (const p of week.projects) {
				totals.set(p.name, (totals.get(p.name) ?? 0) + projectSeconds(p));
			}
		return [...totals.entries()]
			.sort((a, b) => b[1] - a[1])
			.slice(0, 7)
			.map(([name]) => name);
	});
	const hasOtherProjects = $derived(
		weeks.some((week) => week.projects.some((project) => !projectNames.includes(project.name) && projectSeconds(project) > 0))
	);
	const rows: TimelineRow[] = $derived(
		weeks.map((week) => {
			const values: TimelineValue[] = projectNames.map((name, index) => {
				const p = week.projects.find((item) => item.name === name);
				return {
					name,
					color: colors[index % colors.length],
					seconds: p ? projectSeconds(p) : 0
				};
			});
			const otherSeconds = week.projects
				.filter((project) => !projectNames.includes(project.name))
				.reduce((sum, project) => sum + projectSeconds(project), 0);
			if (otherSeconds > 0) values.push({ name: 'Other projects', color: colors[7], seconds: otherSeconds });
			return { ...week, values, total: values.reduce((sum, item) => sum + item.seconds, 0) };
		})
	);
	const maxTotal = $derived(Math.max(1, ...rows.map((week) => week.total)));
	let hovered = $state<{ week: TimelineRow; left: number; top: number } | null>(null);
	const dateLabel = (date: string) =>
		new Intl.DateTimeFormat('en-IN', { month: 'short', day: 'numeric', timeZone: 'UTC' }).format(
			new Date(`${date}T00:00:00Z`)
		);
	const weekLabel = (week: Week) => {
		const start = parseDate(week.start);
		const end = parseDate(week.end);
		const sameMonth = start.getUTCFullYear() === end.getUTCFullYear() && start.getUTCMonth() === end.getUTCMonth();
		return sameMonth
			? `${dateLabel(week.start)}–${end.getUTCDate()}`
			: `${dateLabel(week.start)}–${dateLabel(week.end)}`;
	};
	function showWeek(event: PointerEvent, week: TimelineRow) {
		const visibleCount = week.values.filter((value) => value.seconds > 0).length;
		const width = 320;
		const height = 62 + visibleCount * 26;
		const left = Math.max(8, Math.min(event.clientX + 14, window.innerWidth - width - 8));
		let top = event.clientY + 14;
		if (top + height > window.innerHeight - 8) top = event.clientY - height - 14;
		top = Math.max(8, top);
		hovered = { week, left, top };
	}
</script>

<Panel title="Project timeline" meta="last 12 weeks">
	{#if rows.every((week) => week.total === 0)}
		<p class="mute">Project activity will appear here as Logbook records time.</p>
	{:else}
		<div class="legend">
			{#each projectNames as name, i (name)}
				<span><i style:background={colors[i % colors.length]}></i>{name}</span>
			{/each}
			{#if hasOtherProjects}
				<span><i style:background={colors[7]}></i>Other projects</span>
			{/if}
		</div>
		<div class="chart" role="img" aria-label="Weekly project activity, stacked by project">
			<div class="axis">
				<span>{duration(maxTotal)}</span><span>{duration(maxTotal / 2)}</span><span>0m</span>
			</div>
			<div class="plot">
				<div class="gridline top"></div>
				<div class="gridline mid"></div>
				<div class="gridline bottom"></div>
				{#each rows as week (week.start)}
					<div class="week">
						<div
							class="stack"
							style:height="{(week.total / maxTotal) * 100}%"
							aria-label="Week of {dateLabel(week.start)}: {duration(week.total)} total"
							role="img"
							title="{weekLabel(week)} · {week.values.filter((value) => value.seconds > 0).map((value) => `${value.name}: ${duration(value.seconds)}`).join(' · ')} · total {duration(week.total)}"
							onpointerenter={(event) => showWeek(event, week)}
							onpointermove={(event) => showWeek(event, week)}
							onpointerleave={() => (hovered = null)}
						>
							{#each week.values as segment (segment.name)}
								{#if segment.seconds > 0}<i
										style:height="{(segment.seconds / week.total) * 100}%"
										style:background={segment.color}
									></i>{/if}
							{/each}
						</div>
						<span>{dateLabel(week.start)}</span>
					</div>
				{/each}
			</div>
		</div>
		{#if hovered}
			<div
				class="week-tip"
				role="tooltip"
				style="left: {hovered.left}px; top: {hovered.top}px"
			>
				<strong class="tip-title">{weekLabel(hovered.week)}</strong>
				<div class="tip-values">
					{#each [...hovered.week.values].filter((value) => value.seconds > 0).sort((a, b) => b.seconds - a.seconds) as value (value.name)}
						<div class="tip-row">
							<i style:background={value.color}></i>
							<span>{value.name}</span>
							<b>{duration(value.seconds)}</b>
						</div>
					{/each}
				</div>
				<div class="tip-total"><span>total</span><b>{duration(hovered.week.total)}</b></div>
			</div>
		{/if}
	{/if}
</Panel>

<style>
	.legend {
		display: flex;
		flex-wrap: wrap;
		gap: 8px 14px;
		margin-bottom: 18px;
		color: var(--color-ink-3);
		font-size: 11px;
	}
	.legend span {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		max-width: 180px;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.legend i {
		width: 9px;
		height: 9px;
		flex: none;
		border-radius: 50%;
	}
	.chart {
		display: grid;
		grid-template-columns: 42px minmax(0, 1fr);
		gap: 10px;
		height: 280px;
	}
	.axis {
		display: flex;
		flex-direction: column;
		justify-content: space-between;
		padding: 0 0 23px;
		color: var(--color-ink-3);
		font: 10px var(--font-mono);
		text-align: right;
	}
	.plot {
		position: relative;
		display: grid;
		grid-template-columns: repeat(12, minmax(0, 1fr));
		align-items: end;
		height: 100%;
	}
	.gridline {
		position: absolute;
		right: 0;
		left: 0;
		border-top: 1px solid var(--color-rule);
	}
	.gridline.top {
		top: 0;
	}
	.gridline.mid {
		top: 50%;
	}
	.gridline.bottom {
		top: calc(100% - 24px);
	}
	.week {
		z-index: 1;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: end;
		height: 100%;
		min-width: 0;
	}
	.stack {
		display: flex;
		flex-direction: column-reverse;
		width: min(48%, 32px);
		min-height: 2px;
		overflow: hidden;
		border-radius: 4px 4px 0 0;
	}
	.stack i {
		display: block;
		width: 100%;
		min-height: 1px;
	}
	.week-tip {
		position: fixed;
		z-index: 80;
		width: min(320px, calc(100vw - 16px));
		padding: 11px 12px 9px;
		border: 1px solid #484258;
		border-radius: 5px;
		background: rgb(57 53 73 / 96%);
		box-shadow: 0 8px 24px #0006;
		color: #c8c1d5;
		font-size: 12px;
		backdrop-filter: blur(8px);
		pointer-events: none;
	}
	.tip-title {
		display: block;
		padding-bottom: 8px;
		border-bottom: 1px solid #ffffff20;
		color: #f2eff8;
		font-size: 13px;
	}
	.tip-values {
		display: grid;
		gap: 6px;
		padding: 8px 0;
	}
	.tip-row {
		display: grid;
		grid-template-columns: 9px minmax(0, 1fr) auto;
		align-items: center;
		gap: 8px;
		min-width: 0;
		line-height: 1.2;
	}
	.tip-row i {
		width: 9px;
		height: 9px;
		border-radius: 50%;
	}
	.tip-row span {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.tip-row b,
	.tip-total b {
		color: #f2eff8;
		font-variant-numeric: tabular-nums;
	}
	.tip-total {
		display: flex;
		justify-content: space-between;
		padding-top: 8px;
		border-top: 1px solid #ffffff20;
		text-transform: lowercase;
	}
	.week > span {
		height: 24px;
		padding-top: 7px;
		color: var(--color-ink-3);
		font: 9px var(--font-mono);
		white-space: nowrap;
	}
</style>
