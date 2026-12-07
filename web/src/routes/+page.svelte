<script lang="ts">
	import Dashboard from '#lib/home/Dashboard.svelte';
	import Landing from '#lib/home/Landing.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

{#if data.kind === 'signed-out'}
	<Landing />
{:else}
	<Dashboard
		range={data.range}
		today={data.today}
		summary={data.summary}
		projects={data.projects}
		projectTimeline={data.projectTimeline}
	/>
{/if}
