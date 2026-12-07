<script lang="ts">
	import { page } from '$app/state';
	import { app } from '#lib/app.svelte.ts';
	import { REPO_URL, RULES_URL } from '#lib/links.ts';

	const errors: Record<string, string> = {
		invalid_state: 'That sign-in took too long or was interrupted. Please try again.',
		access_denied: 'Sign-in was cancelled.',
		failed: 'Hack Club sign-in didn’t work this time. Please try again.'
	};
	const authError = $derived(errors[page.url.searchParams.get('auth_error') ?? ''] ?? null);
	const features = [
		{
			icon: '◷',
			title: 'Automatic time tracking',
			body: 'The Logbook agent records your work in the background, so you can focus on building instead of starting a timer.'
		},
		{
			icon: '⌘',
			title: 'Human and AI time',
			body: 'See human-counted and AI-assisted minutes separately, with an explanation for how each minute was credited.'
		},
		{
			icon: '◫',
			title: 'Project and language stats',
			body: 'Explore time by project, language, editor, operating system, and the work you did each day.'
		},
		{
			icon: '↗',
			title: 'A record you can inspect',
			body: 'Review counted minutes and see why idle time or unsupported activity was left out.'
		},
		{
			icon: '↔',
			title: 'Bring your Hackatime history',
			body: 'Link Hackatime to import editor history. Keep using the WakaTime-compatible plugins you already have.'
		},
		{
			icon: '◎',
			title: 'Private by design',
			body: 'Your source code, prompts, and keystrokes stay on your computer. Logbook stores the activity metadata needed for your time record.'
		}
	];

	const editors = [
		{ name: 'VS Code', icon: 'vs-code-128.png' },
		{ name: 'JetBrains', icon: 'jetbrains-128.png' },
		{ name: 'Vim', icon: 'vim-128.png' },
		{ name: 'Neovim', icon: 'neovim-128.png' },
		{ name: 'Sublime Text', icon: 'sublime-text-128.png' },
		{ name: 'Cursor', icon: 'cursor-128.png' },
		{ name: 'Zed', icon: 'zed-128.png' },
		{ name: 'Godot', icon: 'godot-128.png' },
		{ name: 'Terminal', icon: 'terminal-128.png' }
	];

	const steps = [
		{
			number: '01',
			title: 'Sign in',
			body: 'Use your Hack Club account to open your personal Logbook.'
		},
		{
			number: '02',
			title: 'Install the agent',
			body: 'Get an install command for this computer from Settings. The agent runs quietly in the background.'
		},
		{
			number: '03',
			title: 'Build and review',
			body: 'Use your editor and AI tools as usual. Logbook adds your time and the reason behind it to your dashboard.'
		}
	];

	const faqs = [
		{
			question: 'Does Logbook send my code or prompts?',
			answer:
				'No. Source code, prompts, and keystrokes stay on your computer. Logbook receives activity metadata such as project, language, file name, and counted minutes so it can build your time record.'
		},
		{
			question: 'Can I keep using Hackatime?',
			answer:
				'Yes. Link your Hackatime account in Settings to import past editor activity. Your existing WakaTime-compatible plugins can keep sending heartbeats to Hackatime.'
		},
		{
			question: 'How does Logbook count AI-assisted work?',
			answer:
				'Logbook separates human-counted time from AI-assisted time. The dashboard shows the credited minutes and the evidence used to count them.'
		},
		{
			question: 'Is Logbook free and open source?',
			answer:
				'Yes. Logbook is free to use, and its source code is available under the AGPLv3 license.'
		}
	];
</script>

<svelte:head>
	<title>Logbook — the open-source coding time tracker</title>
	<meta
		name="description"
		content="Logbook records coding time with or without AI, breaks it down by project and language, and shows why each minute counted."
	/>
</svelte:head>

