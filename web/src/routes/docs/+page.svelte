<script lang="ts">
	import { asset, resolve } from '$app/paths';
	import DocsShell from '#lib/docs/DocsShell.svelte';
	import { EDITOR_GUIDES } from '#lib/docs/hackatime-guides.ts';
	import { DOCS_SITE, RULES_DOC } from '#lib/docs/pages.ts';

	const HACKATIME_GUIDES =
		'https://github.com/hackclub/hackatime/tree/bc3ba238b8f88769432e69bc630966d166a2609a/docs/editors';
	const toc = [
		{ id: 'quick-start', label: 'Quick start', level: 2 },
		{ id: 'editor-guides', label: 'Editor guides', level: 2 },
		{ id: 'how-counting-works', label: 'How counting works', level: 2 },
		{ id: 'full-documentation', label: 'Full documentation', level: 2 },
		{ id: 'source-and-license', label: 'Editor guides’ source', level: 2 }
	];
	// What "Copy as Markdown" copies: the page below, as text.
	const markdown = `# Logbook documentation

Install Logbook once, connect your editor, and keep a clear record of your coding work.

## Quick start

1. Install the agent: open Settings → Install keys, press Get my install command, and run it in a terminal (macOS, Linux) or PowerShell (Windows).
2. Set up your editor: pick it under Editors. A WakaTime or Hackatime plugin you already have works once you restart the editor.
3. Start coding: open a project and edit a file. Your time shows on Home within a few minutes.

Used Hackatime before? Link it in Settings to bring your history over. Imported time shows as time at the keyboard; it is never counted time.

## Editor guides

Setup guides for ${EDITOR_GUIDES.length} editors, adapted from Hackatime's.

## How counting works

A minute counts when you are at your computer and working in it:

- you used the keyboard or mouse in that minute, and
- the app in front is an editor, a terminal or an AI app. A browser counts only in a minute in which you also edited code, sent a prompt or answered an AI tool.

While an AI agent works, a minute counts when you are at the keyboard in it. Minutes the agent works alone are agent time and never count, and nor do idle minutes. A few patterns are cut even at the keyboard, such as approving an agent with "yes" over and over, and each cut says why.

These are rules v2. Agents released before them (v0.2.0) count with rules v1, which also counted the 3 minutes after your last input. Every minute keeps the version that counted it, and a submission is re-checked with that version. Full rules: ${RULES_DOC}

## Full documentation

${DOCS_SITE}

## Editor guides' source

The editor guides are adapted from Hack Club's Hackatime docs (${HACKATIME_GUIDES}), MIT license.`;
</script>

<svelte:head>
	<title>Documentation · Logbook</title>
	<meta
		name="description"
		content="Install the Logbook agent and set up your editor to count coding time."
	/>
</svelte:head>

<DocsShell
	activeSection="overview"
	{toc}
	editHref="https://github.com/apneduniya/logbook/edit/main/web/src/routes/docs/+page.svelte"
	{markdown}
