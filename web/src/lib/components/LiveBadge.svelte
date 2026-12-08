<!--
  Recent project data was recorded. This status does not claim that a person is
  currently typing. Doop component "LiveBadge".
-->
<script lang="ts">
	let { label = 'recent data' }: { label?: string } = $props();
</script>

<span class="live" role="status">
	<span class="dot" aria-hidden="true"></span>
	<span>{label}</span>
</span>

<style>
	.live {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		font-family: var(--font-pixel);
		font-size: var(--text-xs);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-accent);
		white-space: nowrap;
	}
	.dot {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: currentColor;
	}
</style>
