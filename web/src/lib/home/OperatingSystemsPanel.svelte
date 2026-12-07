<script lang="ts">
	import type { Named } from '#lib/types.ts';
	import BreakdownPiePanel from './BreakdownPiePanel.svelte';

	let { operatingSystems, selected = '' }: { operatingSystems: Named[]; selected?: string } =
		$props();
	const format = (name: string) =>
		({ darwin: 'macOS', windows: 'Windows', linux: 'Linux' })[name.toLowerCase()] ?? name;
</script>

<BreakdownPiePanel
	title="Operating systems"
	meta="time breakdown"
	items={operatingSystems}
	{selected}
	formatName={format}
/>
