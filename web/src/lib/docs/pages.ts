/**
 * The in-app docs pages under /docs/[section] (DocsSectionArticle.svelte).
 * They are short on purpose: each links to the full docs site, or to the
 * repository's docs, where those say more. The docs site pages they may
 * link are listed in pages.spec.ts.
 */

/** Section links all leave the app. */
export type DocLink = { label: string; href: `https://${string}` };

export type DocSection = {
	title: string;
	/** The anchor; a slug of the title when unset. */
	id?: string;
	paragraphs?: string[];
	bullets?: string[];
	links?: DocLink[];
	subsections?: DocSection[];
};

export type DocPage = { title: string; eyebrow: string; intro: string; sections: DocSection[] };

export const DOCS_SITE = 'https://docs.logbook.boogles.dev';

/**
 * What a page that links the docs site says about it. The site is updated
 * after each release (docs/deploy.md, step 7), so for a while its pages can
 * describe the previous one.
 */
export const SITE_NOTE =
	'Pages on the docs site are updated after each release, so for a while they can describe the previous one. Where they differ from this page, this page is current.';
const REPO = 'https://github.com/apneduniya/logbook/blob/main';
/** The full crediting rules (docs/STRUGGLE-RULES.md). */
export const RULES_DOC = `${REPO}/docs/STRUGGLE-RULES.md`;

const site = (label: string, path: string): DocLink => ({
	label,
	href: `${DOCS_SITE}${path}` as `https://${string}`
});
const repo = (label: string, path: string): DocLink => ({
	label,
	href: `${REPO}${path}` as `https://${string}`
});

/** Whether any section of `page` links the docs site. */
export function linksSite(page: DocPage): boolean {
	const links = (sections: DocSection[]): DocLink[] =>
		sections.flatMap((s) => [...(s.links ?? []), ...links(s.subsections ?? [])]);
	return links(page.sections).some((link) => link.href.startsWith(DOCS_SITE));
}

