<script lang="ts">
	import { duration } from '#lib/format.ts';
	import type { RhythmBucket } from '#lib/types.ts';
	import Panel from '#lib/components/Panel.svelte';

	let { buckets }: { buckets: RhythmBucket[] } = $props();
	const days = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
	const fullDays = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];
	const maxSeconds = $derived(Math.max(1, ...buckets.map((bucket) => bucket.seconds)));
	const at = (weekday: number, hour: number) =>
		buckets.find((b) => b.weekday === weekday && b.hour === hour)?.seconds ?? 0;
	const opacity = (seconds: number) =>
		seconds === 0 ? 0.12 : 0.22 + 0.78 * Math.sqrt(seconds / maxSeconds);
	let hovered = $state<{
		day: string;
		range: string;
		seconds: number;
		left: number;
		top: number;
	} | null>(null);
	const hourLabel = (hour: number) => {
		const normalized = hour % 24;
		const display = normalized % 12 || 12;
		return `${display} ${normalized < 12 ? 'AM' : 'PM'}`;
	};
	function showCell(event: PointerEvent, weekday: number, hour: number) {
		const width = 260;
		const height = 38;
		const left = Math.max(8, Math.min(event.clientX + 14, window.innerWidth - width - 8));
		const top = Math.max(8, Math.min(event.clientY + 14, window.innerHeight - height - 8));
		hovered = {
			day: fullDays[weekday],
			range: `${hourLabel(hour)}–${hourLabel(hour + 1)}`,
			seconds: at(weekday, hour),
			left,
			top
		};
	}
</script>

<Panel title="Coding rhythm" meta="when you code">
	{#if maxSeconds === 1}
		<p class="mute">Your coding rhythm will appear after time is recorded.</p>
	{:else}
		<div class="hours">
			<span></span>{#each Array.from({ length: 8 }, (_, i) => i * 3) as hour}<span>
					{hour === 0 ? '12AM' : hour < 12 ? `${hour}AM` : hour === 12 ? '12PM' : `${hour - 12}PM`}
				</span>{/each}
		</div>
		<div class="heatmap" role="img" aria-label="Coding time by weekday and hour">
			{#each days as day, weekday}
				<span class="day">{day}</span>
				{#each Array.from({ length: 24 }, (_, hour) => hour) as hour}
					<span
						class="cell"
						role="presentation"
						title="{fullDays[weekday]}, {hourLabel(hour)}–{hourLabel(hour + 1)} · {duration(at(weekday, hour))}"
						onpointerenter={(event) => showCell(event, weekday, hour)}
						onpointermove={(event) => showCell(event, weekday, hour)}
						onpointerleave={() => (hovered = null)}
						style:opacity={opacity(at(weekday, hour))}
					></span>
				{/each}
			{/each}
		</div>
	{/if}
	{#if hovered}
		<div
			class="heat-tip"
			role="tooltip"
			style="left: {hovered.left}px; top: {hovered.top}px"
		>
			<span>{hovered.day}, {hovered.range} · <strong>{duration(hovered.seconds)}</strong></span>
		</div>
	{/if}
</Panel>

<style>
	.hours,
	.heatmap {
		display: grid;
		grid-template-columns: 52px repeat(24, minmax(0, 1fr));
		gap: 7px;
	}
	.hours {
		margin: 24px 0 10px;
		color: var(--color-ink-3);
		font-size: 10px;
	}
	.hours span:not(:first-child) {
		grid-column: span 3;
	}
	.day {
		align-self: center;
		color: var(--color-ink-2);
		text-align: right;
		padding-right: 5px;
	}
	.cell {
		aspect-ratio: 1;
		min-width: 0;
		border-radius: 5px;
		background: #eb6b98;
	}
	.heat-tip {
		position: fixed;
		z-index: 80;
		padding: 7px 10px;
		border: 1px solid #484258;
		border-radius: 5px;
		background: rgb(37 35 49 / 97%);
		box-shadow: 0 5px 16px #0005;
		color: #e6e1ef;
		font-size: 12px;
		white-space: nowrap;
		backdrop-filter: blur(8px);
		pointer-events: none;
	}
	.heat-tip strong {
		font-weight: 700;
	}
	.heatmap {
		row-gap: 8px;
	}
	@media (max-width: 720px) {
		.hours,
		.heatmap {
			grid-template-columns: 34px repeat(24, minmax(0, 1fr));
			gap: 3px;
		}
		.cell {
			border-radius: 3px;
		}
	}
</style>
