<!-- Ranked project time, linked to each project's real Logbook detail page. -->
<script lang="ts">
	import { resolve } from '$app/paths';
	import { duration } from '#lib/format.ts';
	import type { Project, Summary } from '#lib/types.ts';
	import Panel from '#lib/components/Panel.svelte';

	let {
		summary,
		projects,
		meta,
		selectedProject = ''
	}: { summary: Summary; projects: Project[]; meta: string; selectedProject?: string } = $props();
	type SummaryProject = Summary['projects'][number];

	const candidates = $derived(
		selectedProject
			? summary.projects.filter((project) => project.name === selectedProject)
			: summary.projects
	);
	const barSeconds = (project: SummaryProject) =>
		(project.credited_seconds ?? project.seconds) + project.ai_seconds;
	const rows = $derived([...candidates].sort((a, b) => barSeconds(b) - barSeconds(a)).slice(0, 8));
	const max = $derived(Math.max(1, ...rows.map(barSeconds)));
</script>

<Panel title="Project durations" {meta}>
	{#if rows.length === 0}
		<p class="mute">No project time in this range.</p>
	{:else}
		<div class="rows">
			{#each rows as project (project.name)}
				<a
					class="project"
					href={resolve('/projects/[name]', { name: encodeURIComponent(project.name) })}
					title="{project.name}: {duration(barSeconds(project))} total · {duration(project.credited_seconds)} human · {duration(project.ai_seconds)} AI. Open project details."
				>
					<span class="name">{project.name}</span>
					<span
						class="bar"
						aria-label="{duration(barSeconds(project))} total; {duration(project.credited_seconds)} human; {duration(project.ai_seconds)} AI"
						title="{project.name}: {duration(barSeconds(project))} total · {duration(project.credited_seconds)} human · {duration(project.ai_seconds)} AI"
					>
						<i style:width="{(barSeconds(project) / max) * 100}%"></i>
					</span>
					<span class="time">{duration(barSeconds(project))}</span>
					{#if project.credited_seconds !== null || project.ai_seconds > 0}
						<span class="counted">
							{duration(project.credited_seconds)} human · {duration(project.ai_seconds)} AI
						</span>
					{/if}
				</a>
			{/each}
		</div>
	{/if}
	<div class="more">
		<span class="lbl">{rows.length} shown · {projects.length} projects with activity</span>
		<a class="link" href={resolve('/projects')}>All projects <span aria-hidden="true">→</span></a>
	</div>
</Panel>

<style>
	.rows {
		display: grid;
		gap: 12px;
	}
	.project {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		grid-template-rows: auto auto auto;
		align-items: center;
		gap: 6px 12px;
		padding: 5px 0;
		color: var(--color-ink);
		text-decoration: none;
	}
	.project:hover .name {
		color: var(--color-accent);
	}
	.name {
		grid-column: 1;
		grid-row: 1;
		min-width: 0;
		overflow: hidden;
		color: var(--color-ink-2);
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.bar {
		grid-column: 1 / -1;
		grid-row: 2;
		height: 9px;
		overflow: hidden;
		border-radius: 999px;
		background: #242532;
	}
	.bar i {
		display: block;
		height: 100%;
		min-width: 2px;
		border-radius: inherit;
		background: #eb6b98;
	}
	.time {
		grid-column: 2;
		grid-row: 1;
		color: var(--color-ink);
		font-family: var(--font-mono);
		font-size: 12px;
		white-space: nowrap;
	}
	.counted {
		grid-column: 1 / -1;
		grid-row: 3;
		line-height: 1.4;
		color: var(--color-ink-3);
		font-family: var(--font-mono);
		font-size: 10px;
	}
	.more {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
		margin-top: 16px;
		padding-top: 13px;
		border-top: 1px solid var(--color-rule);
	}
	@media (max-width: 520px) {
		.project {
			gap: 6px 8px;
		}
	}
</style>
