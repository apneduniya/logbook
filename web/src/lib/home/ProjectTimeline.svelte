<!--
  "Project timeline": one stacked bar per week for the last 12 weeks, one
  colour per project (the seven largest). Hovering a bar shows the week; a
  hidden table gives screen readers the same numbers.
-->
<script lang="ts">
	import { duration } from '#lib/format.ts';
	import { projectName } from '#lib/project/name.ts';
	import {
		PROJECT_COLORS,
		timelineRows,
		tooltipPosition,
		weekLabel,
		type TimelineWeek,
		type Week
	} from './dashboard.ts';
	import { portal } from './portal.ts';
	import DashPanel from './DashPanel.svelte';

	let { weeks }: { weeks: Week[] } = $props();

	const timeline = $derived(timelineRows(weeks));
	const maxTime = $derived(Math.max(1, ...timeline.rows.map((row) => row.total)));
	let hovered = $state<{ week: TimelineWeek; left: number; top: number } | null>(null);

	function show(event: PointerEvent, week: TimelineWeek) {
		const height = 58 + week.segments.filter((segment) => segment.seconds > 0).length * 24;
		hovered = { week, ...tooltipPosition(event.clientX, event.clientY, 320, height) };
	}
</script>

<DashPanel title="Project timeline" meta="last 12 weeks" class="rd-wide">
	{#if timeline.rows.every((row) => row.total === 0)}
		<p class="rd-muted">Project activity will appear here as Logbook records time.</p>
	{:else}
		<div class="rd-timeline-legend">
			{#each timeline.names as name, i (name)}
				<span>
					<i style:background={PROJECT_COLORS[i % PROJECT_COLORS.length]}></i>{projectName(name)}
				</span>
			{/each}
		</div>
		<div class="rd-timeline" aria-hidden="true">
			<div class="rd-y-axis">
				<span>{duration(maxTime)}</span>
				<span>{duration(maxTime / 2)}</span>
				<span>0m</span>
			</div>
			<div class="rd-plot">
				{#each [0, 50, 100] as n (n)}
					<i class="rd-gridline g{n}"></i>
				{/each}
				{#each timeline.rows as week (week.start)}
					<div class="rd-week">
						<div
							class="rd-stack"
							style:height="{(week.total / maxTime) * 100}%"
							role="presentation"
							onpointerenter={(event) => show(event, week)}
							onpointermove={(event) => show(event, week)}
							onpointerleave={() => (hovered = null)}
						>
							{#each week.segments as segment (segment.name)}
								{#if segment.seconds > 0}
									<i
										title="{projectName(segment.name)}: {duration(segment.seconds)}"
										style:height="{(segment.seconds / week.total) * 100}%"
										style:background={segment.color}
									></i>
								{/if}
							{/each}
						</div>
						<span>{weekLabel(week.start)}</span>
					</div>
				{/each}
			</div>
		</div>
		<!-- A table can't be shrunk to 1 px; its wrapper can, so it never widens the page. -->
		<div class="sr-only">
			<table>
				<caption>Project time per week, last 12 weeks</caption>
				<thead>
					<tr>
						<th scope="col">Week</th>
						{#each timeline.names as name (name)}<th scope="col">{projectName(name)}</th>{/each}
						<th scope="col">Total</th>
					</tr>
				</thead>
				<tbody>
					{#each timeline.rows as week (week.start)}
						<tr>
							<th scope="row">{weekLabel(week.start)} – {weekLabel(week.end)}</th>
							{#each week.segments as segment (segment.name)}<td>
									{duration(segment.seconds)}
								</td>{/each}
							<td>{duration(week.total)}</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
		{#if hovered}
			<div
				use:portal
				class="rd-chart-tooltip rd-week-tooltip"
				role="tooltip"
				style:left="{hovered.left}px"
				style:top="{hovered.top}px"
			>
				<strong class="rd-tip-title">
					{weekLabel(hovered.week.start)} – {weekLabel(hovered.week.end)}
				</strong>
				<div class="rd-tip-rows">
					{#each [...hovered.week.segments]
						.filter((segment) => segment.seconds > 0)
						.sort((a, b) => b.seconds - a.seconds) as segment (segment.name)}
						<div class="rd-tip-row">
							<i style:background={segment.color}></i>
							<span>{projectName(segment.name)}</span>
							<b>{duration(segment.seconds)}</b>
						</div>
					{/each}
				</div>
				<div class="rd-tip-total">
					<span>total</span>
					<b>{duration(hovered.week.total)}</b>
				</div>
			</div>
		{/if}
	{/if}
</DashPanel>
