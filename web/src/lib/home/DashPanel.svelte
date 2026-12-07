<!--
  A dashboard panel: a head with the title and optional meta on the right,
  then the body. Styled by dashboard.css (.rd-panel).
-->
<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		title: string;
		/** Right-aligned meta in the head, e.g. a date range. */
		meta?: string;
		/** Extra classes on the section (layout). */
		class?: string;
		children: Snippet;
	}
	let { title, meta, class: cls = '', children }: Props = $props();
</script>

<section class="rd-panel {cls}">
	<header class="rd-panel-head">
		<strong>{title}</strong>
		{#if meta}<span>{meta}</span>{/if}
	</header>
	<div class="rd-panel-body">{@render children()}</div>
</section>
