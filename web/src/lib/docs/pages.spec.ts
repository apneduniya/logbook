import { existsSync, readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';
import {
	DOC_PAGES,
	DOCS_SITE,
	linksSite,
	SITE_NOTE,
	type DocLink,
	type DocPage,
	type DocSection
} from './pages.ts';

// Docs site pages the in-app docs may link. The site (the docs/site branch)
// still describes the previous release, these pages included, until it is
// updated: docs/deploy.md (step 7) lists what changed on each, and the
// pages that link it say so (SITE_NOTE). Pages left out describe more of
// it (the review page's TRUST panel and submitter, the inbox's submitter
// column, admin-key-only Fraud Squad access, bans staying in Hackatime,
// rules v1 as the current rules).
const CHECKED_SITE_PAGES = [
	'/users/install/',
	'/users/coming-from-hackatime/',
	'/users/check-it-works/',
	'/users/privacy/',
	'/users/troubleshooting/',
	'/reviewers/open-a-review-link/',
	'/reviewers/read-the-hours/',
	'/reviewers/days-and-ai-sessions/',
	'/reviewers/decide/',
	'/reviewers/paste-into-airtable/',
	'/programs/oauth/',
	'/programs/register-an-app/',
	'/programs/add-reviewers/',
	'/programs/switch-from-hackatime/',
	'/programs/api-reference/',
	'/fraud-squad/verify-a-bundle/',
	'/fraud-squad/audit-log/',
	'/fraud-squad/get-an-admin-key/'
];
const REPO_DOCS = 'https://github.com/apneduniya/logbook/blob/main/';

function sections(list: DocSection[]): DocSection[] {
	return list.flatMap((s) => [s, ...sections(s.subsections ?? [])]);
}
const all = Object.values(DOC_PAGES).flatMap((page) => sections(page.sections));
const links = all.flatMap((s) => s.links ?? []);
const text = all.flatMap((s) => [...(s.paragraphs ?? []), ...(s.bullets ?? [])]).join('\n');

// GitHub's heading anchors: lower case, punctuation dropped, spaces to dashes.
const anchor = (heading: string) =>
	heading
		.toLowerCase()
		.replace(/[^\p{L}\p{N}\s_-]/gu, '')
		.replace(/\s/g, '-');

describe('in-app docs pages', () => {
	it.each(links.filter((l) => l.href.startsWith(DOCS_SITE)))(
		'links only checked docs site pages: $href',
		({ href }) => {
			expect(CHECKED_SITE_PAGES).toContain(href.slice(DOCS_SITE.length));
		}
	);

	it.each(links.filter((l) => l.href.startsWith(REPO_DOCS)))(
		'links repository docs that exist: $href',
		({ href }) => {
			const [path, hash] = href.slice(REPO_DOCS.length).split('#');
			const file = fileURLToPath(new URL(`../../../../${path}`, import.meta.url));
			expect(existsSync(file), path).toBe(true);
			if (hash) {
				const headings = [...readFileSync(file, 'utf8').matchAll(/^#+\s+(.+)$/gm)];
				expect(headings.map(([, h]) => anchor(h))).toContain(hash);
			}
		}
	);

	// Until the site is updated (docs/deploy.md, step 7) a linked page can
	// still describe the previous release, so a page that links one says so.
	it('finds the docs site links of a page, subsections included', () => {
		const page = (links: DocLink[]): DocPage => ({
			title: 'T',
			eyebrow: 'T',
			intro: 'T',
			sections: [{ title: 'A', subsections: [{ title: 'B', links }] }]
		});
		expect(linksSite(page([{ label: 'Privacy', href: `${DOCS_SITE}/users/privacy/` }]))).toBe(true);
		expect(linksSite(page([{ label: 'Rules', href: `${REPO_DOCS}docs/STRUGGLE-RULES.md` }]))).toBe(
			false
		);
		expect(Object.keys(DOC_PAGES).filter((id) => linksSite(DOC_PAGES[id]))).toEqual([
			'getting-started',
			'configuration',
			'oauth',
			'troubleshooting'
		]);
	});

	it('says what the docs site can describe and which page is current', () => {
		expect(SITE_NOTE).toMatch(/can describe the previous one/);
		expect(SITE_NOTE).toMatch(/this page is current/);
	});

	// Fraud Squad investigators can read any account (docs/THREAT-MODEL.md).
	it('says who else can read your activity', () => {
		const privacy = sections(DOC_PAGES.configuration.sections).find((s) => s.title === 'Privacy');
		const said = (privacy?.paragraphs ?? []).join('\n');
		expect(said).toMatch(/investigators on a Fraud Squad roster that a maker admin approved/);
		expect(said).toMatch(/server admins/);
		expect(said).toMatch(/file paths/);
		expect(said).toMatch(/every read is recorded/);
	});

	it('says Logbook runs its own bans', () => {
		expect(text).not.toMatch(/bans (?:remain|stay) in Hackatime/i);
		expect(text).toMatch(/Logbook runs its own bans/);
	});

	it('describes rules v2: agent minutes count only with input in that minute', () => {
		expect(text).toMatch(/While an AI agent works, a minute counts when you are at the keyboard/);
		expect(text).not.toMatch(/within (?:the last )?3 minutes/);
	});
});
