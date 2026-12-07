<script lang="ts">
	import { tick } from 'svelte';
	import { asset, resolve } from '$app/paths';
	import { page } from '$app/state';
	import { marked } from 'marked';
	import DOMPurify from 'dompurify';
	import DocsShell from '#lib/docs/DocsShell.svelte';
	import { EDITOR_GUIDES } from '#lib/docs/hackatime-guides.ts';
	import { prepareHackatimeGuide } from '#lib/docs/render-hackatime-guide.ts';
	import Panel from '#lib/components/Panel.svelte';

	let toc = $state<{ id: string; label: string; level: number }[]>([]);
	let articleElement: HTMLElement | undefined = $state();
	const slug = $derived(decodeURIComponent(page.params.slug ?? ''));
	const guide = $derived(EDITOR_GUIDES.find((item) => item.slug === slug));
	const sourceFile = $derived(guide?.source.split('/').at(-1) ?? '');
	const editHref = $derived(
		sourceFile
			? `https://github.com/apneduniya/logbook/edit/main/web/src/lib/docs/hackatime/editors/${sourceFile}`
			: ''
	);
	const markdown = $derived(guide ? prepareHackatimeGuide(guide.markdown) : '');
	// The guides are bundled with the app (#lib/docs/hackatime), and their HTML
	// is sanitized before it is shown.
	const rendered = $derived.by(() => {
		if (!markdown) return '';
		try {
			return DOMPurify.sanitize(marked.parse(markdown, { async: false }));
		} catch {
			return '<p>Could not render this guide.</p>';
		}
	});

	function headingId(text: string): string {
		return text
			.toLowerCase()
			.trim()
			.replace(/[`*_~]/g, '')
			.replace(/[^\p{L}\p{N}\s-]/gu, '')
			.replace(/\s+/g, '-');
	}

	$effect(() => {
		const html = rendered;
		void tick().then(() => {
			if (!articleElement || !html) {
				toc = [];
				return;
			}
			const entries: typeof toc = [];
			for (const heading of articleElement.querySelectorAll('h2, h3')) {
				const label = heading.textContent?.trim() ?? '';
				if (!label) continue;
				const id = heading.id || headingId(label);
				heading.id = id;
				entries.push({ id, label, level: Number(heading.tagName.slice(1)) });
			}
			toc = entries;
		});
	});
</script>

<svelte:head>
	<title>{guide ? `${guide.title} · Logbook Docs` : 'Guide not found · Logbook Docs'}</title>
	{#if guide}<meta
			name="description"
			content="Set up {guide.title} to send coding activity to Logbook."
		/>{/if}
</svelte:head>

<DocsShell activeSection="editors" activeEditorSlug={guide?.slug ?? ''} {toc} {editHref} {markdown}>
	{#if guide}
		<article class="guide-page">
			<div class="breadcrumbs">
				<a href={resolve('/docs')}>Overview</a><span>/</span><span>Editors</span>
			</div>
			<header class="guide-heading">
				<p class="eyebrow">Editors</p>
				<h1>{guide.title}</h1>
			</header>
			<div bind:this={articleElement} class="prose">
				<!-- eslint-disable-next-line svelte/no-at-html-tags -- a bundled guide, sanitized with DOMPurify above -->
				{@html rendered}
			</div>
			<footer class="source-footer">
				<p>
					Adapted for Logbook from Hack Club’s
					<a href={guide.source} target="_blank" rel="external noreferrer">
						Hackatime guide for {guide.title}
					</a>.
					<a href={asset('hackatime-docs/LICENSE')} target="_blank">MIT license</a>.
				</p>
			</footer>
		</article>
	{:else}
		<Panel title="Editor guide not found">
			<p class="copy">This editor guide isn’t available.</p>
			<a href={resolve('/docs')}>← Documentation overview</a>
		</Panel>
	{/if}
</DocsShell>

<style>
	.guide-page {
		min-width: 0;
		display: grid;
		gap: 24px;
	}
	.breadcrumbs {
		display: flex;
		gap: 9px;
		color: var(--color-ink-3);
		font-size: 13px;
	}
	.breadcrumbs a {
		color: var(--color-ink-2);
		text-decoration: none;
	}
	.breadcrumbs a:hover {
		color: var(--color-accent-strong);
	}
	.guide-heading {
		display: grid;
		gap: 7px;
	}
	.eyebrow {
		margin: 0;
		color: var(--color-ink-2);
		font-size: 14px;
	}
	h1 {
		margin: 0;
		font-size: clamp(38px, 5vw, 58px);
		line-height: 1.08;
		letter-spacing: -0.045em;
	}
	.prose {
		min-width: 0;
		color: var(--color-ink-2);
		line-height: 1.7;
		overflow-wrap: anywhere;
	}
	.prose :global(h1) {
		display: none;
	}
	.prose :global(h2),
	.prose :global(h3) {
		scroll-margin-top: 90px;
		margin: 38px 0 12px;
		color: var(--color-ink);
		line-height: 1.25;
	}
	.prose :global(h2) {
		font-size: clamp(24px, 2.8vw, 31px);
		letter-spacing: -0.025em;
	}
	.prose :global(h3) {
		font-size: 19px;
	}
	.prose :global(p),
	.prose :global(ul),
	.prose :global(ol) {
		margin: 12px 0;
	}
	.prose :global(a) {
		color: var(--color-accent-strong);
	}
	.prose :global(code) {
		padding: 2px 5px;
		border-radius: 4px;
		background: var(--color-fill);
		color: var(--color-ink);
		font-family: var(--font-mono);
		font-size: 0.92em;
	}
	.prose :global(pre) {
		overflow: auto;
		padding: 14px;
		border: 1px solid var(--color-rule);
		border-radius: 10px;
		background: var(--color-surface);
		color: var(--color-ink);
	}
	.prose :global(pre code) {
		padding: 0;
		background: transparent;
	}
	.prose :global(blockquote) {
		margin: 16px 0;
		padding: 10px 14px;
		border-left: 3px solid var(--color-accent);
		background: var(--color-surface);
	}
	.prose :global(blockquote p:first-child) {
		margin-top: 0;
	}
	.prose :global(blockquote p:last-child) {
		margin-bottom: 0;
	}
	.prose :global(img) {
		display: block;
		max-width: min(100%, 700px);
		height: auto;
		margin: 18px 0;
		border-radius: 9px;
	}
	/* Screenshots come in light and dark pairs: show the one that matches the
	   page (appearance.ts sets data-color-mode; dark until it runs). */
	.prose :global(img[data-docs-theme='light']) {
		display: none;
	}
	:global(:root[data-color-mode='light']) .prose :global(img[data-docs-theme='light']) {
		display: block;
	}
	:global(:root[data-color-mode='light']) .prose :global(img[data-docs-theme='dark']) {
		display: none;
	}
	.prose :global(table) {
		display: block;
		max-width: 100%;
		overflow-x: auto;
		border-collapse: collapse;
	}
	.prose :global(th),
	.prose :global(td) {
		padding: 8px 10px;
		border: 1px solid var(--color-rule);
	}
	.source-footer {
		padding-top: 15px;
		border-top: 1px solid var(--color-rule);
		color: var(--color-ink-3);
		font-size: 12px;
		line-height: 1.55;
	}
	.source-footer p {
		margin: 0;
	}
	.source-footer a {
		color: var(--color-accent-strong);
	}
	.copy {
		color: var(--color-ink-2);
	}
</style>
