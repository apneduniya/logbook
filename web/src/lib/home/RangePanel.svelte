<!--
  The chosen range by day (7d, 30d) or by week (year): tracked time in ink
  inside a hatched box for time at the keyboard. Then best day, daily average
  and the previous period. With no device yet, all of it is time at the
  keyboard.
-->
<script lang="ts">
	import { dayLabel, duration, percent, rangeLabel } from '#lib/format.ts';
	import type { Day, Summary } from '#lib/types.ts';
	import Panel from '#lib/components/Panel.svelte';
	import DayBars from '#lib/components/DayBars.svelte';
	import { dailyBars, weeklyBars } from '#lib/bars.ts';
	import type { Range } from '#lib/types.ts';

	let { range, summary, year }: { range: Range; summary: Summary; year: Summary } = $props();

	const titles: Record<Range, string> = {
		all: 'All time',
		'7d': 'Last 7 days',
		'30d': 'Last 30 days',
		year: 'Last year'
	};

	const bars = $derived(
		range === 'year' || range === 'all' ? weeklyBars(summary.days) : dailyBars(summary.days)
	);
	// Before a device registers there is no counted time, only time at the
	// keyboard (often imported from Hackatime): every figure uses that instead.
	const counting = $derived(summary.credited_seconds !== null);
	const of = (d: Day) => (counting ? (d.credited_seconds ?? 0) + d.ai_seconds : d.seconds);
	const aiTotal = $derived(summary.days.reduce((s, d) => s + d.ai_seconds, 0));
	const counted = $derived(
		counting ? (summary.credited_seconds ?? 0) + aiTotal : summary.total_seconds
	);
	const kind = $derived(counting ? 'tracked time' : 'at the keyboard');

	const best = $derived(
		summary.days.reduce<Day | null>((b, d) => (!b || of(d) > of(b) ? d : b), null)
	);
	const average = $derived(summary.days.length ? counted / summary.days.length : 0);

	// The period before this one, from the year's days (none for the year itself).
	const previous = $derived.by(() => {
		if (range === 'year' || range === 'all') return null;
		const n = summary.days.length;
		const prior = year.days.slice(-2 * n, -n);
		if (prior.length < n) return null;
		const first = prior[0]?.date;
		const last = prior.at(-1)?.date;
		if (!first || !last) return null;
		return {
			tracked: prior.reduce((s, d) => s + of(d), 0),
			label: rangeLabel(first, last)
		};
	});
	const change = $derived(
		previous && previous.tracked > 0 ? percent(counted - previous.tracked, previous.tracked) : null
	);
</script>

<Panel title={titles[range]} meta={rangeLabel(summary.start, summary.end)}>
	<div class="grid gap-5">
		<div class="flex flex-wrap items-center justify-between gap-3">
			<div class="text-base">
				{#if counting}
					<span class="mono">{duration(counted)}</span>
					<span class="mute">tracked · </span>
					<span class="mono">{duration(summary.credited_seconds)}</span>
					<span class="mute">human · </span>
					<span class="mono">{duration(aiTotal)}</span>
					<span class="mute">AI · </span>
					<span class="mono">{duration(summary.total_seconds)}</span>
					<span class="mute">at the keyboard</span>
				{:else}
					<span class="mono">{duration(summary.total_seconds)}</span>
					<span class="mute">at the keyboard</span>
				{/if}
			</div>
			<span class="range-label">
				{range === 'year' || range === 'all' ? 'Weekly view' : 'Daily view'}
			</span>
		</div>

		<div>
			<DayBars
				{bars}
				{counting}
				label="{counting ? 'Tracked time' : 'Time at the keyboard'} {range === 'year' ||
				range === 'all'
					? 'per week'
					: 'per day'}, {rangeLabel(summary.start, summary.end)}"
			/>
		</div>

		<div class="stats">
			<div>
				<div class="lbl">Best day</div>
				<div class="mono mt-1 text-lg">{duration(best ? of(best) : 0)}</div>
				<div class="mute">
					{best && of(best) > 0 ? dayLabel(best.date) : 'none yet'}
				</div>
			</div>
			<div>
				<div class="lbl">Daily average</div>
				<div class="mono mt-1 text-lg">{duration(average)}</div>
				<div class="mute">{kind}, over {summary.days.length} days</div>
			</div>
			{#if previous}
				<div>
					<div class="lbl">Previous {summary.days.length} days</div>
					<div class="mono mt-1 text-lg">{duration(previous.tracked)}</div>
					<div class="mute">
						{previous.label}{#if change !== null}{` · now ${Math.abs(change)}% ${change >= 0 ? 'more' : 'less'}`}{/if}
					</div>
				</div>
			{/if}
		</div>
	</div>
</Panel>

<style>
	.stats {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 16px;
		padding-top: 16px;
		border-top: 1px solid var(--color-rule);
	}
	.range-label {
		color: var(--color-ink-3);
		font-family: var(--font-mono);
		font-size: 11px;
	}
	@media (max-width: 560px) {
		.stats {
			grid-template-columns: 1fr 1fr;
		}
	}
</style>
