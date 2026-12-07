<script lang="ts">
	import { duration, parseDate } from '#lib/format.ts';
	import type { Day, Summary, Today } from '#lib/types.ts';
	import Panel from '#lib/components/Panel.svelte';

	let { today, year }: { today: Today; year: Summary } = $props();
	const trackedDay = (day: Day) =>
		day.credited_seconds === null ? day.seconds : day.credited_seconds + day.ai_seconds;
	const todayTime = $derived(
		today.credited_seconds === null
			? today.total_seconds
			: today.credited_seconds + (today.credited_labels?.agent ?? 0)
	);
	const weekday = $derived(parseDate(today.end).getUTCDay());
	const usualDays = $derived(
		year.days
			.filter((day) => day.date < today.end && parseDate(day.date).getUTCDay() === weekday)
			.slice(-8)
	);
	const average = $derived(
		usualDays.length
			? usualDays.reduce((sum, day) => sum + trackedDay(day), 0) / usualDays.length
			: 0
	);
	const ratio = $derived(average > 0 ? Math.min(todayTime / average, 1) : todayTime > 0 ? 1 : 0);
	const difference = $derived(average > 0 ? Math.round((todayTime / average - 1) * 100) : null);
</script>

<Panel title="Coding time today" meta="vs your last 8 matching days">
	<div class="gauge-wrap">
		<div
			class="gauge"
			aria-label="Today {duration(todayTime)} · Usual {duration(average)}"
			title="Today: {duration(todayTime)} · Average of the last {usualDays.length} matching days: {duration(average)}"
			style:--progress="{ratio * 180}deg"
		><div class="gauge-inner"></div></div>
		<strong class="value">
			{average > 0 ? `${Math.round(ratio * 100)}%` : duration(todayTime)}
		</strong>
		<p class="difference">
			{#if difference === null}No earlier matching days yet{:else if difference >= 0}{difference}%
				above your usual day{:else}{Math.abs(difference)}% below your usual day{/if}
		</p>
		<p class="compare">Today {duration(todayTime)} · Usual {duration(average)}</p>
	</div>
</Panel>

<style>
	.gauge-wrap {
		display: flex;
		flex-direction: column;
		align-items: center;
		padding: 12px 0 4px;
	}
	.gauge {
		position: relative;
		width: min(240px, 80%);
		height: 120px;
		overflow: hidden;
		border-radius: 150px 150px 0 0;
		background: conic-gradient(
			from 270deg at 50% 100%,
			#eb6b98 0deg var(--progress),
			#302b40 var(--progress) 180deg,
			transparent 180deg 360deg
		);
	}
	.gauge-inner {
		position: absolute;
		right: 12%;
		bottom: 0;
		left: 12%;
		height: 82%;
		border-radius: 150px 150px 0 0;
		background: #211d2e;
	}
	.value {
		margin-top: -57px;
		z-index: 1;
		color: var(--color-ink);
		font-size: 26px;
	}
	.difference {
		min-height: 21px;
		margin: 5px 0 12px;
		color: var(--color-accent);
		font-size: 13px;
		font-weight: 700;
	}
	.compare {
		margin: 0;
		color: var(--color-ink-3);
		font-size: 12px;
	}
</style>
