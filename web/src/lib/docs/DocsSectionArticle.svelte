<script lang="ts">
	import DocsShell from './DocsShell.svelte';
	import Panel from '#lib/components/Panel.svelte';

	type DocLink = { label: string; href: string };
	type DocSection = {
		title: string;
		paragraphs?: string[];
		bullets?: string[];
		links?: DocLink[];
		subsections?: DocSection[];
		id?: string;
	};
	type DocPage = { title: string; eyebrow: string; intro: string; sections: DocSection[] };

	let { section = '' }: { section?: string } = $props();
	const pages: Record<string, DocPage> = {
		'getting-started': {
			title: 'Getting started',
			eyebrow: 'Getting started',
			intro:
				'Install Logbook, connect an editor, and see your first coding activity on the dashboard.',
			sections: [
				{
					title: 'Install the agent',
					paragraphs: [
						'Open Settings → Computers in Logbook and generate an install command for your operating system. Run it in PowerShell on Windows, or in a terminal on macOS and Linux.',
						'The agent runs in the background and connects compatible editor plugins to your Logbook account. Keep it running while you code.'
					]
				},
				{
					title: 'Connect an editor',
					paragraphs: [
						'Choose your editor from the Editors section in the left navigation. Follow the editor-specific steps and keep the WakaTime-compatible plugin enabled.',
						'If you already use Hackatime or WakaTime, the existing plugin can continue sending activity through the Logbook agent.'
					]
				},
				{
					title: 'Check your first session',
					paragraphs: [
						'Open a project, edit code, and give the agent a minute to receive activity. Then check Home or Projects.',
						'Leaving an editor open by itself does not count as coding time; the tracker needs actual editor activity.'
					]
				}
			]
		},
		configuration: {
			title: 'Configuration',
			eyebrow: 'Configuration',
			intro: 'Tune the agent and your Logbook account while keeping editor setup simple.',
			sections: [
				{
					title: 'Computers and the agent',
					paragraphs: [
						'Manage connected computers in Settings → Computers. Each computer receives its own setup command and can be revoked if you stop using it.',
						'The background agent provides the local endpoint used by compatible editor plugins. If you reinstall it, generate a fresh command from Settings.'
					]
				},
				{
					title: 'Projects and names',
					paragraphs: [
						'Logbook groups editor activity by the project information sent by the plugin. Open Projects to review activity and rename projects where the app offers that option.',
						'A project folder can appear under a different name when the editor reports a workspace or repository name.'
					]
				},
				{
					title: 'Import Hackatime history',
					paragraphs: [
						'Link Hackatime from Settings to import its heartbeat history in the background. Project details show the combined at-the-keyboard total and split it into time imported from Hackatime and time tracked by Logbook; duplicate heartbeats count once.',
						'Imported heartbeats do not identify which YSWS received a past submission. The review page shows your earlier Logbook submissions of the project to the same program, and only how many went to other programs; older submissions made elsewhere need to be supplied by that YSWS integration.'
					]
				},
				{
					title: 'AI-assisted coding',
					paragraphs: [
						'Logbook labels AI-assisted time when incoming activity includes an AI category. The editor plugin and agent determine which metadata is available.',
						'The dashboard can show AI activity separately from human activity. AI-only minutes are tracked, but do not earn credited time by themselves. While an AI agent is working, you need qualifying input during that same minute for it to count toward a submission.'
					]
				},
				{
					title: 'Privacy',
					paragraphs: [
						'Logbook tracks activity metadata such as project, language, editor, and duration. It is designed to record coding activity rather than the contents of your files.',
						'Disconnect or revoke a computer from Settings when you want that device to stop sending activity.'
					]
				}
			]
		},
		oauth: {
			title: 'OAuth',
			eyebrow: 'OAuth',
			intro:
				'Logbook uses Hack Club Auth for sign-in and lets you manage OAuth apps. This guide also brings together the docs for people reviewing submissions, running programs, and working on Fraud Squad.',
			sections: [
				{
					title: 'Sign in with Hack Club Auth',
					paragraphs: [
						'Logbook requests the identity details needed to create your account, including your email, name, and Slack ID when those scopes are enabled in the OAuth app. The Slack ID links a person to an approved Fraud Squad roster; having a Slack ID by itself grants no extra access.',
						'For local development, configure the backend callback URL shown in your environment settings. Keep your client secret on the backend and out of browser code.'
					]
				},
				{
					title: 'Manage OAuth apps',
					paragraphs: [
						'Open My OAuth Apps in the Logbook navigation to register apps, review apps connected to your account, or manage apps you own. Use the exact callback URL configured by the app when completing authorization.',
						'A new app starts unverified. It can request the profile scope first; a Logbook maker admin must verify it before users can grant the optional read scope. The app owner chooses these scopes at registration. Fraud Squad access uses a separate organization application and cannot be enabled by checking a scope during registration.',
						'The Hack Club Auth documentation covers the provider’s authorization flow and supported scopes.'
					],
					links: [
						{
							label: 'Hack Club Auth OAuth guide ↗',
							href: 'https://auth.hackclub.com/docs/oauth-guide'
						},
						{ label: 'OAuth quick reference ↗', href: 'https://auth.hackclub.com/docs/tldr' }
					]
				},
				{
					title: 'Slack profile information',
					paragraphs: [
						'Logbook can use the Slack ID returned during sign-in to show your Slack profile photo. If the photo does not appear, verify the OAuth app scopes and sign in again so the updated profile fields are returned.'
					]
				},
				{
					title: 'I review submissions',
					id: 'reviewers',
					paragraphs: [
						'You review hours for a program. Someone sent their hours with Logbook, and you got a review link, usually in your program’s Airtable. This guide shows you how to read that link and decide quickly and fairly.'
					],
					subsections: [
						{
							title: 'What the review page gives you',
							paragraphs: [
								'One page per submission brings together the counted hours, time at the keyboard, and one-third AI comparison; evidence showing whether the server recounted each minute from signed device logs; every cut and flag with its reason; a minute-by-minute view of each day with commits and AI sessions; the submitter’s earlier Logbook submissions of the same project to your program (dates, hours, status and decision, without submitter identity) and how many went to other programs; an Airtable-ready justification; and the approve, adjust, or reject decision when you are a program reviewer. Hackatime account and trust details stay private; Logbook checks eligibility on the server when a reviewer decides.'
							]
						},
						{
							title: 'The usual path',
							bullets: [
								'Open the review link. Reading does not need an account; deciding requires sign-in and reviewer access for the program.',
								'Read the hours, cuts, and flags.',
								'Check the signed evidence, earlier submissions, days, and AI sessions when something needs a closer look. Logbook rechecks eligibility on the server when you decide; it does not show the submitter’s Hackatime account or trust details.',
								'To confirm the submission is your applicant’s, enter their Logbook username or Slack ID under Submitter. You only learn yes or no, and each check is recorded.',
								'Approve, adjust, or reject the submission.',
								'Copy the justification into Airtable. For multiple submissions, work from the inbox.'
							]
						},
						{
							title: 'What Logbook decides',
							paragraphs: [
								'Logbook counts and explains the hours; it does not approve them. Your program’s rules decide what gets approved, and you apply those rules using the numbers and reasons shown.'
							]
						},
						{
							title: 'Reviewer guides',
							paragraphs: ['Open the official guide for the detailed walkthroughs and FAQ.'],
							links: [
								{
									label: 'Open a review link',
									href: 'https://docs.logbook.boogles.dev/reviewers/open-a-review-link/'
								},
								{
									label: 'Read the hours',
									href: 'https://docs.logbook.boogles.dev/reviewers/read-the-hours/'
								},
								{
									label: 'Evidence and trust',
									href: 'https://docs.logbook.boogles.dev/reviewers/evidence-and-trust/'
								},
								{
									label: 'Days and AI sessions',
									href: 'https://docs.logbook.boogles.dev/reviewers/days-and-ai-sessions/'
								},
								{ label: 'Decide', href: 'https://docs.logbook.boogles.dev/reviewers/decide/' },
								{ label: 'Your inbox', href: 'https://docs.logbook.boogles.dev/reviewers/inbox/' },
								{
									label: 'Paste into Airtable',
									href: 'https://docs.logbook.boogles.dev/reviewers/paste-into-airtable/'
								},
								{ label: 'Reviewer FAQ', href: 'https://docs.logbook.boogles.dev/reviewers/faq/' }
							]
						}
					]
				},
				{
					title: 'I run a program',
					id: 'programs',
					paragraphs: [
						'Logbook tracks coding time on a teen’s own computer, decides which minutes count, and lets your program check that result. This guide is for program owners and developers connecting a program.'
					],
					subsections: [
						{
							title: 'What your program gets',
							bullets: [
								'Credited hours with signed evidence: qualifying human activity in a coding session earns credit. During an active AI-agent run, the person must have qualifying input in that same minute; AI-only minutes are tracked separately with zero credit. Idle time and other rule-based cuts are explained.',
								'A Hackatime-shaped API for familiar calls such as authenticated/me, users/{id}/stats, and trust_factor. Most programs can switch by changing a base URL and registering a new OAuth app.',
								'Submissions with evidence: Logbook rechecks each minute against signed device logs and gives reviewers a link showing the hours and why time was cut.'
							]
						},
						{
							title: 'One app is one program',
							paragraphs: [
								'Register an app once. It can sign users in and read activity; when Take submissions is enabled, it is listed as a program and users can submit hours with its program slug. Program owners and reviewers decide on submissions. Your apps and the apps you review for are managed from the Apps page.'
							]
						},
						{
							title: 'Connect a YSWS form',
							bullets: [
								'Register the YSWS OAuth app, set its exact callback URL, and request profile plus read if the form needs the participant’s projects and time.',
								'The participant signs in and consents. The YSWS backend uses that token to list projects and read the selected date range; never put a client secret or long-lived token in browser code.',
								'The app’s submission inbox is separate: a confidential backend uses client credentials with the submissions scope to read submissions addressed to that program.',
								'A project picker is a time preview. Evidence-backed submissions still go through the Logbook agent, which returns the review link for the YSWS record.'
							]
						},
						{
							title: 'OAuth review and scopes',
							paragraphs: [
								'A Logbook admin verifies new app registrations. After verification, users may consent to the app’s registered profile and read scopes. The owner can separately apply for Fraud Squad access; admins decide that request only after verifying the app. An admin decision does not grant the admin investigation access. See “I’m on Fraud Squad” below for the selected-user and audit rules.'
							]
						},
						{
							title: 'Where to start',
							bullets: [
								'Register an app and configure its OAuth redirect URIs.',
								'Add program reviewers so volunteers can decide on submissions.',
								'Move an existing Hackatime integration by switching its API base URL and OAuth app.',
								'Use the API reference for endpoints and the receive-submissions guide to connect the workflow.',
								'Reviewers who only open links and decide do not need the API setup.'
							],
							links: [
								{
									label: 'Register an app',
									href: 'https://docs.logbook.boogles.dev/programs/register-an-app/'
								},
								{
									label: 'Add reviewers',
									href: 'https://docs.logbook.boogles.dev/programs/add-reviewers/'
								},
								{
									label: 'Switch from Hackatime',
									href: 'https://docs.logbook.boogles.dev/programs/switch-from-hackatime/'
								},
								{
									label: 'Program OAuth',
									href: 'https://docs.logbook.boogles.dev/programs/oauth/'
								},
								{
									label: 'API reference',
									href: 'https://docs.logbook.boogles.dev/programs/api-reference/'
								},
								{
									label: 'Receive submissions',
									href: 'https://docs.logbook.boogles.dev/programs/receive-submissions/'
								},
								{ label: 'Program FAQ', href: 'https://docs.logbook.boogles.dev/programs/faq/' }
							]
						}
					]
				},
				{
					title: 'I’m on Fraud Squad',
					id: 'fraud-squad',
					paragraphs: [
						'Fraud Squad access is an organization-level application attached to a Logbook OAuth app. It is separate from ordinary program review and does not require giving every reviewer a server-admin key. Each counted minute can still be traced back to logs its device signed on the day.'
					],
					subsections: [
						{
							title: 'Apply for access',
							bullets: [
								'The OAuth app owner opens the app and submits a separate Fraud Squad access application with the organization name and purpose.',
								'The owner selects the exact current app members who need access. Each selected member must have a linked Slack ID from Hack Club Auth.',
								'A Logbook admin checks the request in the Admin panel. The OAuth app must already be verified before the request can be approved.',
								'After approval, each selected member signs in to the YSWS through Logbook OAuth and personally consents to the fraud_review scope. The YSWS backend uses each person’s token server-side.'
							]
						},
						{
							title: 'What approved access can read',
							bullets: [
								'A selected member’s fraud_review token can call Logbook’s read-only investigation API for profiles, heartbeats, projects, trust logs, devices, evidence, and the user’s submission history, including program names, dates, hours, and decisions.',
								'Logbook checks the app’s approval, the token scope, and the member’s current Slack ID against the approved roster on every request.',
								'Every request is audited with the acting user, app and token, request parameters, target users, and response status. Removing a member from the approved roster blocks their next request.',
								'This OAuth scope cannot change data, issue server-admin keys, run server commands, or approve ordinary program submissions.'
							]
						},
						{
							title: 'What imported Hackatime history can show',
							paragraphs: [
								'Linking Hackatime imports heartbeat activity and its project names. Those heartbeat records do not say which YSWS received a past submission. The review page lists the submitter’s earlier Logbook submissions to the same program and counts those to other programs; the Fraud Squad API can read the full Logbook submission history. YSWS integrations would need to provide their older external submission records to include them here.'
							]
						},
						{
							title: 'Admin decisions and investigator access are separate',
							paragraphs: [
								'The server operator sets LOGBOOK_ADMIN_PANEL_SLACK_IDS to choose which linked Slack accounts can open the maker Admin panel. Admins can verify OAuth apps and approve or reject organization applications. An application decision does not add an admin to the investigator roster or grant the fraud_review scope; selected members must still authorize the app themselves.'
							]
						},
						{
							title: 'Where to start',
							bullets: [
								'If you are applying for an organization, ask the app owner to submit the Fraud Squad application and select your linked Slack ID.',
								'If you are an admin deciding a Fraud Squad application, use the Admin panel and verify the OAuth app before approving it.',
								'Use the API reference for the read-only investigation calls and their audit behavior.',
								'Verify a submission bundle when you need proof independent of the review page.',
								'A server-admin key is a separate operator-issued credential; it is not needed for the approved Fraud Squad OAuth flow.'
							],
							links: [
								{
									label: 'Server-admin keys (separate credential)',
									href: 'https://docs.logbook.boogles.dev/fraud-squad/get-an-admin-key/'
								},
								{
									label: 'Admin API',
									href: 'https://docs.logbook.boogles.dev/fraud-squad/admin-api/'
								},
								{
									label: 'Verify a bundle',
									href: 'https://docs.logbook.boogles.dev/fraud-squad/verify-a-bundle/'
								},
								{
									label: 'Read the audit log',
									href: 'https://docs.logbook.boogles.dev/fraud-squad/audit-log/'
								},
								{
									label: 'Fraud Squad FAQ',
									href: 'https://docs.logbook.boogles.dev/fraud-squad/faq/'
								}
							]
						},
						{
							title: 'Every call is recorded',
							paragraphs: [
								'Fraud Squad OAuth reads are recorded in a dedicated audit trail with the user, OAuth app, token, path, parameters, target users, and result status. Server-admin key reads have a separate audit record. Both investigation paths are read-only. Logbook’s own account bans are a separate maker-admin action, recorded in the main audit log.'
							]
						},
						{
							title: 'Related pages',
							links: [
								{
									label: 'Reviewer evidence and trust',
									href: 'https://docs.logbook.boogles.dev/reviewers/evidence-and-trust/'
								},
								{ label: 'Privacy', href: 'https://docs.logbook.boogles.dev/users/privacy/' }
							]
						}
					]
				}
			]
		},
		troubleshooting: {
			title: 'Troubleshooting',
			eyebrow: 'Troubleshooting',
			intro: 'Use these checks when the agent or editor activity does not appear in Logbook.',
			sections: [
				{
					title: 'Agent is not connected',
					paragraphs: [
						'Open Settings → Computers and confirm the device is active. Check that the Logbook agent is running in the background.',
						'If the agent is missing or reports an error, reinstall it with a fresh command from the computer settings page.'
					]
				},
				{
					title: 'Editor time is missing',
					paragraphs: [
						'Confirm that the time-tracking plugin is installed and enabled in your editor. Restart the editor after changing plugin settings.',
						'Open a code file and make edits. An idle editor window does not generate coding time. Wait briefly for the plugin to send the activity.'
					]
				},
				{
					title: 'The project, language, or editor looks wrong',
					paragraphs: [
						'Logbook can only display fields supplied by the editor plugin. Confirm that you opened a project workspace and that the plugin is active in that editor.',
						'Older records may not contain all metadata. New activity should include richer editor details when the plugin provides them.'
					]
				},
				{
					title: 'Get help',
					paragraphs: [
						'If the issue persists, collect the agent logs and include your operating system, editor name, and the time the issue happened. Do not share OAuth client secrets or access tokens.'
					]
				}
			]
		}
	};
	const docPage = $derived(pages[section]);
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
	const markdown = $derived(
		docPage
			? `# ${docPage.title}\n\n${docPage.intro}\n\n${docPage.sections.map((item) => `## ${item.title}\n\n${sectionMarkdown(item)}`).join('\n\n')}`
			: ''
	);
	function slugify(label: string) {
		return label
			.toLowerCase()
			.replace(/[^a-z0-9\s-]/g, '')
			.trim()
			.replace(/\s+/g, '-');
	}
	const editHref = $derived(
		`https://github.com/apneduniya/logbook/edit/main/web/src/lib/docs/DocsSectionArticle.svelte`
	);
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
			{#each docPage.sections as item (item.title)}
				<section id={item.id ?? slugify(item.title)} class="doc-section">
					<h2>{item.title}</h2>
					{#each item.paragraphs ?? [] as paragraph (paragraph)}<p>{paragraph}</p>{/each}
					{#if item.bullets}<ul>
							{#each item.bullets as bullet (bullet)}<li>{bullet}</li>{/each}
						</ul>{/if}
					{#if item.links}<ul class="related-links">
							{#each item.links as link (link.href)}<li>
									<a
										href={link.href}
										target={link.href.startsWith('http') ? '_blank' : undefined}
										rel={link.href.startsWith('http') ? 'noreferrer' : undefined}
									>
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
											<a
												href={link.href}
												target={link.href.startsWith('http') ? '_blank' : undefined}
												rel={link.href.startsWith('http') ? 'noreferrer' : undefined}
											>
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
			<a href="/docs">← Overview</a>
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
		color: var(--color-ink-2);
		line-height: 1.7;
	}
	.doc-section a {
		color: var(--color-accent-strong);
	}
	.doc-section ul {
		display: grid;
		gap: 7px;
		padding-left: 20px;
	}
</style>
