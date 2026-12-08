<!--
  The signed-in home: total time, a filter menu, the agent's install until
  the first device registers, project durations, the language and editor
  pies, the project timeline, the OS and category pies, the streak and the
  coding rhythm. Styled by dashboard.css.
-->
<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { app } from '#lib/app.svelte.ts';
	import { duration, rangeLabel } from '#lib/format.ts';
	import { projectName } from '#lib/project/name.ts';
	import type { Project, Range, Summary, Today } from '#lib/types.ts';
	import {
		editorTotals,
		needsAgent,
		osName,
		todayIntro,
		totalSeconds,
		trackedSeconds,
		type Week
	} from './dashboard.ts';
	import { rangeSearch } from './range.ts';
	import CodingRhythm from './CodingRhythm.svelte';
	import DashPanel from './DashPanel.svelte';
	import InstallPrompt from './InstallPrompt.svelte';
	import PiePanel from './PiePanel.svelte';
	import ProjectsPanel from './ProjectsPanel.svelte';
	import ProjectTimeline from './ProjectTimeline.svelte';
	import './dashboard.css';

	interface Props {
		range: Range;
		today: Today;
		summary: Summary;
		projects: Project[];
		projectTimeline: Week[];
	}
	let { range, today, summary, projects, projectTimeline }: Props = $props();

	let projectFilter = $state('');
	let languageFilter = $state('');
	let editorFilter = $state('');
	let osFilter = $state('');
	let categoryFilter = $state('');
	let filtersOpen = $state(false);

	// Beside the project durations, the language and editor pies are at least
	// as tall (dashboard.css).
	let projectDuration = $state<HTMLDivElement>();
	let projectDurationHeight = $state(0);
	$effect(() => {
		const element = projectDuration;
		if (!element) return;
		const resize = new ResizeObserver(
			() => (projectDurationHeight = element.getBoundingClientRect().height)
		);
		resize.observe(element);
		projectDurationHeight = element.getBoundingClientRect().height;
		return () => resize.disconnect();
	});

	const editors = $derived(editorTotals([...summary.editors, ...(summary.ai_editors ?? [])]));
	const totalTime = $derived(totalSeconds(range, summary, projects));
	const intro = $derived(todayIntro(trackedSeconds(today), today.languages, today.editors));
	const dateMeta = $derived(rangeLabel(summary.start, summary.end));

	function changeRange(selected: Range) {
		void goto(resolve(`/${rangeSearch(selected)}`), { reset: false, replaceState: true });
	}
</script>

<svelte:head><title>Home · Logbook</title></svelte:head>

<div class="rdash">
	<header class="rd-head">
		<div>
			<p class="rd-eyebrow">better late than never</p>
			<h1>Keep Track of <span>Your</span> Coding Time</h1>
			<p class="rd-intro">{intro}</p>
		</div>
		<div class="rd-head-actions">
			<article class="rd-head-total">
				<span>Total time</span>
				<strong>{duration(totalTime)}</strong>
			</article>
			<button
				class="rd-sort-button"
				type="button"
				aria-expanded={filtersOpen}
				aria-controls="dashboard-sort-menu"
				onclick={() => (filtersOpen = !filtersOpen)}
			>
				Sort by <span aria-hidden="true">{filtersOpen ? '⌃' : '⌄'}</span>
			</button>
		</div>
	</header>
	{#if filtersOpen}
		<div class="rd-sort-menu" id="dashboard-sort-menu" aria-label="Dashboard filters">
			<label>
				<span>Date range</span>
				<select value={range} onchange={(e) => changeRange(e.currentTarget.value as Range)}>
					<option value="all">All Time</option>
					<option value="7d">Last 7 days</option>
					<option value="30d">Last 30 days</option>
					<option value="year">Last year</option>
				</select>
			</label>
			<label>
				<span>Project</span>
				<select bind:value={projectFilter}>
					<option value="">All projects</option>
					{#each summary.projects as p (p.name)}
						<option value={p.name}>{projectName(p.name)}</option>
					{/each}
				</select>
			</label>
			<label>
				<span>Language</span>
				<select bind:value={languageFilter}>
					<option value="">All languages</option>
					{#each summary.languages.filter((l) => l.seconds > 0) as l (l.name)}
						<option value={l.name}>{l.name}</option>
					{/each}
				</select>
			</label>
			<label>
				<span>OS</span>
				<select bind:value={osFilter}>
					<option value="">All operating systems</option>
					{#each summary.operating_systems.filter((os) => os.seconds > 0) as os (os.name)}
						<option value={os.name}>{osName(os.name)}</option>
					{/each}
				</select>
			</label>
			<label>
				<span>Editor</span>
				<select bind:value={editorFilter}>
					<option value="">All editors</option>
					{#each editors as editor (editor.name)}
						<option value={editor.name}>{editor.name}</option>
					{/each}
				</select>
			</label>
			<label>
				<span>Category</span>
				<select bind:value={categoryFilter}>
					<option value="">All categories</option>
					{#each summary.categories.filter((c) => c.seconds > 0) as c (c.name)}
						<option value={c.name}>{c.name}</option>
					{/each}
				</select>
			</label>
			<p class="rd-filter-note">
				Select a chart label to filter that breakdown; select it again to clear the filter.
			</p>
		</div>
	{/if}
	{#if needsAgent(today)}
		<InstallPrompt />
	{/if}
	<div class="rd-grid-2 rd-project-language-row">
		<div class="rd-project-duration-measure" bind:this={projectDuration}>
			<ProjectsPanel {summary} {projects} selected={projectFilter} meta={dateMeta} {range} />
		</div>
		<div
			class="rd-language-editor-stack"
			style:--rd-project-durations-height={projectDurationHeight
				? `${projectDurationHeight}px`
				: undefined}
		>
			<PiePanel
				title="Languages"
				meta="this range"
				items={summary.languages}
				bind:selected={languageFilter}
				class="rd-stacked-pie-panel"
			/>
			<PiePanel
				title="Editors"
				meta="time breakdown"
				items={editors}
				bind:selected={editorFilter}
				class="rd-stacked-pie-panel"
			/>
		</div>
	</div>
	<ProjectTimeline weeks={projectTimeline} />
	<div class="rd-grid-3">
		<PiePanel
			title="Operating systems"
			meta="time breakdown"
			items={summary.operating_systems}
			bind:selected={osFilter}
			formatName={osName}
		/>
		<PiePanel
			title="Categories"
			meta="time breakdown"
			items={summary.categories}
			bind:selected={categoryFilter}
		/>
		<DashPanel title="Coding streak" meta="15 min a day">
			<div class="rd-streak">
				<strong>
					{today.streak.current} <small>{today.streak.current === 1 ? 'day' : 'days'}</small>
				</strong>
				<p>
					Longest streak: {today.streak.longest}
					{today.streak.longest === 1 ? 'day' : 'days'}
				</p>
				<span>Time at the keyboard builds your streak.</span>
			</div>
		</DashPanel>
	</div>
	<CodingRhythm buckets={summary.coding_rhythm} />
	<footer class="rd-footer">
		<span role="status">
			{app.stale
				? 'Couldn’t refresh, showing earlier data. Retrying.'
				: `Showing ${totalTime > 0 ? duration(totalTime) : 'no time'} from ${summary.start} to ${summary.end}`}
		</span>
		<span>Times in {app.timezone}</span>
	</footer>
</div>
