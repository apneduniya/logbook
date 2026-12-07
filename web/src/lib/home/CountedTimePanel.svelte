<script lang="ts">
	import { duration, percent } from '#lib/format.ts';
	import type { Labels } from '#lib/types.ts';
	import Panel from '#lib/components/Panel.svelte';

	let { labels }: { labels: Labels | null } = $props();
	const human = $derived(labels?.you ?? 0);
	const ai = $derived(labels?.agent ?? 0);
	const total = $derived(human + ai);
	const aiShare = $derived(percent(ai, total));
</script>

<Panel title="AI vs human coding" meta="based on counted minutes">
	{#if labels === null}
		<p class="mute">This breakdown appears after the Logbook agent connects.</p>
	{:else if total === 0}
		<p class="mute">No human or AI coding time in this range.</p>
	{:else}
		<div class="body">
			<div
				class="bar"
				role="img"
				aria-label="AI coding {aiShare}%, {duration(ai)}; human coding {100 - aiShare}%, {duration(human)}"
				title="AI counted: {duration(ai)} ({aiShare}%) · Human counted: {duration(human)} ({100 - aiShare}%) · Total: {duration(total)}"
			>
				<span class="ai" style:width="{aiShare}%"></span>
				<span class="human" style:width="{100 - aiShare}%"></span>
			</div>
			<div class="figures">
				<div class="figure ai-figure">
					<span class="label"><i></i>AI counted</span>
					<strong>{aiShare}%</strong>
					<span class="time">{duration(ai)}</span>
				</div>
				<div class="figure human-figure">
					<span class="label">Human counted<i></i></span>
					<strong>{100 - aiShare}%</strong>
					<span class="time">{duration(human)}</span>
				</div>
			</div>
			<p class="total">Total tracked {duration(total)}</p>
		</div>
	{/if}
</Panel>

<style>
	.body {
		display: grid;
		align-content: center;
		min-height: 245px;
	}
	.bar {
		display: flex;
		width: 100%;
		height: 18px;
		overflow: hidden;
		border-radius: 999px;
		background: #302b40;
	}
	.ai,
	.human {
		height: 100%;
		min-width: 2px;
	}
	.ai {
		background: #eb6b98;
	}
	.human {
		background: #b894e4;
	}
	.figures {
		display: flex;
		justify-content: space-between;
		gap: 20px;
		margin-top: 20px;
	}
	.figure {
		display: grid;
		gap: 4px;
	}
	.human-figure {
		text-align: right;
	}
	.label {
		display: flex;
		align-items: center;
		gap: 7px;
		color: var(--color-ink-3);
		font-size: 12px;
	}
	.human-figure .label {
		justify-content: flex-end;
	}
	.label i {
		width: 9px;
		height: 9px;
		border-radius: 50%;
		background: #eb6b98;
	}
	.human-figure .label i {
		order: 1;
		background: #b894e4;
	}
	.figure strong {
		color: var(--color-ink);
		font-size: 22px;
	}
	.time {
		color: var(--color-ink-3);
		font: 11px var(--font-mono);
	}
	.total {
		margin: 22px 0 0;
		color: var(--color-ink-3);
		font: 11px var(--font-mono);
		text-align: center;
	}
</style>
