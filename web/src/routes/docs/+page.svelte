<script lang="ts">
	import { resolve } from '$app/paths';
	import DocsShell from '#lib/docs/DocsShell.svelte';
	import { EDITOR_GUIDES } from '#lib/docs/hackatime-guides.ts';

	const toc = [
		{ id: 'quick-start', label: 'Quick start', level: 2 },
		{ id: 'editor-guides', label: 'Editor guides', level: 2 },
		{ id: 'how-counting-works', label: 'How counting works', level: 2 },
		{ id: 'hack-club-documentation', label: 'Hack Club documentation', level: 2 },
		{ id: 'source-and-license', label: 'Source and license', level: 2 }
	];
	const markdown = `# Logbook documentation\n\nInstall Logbook once, connect your editor, and keep a clear record of your coding work.\n\n## Quick start\n1. Install the agent from Settings → Computers.\n2. Pick an editor guide from the Editors navigation.\n3. Open a project and code; then check Home or Projects.\n\n## Editor guides\nStep-by-step setup for ${EDITOR_GUIDES.length} editors.\n\n## How counting works\nThe agent records editor activity and groups it by project, language, operating system, and editor. AI-only minutes are tracked separately and do not earn credited time by themselves. During an active AI-agent run, qualifying human input must happen in that same minute for the minute to count. Logbook applies its published rules and explains cuts on a submission review page.\n\n## Hack Club documentation\nHack Club documentation portal: https://docs.hackclub.com\n\n## Editor instructions and attribution\nLogbook adapts the open-source Hackatime editor docs under the MIT license.`;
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
				Logbook runs a small background agent on your computer. Your WakaTime-compatible editor
				plugin sends coding activity to that agent, which securely forwards it to your Logbook
				account. You can also link Hackatime in Settings to import its activity history; project
				totals combine imported history and activity tracked by Logbook, with duplicate heartbeats
				counted once.
			</p>
			<ol class="steps">
				<li>
					<span class="step-num">1</span>
					<div>
						<h3>Install the agent</h3>
						<p>
							Open <a href={resolve('/settings') + '#devices'}>Settings → Computers</a>, choose your
							operating system, and run the install command.
						</p>
					</div>
				</li>
				<li>
					<span class="step-num">2</span>
					<div>
						<h3>Set up your editor</h3>
						<p>
							Choose your editor from the navigation. Each page walks through its plugin setup with
							the original screenshots.
						</p>
					</div>
				</li>
				<li>
					<span class="step-num">3</span>
					<div>
						<h3>Start coding</h3>
						<p>
							Restart your editor, open a project, and work as usual. Your dashboard updates as
							activity arrives.
						</p>
					</div>
				</li>
			</ol>
			<a class="primary-link" href={resolve('/settings') + '#devices'}>
				Get my install command <span aria-hidden="true">↗</span>
			</a>
		</section>

		<section id="editor-guides" class="doc-section">
			<h2>Editor guides</h2>
			<p>
				Step-by-step setup for {EDITOR_GUIDES.length} editors. Open Editors in the left navigation to
				pick yours.
			</p>
			<a class="text-link" href="/docs/editors/vs-code">Start with VS Code →</a>
		</section>

		<section id="how-counting-works" class="doc-section">
			<h2>How counting works</h2>
			<p>
				The agent records editor activity while you work. It separates human and AI-assisted
				activity when the incoming data identifies it, and groups time by project, language,
				operating system, and editor. AI-only minutes are tracked separately and do not earn
				credited time by themselves; during an active AI-agent run, qualifying human input must
				happen in that same minute for the minute to count.
			</p>
			<p>
				Time is not counted just because an editor window is open. The agent and editor plugin both
				need to be connected, and the project needs to receive activity. Logbook applies its
				published crediting rules and explains any cuts on a submission’s review page.
			</p>
		</section>

		<section id="hack-club-documentation" class="doc-section">
			<h2>Hack Club documentation</h2>
			<p>
				Open the <a href="https://docs.hackclub.com" target="_blank" rel="noreferrer">
					Hack Club documentation portal ↗
				</a> for organization-wide guides. It may ask you to sign in with your Hack Club account.
			</p>
		</section>

		<section id="source-and-license" class="doc-section">
			<h2>Editor instructions and attribution</h2>
			<p>
				Logbook adapts Hackatime’s open-source editor setup guides, including their screenshots.
				Original instructions and assets are available in the <a
					href="https://github.com/hackclub/hackatime/tree/bc3ba238b8f88769432e69bc630966d166a2609a/docs/editors"
					target="_blank"
					rel="noreferrer"
				>
					Hackatime documentation source
				</a>.
			</p>
			<p>
				<a href="/hackatime-docs/LICENSE" target="_blank">MIT license</a>. Where an upstream step is
				specific to Hackatime accounts, use the Logbook install instructions on that editor page.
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
		color: var(--color-ink-2);
		line-height: 1.7;
	}
	.doc-section a {
		color: var(--color-accent-strong);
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
