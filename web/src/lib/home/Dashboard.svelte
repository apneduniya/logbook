<!-- React/TSX dashboard mounted inside Logbook's SvelteKit auth and layout. -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { goto } from '$app/navigation';
	import { app } from '#lib/app.svelte.ts';
	import React from 'react';
	import { createRoot, type Root } from 'react-dom/client';
	import DashboardView from './DashboardView';
	import type { Project, Range, Summary, Today } from '#lib/types.ts';
	import './dashboard.css';

	interface Props {
		range: Range;
		today: Today;
		summary: Summary;
		projects: Project[];
		projectTimeline: { start: string; end: string; projects: Summary['projects'] }[];
	}
	let { range, today, summary, projects, projectTimeline }: Props = $props();
	let host: HTMLDivElement;
	let root = $state.raw<Root | null>(null);

	onMount(() => {
		root = createRoot(host);
		return () => root?.unmount();
	});

	$effect(() => {
		root?.render(
			React.createElement(DashboardView, {
				range,
				today,
				summary,
				projects,
				projectTimeline,
				stale: app.stale,
				timezone: app.timezone,
				onRangeChange: (selected: Range) => {
					void goto(selected === '7d' ? resolve('/') : resolve(`/?range=${selected}`), {
						reset: false,
						replaceState: true
					});
				}
			})
		);
	});
</script>

<svelte:head><title>Home · Logbook</title></svelte:head>
<div class="react-dashboard-host" bind:this={host}></div>
