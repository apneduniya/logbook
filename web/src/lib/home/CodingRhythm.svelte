<!--
  "Coding rhythm": keyboard time by weekday and local hour, one cell per
  hour, darker for more time. Hovering a cell shows its hour; a hidden
  table gives screen readers the same numbers.
-->
<script lang="ts">
	import { duration } from '#lib/format.ts';
	import type { RhythmBucket } from '#lib/types.ts';
	import {
		RHYTHM_DAYS,
		RHYTHM_FULL_DAYS,
		hourLabel,
		rhythmHourHeads,
		rhythmLookup,
		rhythmOpacity,
		tooltipPosition
	} from './dashboard.ts';
	import { portal } from './portal.ts';
	import DashPanel from './DashPanel.svelte';

	let { buckets }: { buckets: RhythmBucket[] } = $props();

	const lookup = $derived(rhythmLookup(buckets));
	const hours = Array.from({ length: 24 }, (_, hour) => hour);
	const heads = rhythmHourHeads();
	let hovered = $state<{
		day: string;
		range: string;
		seconds: number;
		left: number;
		top: number;
	} | null>(null);

	function show(event: PointerEvent, weekday: number, hour: number, seconds: number) {
		hovered = {
			day: RHYTHM_FULL_DAYS[weekday],
			range: `${hourLabel(hour)}–${hourLabel(hour + 1)}`,
			seconds,
			...tooltipPosition(event.clientX, event.clientY, 260, 42)
		};
	}
</script>

<DashPanel title="Coding rhythm" meta="keyboard activity · local time" class="rd-wide">
	{#if lookup.max === 1}
		<p class="rd-muted">Your coding rhythm will appear after time is recorded.</p>
	{:else}
		<div class="rd-heat-scroll" aria-hidden="true">
			<div class="rd-hours">
				<span></span>
				{#each heads as head (head)}
					<span>{head}</span>
				{/each}
			</div>
			<div class="rd-heatmap">
				{#each RHYTHM_DAYS as day, weekday (day)}
					<span class="rd-day">{day}</span>
					{#each hours as hour (hour)}
						{@const seconds = lookup.seconds(weekday, hour)}
						<i
							role="presentation"
							title="{RHYTHM_FULL_DAYS[weekday]} {hourLabel(hour)}–{hourLabel(
								hour + 1
							)} · {duration(seconds)}"
							style:opacity={rhythmOpacity(seconds, lookup.max)}
							onpointerenter={(event) => show(event, weekday, hour, seconds)}
							onpointermove={(event) => show(event, weekday, hour, seconds)}
							onpointerleave={() => (hovered = null)}
						></i>
					{/each}
				{/each}
			</div>
			{#if hovered}
				<div
					use:portal
					class="rd-chart-tooltip rd-rhythm-tooltip"
					role="tooltip"
					style:left="{hovered.left}px"
					style:top="{hovered.top}px"
				>
					{hovered.day}, {hovered.range} · <strong>{duration(hovered.seconds)}</strong>
				</div>
			{/if}
		</div>
		<!-- A table can't be shrunk to 1 px; its wrapper can, so it never widens the page. -->
		<div class="sr-only">
			<table>
				<caption>Keyboard time per weekday and hour, local time</caption>
				<thead>
					<tr>
						<th scope="col">Day</th>
						{#each hours as hour (hour)}<th scope="col">{hourLabel(hour)}</th>{/each}
					</tr>
				</thead>
				<tbody>
					{#each RHYTHM_FULL_DAYS as day, weekday (day)}
						<tr>
							<th scope="row">{day}</th>
							{#each hours as hour (hour)}<td>{duration(lookup.seconds(weekday, hour))}</td>{/each}
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
</DashPanel>
