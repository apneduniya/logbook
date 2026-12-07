<!--
  "Project durations": the range's ten largest projects by tracked time,
  each with a bar against the largest and what it is made of.
-->
<script lang="ts">
	import { resolve } from '$app/paths';
	import { duration } from '#lib/format.ts';
	import type { Project, Range, Summary } from '#lib/types.ts';
	import { projectRows } from './dashboard.ts';
	import DashPanel from './DashPanel.svelte';

	interface Props {
		summary: Summary;
		projects: Project[];
		/** Show only this project, or every project with ''. */
		selected: string;
		meta: string;
		range: Range;
	}
	let { summary, projects, selected, meta, range }: Props = $props();

	const rows = $derived(projectRows(summary, projects, selected, range));
	const maxTime = $derived(Math.max(1, ...rows.map((row) => row.total)));
</script>

<DashPanel title="Project durations" {meta}>
	{#if rows.length === 0}
		<p class="rd-muted">No project time in this range.</p>
	{:else}
		<div class="rd-projects">
			{#each rows as project (project.name)}
				<a
					class="rd-project"
					href={resolve('/projects/[name]', { name: encodeURIComponent(project.name) })}
				>
					<span class="rd-project-name">{project.name}</span>
					<strong>{duration(project.total)}</strong>
					<span class="rd-progress" aria-label="{duration(project.total)} of {duration(maxTime)}">
						<i style:width="{(project.total / maxTime) * 100}%"></i>
					</span>
					{#if project.credited !== null || project.ai > 0 || project.imported > 0}
						<small>
							{duration(project.credited)} Logbook · {duration(project.ai)} AI{project.imported > 0
								? ` · ${duration(project.imported)} Hackatime`
								: ''}
						</small>
					{/if}
				</a>
			{/each}
		</div>
	{/if}
	<div class="rd-more">
		<span>{rows.length} shown · {projects.length} projects with activity</span>
		<a href={resolve('/projects')}>All projects →</a>
	</div>
</DashPanel>
