import { existsSync, readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { marked } from 'marked';
import { describe, expect, it } from 'vitest';
import { EDITOR_GUIDES } from './hackatime-guides.ts';
import { prepareHackatimeGuide } from './render-hackatime-guide.ts';

// What the installer writes to ~/.wakatime.cfg (docs/agent/install.md).
const AGENT_API_URL = 'http://127.0.0.1:47231/api/v1';

const guides = EDITOR_GUIDES.map((guide) => {
	const markdown = prepareHackatimeGuide(guide.markdown);
	return {
		slug: guide.slug,
		source: guide.markdown,
		markdown,
		html: marked.parse(markdown, { async: false })
	};
});
const guide = (slug: string) => guides.find((g) => g.slug === slug)!;
const staticFile = (path: string) =>
	fileURLToPath(new URL(`../../../static${decodeURI(path)}`, import.meta.url));
const settingsPage = readFileSync(
	fileURLToPath(new URL('../../routes/settings/+page.svelte', import.meta.url)),
	'utf8'
);

describe('editor guides', () => {
	it('loads every guide', () => {
		expect(guides.length).toBe(73);
	});

	it.each(guides)('$slug sends nothing to Hackatime', ({ markdown }) => {
		// No link to Hackatime's site: its setup page, settings, API key page or API.
		expect(markdown).not.toMatch(/hackatime\.hackclub\.com/);
		// Every config line the guide shows points at the agent.
		for (const [, url] of markdown.matchAll(/^\s*api_url\s*=\s*(\S+)/gm)) {
			expect(url).toBe(AGENT_API_URL);
		}
	});

	it('tells plugins that need an address the agent’s', () => {
		expect(guide('unity').markdown).toContain(`\`${AGENT_API_URL}/\``);
		expect(guide('unreal-engine-4').markdown).toContain(`\`${AGENT_API_URL}\``);
		expect(guide('intellij-idea').markdown).toContain(`api_url = ${AGENT_API_URL}`);
	});

	it.each(guides)('$slug sends nobody to a person for help', ({ markdown }) => {
		expect(markdown).not.toMatch(/slack\.com\/team\//);
		expect(markdown).not.toMatch(/#hackatime-help|DMs|pinging @/);
	});

	it('keeps plugin authors’ credits as they wrote them', () => {
		expect(guide('unity').markdown).toContain(
			"created a fork of **[Vladfaust's plugin](https://github.com/vladfaust/unity-wakatime)** to work with Hackatime."
		);
		expect(guide('unity').markdown).toContain(
			'**Special thanks to [Daniel-George](https://github.com/Daniel-Geo) for editing the original plugin for use with Hackatime.**'
		);
		expect(guide('aseprite').markdown).toContain(
			'**[espcaa](https://github.com/espcaa)** who created this plugin to work with Hackatime.'
		);
		expect(guide('godot').markdown).toContain('*Plugin created by [Bartosz (BudzioT)]');
		for (const { markdown } of guides) {
			expect(markdown).not.toMatch(/(?:to work|for use) with Logbook/);
		}
	});

	it.each(guides)('$slug serves every image from Logbook', ({ html }) => {
		const srcs = [...html.matchAll(/<img[^>]*\ssrc="([^"]+)"/g)].map(([, src]) => src);
		const missing = srcs.filter(
			(src) => !src.startsWith('/hackatime-docs/') || !existsSync(staticFile(src))
		);
		expect(missing).toEqual([]);
	});

	it.each(guides)('$slug marks each themed screenshot so one shows', ({ html }) => {
		const shots = [...html.matchAll(/<img[^>]*>/g)].map(([tag]) => tag);
		const srcs = shots.map((tag) => tag.match(/\ssrc="([^"]+)"/)?.[1]);
		expect(new Set(srcs).size).toBe(srcs.length);
		for (const tag of shots) {
			const theme = tag.match(/-(light|dark)\.png"/)?.[1];
			if (theme) expect(tag).toContain(`data-docs-theme="${theme}"`);
		}
	});

	it.each(guides)('$slug leaves no MDX or relative links behind', ({ source, markdown, html }) => {
		expect(markdown).not.toMatch(/^import\s/m);
		expect(markdown).not.toMatch(/<\/?(?:Accordion|AccordionItem|Expandable|Panel|Tooltip)\b/);
		expect(markdown).not.toMatch(/\.src\}/);
		expect(html).not.toMatch(/(?:href|src)="\.{1,2}\//);
		// Only the source's fenced blocks become code blocks; indented MDX doesn't.
		const fences = (source.match(/^\s*```/gm) ?? []).length / 2;
		expect((html.match(/<pre>/g) ?? []).length).toBe(fences);
	});

	it.each(guides)('$slug links only to pages that exist', ({ html }) => {
		for (const [, href] of html.matchAll(/href="(\/[^"]*)"/g)) {
			const [path, hash] = href.split('#');
			if (path.startsWith('/docs/editors/')) {
				expect(guides.map((g) => g.slug)).toContain(path.slice('/docs/editors/'.length));
			} else if (path === '/settings') {
				expect(settingsPage).toContain(`anchor="${hash}"`);
			} else {
				expect(['/', '/docs']).toContain(path);
			}
		}
	});
});