<div class="landing">
	<section class="hero" aria-labelledby="hero-title">
		<div class="hero-copy">
			<p class="eyebrow lbl">BETTER LATE THAN NEVER</p>
			<h1 id="hero-title">Count the hours you actually worked.</h1>
			<p class="lede">
				Logbook keeps track of the time you spend building, with or without AI. See your projects,
				languages, and coding history, with a reason behind every counted minute.
			</p>
			{#if authError}<p class="err" role="alert">{authError}</p>{/if}
			<div class="hero-actions">
				<button class="cta primary" type="button" onclick={() => app.signIn()}>
					Start tracking <span aria-hidden="true">→</span>
				</button>
				<a class="cta secondary" href="/docs">See what Logbook does</a>
			</div>
			<div class="hero-facts" aria-label="About Logbook">
				<div><strong>Every minute</strong><span>comes with a reason</span></div>
				<div><strong>Your history</strong><span>stays yours to inspect</span></div>
			</div>
		</div>

		<figure class="dashboard-preview" aria-labelledby="preview-caption">
			<div class="window-bar" aria-hidden="true">
				<span></span><span></span><span></span>
				<div class="window-address">logbook · your coding time</div>
			</div>
			<div class="preview-app">
				<aside class="preview-sidebar" aria-hidden="true">
					<div class="preview-brand"><b>LB</b><span>LOGBOOK</span></div>
					<div class="preview-nav active">⌂ <span>Home</span></div>
					<div class="preview-nav">▦ <span>Projects</span></div>
					<div class="preview-nav">◷ <span>History</span></div>
					<div class="preview-nav">⚙ <span>Settings</span></div>
				</aside>
				<div class="preview-main" aria-hidden="true">
					<div class="preview-heading">
						<div>
							<span class="preview-kicker">YOUR CODING ACTIVITY</span>
							<h2>Keep track of your coding time</h2>
							<p>Project by project. Minute by minute.</p>
						</div>
						<div class="preview-total"><span>TOTAL TIME</span><b>18h 42m</b></div>
					</div>
					<div class="preview-stats">
						<div><span>TOP PROJECT</span><b>website</b></div>
						<div><span>TOP LANGUAGE</span><b>TypeScript</b></div>
						<div>
							<span>TOP EDITOR</span><b class="preview-editor">
								<img src="/hackatime-docs/public/images/editor-icons/vs-code-128.png" alt="" />VS
								Code
							</b>
						</div>
						<div><span>AI TIME</span><b>3h 16m</b></div>
					</div>
					<div class="preview-panels">
						<div class="mini-panel project-panel">
							<strong>Project durations</strong>
							<div class="project-bar">
								<span>website</span><i><b style="width: 92%"></b></i><em>7h 20m</em>
							</div>
							<div class="project-bar">
								<span>logbook</span><i><b style="width: 64%"></b></i><em>5h 08m</em>
							</div>
							<div class="project-bar">
								<span>playground</span><i><b style="width: 39%"></b></i><em>3h 12m</em>
							</div>
							<div class="project-bar">
								<span>other</span><i><b style="width: 23%"></b></i><em>2h 02m</em>
							</div>
						</div>
						<div class="mini-panel languages-panel">
							<strong>Languages</strong>
							<div class="language-graph"><i></i><i></i><i></i><i></i><i></i></div>
							<div class="language-key">
								<span>● TypeScript <b>8h 12m</b></span><span>● CSS <b>5h 04m</b></span><span>
									● HTML <b>3h 10m</b>
								</span><span>● Other <b>2h 16m</b></span>
							</div>
						</div>
					</div>
				</div>
			</div>
			<figcaption id="preview-caption">
				A sample Logbook dashboard with project, language, and editor breakdowns.
			</figcaption>
		</figure>
	</section>

	<section id="philosophy" class="ownership full-band alternate" aria-labelledby="ownership-title">
		<div class="ownership-inner">
			<div class="section-intro">
				<p class="eyebrow lbl">YOUR WORK. YOUR HISTORY.</p>
				<h2 id="ownership-title">Your coding data should belong to you.</h2>
				<p>
					Logbook gives you a clear record of your coding time and lets you understand how that
					record was made.
				</p>
			</div>
			<div class="ownership-cards">
				<article class="ownership-card">
					<span class="mini-icon" aria-hidden="true">↗</span>
					<h3>Open source, end to end</h3>
					<p>Read the code, contribute improvements, or run your own Logbook instance.</p>
					<a href={REPO_URL} rel="external">Explore the source <span aria-hidden="true">↗</span></a>
				</article>
				<article class="ownership-card">
					<span class="mini-icon" aria-hidden="true">◎</span>
					<h3>Private by design</h3>
					<p>
						Your code and prompts stay on your computer. Logbook records activity metadata, not what
						you write.
					</p>
					<a href={RULES_URL} rel="external">
						See how counting works <span aria-hidden="true">↗</span>
					</a>
				</article>
			</div>
		</div>
	</section>

	<section
		id="features"
		class="section capabilities full-band"
		aria-labelledby="capabilities-title"
	>
		<div class="section-inner">
			<div class="section-intro centered">
				<p class="eyebrow lbl">MADE FOR HOW YOU BUILD</p>
				<h2 id="capabilities-title">Everything you need. Nothing you don’t.</h2>
				<p>Useful detail about your work, without getting in the way of it.</p>
			</div>
			<div class="feature-grid">
				{#each features as feature (feature.title)}
					<article class="feature-card">
						<span class="feature-icon" aria-hidden="true">{feature.icon}</span>
						<h3>{feature.title}</h3>
						<p>{feature.body}</p>
					</article>
				{/each}
			</div>
		</div>
	</section>

	<section id="integrations" class="editor-band full-band alternate" aria-labelledby="editor-title">
		<div class="editor-inner">
			<div class="editor-copy">
				<p class="eyebrow lbl">YOUR TOOLS, YOUR WORKFLOW</p>
				<h2 id="editor-title">Works where you work.</h2>
				<p>
					Use your editor, terminal, and AI coding tools as usual. The Logbook agent records
					activity from your computer; link Hackatime to bring in your earlier editor history.
				</p>
			</div>
			<div class="editor-grid" aria-label="Example editors and development tools">
				{#each editors as editor (editor.name)}
					<div class="editor-item">
						<span>
							<img
								src={`/hackatime-docs/public/images/editor-icons/${editor.icon}`}
								alt=""
								loading="lazy"
							/>
						</span>
						<small>{editor.name}</small>
					</div>
				{/each}
			</div>
		</div>
	</section>

	<section id="setup" class="section setup full-band" aria-labelledby="setup-title">
		<div class="section-inner">
			<div class="section-intro centered">
				<p class="eyebrow lbl">A SIMPLE SETUP</p>
				<h2 id="setup-title">Start tracking your code.</h2>
				<p>Get Logbook running on your computer in three steps.</p>
			</div>
			<div class="steps">
				{#each steps as step (step.number)}
					<article class="step">
						<span class="step-number">{step.number}</span>
						<h3>{step.title}</h3>
						<p>{step.body}</p>
					</article>
				{/each}
			</div>
		</div>
	</section>

	<section id="faq" class="section faq full-band alternate" aria-labelledby="faq-title">
		<div class="section-inner">
			<div class="section-intro">
				<p class="eyebrow lbl">GOOD QUESTIONS</p>
				<h2 id="faq-title">Frequently asked questions.</h2>
			</div>
			<div class="faq-grid">
				{#each faqs as faq (faq.question)}
					<details>
						<summary>{faq.question}<span aria-hidden="true">＋</span></summary>
						<p>{faq.answer}</p>
					</details>
				{/each}
			</div>
		</div>
	</section>

	<section class="closing full-band" aria-labelledby="closing-title">
		<div class="closing-inner">
			<h2 id="closing-title">Start tracking your code.</h2>
			<p>Join Logbook to see where your time goes, and how every minute was counted.</p>
			<button class="cta closing-cta" type="button" onclick={() => app.signIn()}>
				Create your Logbook <span aria-hidden="true">→</span>
			</button>
			<small>Free to use · Open source under AGPLv3</small>
		</div>
	</section>

	<footer class="foot full-band" aria-label="Footer">
		<div class="foot-inner">
			<div class="foot-about">
				<a class="mark" href="/">LOGBOOK</a>
				<p>A clear record of coding time, with or without AI.</p>
			</div>
			<div class="foot-group">
				<strong>PRODUCT</strong><a href="/docs">Documentation</a><a href="#features">Features</a><a
					href={RULES_URL}
					rel="external"
				>
					Counting rules
				</a>
			</div>
			<div class="foot-group">
				<strong>COMMUNITY</strong><a href={REPO_URL} rel="external">GitHub</a><a
					href={REPO_URL + '/issues'}
					rel="external"
				>
					Contribute
				</a>
			</div>
			<div class="foot-group">
				<strong>ACCOUNT</strong><button type="button" onclick={() => app.signIn()}>
					Sign in
				</button><a href="#setup">Get started</a>
			</div>
		</div>
		<div class="foot-legal">
			<span>Logbook · AGPLv3</span><span>Built for people who make things.</span>
		</div>
	</footer>
</div>

<style>
	.landing {
		--landing-ground: var(--dash-ground);
		--landing-surface: var(--dash-surface);
		--landing-raised: var(--dash-raised);
		--landing-text: var(--dash-text);
		--landing-muted: var(--dash-muted);
		--landing-faint: var(--dash-faint);
		--landing-rule: var(--dash-border);
		--landing-accent: var(--dash-accent);
		width: 100%;
		max-width: 1320px;
		margin: 0 auto;
		color: var(--landing-text);
	}
	.landing * {
		box-sizing: border-box;
	}
	.landing h1,
	.landing h2,
	.landing h3,
	.landing p {
		margin-top: 0;
	}
	#philosophy,
	#features,
	#integrations,
	#setup,
	#faq {
		scroll-margin-top: 90px;
	}
	.full-band {
		width: 100vw;
		margin-inline: calc(50% - 50vw);
		padding-inline: max(28px, calc((100vw - 1320px) / 2));
	}
	.hero {
		display: grid;
		justify-items: center;
		padding: clamp(64px, 7.2vw, 100px) 0 0;
		text-align: center;
	}
	.hero-copy {
		display: grid;
		justify-items: center;
		width: min(100%, 950px);
	}
	.eyebrow {
		margin-bottom: 17px;
		color: var(--color-accent);
		letter-spacing: 0.07em;
	}
	.hero h1 {
		max-width: 18ch;
		margin-bottom: 20px;
		font-size: clamp(46px, 6.2vw, 82px);
		font-weight: 760;
		line-height: 1.02;
		letter-spacing: -0.055em;
		text-wrap: balance;
	}
	.lede {
		max-width: 78ch;
		margin-bottom: 28px;
		color: var(--landing-muted);
		font-size: clamp(17px, 1.8vw, 21px);
		line-height: 1.55;
		text-wrap: balance;
	}
	.hero-actions {
		display: flex;
		justify-content: center;
		flex-wrap: wrap;
		gap: 12px;
	}
	.cta {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 12px;
		min-height: 54px;
		padding: 0 24px;
		border: 1px solid transparent;
		border-radius: 12px;
		font: inherit;
		font-size: 16px;
		font-weight: 700;
		text-decoration: none;
		cursor: pointer;
		transition:
			transform 150ms ease,
			border-color 150ms ease,
			background 150ms ease;
	}
	.cta:hover {
		transform: translateY(-1px);
	}
	.cta span {
		font-size: 20px;
		line-height: 1;
	}
	.primary {
		background: var(--landing-accent);
		color: var(--color-accent-contrast);
	}
	.primary:hover {
		filter: brightness(1.05);
	}
	.secondary {
		border-color: var(--landing-rule);
		background: var(--landing-surface);
		color: var(--landing-text);
	}
	.secondary:hover {
		border-color: var(--landing-accent);
	}
	.err {
		width: fit-content;
		margin: 0 0 16px;
		border-left: 2px solid var(--landing-accent);
		padding: 7px 12px;
		color: var(--landing-text);
		text-align: left;
	}
	.hero-facts {
		display: flex;
		justify-content: center;
		gap: clamp(30px, 5vw, 72px);
		margin: 42px 0 58px;
	}
	.hero-facts div {
		display: grid;
		gap: 3px;
	}
	.hero-facts strong {
		font-size: clamp(19px, 2vw, 25px);
		letter-spacing: -0.025em;
	}
	.hero-facts span {
		color: var(--landing-muted);
		font-size: 14px;
	}
	.dashboard-preview {
		width: min(100%, 1080px);
		margin: 0;
		overflow: hidden;
		border: 1px solid var(--landing-rule);
		border-radius: 14px 14px 0 0;
		background: var(--landing-surface);
		box-shadow: 0 24px 80px #00000022;
		text-align: left;
	}
	.window-bar {
		display: flex;
		align-items: center;
		gap: 8px;
		height: 42px;
		padding: 0 18px;
		border-bottom: 1px solid var(--landing-rule);
		background: var(--landing-raised);
	}
	.window-bar > span {
		width: 10px;
		height: 10px;
		border-radius: 50%;
		background: var(--landing-accent);
		opacity: 0.9;
	}
	.window-bar > span:nth-child(2) {
		opacity: 0.65;
	}
	.window-bar > span:nth-child(3) {
		opacity: 0.42;
	}
	.window-address {
		width: min(44%, 360px);
		margin: 0 auto;
		border: 1px solid var(--landing-rule);
		border-radius: 6px;
		padding: 4px 12px;
		color: var(--landing-faint);
		font: 10px var(--font-mono);
		text-align: center;
	}
	.preview-app {
		display: grid;
		grid-template-columns: 156px minmax(0, 1fr);
		min-height: 410px;
	}
	.preview-sidebar {
		display: grid;
		align-content: start;
		gap: 5px;
		padding: 20px 12px;
		border-right: 1px solid var(--landing-rule);
		background: color-mix(in srgb, var(--landing-ground) 64%, var(--landing-surface));
	}
	.preview-brand {
		display: flex;
		align-items: center;
		gap: 8px;
		margin: 0 0 18px;
		padding: 0 8px;
		color: var(--landing-text);
		font-size: 10px;
		letter-spacing: 0.1em;
	}
	.preview-brand b {
		display: grid;
		place-items: center;
		width: 25px;
		height: 25px;
		border-radius: 7px;
		background: var(--landing-accent);
		color: var(--color-accent-contrast);
		font-size: 11px;
	}
	.preview-nav {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 9px;
		border-radius: 7px;
		color: var(--landing-muted);
		font-size: 11px;
	}
	.preview-nav.active {
		background: var(--landing-accent);
		color: var(--color-accent-contrast);
		font-weight: 700;
	}
	.preview-main {
		min-width: 0;
		padding: 24px;
	}
	.preview-heading {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 20px;
		margin-bottom: 18px;
	}
	.preview-kicker,
	.preview-total span,
	.preview-stats span {
		color: var(--landing-faint);
		font: 9px var(--font-mono);
		letter-spacing: 0.06em;
	}
	.preview-heading h2 {
		margin: 6px 0 4px;
		font-size: clamp(18px, 2vw, 27px);
		letter-spacing: -0.035em;
	}
	.preview-heading p {
		margin: 0;
		color: var(--landing-muted);
		font-size: 11px;
	}
	.preview-total {
		display: grid;
		gap: 5px;
		flex: none;
		padding: 9px 12px;
		border: 1px solid var(--landing-rule);
		border-radius: 8px;
		background: var(--landing-raised);
	}
	.preview-total b {
		font-size: 20px;
	}
	.preview-stats {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 8px;
		margin-bottom: 12px;
	}
	.preview-stats > div {
		display: grid;
		gap: 8px;
		min-width: 0;
		padding: 12px;
		border: 1px solid var(--landing-rule);
		border-radius: 8px;
		background: var(--landing-raised);
	}
	.preview-stats b {
		overflow: hidden;
		font-size: 14px;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.preview-stats .preview-editor {
		display: flex;
		align-items: center;
		gap: 7px;
	}
	.preview-editor img {
		width: 18px;
		height: 18px;
		object-fit: contain;
	}
	.preview-panels {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 12px;
	}
	.mini-panel {
		min-width: 0;
		min-height: 210px;
		padding: 15px;
		border: 1px solid var(--landing-rule);
		border-radius: 8px;
		background: var(--landing-raised);
	}
	.mini-panel > strong {
		display: block;
		margin-bottom: 18px;
		font-size: 12px;
	}
	.project-bar {
		display: grid;
		grid-template-columns: minmax(52px, 0.7fr) minmax(55px, 2fr) auto;
		align-items: center;
		gap: 8px;
		margin: 13px 0;
		color: var(--landing-muted);
		font-size: 9px;
	}
	.project-bar i {
		height: 6px;
		overflow: hidden;
		border-radius: 99px;
		background: color-mix(in srgb, var(--landing-text) 9%, transparent);
	}
	.project-bar i b {
		display: block;
		height: 100%;
		border-radius: inherit;
		background: var(--landing-accent);
	}
	.project-bar em {
		color: var(--landing-text);
		font: 9px var(--font-mono);
		font-style: normal;
	}
	.language-graph {
		display: flex;
		gap: 4px;
		height: 12px;
		overflow: hidden;
		margin-bottom: 17px;
		border-radius: 99px;
	}
	.language-graph i {
		background: var(--landing-accent);
	}
	.language-graph i:nth-child(1) {
		width: 43%;
	}
	.language-graph i:nth-child(2) {
		width: 29%;
		opacity: 0.74;
	}
	.language-graph i:nth-child(3) {
		width: 16%;
		opacity: 0.52;
	}
	.language-graph i:nth-child(4) {
		flex: 1;
		opacity: 0.3;
	}
	.language-key {
		display: grid;
		gap: 10px;
		color: var(--landing-muted);
		font-size: 10px;
	}
	.language-key span {
		display: flex;
		justify-content: space-between;
		gap: 8px;
	}
	.language-key span:first-child {
		color: var(--landing-accent);
	}
	.language-key b {
		color: var(--landing-faint);
		font: 9px var(--font-mono);
	}
	.dashboard-preview figcaption {
		padding: 10px 15px;
		border-top: 1px solid var(--landing-rule);
		color: var(--landing-faint);
		font-size: 11px;
	}
	.full-band {
		padding-top: clamp(68px, 7vw, 96px);
		padding-bottom: clamp(68px, 7vw, 96px);
	}
	.alternate {
		background: var(--landing-surface);
	}
	.ownership {
		margin-top: 0;
	}
	.ownership-inner,
	.section-inner,
	.editor-inner,
	.closing-inner,
	.foot-inner,
	.foot-legal {
		width: min(100%, 1320px);
		margin-inline: auto;
	}
	.ownership-inner {
		display: grid;
		grid-template-columns: minmax(0, 0.9fr) minmax(0, 1.1fr);
		align-items: center;
		gap: clamp(36px, 7vw, 100px);
	}
	.section-intro {
		display: grid;
		justify-items: start;
		gap: 12px;
		margin-bottom: 30px;
	}
	.section-intro .eyebrow,
	.editor-copy .eyebrow {
		margin-bottom: 0;
	}
	.section-intro h2,
	.editor-copy h2 {
		max-width: 22ch;
		margin-bottom: 0;
		font-size: clamp(32px, 4.1vw, 50px);
		font-weight: 720;
		line-height: 1.08;
		letter-spacing: -0.045em;
		text-wrap: balance;
	}
	.section-intro > p:last-child,
	.editor-copy > p:last-child {
		max-width: 60ch;
		margin-bottom: 0;
		color: var(--landing-muted);
		font-size: clamp(16px, 1.6vw, 19px);
		line-height: 1.55;
	}
	.ownership .section-intro {
		margin: 0;
	}
	.ownership-cards {
		display: grid;
		gap: 14px;
	}
	.ownership-card {
		display: grid;
		grid-template-columns: 42px minmax(0, 1fr);
		align-items: start;
		column-gap: 15px;
		padding: 22px 24px;
		border: 1px solid var(--landing-rule);
		border-radius: 12px;
		background: var(--landing-ground);
	}
	.mini-icon {
		display: grid;
		grid-row: span 3;
		place-items: center;
		width: 38px;
		height: 38px;
		border-radius: 9px;
		background: var(--landing-accent);
		color: var(--color-accent-contrast);
		font-size: 19px;
	}
	.ownership-card h3 {
		margin: 1px 0 7px;
		font-size: 19px;
	}
	.ownership-card p {
		margin: 0 0 13px;
		color: var(--landing-muted);
		line-height: 1.5;
	}
	.ownership-card a {
		color: var(--landing-text);
		font-size: 14px;
		font-weight: 650;
		text-underline-offset: 4px;
	}
	.capabilities {
		background: var(--landing-ground);
	}
	.centered {
		justify-items: center;
		text-align: center;
	}
	.centered h2 {
		max-width: 25ch;
	}
	.feature-grid {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 22px;
	}
	.feature-card {
		display: grid;
		align-content: start;
		justify-items: start;
		min-height: 220px;
		padding: 28px 26px;
		border: 1px solid var(--landing-rule);
		border-radius: 10px;
		background: var(--landing-surface);
	}
	.feature-icon {
		display: grid;
		place-items: center;
		width: 36px;
		height: 36px;
		margin-bottom: 22px;
		border-radius: 8px;
		background: var(--landing-accent);
		color: var(--color-accent-contrast);
		font-size: 20px;
	}
	.feature-card h3 {
		margin: 0 0 10px;
		font-size: 19px;
		font-weight: 700;
		line-height: 1.25;
	}
	.feature-card p {
		max-width: 42ch;
		margin: 0;
		color: var(--landing-muted);
		line-height: 1.55;
	}
	.editor-inner {
		display: grid;
		justify-items: center;
		gap: 42px;
	}
	.editor-copy {
		display: grid;
		justify-items: center;
		gap: 13px;
		max-width: 820px;
		text-align: center;
	}
	.editor-copy h2 {
		max-width: unset;
	}
	.editor-grid {
		display: flex;
		justify-content: center;
		flex-wrap: wrap;
		gap: 28px 44px;
		max-width: 850px;
	}
	.editor-item {
		display: grid;
		justify-items: center;
		gap: 9px;
		width: 86px;
		color: var(--landing-muted);
		text-align: center;
	}
	.editor-item > span {
		display: grid;
		place-items: center;
		width: 64px;
		height: 64px;
		border: 1px solid var(--landing-rule);
		border-radius: 13px;
		background: var(--landing-ground);
	}
	.editor-item img {
		width: 38px;
		height: 38px;
		object-fit: contain;
	}
	.editor-item small {
		font-size: 13px;
	}
	.setup {
		background: var(--landing-ground);
	}
	.steps {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		margin-top: 40px;
	}
	.step {
		display: grid;
		align-content: start;
		gap: 14px;
		min-height: 175px;
		padding: 0 25px;
		border-left: 1px solid var(--landing-rule);
	}
	.step:first-child {
		padding-left: 0;
		border-left: 0;
	}
	.step:last-child {
		padding-right: 0;
	}
	.step-number {
		color: var(--landing-accent);
		font: 700 15px var(--font-mono);
	}
	.step h3 {
		margin: 0;
		font-size: 20px;
	}
	.step p {
		max-width: 42ch;
		margin: 0;
		color: var(--landing-muted);
		line-height: 1.6;
	}
	.faq {
		background: var(--landing-surface);
	}
	.faq-grid {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		column-gap: 44px;
	}
	.faq-grid details {
		border-top: 1px solid var(--landing-rule);
	}
	.faq-grid details:nth-last-child(-n + 2) {
		border-bottom: 1px solid var(--landing-rule);
	}
	.faq-grid summary {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 16px;
		padding: 18px 0;
		color: var(--landing-text);
		cursor: pointer;
		list-style: none;
		font-size: 17px;
		font-weight: 700;
	}
	.faq-grid summary::-webkit-details-marker {
		display: none;
	}
	.faq-grid summary span {
		color: var(--landing-accent);
		font-size: 20px;
		transition: transform 150ms ease;
	}
	.faq-grid details[open] summary span {
		transform: rotate(45deg);
	}
	.faq-grid details p {
		max-width: 60ch;
		margin: 0;
		padding: 0 24px 18px 0;
		color: var(--landing-muted);
		line-height: 1.6;
	}
	.closing {
		background: var(--landing-accent);
		color: var(--color-accent-contrast);
		text-align: center;
	}
	.closing-inner {
		display: grid;
		justify-items: center;
		gap: 14px;
	}
	.closing h2 {
		margin: 0;
		font-size: clamp(36px, 4.5vw, 54px);
		font-weight: 760;
		letter-spacing: -0.045em;
	}
	.closing p {
		max-width: 70ch;
		margin: 0 0 20px;
		font-size: clamp(17px, 1.8vw, 21px);
		line-height: 1.5;
	}
	.closing-cta {
		background: var(--landing-ground);
		color: var(--landing-accent);
	}
	.closing-cta:hover {
		filter: brightness(1.12);
	}
	.closing small {
		margin-top: 7px;
		font-size: 13px;
	}
	.foot {
		background: color-mix(in srgb, var(--landing-surface) 70%, var(--landing-ground));
		color: var(--landing-muted);
	}
	.foot-inner {
		display: grid;
		grid-template-columns: 1.2fr repeat(3, 1fr);
		gap: 30px;
		padding: 6px 0 32px;
	}
	.mark {
		display: inline-block;
		margin-bottom: 14px;
		color: var(--landing-text);
		font-size: 20px;
		font-weight: 760;
		letter-spacing: -0.02em;
		text-decoration: none;
	}
	.foot-about p {
		max-width: 28ch;
		margin: 0;
		line-height: 1.55;
	}
	.foot-group {
		display: grid;
		align-content: start;
		justify-items: start;
		gap: 12px;
	}
	.foot-group strong {
		margin-bottom: 4px;
		color: var(--landing-faint);
		font-size: 12px;
		letter-spacing: 0.08em;
	}
	.foot-group a,
	.foot-group button {
		padding: 0;
		border: 0;
		background: none;
		color: var(--landing-muted);
		font: inherit;
		text-decoration: none;
		cursor: pointer;
	}
	.foot-group a:hover,
	.foot-group button:hover {
		color: var(--landing-text);
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	.foot-legal {
		display: flex;
		justify-content: space-between;
		gap: 18px;
		padding-top: 18px;
		border-top: 1px solid var(--landing-rule);
		color: var(--landing-faint);
		font-size: 12px;
	}
	@media (max-width: 860px) {
		.preview-app {
			grid-template-columns: 112px minmax(0, 1fr);
		}
		.preview-sidebar {
			padding-inline: 8px;
		}
		.preview-nav {
			padding-inline: 7px;
		}
		.preview-main {
			padding: 18px;
		}
		.ownership-inner {
			grid-template-columns: 1fr;
			gap: 34px;
		}
		.editor-grid {
			gap: 24px;
		}
	}
	@media (max-width: 640px) {
		.full-band {
			padding-inline: 18px;
			padding-top: 54px;
			padding-bottom: 54px;
		}
		.hero {
			padding-top: 52px;
		}
		.hero h1 {
			font-size: clamp(42px, 12vw, 62px);
		}
		.lede {
			font-size: 16px;
		}
		.hero-facts {
			gap: 24px;
			margin: 32px 0 40px;
		}
		.hero-facts strong {
			font-size: 17px;
		}
		.hero-facts span {
			max-width: 140px;
			font-size: 12px;
		}
		.dashboard-preview {
			width: calc(100% + 36px);
			border-right: 0;
			border-left: 0;
			border-radius: 12px 12px 0 0;
		}
		.preview-app {
			grid-template-columns: 1fr;
		}
		.preview-sidebar {
			display: none;
		}
		.preview-main {
			padding: 14px;
		}
		.preview-heading {
			align-items: flex-start;
		}
		.preview-total {
			padding: 7px 8px;
		}
		.preview-total b {
			font-size: 15px;
		}
		.preview-stats {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.preview-panels {
			grid-template-columns: 1fr;
		}
		.languages-panel {
			display: none;
		}
		.section-intro h2,
		.editor-copy h2 {
			font-size: 34px;
		}
		.feature-grid {
			grid-template-columns: 1fr;
			gap: 13px;
		}
		.feature-card {
			min-height: 0;
			padding: 23px;
		}
		.feature-icon {
			margin-bottom: 16px;
		}
		.editor-grid {
			gap: 22px 13px;
		}
		.editor-item {
			width: 76px;
		}
		.editor-item > span {
			width: 54px;
			height: 54px;
		}
		.steps {
			grid-template-columns: 1fr;
			gap: 0;
		}
		.step,
		.step:first-child,
		.step:last-child {
			min-height: 0;
			padding: 19px 0;
			border-top: 1px solid var(--landing-rule);
			border-left: 0;
		}
		.step:first-child {
			border-top: 0;
		}
		.faq-grid {
			grid-template-columns: 1fr;
		}
		.faq-grid details:nth-last-child(-n + 2) {
			border-bottom: 0;
		}
		.faq-grid details:last-child {
			border-bottom: 1px solid var(--landing-rule);
		}
		.foot-inner {
			grid-template-columns: repeat(2, minmax(0, 1fr));
			gap: 26px 16px;
		}
		.foot-legal {
			flex-direction: column;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.cta,
		.faq-grid summary span {
			transition: none;
		}
		.cta:hover {
			transform: none;
		}
	}
</style>