export const DOC_PAGES: Record<string, DocPage> = {
	'getting-started': {
		title: 'Getting started',
		eyebrow: 'Getting started',
		intro: 'Install the Logbook agent, connect an editor and see your first coding time.',
		sections: [
			{
				title: 'Install the agent',
				paragraphs: [
					'Open Settings → Install keys and press Get my install command. Run the command on the computer you code on: in a terminal on macOS and Linux, or in PowerShell on Windows. The command holds a new key for that computer and is shown once, so don’t paste it anywhere public.',
					'The installer starts the agent, which runs in the background and starts again when you log in. It also points ~/.wakatime.cfg at the agent, so your editor plugins send their activity to it.'
				],
				links: [site('Install Logbook', '/users/install/')]
			},
			{
				title: 'Connect an editor',
				paragraphs: [
					'Pick your editor under Editors and follow its steps. If your editor already has a WakaTime or Hackatime plugin, keep it and restart the editor: it reads ~/.wakatime.cfg when it starts.',
					'If you used Hackatime before, the agent also sends a copy of each heartbeat to Hackatime, so programs that still read Hackatime keep working.'
				],
				links: [site('Coming from Hackatime', '/users/coming-from-hackatime/')]
			},
			{
				title: 'Check your first session',
				paragraphs: [
					'Open a project and edit a file. Your time shows on Home within a few minutes.',
					'An editor that is only open doesn’t count. Logbook counts the minutes you are at the keyboard and working: see How counting works on the overview.'
				],
				links: [site('Check it works', '/users/check-it-works/')]
			}
		]
	},
	configuration: {
		title: 'Configuration',
		eyebrow: 'Configuration',
		intro: 'Your computers, projects, Hackatime history, appearance and what Logbook keeps.',
		sections: [
			{
				title: 'Computers and keys',
				paragraphs: [
					'Each computer gets its own key, under Settings → Install keys. Revoke a key to stop its computer sending time.',
					'Settings → Computers lists every computer the agent runs on and when it last uploaded. Disconnect a computer you no longer use; its counted time stays.'
				]
			},
			{
				title: 'Projects',
				paragraphs: [
					'Logbook groups time by the project name your editor plugin sends: usually the git repository, or the folder you opened. Open Projects to see each one. A project’s page links its GitHub repository, hides it from your public profile or archives it.',
					'To give a folder a fixed project name, add a .wakatime-project file to it.'
				],
				links: [
					{
						label: 'The .wakatime-project file',
						href: 'https://github.com/wakatime/wakatime-cli/blob/develop/USAGE.md#wakatime-project-file'
					}
				]
			},
			{
				title: 'Import Hackatime history',
				paragraphs: [
					'Link Hackatime in Settings to import your Hackatime history in the background, the last 30 days first. A project’s page splits its time at the keyboard into time imported from Hackatime and time tracked by Logbook; a heartbeat both have counts once. Imported time is never counted time.',
					'Imported heartbeats don’t say which program received a past submission. Review pages show only earlier submissions made through Logbook: your earlier submissions of the project to the same program, and how many went to other programs.'
				]
			},
			{
				title: 'AI-assisted coding',
				paragraphs: [
					'Logbook counts AI work by the same rules as typing. While an AI agent works, a minute counts when you are at the keyboard in that minute. Minutes the agent works while you are away are shown as agent time and never counted.',
					'Your dashboard shows agent time apart from your own, by AI tool.'
				],
				links: [{ label: 'The crediting rules', href: RULES_DOC }]
			},
			{
				title: 'Appearance',
				paragraphs: [
					'Settings → Appearance picks a palette (the default slate one, or one of the T3 and Hackatime palettes) and System, Light or Dark. The choice is saved in this browser only.'
				]
			},
			{
				title: 'Privacy',
				paragraphs: [
					'The agent sends Logbook your editor heartbeats (time, project, file path, language, editor, branch and computer name), your minutes with their labels and the AI tool that worked in agent minutes, and one signed fingerprint per computer per day. It never records prompt text, the AI’s answers, your code, keystrokes or the screen. More leaves your computer only when you submit hours, and only after you confirm.',
					'The sidebar shows your Slack profile photo. It loads from Cachet (cachet.dunkirk.sh), a Hack Club community service, by your Slack ID, so Cachet sees your Slack ID and your IP address. Without a Slack ID you get a pixel pattern instead.',
					'To look into cheating, two groups can read any account’s activity: investigators on a Fraud Squad roster that a maker admin approved, through their organization’s app, and Logbook’s server admins. They see your email, your heartbeats with their file paths, your projects, computers, Hackatime trust history, evidence and submissions. They can’t change anything, and every read is recorded with who read whose data.'
				],
				links: [site('Privacy', '/users/privacy/')]
			}
		]
	},
	oauth: {
		title: 'OAuth',
		eyebrow: 'OAuth',
		intro:
			'Sign-in, OAuth apps, and the guides for people who review submissions, run programs or work on Fraud Squad.',
		sections: [
			{
				title: 'Sign in with Hack Club Auth',
				paragraphs: [
					'You sign in to Logbook with Hack Club Auth. Logbook keeps your name, email and Slack ID. The Slack ID links your account to maker-admin access, bans and Fraud Squad rosters; on its own it grants nothing. Settings shows it to you; apart from maker admins, nobody else sees it.'
				]
			},
			{
				title: 'OAuth apps',
				paragraphs: [
					'Open My OAuth Apps to register an app, or to manage the apps you own or review for.',
					'A new app is unverified: people can grant it only profile, and it can’t take submissions. Its owner asks for verification on the app’s page. Once a maker admin verifies it, people can also grant read, and with Take submissions on it becomes a program. Scopes are fixed when the app is registered.',
					'Changing the app’s name, homepage or redirect URIs sends it back for verification and ends every grant and token it holds, Fraud Squad access included. Turning Take submissions on or off doesn’t.'
				],
				links: [
					site('Program OAuth', '/programs/oauth/'),
					repo('OAuth API', '/docs/api/programs.md#oauth-2')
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
							'One page per submission: the counted hours beside time at the keyboard and what the one-third AI rule would give; whether Logbook’s server recounted every minute from logs the submitter’s computer signed; each cut and flag with its reason; every day minute by minute, with commits and AI sessions; the submitter’s earlier submissions of the same project to your program, with their decisions, and how many went to other programs; a paragraph for Airtable; and, for the program’s reviewers, Approve, Adjust and Reject.',
							'The page doesn’t show who submitted or their Hackatime account. When you decide, Logbook checks on its server that the account can still be credited, for example that it isn’t banned.'
						]
					},
					{
						title: 'The usual path',
						bullets: [
							'Open the review link. Reading needs no account; deciding needs you to sign in as a reviewer for the program.',
							'Read the hours, then the cuts and flags.',
							'Check the evidence line, the days and the AI sessions when something needs a closer look.',
							'To confirm the submission is your applicant’s, enter their Logbook username or Slack ID under Submitter, or press Check on its row in the inbox. You learn only yes or no, and each check is recorded.',
							'Approve, adjust or reject.',
							'Copy the justification into Airtable. Many submissions? Work from your program’s inbox, under My OAuth Apps.'
						]
					},
					{
						title: 'What Logbook decides',
						paragraphs: [
							'Logbook counts and explains the hours; it doesn’t approve them. Your program’s rules decide what gets approved, and you apply them with the numbers and reasons shown.'
						]
					},
					{
						title: 'Reviewer guides',
						paragraphs: ['The full guides walk through each part of the page.'],
						links: [
							site('Open a review link', '/reviewers/open-a-review-link/'),
							site('Read the hours', '/reviewers/read-the-hours/'),
							site('Days and AI sessions', '/reviewers/days-and-ai-sessions/'),
							site('Decide', '/reviewers/decide/'),
							site('Paste into Airtable', '/reviewers/paste-into-airtable/')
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
							'Counted hours with evidence: a minute counts when the person was at the keyboard and working in it, with or without AI. Idle time and time an AI agent worked alone are cut, and every cut is explained.',
							'A Hackatime-shaped API for the calls programs already make, such as authenticated/me, users/{id}/stats and trust_factor. Most programs switch by changing a base URL and registering a new OAuth app.',
							'Submissions with evidence: Logbook rechecks every minute against signed device logs and gives your reviewers a link with the hours and why time was cut, without who submitted.'
						]
					},
					{
						title: 'One app is one program',
						paragraphs: [
							'Register an app once. It can sign people in and read their activity. With Take submissions on, and once a maker admin has verified it, it is a program: people send it their hours with its program ID, and its owner and reviewers decide on them. Your apps, and the apps you review for, are under My OAuth Apps.'
						]
					},
					{
						title: 'Connect a YSWS form',
						bullets: [
							'Register the YSWS’s OAuth app with its exact callback URL, and request profile plus read if the form needs the participant’s projects and time.',
							'The participant signs in and allows it. The YSWS backend uses that token to list projects and read the chosen date range. Never put a client secret or long-lived token in browser code.',
							'The app’s submission inbox is separate: a confidential backend uses client credentials with the submissions scope to read submissions sent to the program.',
							'A project picker only previews time. Evidence-backed hours are submitted from Logbook: from the project’s page, which asks the agent on the participant’s computer, or with logbook submit. Either returns the review link for the YSWS record.'
						],
						links: [repo('Connect a YSWS form (full guide)', '/docs/integrations/ysws.md')]
					},
					{
						title: 'Verification and scopes',
						paragraphs: [
							'A maker admin verifies new apps. Only then can people grant read, and only then can the app take submissions. A maker admin can also take verification back; the app then loses every grant and token, and its owner can ask again.',
							'The owner can apply separately for Fraud Squad access, which a maker admin decides only for a verified app. Maker admins never decide on apps or applications they are part of, and deciding grants them nothing. See “I’m on Fraud Squad” below.'
						]
					},
					{
						title: 'Where to start',
						bullets: [
							'Register an app and set its redirect URIs.',
							'Add reviewers, so volunteers can decide on submissions.',
							'Moving from Hackatime? Switch the API base URL and the OAuth app.',
							'Reviewers who only open links and decide don’t need any of this.'
						],
						links: [
							site('Register an app', '/programs/register-an-app/'),
							site('Add reviewers', '/programs/add-reviewers/'),
							site('Switch from Hackatime', '/programs/switch-from-hackatime/'),
							site('API reference', '/programs/api-reference/'),
							repo('Submissions API', '/docs/api/submissions.md')
						]
					}
				]
			},
			{
				title: 'I’m on Fraud Squad',
				id: 'fraud-squad',
				paragraphs: [
					'Fraud Squad reads Logbook’s read-only, audited investigation API through an OAuth app that a maker admin approved for it. It doesn’t need a server-admin key. Each counted minute can still be traced back to logs its device signed on the day.'
				],
				subsections: [
					{
						title: 'Apply for access',
						bullets: [
							'The owner of a verified OAuth app adds each investigator to the app as a reviewer, and asks them for the Slack ID shown in their Logbook Settings. Logbook doesn’t show members’ Slack IDs to the owner.',
							'On the app’s page, the owner applies for Fraud Squad access with the organization, the purpose and those Slack IDs.',
							'A maker admin checks the application in the Admin panel, including that every Slack ID belongs to a current member of the app, and approves or rejects it.',
							'After approval, each investigator signs in to the organization’s tool through Logbook OAuth and allows the fraud_review scope. The tool keeps each person’s token on its server.'
						]
					},
					{
						title: 'What approved access can read',
						bullets: [
							'A fraud_review token can call the investigation API for profiles, heartbeats, projects, trust logs, devices, evidence and the user’s submission history.',
							'On every request Logbook checks the app’s approval, the token’s scope and the investigator’s current Slack ID against the approved roster. Removing someone from the roster, or from the app, blocks their next request.',
							'Every request is audited: the acting user, app and token, the parameters, the users read and the result.',
							'The scope can’t change data, issue server-admin keys or decide program submissions.'
						]
					},
					{
						title: 'What imported Hackatime history can show',
						paragraphs: [
							'Linking Hackatime imports heartbeats and their project names. They don’t say which program received a past submission. A review page lists the submitter’s earlier Logbook submissions of the project to the same program and only counts those to other programs; the investigation API reads the full history of submissions made through Logbook. Older submissions made elsewhere would have to come from those programs.'
						]
					},
					{
						title: 'Bans',
						paragraphs: [
							'Logbook runs its own bans. When the server’s recount of a submission disagrees with the device, it opens an integrity report in the Admin panel. A report never bans anyone by itself: a maker admin reviews it and can ban the account from the report, or ban any account by its username or Slack ID, with a reason the person sees. A ban revokes the account’s keys and its OAuth grants and tokens, and Logbook stops accepting its activity. Hackatime’s own bans still apply too.'
						]
					},
					{
						title: 'Admin decisions and investigator access are separate',
						paragraphs: [
							'The server operator lists maker admins by Slack ID in LOGBOOK_ADMIN_PANEL_SLACK_IDS. Maker admins verify apps, decide Fraud Squad applications and review integrity reports. Deciding an application doesn’t put them on its roster or grant them fraud_review, and they can’t decide on apps or applications they are part of.'
						]
					},
					{
						title: 'Where to start',
						bullets: [
							'Applying for an organization? Ask the app owner to apply and to include your Slack ID.',
							'Use the admin API reference for the investigation calls; a fraud_review token calls the same endpoints.',
							'Verify a submission’s bundle when you want proof that doesn’t rely on Logbook’s server.',
							'A server-admin key is a separate credential that only the server operator issues. The Fraud Squad OAuth flow doesn’t need one.'
						],
						links: [
							repo('Admin API', '/docs/api/admin.md'),
							site('Verify a bundle', '/fraud-squad/verify-a-bundle/'),
							site('Read the audit log', '/fraud-squad/audit-log/'),
							site('Server-admin keys', '/fraud-squad/get-an-admin-key/')
						]
					},
					{
						title: 'Every call is recorded',
						paragraphs: [
							'Fraud Squad OAuth reads are recorded in their own audit trail, with the user, app, token, path, parameters, the users read and the result. Server-admin key reads are audited separately. Both investigation paths are read-only. Logbook’s own bans are a separate maker-admin action, recorded in the main audit log.'
						],
						links: [site('Privacy', '/users/privacy/')]
					}
				]
			}
		]
	},
	troubleshooting: {
		title: 'Troubleshooting',
		eyebrow: 'Troubleshooting',
		intro: 'Checks to run when your time doesn’t show up in Logbook.',
		sections: [
			{
				title: 'Is the agent running?',
				paragraphs: [
					'On the computer you code on, open http://127.0.0.1:47231 in a browser. It is the agent’s status page. If it doesn’t open, the agent isn’t running: run the install command again from Settings → Install keys.',
					'logbook doctor checks the whole setup and prints a fix under every problem.'
				]
			},
			{
				title: 'Editor time is missing',
				paragraphs: [
					'Restart the editor after installing: plugins read ~/.wakatime.cfg only when they start. Check that its api_url is http://127.0.0.1:47231/api/v1. If something changed it, run the install command again.',
					'Open a code file and edit it. An editor that is only open sends nothing.'
				]
			},
			{
				title: 'The project, language or editor looks wrong',
				paragraphs: [
					'Logbook shows what the editor plugin sends. Check that you opened the project’s folder, and that the plugin is enabled in that editor.',
					'Older records may lack some details. New activity has them when the plugin sends them.'
				]
			},
			{
				title: 'Get help',
				paragraphs: [
					'The full troubleshooting guide explains logbook doctor’s messages. Still stuck? Open an issue on GitHub with your operating system, your editor and what logbook doctor prints. Never share your install command, your key or a token.'
				],
				links: [
					site('Troubleshooting', '/users/troubleshooting/'),
					{ label: 'Logbook issues', href: 'https://github.com/apneduniya/logbook/issues' }
				]
			}
		]
	}
};
