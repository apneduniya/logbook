<!--
  A project card with keyboard and counted time: a link to the project's
  page (href, a resolve() result), or a plain card when it has no page.
-->
<script lang="ts">
	interface Props {
		href?: string;
		name: string;
		keyboard: string;
		counted: string;
		live?: boolean;
		note?: string;
	}
	let { href, name, keyboard, counted, live = false, note }: Props = $props();
</script>

<svelte:element this={href ? 'a' : 'div'} class="pr" {href} data-live={live || undefined}>
	<span class="top">
		<span class="n">
			<span class="name">{name}</span>
			{#if note}<span class="note">{note}</span>{/if}
		</span>
		{#if href}
			<svg class="go" width="7" height="11" viewBox="0 0 7 11" aria-hidden="true">
				<path d="M1 1l4.5 4.5L1 10" fill="none" stroke="currentColor" stroke-width="1.4" />
			</svg>
		{/if}
	</span>
	<span class="metrics">
		<span class="metric kb">
			<span class="label">Keyboard</span>
			<strong>{keyboard}<span class="sr-only"> at the keyboard</span></strong>
		</span>
		<span class="metric ct">
			<span class="label">Tracked</span>
			<strong>
				{#if counted === '—'}<span aria-hidden="true">—</span><span class="sr-only">
						not tracked
					</span>
				{:else}{counted}<span class="sr-only"> tracked</span>{/if}
			</strong>
		</span>
	</span>
</svelte:element>

<style>
	.pr {
		display: flex;
		flex-direction: column;
		justify-content: space-between;
		gap: 18px;
		min-width: 0;
		min-height: 112px;
		padding: 15px;
		border: 1px solid var(--color-rule);
		border-radius: 12px;
		background: var(--color-surface, transparent);
		color: var(--color-ink);
		text-decoration: none;
		font-size: var(--text-base);
		transition:
			background 150ms ease-out,
			border-color 150ms ease-out,
			transform 150ms ease-out;
	}
	.top {
		display: flex;
		align-items: flex-start;
		gap: 12px;
		min-width: 0;
	}
	.n {
		display: flex;
		flex: 1;
		flex-direction: column;
		gap: 7px;
		min-width: 0;
	}
	.name {
		font-weight: 650;
		line-height: 1.35;
		overflow-wrap: anywhere;
	}
	.note {
		color: var(--color-ink-3);
		font-family: var(--font-mono);
		font-size: var(--text-xs);
		letter-spacing: 0.04em;
		white-space: normal;
	}
	.metrics {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 12px;
	}
	.metric {
		display: flex;
		flex-direction: column;
		gap: 5px;
		min-width: 0;
	}
	.label {
		color: var(--color-ink-3);
		font-size: var(--text-xs);
	}
	.metric strong {
		font-family: var(--font-mono);
		font-size: var(--text-sm);
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
	.kb strong {
		color: var(--color-ink-3);
	}
	.go {
		flex: none;
		margin-top: 3px;
		color: var(--color-ink-3);
		transition:
			transform 150ms ease-out,
			color 150ms ease-out;
	}
	a.pr:hover {
		transform: translateY(-1px);
		border-color: var(--color-ink-3);
		background: var(--color-fill);
	}
	a.pr:hover .go {
		color: var(--color-ink);
		transform: translateX(2px);
	}
	.pr:focus-visible {
		outline: 1px solid var(--color-ink);
		outline-offset: 2px;
	}
	.pr[data-live] {
		border-color: var(--color-accent);
		box-shadow: inset 0 2px 0 var(--color-accent);
	}
</style>
