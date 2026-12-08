<script lang="ts">
	import type { Snippet } from 'svelte';
	import { resolve } from '$app/paths';
	import { EDITOR_GUIDES } from './hackatime-guides';

	type TocItem = { id: string; label: string; level?: number };
	let {
		children,
		activeSection = 'overview',
		activeEditorSlug = '',
		toc = [],
		editHref = '',
		markdown = ''
	}: {
		children: Snippet;
		activeSection?: string;
		activeEditorSlug?: string;
		toc?: TocItem[];
		editHref?: string;
		markdown?: string;
	} = $props();

	// Open on an editor's page; the button and search open and close it.
	let editorsOpen = $derived(Boolean(activeEditorSlug));
	let searchOpen = $state(false);
	let editorQuery = $state('');
	let articleColumn: HTMLElement | undefined = $state();
	const filteredEditors = $derived(
		EDITOR_GUIDES.filter((item) =>
			item.title.toLowerCase().includes(editorQuery.trim().toLowerCase())
		)
	);

	async function copyMarkdown() {
		const content = markdown || articleColumn?.innerText || window.location.href;
		try {
			await navigator.clipboard.writeText(content);
		} catch {
			/* Clipboard may be unavailable on HTTP. */
		}
	}
</script>

<div class="docs-shell">
	<header class="docs-topbar">
		<a href={resolve('/')} class="brand" title="Return to Logbook Home">
			<span class="brand-mark">L</span><span>Logbook <span class="brand-muted">Docs</span></span>
		</a>
		{#if searchOpen}
			<label class="search-box">
				<span class="sr-only">Search editor guides</span><input
					bind:value={editorQuery}
					placeholder="Search editors…"
					onkeydown={(event) => event.key === 'Escape' && (searchOpen = false)}
				/>
			</label>
		{/if}
		<button
			class="search-toggle"
			type="button"
			aria-label={searchOpen ? 'Close search' : 'Search editor guides'}
			onclick={() => {
				searchOpen = !searchOpen;
				if (searchOpen) editorsOpen = true;
			}}
		>
			{searchOpen ? '×' : '⌕'}
		</button>
	</header>

	<div class="docs-grid">
		<aside class="left-rail" aria-label="Documentation navigation">
			<nav class="global-nav">
				<div class="audience-nav" aria-label="Program and review guides">
					<a href={resolve('/docs/[section]#reviewers', { section: 'oauth' })}>
						<span class="nav-icon">▤</span>I review submissions
					</a>
					<a href={resolve('/docs/[section]#programs', { section: 'oauth' })}>
						<span class="nav-icon">♧</span>I run a program
					</a>
					<a href={resolve('/docs/[section]#fraud-squad', { section: 'oauth' })}>
						<span class="nav-icon">⌕</span>I'm on Fraud Squad
					</a>
				</div>
				<a class:active={activeSection === 'overview'} href={resolve('/docs')}>
					<span class="nav-icon">⌂</span>Overview
				</a>
				<a
					class:active={activeSection === 'getting-started'}
					href={resolve('/docs/[section]', { section: 'getting-started' })}
				>
					<span class="nav-icon">↗</span>Getting started
				</a>
				<button
					class:active={activeSection === 'editors'}
					class:expanded={editorsOpen}
					class="nav-button"
					type="button"
					onclick={() => (editorsOpen = !editorsOpen)}
					aria-expanded={editorsOpen}
				>
					<span class="nav-icon">‹›</span><span>Editors</span><span class="chevron">
						{editorsOpen ? '⌄' : '›'}
					</span>
				</button>
				{#if editorsOpen}
					<div class="editor-nav">
						{#if searchOpen}<p class="editor-count">
								{filteredEditors.length} of {EDITOR_GUIDES.length} editors
							</p>{/if}
						{#each filteredEditors as item (item.slug)}
							<a
								class:current={item.slug === activeEditorSlug}
								aria-current={item.slug === activeEditorSlug ? 'page' : undefined}
								href={resolve('/docs/editors/[slug]', { slug: encodeURIComponent(item.slug) })}
							>
								{item.title}
							</a>
						{/each}
						{#if filteredEditors.length === 0}<p class="empty-search">
								No editor matches that search.
							</p>{/if}
					</div>
				{/if}
				<a
					class:active={activeSection === 'configuration'}
					href={resolve('/docs/[section]', { section: 'configuration' })}
				>
					<span class="nav-icon">☷</span>Configuration
				</a>
				<a
					class:active={activeSection === 'oauth'}
					href={resolve('/docs/[section]', { section: 'oauth' })}
				>
					<span class="nav-icon">⚿</span>OAuth
				</a>
				<a
					class:active={activeSection === 'troubleshooting'}
					href={resolve('/docs/[section]', { section: 'troubleshooting' })}
				>
					<span class="nav-icon">ⓘ</span>Troubleshooting
				</a>
			</nav>
			<div class="rail-footer">
				<a href="https://github.com/apneduniya/logbook" target="_blank" rel="noreferrer">
					GitHub ↗
				</a><span>Logbook Docs</span>
			</div>
		</aside>

		<!-- The layout's <main> holds the whole shell, so this is a div. -->
		<div bind:this={articleColumn} class="article-column">
			{@render children()}
		</div>

		<aside class="right-rail" aria-label="Page tools">
			{#if toc.length}
				<h2>On this page</h2>
				<nav class="toc" aria-label="On this page">
					{#each toc as item (item.id)}
						<a class:sub={item.level === 3} href="#{item.id}">{item.label}</a>
					{/each}
				</nav>
			{/if}
			<div class="page-tools">
				{#if editHref}<a href={editHref} target="_blank" rel="external noreferrer">
						↗ <span>Edit on GitHub</span>
					</a>{/if}
				<a
					href="#main"
					onclick={(event) => {
						event.preventDefault();
						window.scrollTo({ top: 0, behavior: 'smooth' });
					}}
				>
					↑ <span>Scroll to top</span>
				</a>
				<button type="button" onclick={copyMarkdown}>▢ <span>Copy as Markdown</span></button>
			</div>
		</aside>
	</div>
</div>

<style>
	.docs-shell {
		--docs-panel: var(--color-surface);
		--docs-muted: var(--color-ink-3);
		width: 100%;
		color: var(--color-ink);
	}
	.docs-topbar {
		position: sticky;
		z-index: 5;
		top: 0;
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 16px;
		min-height: 58px;
		padding: 0 22px;
		border-bottom: 1px solid var(--color-rule);
		background: var(--color-ground);
	}
	.brand {
		display: inline-flex;
		align-items: center;
		gap: 10px;
		color: var(--color-ink);
		font-size: 17px;
		font-weight: 750;
		text-decoration: none;
	}
	.brand-mark {
		display: grid;
		width: 26px;
		height: 26px;
		place-items: center;
		border-radius: 8px;
		background: var(--color-accent);
		color: var(--color-accent-contrast);
		font-weight: 850;
	}
	.brand-muted {
		color: var(--docs-muted);
		font-weight: 550;
	}
	.search-toggle {
		width: 36px;
		height: 36px;
		border: 0;
		border-radius: 8px;
		background: transparent;
		color: var(--docs-muted);
		font-size: 24px;
		cursor: pointer;
	}
	.search-toggle:hover {
		background: var(--color-fill);
		color: var(--color-ink);
	}
	.search-box {
		width: min(360px, 60vw);
		margin-left: auto;
	}
	.search-box input {
		width: 100%;
		height: 36px;
		padding: 0 11px;
		border: 1px solid var(--color-rule);
		border-radius: 8px;
		background: var(--color-surface);
		color: var(--color-ink);
	}
	.docs-grid {
		display: grid;
		grid-template-columns: 230px minmax(0, 1fr) 210px;
		gap: clamp(22px, 3.2vw, 54px);
		align-items: start;
		min-height: calc(100dvh - 58px);
		padding: 24px clamp(18px, 3vw, 42px) 50px;
	}
	.left-rail {
		position: sticky;
		top: 80px;
		display: flex;
		flex-direction: column;
		max-height: calc(100dvh - 100px);
		min-height: 500px;
		overflow: hidden;
	}
	.global-nav {
		display: grid;
		gap: 3px;
		min-height: 0;
		overflow: auto;
		scrollbar-width: thin;
		scrollbar-color: var(--color-rule) transparent;
	}
	.audience-nav {
		display: grid;
		gap: 2px;
		margin-bottom: 12px;
		padding-bottom: 12px;
		border-bottom: 1px solid var(--color-rule);
	}
	.audience-nav a {
		display: flex;
		align-items: center;
		gap: 10px;
		min-height: 38px;
		padding: 0 11px;
		border-radius: 8px;
		color: var(--color-ink-2);
		font-size: 13px;
		font-weight: 600;
		text-decoration: none;
	}
	.audience-nav a:hover {
		background: var(--color-fill);
		color: var(--color-ink);
	}
	.global-nav > a,
	.nav-button {
		display: flex;
		align-items: center;
		gap: 10px;
		min-height: 40px;
		padding: 0 11px;
		border: 0;
		border-radius: 8px;
		background: transparent;
		color: var(--color-ink-2);
		font: inherit;
		font-size: 14px;
		font-weight: 560;
		text-align: left;
		text-decoration: none;
		cursor: pointer;
	}
	.global-nav > a:hover,
	.nav-button:hover,
	.global-nav .active {
		background: var(--color-fill);
		color: var(--color-ink);
	}
	.nav-icon {
		display: inline-grid;
		width: 19px;
		place-items: center;
		color: var(--color-accent-strong);
		font-size: 15px;
	}
	.nav-button {
		width: 100%;
	}
	.nav-button > span:nth-child(2) {
		flex: 1;
	}
	.chevron {
		color: var(--docs-muted);
	}
	.editor-nav {
		display: grid;
		gap: 2px;
		margin: 1px 0 7px 12px;
		padding-left: 12px;
		border-left: 1px solid var(--color-rule);
		overflow: auto;
		scrollbar-width: thin;
	}
	.editor-nav a {
		padding: 6px 9px;
		border-radius: 6px;
		color: var(--docs-muted);
		font-size: 13px;
		text-decoration: none;
	}
	.editor-nav a:hover,
	.editor-nav a.current {
		background: var(--color-fill);
		color: var(--color-ink);
	}
	.editor-nav a.current {
		font-weight: 700;
	}
	.editor-count,
	.empty-search {
		margin: 6px 8px;
		color: var(--docs-muted);
		font: 11px var(--font-mono);
	}
	.rail-footer {
		display: grid;
		gap: 8px;
		margin-top: auto;
		padding: 16px 10px 0;
		border-top: 1px solid var(--color-rule);
		color: var(--docs-muted);
		font: 11px var(--font-mono);
	}
	.rail-footer a {
		color: var(--docs-muted);
		text-decoration: none;
	}
	.article-column {
		min-width: 0;
		max-width: 900px;
		width: 100%;
		margin: 0 auto;
	}
	.right-rail {
		position: sticky;
		top: 85px;
		display: grid;
		gap: 12px;
		padding-top: 16px;
		color: var(--docs-muted);
	}
	.right-rail h2 {
		margin: 0 0 3px;
		color: var(--color-ink);
		font-size: 14px;
	}
	.toc {
		display: grid;
		gap: 2px;
	}
	.toc a,
	.page-tools a,
	.page-tools button {
		padding: 6px 0;
		border: 0;
		background: transparent;
		color: var(--docs-muted);
		font: inherit;
		font-size: 13px;
		text-align: left;
		text-decoration: none;
		cursor: pointer;
	}
	.toc a:hover,
	.toc a:focus-visible,
	.page-tools a:hover,
	.page-tools button:hover {
		color: var(--color-ink);
	}
	.toc a.sub {
		padding-left: 12px;
		font-size: 12px;
	}
	.page-tools {
		display: grid;
		gap: 2px;
		margin-top: 20px;
		padding-top: 14px;
		border-top: 1px solid var(--color-rule);
	}
	.page-tools a,
	.page-tools button {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.page-tools span {
		font-size: 13px;
	}
	.sr-only {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip: rect(0, 0, 0, 0);
		white-space: nowrap;
	}
	@media (max-width: 1120px) {
		.docs-grid {
			grid-template-columns: 205px minmax(0, 1fr);
		}
		.right-rail {
			display: none;
		}
	}
	@media (max-width: 760px) {
		.docs-grid {
			grid-template-columns: 1fr;
			gap: 14px;
			padding: 16px;
		}
		.left-rail {
			position: static;
			min-height: 0;
			max-height: 43vh;
			padding: 8px;
			border: 1px solid var(--color-rule);
			border-radius: 10px;
			background: var(--docs-panel);
		}
		.rail-footer {
			display: none;
		}
		.article-column {
			padding: 8px 2px 28px;
		}
	}
</style>