>
	<article class="overview">
		<p class="eyebrow">LOGBOOK DOCUMENTATION</p>
		<h1>Build with time on your side.</h1>
		<p class="lede">
			Install Logbook once, connect your editor, and keep a clear record of the work you do.
		</p>

		<section id="quick-start" class="doc-section">
			<h2>Quick start</h2>
			<p>
				Logbook runs a small agent in the background on your computer. Your editor’s WakaTime or
				Hackatime plugin sends its activity to the agent, which counts your minutes and sends them
				to your Logbook account.
			</p>
			<ol class="steps">
				<li>
					<span class="step-num">1</span>
					<div>
						<h3>Install the agent</h3>
						<p>
							Open <a href={resolve('/settings#install')}>Settings → Install keys</a>, press Get my
							install command, and run it in a terminal on macOS and Linux, or in PowerShell on
							Windows.
						</p>
					</div>
				</li>
				<li>
					<span class="step-num">2</span>
					<div>
						<h3>Set up your editor</h3>
						<p>
							Pick your editor under Editors. A WakaTime or Hackatime plugin you already have works
							once you restart the editor.
						</p>
					</div>
				</li>
				<li>
					<span class="step-num">3</span>
					<div>
						<h3>Start coding</h3>
						<p>Open a project and edit a file. Your time shows on Home within a few minutes.</p>
					</div>
				</li>
			</ol>
			<p>
				Used Hackatime before? Link it in Settings to bring your history over. Imported time shows
				as time at the keyboard; it is never counted time.
			</p>
			<a class="primary-link" href={resolve('/settings#install')}>
				Get my install command <span aria-hidden="true">↗</span>
			</a>
		</section>

		<section id="editor-guides" class="doc-section">
			<h2>Editor guides</h2>
			<p>
				Setup guides for {EDITOR_GUIDES.length} editors, adapted from Hackatime’s. Open Editors in the
				left navigation to pick yours.
			</p>
			<a class="text-link" href={resolve('/docs/editors/[slug]', { slug: 'vs-code' })}>
				Start with VS Code →
			</a>
		</section>

		<section id="how-counting-works" class="doc-section">
			<h2>How counting works</h2>
			<p>A minute counts when you are at your computer and working in it:</p>
			<ul>
				<li>you used the keyboard or mouse in that minute, and</li>
				<li>
					the app in front is an editor, a terminal or an AI app. A browser counts only in a minute
					in which you also edited code, sent a prompt or answered an AI tool.
				</li>
			</ul>
			<p>
				While an AI agent works, a minute counts when you are at the keyboard in it. Minutes the
				agent works alone are agent time and never count, and nor do idle minutes. A few patterns
				are cut even at the keyboard, such as approving an agent with “yes” over and over, and each
				cut says why.
			</p>
			<p>
				These are rules v2. Agents released before them (v0.2.0) count with rules v1, which also
				counted the 3 minutes after your last input. Every minute keeps the version that counted it,
				and a submission is re-checked with that version. Read
				<a href={RULES_DOC} target="_blank" rel="external noreferrer">the full rules</a>.
			</p>
		</section>

		<section id="full-documentation" class="doc-section">
			<h2>Full documentation</h2>
			<p>
				These pages are the short version. The
				<a href={DOCS_SITE} target="_blank" rel="external noreferrer">Logbook docs site</a> has the full
				guides for coders, reviewers, programs and Fraud Squad.
			</p>
		</section>

		<section id="source-and-license" class="doc-section">
			<h2>Editor guides’ source</h2>
			<p>
				The editor guides and their screenshots are adapted from Hack Club’s
				<a href={HACKATIME_GUIDES} target="_blank" rel="noreferrer">Hackatime docs</a>, under the
				<a href={asset('hackatime-docs/LICENSE')} target="_blank">MIT license</a>. Many plugins were
				made for Hackatime by their authors; they work with Logbook through the agent.
			</p>
		</section>
	</article>
</DocsShell>

<style>
	.overview {
		display: grid;
		gap: 12px;
	}
	.eyebrow {
		margin: 8px 0 0;
		color: var(--color-ink-2);
		font-size: 14px;
	}
	h1 {
		max-width: 760px;
		margin: 0;
		font-size: clamp(38px, 5vw, 58px);
		line-height: 1.08;
		letter-spacing: -0.045em;
	}
	.lede {
		max-width: 65ch;
		margin: 0 0 22px;
		color: var(--color-ink-2);
		font-size: 17px;
		line-height: 1.6;
	}
	.doc-section {
		scroll-margin-top: 85px;
		padding: 22px 0;
		border-top: 1px solid var(--color-rule);
	}
	.doc-section h2 {
		margin: 0 0 15px;
		font-size: clamp(24px, 3vw, 31px);
		letter-spacing: -0.03em;
	}
	.doc-section > p {
		max-width: 75ch;
		margin: 0 0 12px;
		color: var(--color-ink-2);
		line-height: 1.7;
	}
	.doc-section a {
		color: var(--color-accent-strong);
	}
	.doc-section ul {
		display: grid;
		gap: 7px;
		max-width: 75ch;
		margin: 0 0 12px;
		padding-left: 20px;
		color: var(--color-ink-2);
		line-height: 1.7;
		list-style: disc;
	}
	.steps {
		display: grid;
		gap: 0;
		max-width: 780px;
		margin: 24px 0;
		padding: 0;
		list-style: none;
	}
	.steps li {
		display: flex;
		gap: 16px;
		padding: 16px 0;
		border-bottom: 1px solid var(--color-rule);
	}
	.step-num {
		display: grid;
		width: 27px;
		height: 27px;
		flex: 0 0 auto;
		place-items: center;
		border: 1px solid var(--color-rule);
		border-radius: 50%;
		color: var(--color-ink-2);
		font: 12px var(--font-mono);
	}
	.steps h3 {
		margin: 0 0 5px;
		font-size: 16px;
	}
	.steps p {
		margin: 0;
		color: var(--color-ink-2);
		line-height: 1.6;
	}
	.primary-link,
	.text-link {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		color: var(--color-ink);
		text-decoration: none;
	}
	.primary-link {
		width: fit-content;
		padding: 10px 14px;
		border: 1px solid var(--color-rule);
		border-radius: 9px;
		background: var(--color-surface);
		font-weight: 650;
	}
	.primary-link:hover {
		border-color: var(--color-accent);
	}
	.text-link {
		font-weight: 650;
	}
</style>
