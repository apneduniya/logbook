<script lang="ts">
	import type { Named } from '#lib/types.ts';
	import BreakdownPiePanel from './BreakdownPiePanel.svelte';

	let {
		languages,
		meta,
		selected = ''
	}: { languages: Named[]; meta: string; selected?: string } = $props();
</script>

<BreakdownPiePanel title="Languages" {meta} items={languages} {selected} />
