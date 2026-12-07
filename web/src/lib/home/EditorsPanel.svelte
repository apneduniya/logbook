<script lang="ts">
	import { editorName } from '#lib/format.ts';
	import type { Named } from '#lib/types.ts';
	import BreakdownPiePanel from './BreakdownPiePanel.svelte';

	let { editors, selected = '' }: { editors: Named[]; selected?: string } = $props();
	const format = (name: string) => editorName(name);
</script>

<BreakdownPiePanel
	title="Editors"
	meta="time breakdown"
	items={editors}
	{selected}
	formatName={format}
/>
