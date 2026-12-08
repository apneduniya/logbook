<script lang="ts">
	import { resolve } from '$app/paths';
	import DocsShell from './DocsShell.svelte';
	import Panel from '#lib/components/Panel.svelte';
	import { DOC_PAGES, linksSite, SITE_NOTE, type DocSection } from './pages.ts';

	let { section = '' }: { section?: string } = $props();
	const docPage = $derived(DOC_PAGES[section]);
	const toc = $derived(
		docPage
			? docPage.sections.flatMap((item) => [
					{ id: item.id ?? slugify(item.title), label: item.title, level: 2 },
					...(item.subsections ?? []).map((subsection) => ({
						id: `${item.id ?? slugify(item.title)}-${slugify(subsection.title)}`,
						label: subsection.title,
						level: 3
					}))
				])
			: []
	);
	function sectionMarkdown(item: DocSection): string {
		const paragraphs = item.paragraphs?.join('\n\n') ?? '';
		const bullets = item.bullets?.map((bullet) => `- ${bullet}`).join('\n') ?? '';
		const links = item.links?.map((link) => `- [${link.label}](${link.href})`).join('\n') ?? '';
		const subsections =
			item.subsections
				?.map((subsection) => `### ${subsection.title}\n\n${sectionMarkdown(subsection)}`)
				.join('\n\n') ?? '';
		return [paragraphs, bullets, links, subsections].filter(Boolean).join('\n\n');
	}
	const note = $derived(docPage && linksSite(docPage) ? SITE_NOTE : '');
	const markdown = $derived(
		docPage
			? `# ${docPage.title}\n\n${docPage.intro}\n\n${note ? `${note}\n\n` : ''}${docPage.sections.map((item) => `## ${item.title}\n\n${sectionMarkdown(item)}`).join('\n\n')}`
			: ''
	);
	function slugify(label: string) {
		return label
			.toLowerCase()
			.replace(/[^a-z0-9\s-]/g, '')
			.trim()
			.replace(/\s+/g, '-');
	}
	const editHref = 'https://github.com/apneduniya/logbook/edit/main/web/src/lib/docs/pages.ts';
</script>

<svelte:head>
	<title>{docPage ? `${docPage.title} · Logbook Docs` : 'Documentation · Logbook'}</title>
	{#if docPage}<meta name="description" content={docPage.intro} />{/if}
</svelte:head>

<DocsShell activeSection={section} {toc} {editHref} {markdown}>
	{#if docPage}
		<article class="section-page">
			<p class="eyebrow">{docPage.eyebrow}</p>
			<h1>{docPage.title}</h1>
			<p class="lede">{docPage.intro}</p>
			{#if note}<p class="site-note">{note}</p>{/if}
			{#each docPage.sections as item (item.title)}
				<section id={item.id ?? slugify(item.title)} class="doc-section">
					<h2>{item.title}</h2>
					{#each item.paragraphs ?? [] as paragraph (paragraph)}<p>{paragraph}</p>{/each}
					{#if item.bullets}<ul>
							{#each item.bullets as bullet (bullet)}<li>{bullet}</li>{/each}
						</ul>{/if}
					{#if item.links}<ul class="related-links">
							{#each item.links as link (link.href)}<li>
									<a href={link.href} target="_blank" rel="external noreferrer">
										{link.label}
									</a>
								</li>{/each}
						</ul>{/if}
					{#each item.subsections ?? [] as subsection (subsection.title)}
						<section
							id="{item.id ?? slugify(item.title)}-{slugify(subsection.title)}"
							class="subsection"
						>
							<h3>{subsection.title}</h3>
							{#each subsection.paragraphs ?? [] as paragraph (paragraph)}<p>{paragraph}</p>{/each}
							{#if subsection.bullets}<ul>
									{#each subsection.bullets as bullet (bullet)}<li>{bullet}</li>{/each}
								</ul>{/if}
							{#if subsection.links}<ul class="related-links">
									{#each subsection.links as link (link.href)}<li>
											<a href={link.href} target="_blank" rel="external noreferrer">
												{link.label}
											</a>
										</li>{/each}
								</ul>{/if}
						</section>
					{/each}
				</section>
			{/each}
		</article>
	{:else}
		<Panel title="Documentation page not found">
			<p>Choose a section from the documentation navigation.</p>
			<a href={resolve('/docs')}>← Overview</a>
		</Panel>
	{/if}
</DocsShell>

<style>
	.section-page {
		display: grid;
		gap: 10px;
	}
	.eyebrow {
		margin: 6px 0 0;
		color: var(--color-ink-2);
		font-size: 14px;
	}
	h1 {
		margin: 0;
		font-size: clamp(38px, 5vw, 58px);
		line-height: 1.08;
		letter-spacing: -0.045em;
	}
	.lede {
		max-width: 70ch;
		margin: 0 0 24px;
		color: var(--color-ink-2);
		font-size: 17px;
		line-height: 1.6;
	}
	.site-note {
		max-width: 70ch;
		margin: -12px 0 20px;
		color: var(--color-ink-2);
		font-size: 14px;
		line-height: 1.6;
	}
	.doc-section {
		scroll-margin-top: 90px;
		padding: 20px 0;
		border-top: 1px solid var(--color-rule);
	}
	.doc-section h2 {
		margin: 0 0 14px;
		font-size: clamp(23px, 3vw, 30px);
		letter-spacing: -0.03em;
	}
	.subsection {
		scroll-margin-top: 90px;
		padding: 10px 0 4px;
	}
	.subsection h3 {
		margin: 0 0 10px;
		font-size: 19px;
		letter-spacing: -0.015em;
	}
	.doc-section p,
	.doc-section li {
		max-width: 75ch;
		color: var(--color-ink-2);
		line-height: 1.7;
	}
	/* Tailwind's reset drops paragraph margins and list markers. */
	.doc-section p,
	.doc-section ul {
		margin: 0 0 12px;
	}
	.doc-section a {
		color: var(--color-accent-strong);
	}
	.doc-section ul {
		display: grid;
		gap: 7px;
		padding-left: 20px;
		list-style: disc;
	}
	/* Links start on the text's edge, without markers. */
	.doc-section ul.related-links {
		padding-left: 0;
		list-style: none;
	}
</style>
